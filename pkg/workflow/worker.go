/*
 * TencentBlueKing is pleased to support the open source community by making
 * 蓝鲸智云 - 节点管理 (BlueKing - Node Management) available.
 * Copyright (C) Tencent. All rights reserved.
 * Licensed under the MIT License (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at http://opensource.org/licenses/MIT
 * Unless required by applicable law or agreed to in writing,
 * software distributed under the License is distributed on
 * an "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND,
 * either express or implied. See the License for the
 * specific language governing permissions and limitations under the License.

 * We undertake not to change the open source license (MIT license) applicable

 * to the current version of the project delivered to anyone in the future.
 */

// Package workflow ...
package workflow

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"runtime/debug"
	"slices"
	"time"

	"github.com/RichardKnop/machinery/v2/tasks"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/logger"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/action"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/common"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/metric"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/operation"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

// IWorker describes the workflow worker.
type IWorker interface {
}

const (
	consumerTag                        = ""
	engineMaxRetryLimit                = uint(10)
	longTailActionRetryDelayMultiplier = 5
)

func (mgr *manager) launchWorker() error {
	if !mgr.isRunning {
		return errors.New("operation instance manager is not running")
	}

	for _, actionDef := range mgr.registeredActionDefs {
		if err := mgr.server.RegisterTask(actionDef.Name(), mgr.do); err != nil {
			return err
		}
	}

	queueNames := mgr.resolveConsumeQueueNames()

	for _, name := range queueNames {
		worker := mgr.server.NewCustomQueueWorker(consumerTag, mgr.WorkerNum, name)

		worker.SetErrorHandler(func(err error) {
			logger.G.Sys().WithErr(err).Error("worker error")
		})
		worker.SetPreTaskHandler(func(_ *tasks.Signature) {})
		worker.SetPostTaskHandler(func(_ *tasks.Signature) {})

		launchErr := make(chan error, 1)
		mgr.launchWorkerErrs = append(mgr.launchWorkerErrs, launchErr)
		mgr.workers = append(mgr.workers, worker)
		worker.LaunchAsync(launchErr)
	}

	return nil
}

// resolveConsumeQueueNames resolves the machinery queue names consumed by this manager's workers.
// When mgr.consumeQueues is empty, the queues of all registered actions are consumed;
// otherwise only the configured queues are consumed.
func (mgr *manager) resolveConsumeQueueNames() []string {
	if len(mgr.consumeQueues) != 0 {
		return conv.SliceUnique(mgr.consumeQueues)
	}

	queueNames := make([]string, 0, len(mgr.registeredActionDefs))
	for _, actionDef := range mgr.registeredActionDefs {
		queueNames = append(queueNames, string(actionDef.Queue()))
	}

	return conv.SliceUnique(queueNames)
}

// do executes the action defined by actionName for the operation instance with operationInstanceID.
// this func only accept context.Context as input, so we accept context.Context and then change it to contextx.IContext.
//
// nolint: funlen,gocognit,cyclop,gocyclo,lll,nonamedreturns
func (mgr *manager) do(ctx context.Context, actionName string, operationInstanceID string, traceID string, spanID string) (err error) {
	tid, err := trace.TraceIDFromHex(traceID)
	if err != nil {
		logger.G.Sys().With("trace-id", traceID).WithErr(err).Error("get invalid trace id")
	}

	sid, err := trace.SpanIDFromHex(spanID)
	if err != nil {
		logger.G.Sys().With("trace-id", traceID).WithErr(err).Error("get invalid span id")
	}

	spanCtx := trace.NewSpanContext(trace.SpanContextConfig{
		TraceID:    tid,
		SpanID:     sid,
		TraceFlags: trace.FlagsSampled,
		Remote:     true,
	})
	ctx = trace.ContextWithSpanContext(ctx, spanCtx)

	tracer := mgr.traceSvc.TracerProvider().Tracer(scopeNameAction)
	ctx, span := tracer.Start(ctx, fmt.Sprintf("%s %s", scopeNamePrefixAction, actionName),
		trace.WithAttributes(
			attribute.String(attributeKeyActionName, actionName),
			attribute.String(attributeKeyOperationInstanceID, operationInstanceID)),
		trace.WithSpanKind(trace.SpanKindConsumer),
	)
	defer func() {
		if err != nil {
			span.SetStatus(codes.Error, err.Error())
			span.RecordError(err)
		} else {
			span.SetStatus(codes.Ok, "")
		}
		span.End()
	}()

	span.AddEvent(spanEventActionReceived)

	actionDef, ok := mgr.registeredActionDefs[actionName]
	if !ok {
		// record metric.
		metric.ActionNotRegistered(actionName)

		return fmt.Errorf("action not registered, name(%s)", actionName)
	}

	nCtx := contextx.New(ctx, contextx.WithMessageID(actionMessageID(operationInstanceID, actionName)))

	// get operation instance.
	operInstBriefData, err := mgr.stgOperationInstance.GetOperationInstanceBriefData(nCtx, operationInstanceID)
	if err != nil {
		logger.G.Sys().Ctx(nCtx).WithErr(err).With("oper-inst-id", operationInstanceID).Error("failed to get operation instance brief data")

		return fmt.Errorf("failed to get operation instance brief data. "+
			"oper-inst-id(%s): %v", operationInstanceID, err)
	}

	// nolint: contextcheck
	refreshMsgCtx, refreshMsgCancel := contextx.WithCancel(contextx.From(nCtx))
	defer refreshMsgCancel()
	go mgr.autoRefreshExtraExecutionMsg(refreshMsgCtx, operInstBriefData)

	if execErr := mgr.doOperExtraExecution(nCtx, operInstBriefData); execErr != nil {
		logger.G.Sys().Ctx(nCtx).WithErr(execErr).
			With("oper-inst-id", operationInstanceID).
			Error("failed to do operation instance extra execution before do action")

		return fmt.Errorf("failed to do operation instance extra execution. oper-inst-id(%s): %v", operationInstanceID, execErr)
	}

	// nolint: contextcheck
	actionErr := mgr.doAction(nCtx, actionDef, operInstBriefData)

	// when action finished, we also need to execute the extra execution if needed, and update the operation instance state.
	if execErr := mgr.doOperExtraExecution(nCtx, operInstBriefData); execErr != nil {
		logger.G.Sys().Ctx(nCtx).WithErr(execErr).
			With("oper-inst-id", operationInstanceID).
			Error("failed to do operation instance extra execution after do action")

		if actionErr != nil {
			bothErr := fmt.Errorf("do action error: %v; after action finished do extra execution error: %v", actionErr, execErr)
			logger.G.Sys().Ctx(nCtx).WithErr(bothErr).
				With("oper-inst-id", operationInstanceID).
				Error("failed to do action and operation instance extra execution after do action")

			return fmt.Errorf("failed to do extra execution after do action.oper-inst-id(%s): both error: %v", operationInstanceID, bothErr)
		}

		return fmt.Errorf("failed to do operation instance extra execution after action execution. oper-inst-id(%s): %v",
			operationInstanceID, execErr)
	}

	return actionErr
}

// nolint: funlen,gocognit,cyclop,gocyclo,lll
func (mgr *manager) doAction(nCtx contextx.IContext, actionDef action.Definition, operInstBriefData *operation.InstanceBriefData) error {
	operationInstanceID := operInstBriefData.Metadata.OperationInstanceID

	span := trace.SpanFromContext(nCtx)

	// get action instance.
	actionInstData, err := mgr.stgActionInstance.GetActionInstanceData(nCtx, operationInstanceID, actionDef.Name())
	if err != nil {
		// record metric.
		metric.ActionDataNotFound(actionDef.Name())

		operInstBriefData.Lifecycle.EndByActionState(action.StateFailed)
		if refreshErr := mgr.refreshOperationInstanceState(nCtx, operInstBriefData); refreshErr != nil {
			logger.G.Sys().Ctx(nCtx).WithErr(refreshErr).With(
				"oper-inst-id", operationInstanceID, "action-name", actionDef.Name()).
				Error("failed to refresh operation instance state after failed to get action instance data")

			return fmt.Errorf("failed to get action instance data from operation instance. "+
				"oper-inst-id(%s), action-name(%s): %w; additionally failed to refresh operation instance state: %v",
				operationInstanceID, actionDef.Name(), err, refreshErr)
		}

		return fmt.Errorf("failed to get action instance data from operation instance. "+
			"oper-inst-id(%s), action-name(%s): %w", operationInstanceID, actionDef.Name(), err)
	}

	// record metric.
	m := metric.NewActionProcess(actionInstData).Start()
	defer m.End(actionInstData.Lifecycle)

	// handle operation instance lifecycle.
	if !operInstBriefData.Lifecycle.IsRunning() {
		operInstBriefData.Lifecycle.Start()
		if refreshErr := mgr.refreshOperationInstanceState(nCtx, operInstBriefData); refreshErr != nil {
			logger.G.Sys().Ctx(nCtx).WithErr(refreshErr).With(
				"oper-inst-id", operationInstanceID, "action-name", actionDef.Name()).
				Error("failed to refresh operation instance state after failed to start")

			return fmt.Errorf("failed to start operation instance. "+
				"oper-inst-id(%s), action-name(%s): %v", operationInstanceID, actionDef.Name(), refreshErr)
		}
	}

	// update latest action brief data to instance and operation.
	if err = mgr.updateOperationLatestActionBriefData(nCtx, operationInstanceID, actionDef, operInstBriefData); err != nil {
		return err
	}

	// handle action content.
	if actionInstData.IsFirst() {
		// first action should get content from operation instance init data.
		actionInstData.Content = operInstBriefData.Metadata.InitContent
	} else {
		// not-first action should get content from previous action.
		preActionName := operInstBriefData.Metadata.ActionNames[actionInstData.Index-1]
		preActionInstData, err := mgr.stgActionInstance.GetActionInstanceData(nCtx, operationInstanceID, preActionName)
		if err != nil {
			return fmt.Errorf("failed to get pre action instance data from operation instance. "+
				"oper-inst-id(%s), action-name(%s): %v", operationInstanceID, preActionName, err)
		}

		actionInstData.Content = preActionInstData.Content
	}

	// Callbacks may add private data while the action runs. Only keys visible
	// to this action at startup can be removed when it finishes.
	initialPrivateKeys := slices.Collect(maps.Keys(actionInstData.PrivateData))

	// execute and wait for action done.
	// nolint: contextcheck
	executeErr := mgr.executeAndWatchAction(nCtx, actionDef, operInstBriefData, actionInstData)
	if executeErr != nil {
		span.AddEvent(spanEventActionFailed, trace.WithAttributes(
			attribute.String(attributeKeyError, executeErr.Error())))
	} else {
		span.AddEvent(spanEventActionSucceeded)
	}

	// updates action instance lifecycle.
	if err = mgr.updateActionLifecycle(nCtx, operationInstanceID, actionDef.Name(), actionInstData.Lifecycle); err != nil {
		return err
	}

	// updates action content.
	if err = mgr.updateActionContent(nCtx, operationInstanceID, actionDef.Name(), actionInstData.Content); err != nil {
		return err
	}

	// updates action instance private data.
	if err = mgr.updateOperationInstancePrivateData(
		nCtx, operationInstanceID, actionDef.Name(), initialPrivateKeys, actionInstData.PrivateData); err != nil {
		return err
	}

	// when action done or error happens, we need to update the state of the operation instance.
	if actionInstData.IsLast() || executeErr != nil {
		// record oper inst metric.
		defer metric.OperationInstanceProcessed(operInstBriefData)

		operInstBriefData.Lifecycle.EndByActionState(actionInstData.Lifecycle.State)
		if refreshErr := mgr.refreshOperationInstanceState(nCtx, operInstBriefData); refreshErr != nil {
			logger.G.Sys().Ctx(nCtx).WithErr(refreshErr).With(
				"oper-inst-id", operationInstanceID, "action-name", actionDef.Name()).
				Error("failed to refresh operation instance state after failed to end")

			return fmt.Errorf("failed to end operation instance. "+
				"oper-inst-id(%s), action-name(%s): %v", operationInstanceID, actionDef.Name(), refreshErr)
		}

		logger.G.Sys().Ctx(nCtx).With("oper-inst-id", operationInstanceID, "lifecycle", operInstBriefData.Lifecycle).
			Info("updated operation instance lifecycle with terminated state")
	}

	return executeErr
}

func (mgr *manager) updateActionLifecycle(
	ctx contextx.IContext,
	operationInstanceID,
	actionName string,
	actionInstLifecycle *action.Lifecycle) error {

	if err := mgr.stgActionInstance.UpdateActionInstanceLifecycle(ctx,
		operationInstanceID, actionName, actionInstLifecycle); err != nil {
		return fmt.Errorf("failed to update action instance lifecycle. "+
			"oper-inst-id(%s), action-name(%s): %v", operationInstanceID, actionName, err)
	}

	return nil
}

func (mgr *manager) updateActionContent(
	ctx contextx.IContext,
	operationInstanceID,
	actionName string,
	content map[string]any) error {

	if err := mgr.stgActionInstance.UpdateActionInstanceContent(ctx,
		operationInstanceID, actionName, content); err != nil {
		return fmt.Errorf("failed to update action instance content. "+
			"oper-inst-id(%s), action-name(%s): %v", operationInstanceID, actionName, err)
	}

	return nil
}

// refreshOperationInstanceState refreshes operation instance state and latest instance brief data.
func (mgr *manager) refreshOperationInstanceState(
	ctx contextx.IContext,
	operInstBriefData *operation.InstanceBriefData) error {

	operationID := operInstBriefData.Metadata.OperationID
	operationInstanceID := operInstBriefData.Metadata.OperationInstanceID
	// update operation instance lifecycle.
	if err := mgr.stgOperationInstance.UpdateOperationInstanceLifecycle(ctx,
		operationInstanceID, operInstBriefData.Lifecycle); err != nil {
		return fmt.Errorf("failed to update operation instance lifecycle. "+
			"oper-inst-id(%s): %v", operationInstanceID, err)
	}

	// update operation's latest instance brief data.
	if err := mgr.stgOperation.UpdateOperationLatestInstBriefData(ctx,
		operationID, operInstBriefData); err != nil {
		return fmt.Errorf("failed to update operation latest inst brief data. "+
			"operation-id(%s): %v", operationID, err)
	}

	return nil
}

func (mgr *manager) updateOperationLatestActionBriefData(
	ctx contextx.IContext,
	operationInstanceID string,
	actionDef action.Definition,
	operInstBriefData *operation.InstanceBriefData) error {

	latestActionBriefData := &action.InstanceBriefData{
		Name: actionDef.Name(),
		Tags: actionDef.Tags(),
	}

	// update instance.
	if err := mgr.stgOperationInstance.UpdateOperationLatestActionInstBriefData(ctx,
		operationInstanceID, latestActionBriefData); err != nil {
		return fmt.Errorf("failed to update instance table latest action brief data. "+
			"oper-inst-id(%s): %v", operationInstanceID, err)
	}

	operInstBriefData.LatestActionInstBriefData = latestActionBriefData
	// update operation.
	if err := mgr.stgOperation.UpdateOperationLatestInstBriefData(ctx,
		operInstBriefData.Metadata.OperationID, operInstBriefData); err != nil {
		return fmt.Errorf("failed to update operation table latest inst brief data. "+
			"operation-id(%s): %v", operInstBriefData.Metadata.OperationID, err)
	}

	return nil
}

func (mgr *manager) updateOperationInstancePrivateData(
	ctx contextx.IContext,
	operationInstanceID string,
	actionName string,
	initialKeys []string,
	privateData map[string]any) error {

	if len(initialKeys) == 0 && len(privateData) == 0 {
		return nil
	}

	// Explicit nil values remove individual keys in the storage patch.
	updates := make(map[string]any, len(initialKeys)+len(privateData))
	for _, key := range initialKeys {
		updates[key] = nil
	}
	maps.Copy(updates, privateData)

	if err := mgr.stgActionInstance.UpsertActionInstancePrivateData(ctx,
		operationInstanceID, actionName, updates); err != nil {
		return fmt.Errorf("failed to upsert action instance private data. "+
			"oper-inst-id(%s), action-name(%s): %w", operationInstanceID, actionName, err)
	}

	return nil
}

func (mgr *manager) executeAndWatchAction(nCtx contextx.IContext,
	actionDef action.Definition,
	operInstBriefData *operation.InstanceBriefData,
	actionInstData *action.InstanceData) error {

	span := trace.SpanFromContext(nCtx)

	// check if this action should be executed.
	if err := actionInstData.NeedExecuted(); err != nil {
		if errors.Is(err, common.ErrActionAlreadySucceeded()) || errors.Is(err, common.ErrActionSkipped()) {
			span.AddEvent(spanEventActionSkipped, trace.WithAttributes(
				attribute.String(attributeKeySkipReason, err.Error())))

			return nil
		}

		return err
	}

	// handle action instance lifecycle.
	span.AddEvent(spanEventActionStarted, trace.WithAttributes(
		attribute.Bool(attributeKeyIsFirst, actionInstData.IsFirst()),
		attribute.Bool(attributeKeyIsLast, actionInstData.IsLast())))
	defer func() {
		span.AddEvent(spanEventActionCompleted, trace.WithAttributes(
			attribute.String(attributeKeyFinalState, string(actionInstData.Lifecycle.State))))
	}()

	actionTimeoutCtx, actionTimeoutCancel := contextx.WithTimeout(contextx.From(nCtx), actionDef.Timeout())
	defer actionTimeoutCancel()

	operInstTimeoutCtx, operInstTimeoutCancel := context.WithDeadline(
		nCtx, operInstBriefData.Lifecycle.StartedAt.Add(operInstBriefData.Metadata.Timeout))
	defer operInstTimeoutCancel()

	actionInstData.Lifecycle.Start()

	if err := mgr.updateActionLifecycle(nCtx, operInstBriefData.Metadata.OperationInstanceID,
		actionDef.Name(), actionInstData.Lifecycle); err != nil {
		return err
	}

	// watch storage for stopping event.
	terminatingC := mgr.stgOperationInstance.WatchOperInstStopping(actionTimeoutCtx,
		operInstBriefData.Metadata.OperationInstanceID)

	doResult := make(chan error, 1)
	actionInstCtx := &action.InstanceContext{
		Ctx:  actionTimeoutCtx,
		Data: actionInstData,
	}

	go mgr.executeAction(nCtx, doResult, actionInstCtx, actionDef) // nolint:contextcheck

	select {
	case err := <-doResult:
		{
			actionInstData.Lifecycle.EndWithErr(err)

			return err
		}

	case <-actionTimeoutCtx.Done():
		{
			actionInstData.Lifecycle.EndWithTimeout()

			return fmt.Errorf("action timeout, oper-inst-id(%s), action-name(%s)",
				operInstBriefData.Metadata.OperationID, actionInstData.Name)
		}

	case <-operInstTimeoutCtx.Done():
		{
			actionInstData.Lifecycle.EndWithTimeout()

			return fmt.Errorf("operation instance timeout, oper-inst-id(%s), action-name(%s)",
				operInstBriefData.Metadata.OperationID, actionInstData.Name)
		}

	case <-terminatingC:
		{
			actionInstData.Lifecycle.EndWithTerminated()

			return fmt.Errorf("operation instance has been terminated, oper-inst-id(%s), action-name(%s)",
				operInstBriefData.Metadata.OperationID, actionInstData.Name)
		}

	case <-mgr.handlerTail:
		{
			return mgr.handleLongTailAction(nCtx, actionInstData)
		}

	case <-nCtx.Done():
		{
			actionInstData.Lifecycle.EndWithTerminated()

			return fmt.Errorf("operation operInstMgr context done, oper-inst-id(%s), action-name(%s)",
				operInstBriefData.Metadata.OperationID, actionInstData.Name)
		}
	}
}

// longTailActionRetryDelay returns the retry delay for long tail actions.
func longTailActionRetryDelay() time.Duration {
	return redisNormalTasksPollPeriod * time.Millisecond * longTailActionRetryDelayMultiplier
}

// handleLongTailAction handles long tail action, according to whether the action is retryable,
// decide whether to reschedule the execution.
func (mgr *manager) handleLongTailAction(nCtx contextx.IContext, actionInstData *action.InstanceData) error {
	oper, err := mgr.stgOperation.GetOperation(nCtx, actionInstData.OperationID)
	if err != nil {
		return fmt.Errorf("failed to handle long tail action, get operation failed, oper-inst-id(%s): %v",
			actionInstData.OperationID, err)
	}

	if oper.Param.RetryStartPoint[actionInstData.Name] {
		actionInstData.Lifecycle.Pending()

		logger.G.Sys().Ctx(nCtx).
			With("oper-inst-id", actionInstData.OperationID, "action-name", actionInstData.Name).
			Warn("Worker is shutting down, action will be rescheduled")

		actionInstData.Log().
			Zh("worker 即将关闭，action 将在 %s 后被重新调度执行，oper-inst-id(%s), action-name(%s)",
				longTailActionRetryDelay(),
				actionInstData.OperationID, actionInstData.Name).
			En("worker is shutting down, action will be rescheduled after %s, oper-inst-id(%s), action-name(%s)",
				longTailActionRetryDelay(),
				actionInstData.OperationID, actionInstData.Name).Error()

		return tasks.NewErrRetryTaskLater(
			fmt.Sprintf("worker is shutting down, action will be rescheduled, oper-inst-id(%s), action-name(%s), delay(%s)",
				actionInstData.OperationID, actionInstData.Name, longTailActionRetryDelay()), longTailActionRetryDelay())
	}

	actionInstData.Lifecycle.EndWithTerminated()

	logger.G.Sys().Ctx(nCtx).
		With("oper-inst-id", actionInstData.OperationID, "action-name", actionInstData.Name).
		Warn("worker is shutting down and this action is not retryable, action will be terminated")

	actionInstData.Log().
		Zh("worker 即将关闭，action 将被终止执行，oper-inst-id(%s), action-name(%s)",
			actionInstData.OperationID, actionInstData.Name).
		En("worker is shutting down and this action is not retryable, action will be terminated, oper-inst-id(%s), action-name(%s)",
			actionInstData.OperationID, actionInstData.Name).Error()

	return fmt.Errorf("worker is shutting down and this action is not retryable, action will be terminated, oper-inst-id(%s), action-name(%s)",
		actionInstData.OperationID, actionInstData.Name)
}

func (mgr *manager) executeAction(nCtx contextx.IContext, doResult chan error,
	actionInstCtx *action.InstanceContext, actionDef action.Definition) {

	var err error
	defer func() {
		if r := recover(); r != nil {
			err = errors.New("action panic")

			stack := string(debug.Stack())

			logger.G.Sys().Ctx(actionInstCtx.Ctx).
				WithErr(err).
				With("info", actionInstCtx.Data.Info(), "recover", r, "stack", stack).
				Info("failed to execute action, recover from panic")

			actionInstCtx.Data.Log().
				Zh("步骤发生异常: recover(%v), stack(%s)", r, stack).
				En("action panic: recover(%v), stack(%s)", r, stack).
				Error()
		}

		doResult <- err
	}()

	ctx, cancel := contextx.WithCancel(contextx.From(actionInstCtx.Ctx))
	defer cancel()

	go mgr.autoRefreshActionDataMsg(ctx, actionInstCtx.Data)

	err = mgr.callActionDefWithRetry(nCtx, actionInstCtx, actionDef)
}

func (mgr *manager) autoRefreshActionDataMsg(ctx contextx.IContext, data *action.InstanceData) {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	idx := 0

	// refresh action inst data messages to storage
	for {
		select {
		case <-ctx.Done():
			// when finished, push the rest messages to storage.
			msgs := data.Messages[idx:]

			// need to make sure the db operation done, so in this way we use mgr.ctx instead of ctx.
			// nolint: contextcheck
			err := mgr.stgActionInstance.PushActionInstanceMessage(mgr.ctx,
				data.OperationInstanceID,
				data.Name,
				msgs...)
			if err != nil {
				logger.G.Sys().Ctx(ctx).WithErr(err).With("action", data.Name).Error("failed to refresh action inst data messages")
			}

			return

		case <-ticker.C:
			msgs := data.Messages[idx:]
			idx += len(msgs)

			// need to make sure the db operation done, so in this way we use mgr.ctx instead of ctx.
			// nolint: contextcheck
			err := mgr.stgActionInstance.PushActionInstanceMessage(
				mgr.ctx,
				data.OperationInstanceID,
				data.Name,
				msgs...)
			if err != nil {
				logger.G.Sys().Ctx(ctx).WithErr(err).With("action", data.Name).Error("failed to refresh action inst data messages")
			}

			continue
		}
	}
}

// callActionDefWithRetry do action with retry.
func (mgr *manager) callActionDefWithRetry(nCtx contextx.IContext, actionInstCtx *action.InstanceContext,
	actionDef action.Definition) error {

	span := trace.SpanFromContext(nCtx)

	var doErr error
	for retryNum := uint(0); retryNum <= actionDef.MaxRetryCount() && retryNum < engineMaxRetryLimit; retryNum++ {
		logger.G.Sys().Ctx(actionInstCtx.Ctx).
			With("operation", actionInstCtx.Data.OperationDefName).
			With("oper-inst-id", actionInstCtx.Data.OperationInstanceID, "action", actionInstCtx.Data.Name, "retry", retryNum).
			Info("started action")

		if retryNum > 0 {
			actionInstCtx.Data.Log().
				Zh("第%d次重试步骤", retryNum).
				En("retried action, for the No.%d attempt", retryNum).
				Info()
		}

		doErr = actionDef.Do(actionInstCtx)

		if doErr != nil {
			logger.G.Sys().Ctx(actionInstCtx.Ctx).
				WithErr(doErr).
				With("operation", actionInstCtx.Data.OperationDefName).
				With("oper-inst-id", actionInstCtx.Data.OperationInstanceID, "action", actionInstCtx.Data.Name, "retry", retryNum).
				Error("failed to do action")

			if retryNum < actionDef.MaxRetryCount() && retryNum+1 < engineMaxRetryLimit {
				actionInstCtx.Data.Log().
					Zh("步骤执行失败, 即将重试: %v", doErr).
					En("action failed, about to retry: %v", doErr).
					Warn()

				span.AddEvent(spanEventActionRetry,
					trace.WithAttributes(
						attribute.Int(attributeKeyRetryNum, int(retryNum)),
						attribute.String(attributeKeyRetryReason, doErr.Error()),
					),
				)
			}

			delayFn := actionDef.DelayFn(int(retryNum))
			if delayFn != nil {
				delayFn()
			}

			continue
		}

		logger.G.Sys().Ctx(actionInstCtx.Ctx).
			With("operation", actionInstCtx.Data.OperationDefName).
			With("oper-inst-id", actionInstCtx.Data.OperationInstanceID, "action", actionInstCtx.Data.Name, "retry", retryNum).
			Info("done action")

		break
	}

	if doErr != nil {
		logger.G.Sys().Ctx(actionInstCtx.Ctx).
			WithErr(doErr).
			With("operation", actionInstCtx.Data.OperationDefName).
			With("oper-inst-id", actionInstCtx.Data.OperationInstanceID, "action", actionInstCtx.Data.Name).
			Error("failed to do action with all attempts")

		actionInstCtx.Data.Log().Zh("步骤最终失败: %v", doErr).En("action failed: %v", doErr).Error()
	}

	return doErr
}

// doOperExtraExecution executes the extra action for the operation instance.
func (mgr *manager) doOperExtraExecution(nCtx contextx.IContext, oper *operation.InstanceBriefData) error {
	if oper.Metadata.ExtraExecutionName == "" {
		return nil
	}

	if !oper.Lifecycle.NeedExecutedExtraExecution() {
		return nil
	}

	actionDef, ok := mgr.registeredOperExtraExecutionDefs[oper.Metadata.ExtraExecutionName]
	if !ok {
		return fmt.Errorf("extra action not registered, name(%s)", oper.Metadata.ExtraExecutionName)
	}

	if execErr := actionDef.Do(nCtx, oper); execErr != nil {
		oper.Lifecycle.EndByActionState(action.StateFailed)
		if refreshErr := mgr.refreshOperationInstanceState(nCtx, oper); refreshErr != nil {
			logger.G.Sys().Ctx(nCtx).WithErr(refreshErr).With(
				"oper-inst-id", oper.Metadata.OperationInstanceID, "extra-execution-name", oper.Metadata.ExtraExecutionName).
				Error("failed to refresh operation instance state after failed to execute extra execution")

			return fmt.Errorf("failed to execute operation instance extra execution. "+
				"oper-inst-id(%s), extra-execution-name(%s): %v; additionally failed to refresh operation instance state: %v",
				oper.Metadata.OperationInstanceID, oper.Metadata.ExtraExecutionName, execErr, refreshErr)
		}

		return fmt.Errorf("failed to execute operation instance extra execution. "+
			"oper-inst-id(%s), extra-execution-name(%s): %v",
			oper.Metadata.OperationInstanceID, oper.Metadata.ExtraExecutionName, execErr)
	}

	return nil
}

func (mgr *manager) autoRefreshExtraExecutionMsg(nCtx contextx.IContext, oper *operation.InstanceBriefData) {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	idx := len(oper.Metadata.ExtraExecutionMessages)

	// refresh action inst data messages to storage
	for {
		select {
		case <-nCtx.Done():
			// when finished, push the rest messages to storage.
			msgs := oper.Metadata.ExtraExecutionMessages[idx:]

			// need to make sure the db operation done, so in this way we use mgr.ctx instead of ctx.
			// nolint: contextcheck
			err := mgr.stgOperationInstance.UpdateOperationInstanceExtraExecutionMessages(mgr.ctx,
				oper.Metadata.OperationInstanceID,
				msgs...)
			if err != nil {
				logger.G.Sys().Ctx(nCtx).WithErr(err).
					With("operation-extra-execution", oper.Metadata.ExtraExecutionName).
					Error("failed to refresh operation extra execution messages")
			}

			return

		case <-ticker.C:
			msgs := oper.Metadata.ExtraExecutionMessages[idx:]
			idx += len(msgs)

			if len(msgs) == 0 {
				continue
			}

			// need to make sure the db operation done, so in this way we use mgr.ctx instead of ctx.
			// nolint: contextcheck
			err := mgr.stgOperationInstance.UpdateOperationInstanceExtraExecutionMessages(
				mgr.ctx,
				oper.Metadata.OperationInstanceID,
				msgs...)
			if err != nil {
				logger.G.Sys().Ctx(nCtx).WithErr(err).
					With("operation-extra-execution", oper.Metadata.ExtraExecutionName).
					Error("failed to refresh operation extra execution messages")
			}

			continue
		}
	}
}

func actionMessageID(operInstID, actionName string) string {
	return fmt.Sprintf("%s|%s", operInstID, actionName)
}
