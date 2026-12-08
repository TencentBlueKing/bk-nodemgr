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

package operation

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/auth"
	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/manager/workflowdef/node"
	nodeStg "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/node"
	workflowStg "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/workflow"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	resterrf "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/errf"
	restserver "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/server"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/action"
	workoper "github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/operation"
	"github.com/gin-gonic/gin"
)

const (
	testOfflineWorkflowID  = "wf:target"
	testOfflineOperationID = "oper:target"
	testOfflineTriggerID   = "trig:target"
	testOfflineAllowedBiz  = "100"
	testOfflineTargetBiz   = "200"
)

type fakeOfflineWorkflowStorage struct {
	workflowStg.IStorage
	lifecycleCalls int
	upsertCalls    int
}

func (f *fakeOfflineWorkflowStorage) GetOperation(
	_ contextx.IContext, operationID string,
) (*workoper.Operation, error) {
	if operationID != testOfflineOperationID {
		return nil, errors.New("unexpected operation ID")
	}

	return &workoper.Operation{
		TriggerID:   testOfflineTriggerID,
		OperationID: testOfflineOperationID,
		Definition: &workoper.DefinitionSnapshot{
			SnapshotName: node.OperDefNameInstallProxyByOffline,
		},
	}, nil
}

func (f *fakeOfflineWorkflowStorage) GetActionInstanceLifecycle(
	_ contextx.IContext, _, _ string,
) (*action.Lifecycle, error) {
	f.lifecycleCalls++

	return &action.Lifecycle{State: action.StateRunning}, nil
}

func (f *fakeOfflineWorkflowStorage) UpsertActionInstancePrivateData(
	_ contextx.IContext, _, _ string, _ map[string]any,
) error {
	f.upsertCalls++

	return nil
}

type fakeOfflineNodeWorkflow struct {
	nodeStg.IDaoNodeWorkflow
	triggerID  string
	getCalls   int
	workflowID string
}

func (f *fakeOfflineNodeWorkflow) GetNodeWorkflow(
	_ contextx.IContext, workflowID string,
) (*types.NodeWorkflow, error) {
	f.getCalls++
	f.workflowID = workflowID

	return &types.NodeWorkflow{
		WorkflowID: workflowID,
		TriggerID:  f.triggerID,
		BizIDs:     []int64{200},
		NodeRoles:  []types.NodeRole{types.NodeRoleProxy},
	}, nil
}

type fakeOfflineNodeDeployment struct {
	nodeStg.IDaoNodeDeployment
	nodeConfCalls int
	infoCalls     int
}

func (f *fakeOfflineNodeDeployment) GetNodeDeploymentNodeConf(
	_ contextx.IContext, _ string,
) (*types.NodeConf, error) {
	f.nodeConfCalls++

	return nil, errors.New("unexpected deployment config read")
}

func (f *fakeOfflineNodeDeployment) GetNodeDeploymentInfo(
	_ contextx.IContext, _ string,
) (*types.DeploymentInfo, error) {
	f.infoCalls++

	return nil, errors.New("unexpected deployment info read")
}

type fakeOfflineAuthorizer struct {
	checkManyCalls   int
	actionResources  map[auth.Action][]types.AuthResource
	authorizedBizIDs map[string]struct{}
}

func (f *fakeOfflineAuthorizer) Check(
	_ contextx.IContext, _ auth.Action, _ []types.AuthResource,
) error {
	return errors.New("unexpected single action permission check")
}

func (f *fakeOfflineAuthorizer) CheckMany(
	_ contextx.IContext, actionResources map[auth.Action][]types.AuthResource,
) error {
	f.checkManyCalls++
	f.actionResources = actionResources
	for _, resources := range actionResources {
		for _, resource := range resources {
			if _, allowed := f.authorizedBizIDs[resource.ID]; !allowed {
				return errors.New("permission denied")
			}
		}
	}

	return nil
}

func (f *fakeOfflineAuthorizer) ListAuthorizedInstances(
	_ contextx.IContext, _ auth.Action, _ types.AuthResourceType,
) (auth.AuthorizedScope, error) {
	return auth.AuthorizedScope{}, errors.New("unexpected authorized scope query")
}

type offlineHandlerTestCase struct {
	name     string
	path     string
	body     string
	register func(*gin.Engine, *handler)
}

func offlineHandlerTestCases() []offlineHandlerTestCase {
	return []offlineHandlerTestCase{
		{
			name: "offline install info",
			path: "/offline/info",
			body: `{"workflow_id":"wf:target","operation_id":"oper:target"}`,
			register: func(router *gin.Engine, h *handler) {
				router.POST("/offline/info", restserver.Handler(h.GetOfflineInstallInfo))
			},
		},
		{
			name: "offline install result",
			path: "/offline/result",
			body: `{"workflow_id":"wf:target","operation_id":"oper:target","result_data":"{}"}`,
			register: func(router *gin.Engine, h *handler) {
				router.POST("/offline/result", restserver.Handler(h.SubmitOfflineInstallResult))
			},
		},
	}
}

type offlineHandlerFixture struct {
	workflowStorage *fakeOfflineWorkflowStorage
	nodeWorkflow    *fakeOfflineNodeWorkflow
	nodeDeployment  *fakeOfflineNodeDeployment
	authorizer      *fakeOfflineAuthorizer
}

func newOfflineHandlerFixture(workflowTriggerID string, authorizedBizIDs ...string) *offlineHandlerFixture {
	allowed := make(map[string]struct{}, len(authorizedBizIDs))
	for _, bizID := range authorizedBizIDs {
		allowed[bizID] = struct{}{}
	}

	return &offlineHandlerFixture{
		workflowStorage: new(fakeOfflineWorkflowStorage),
		nodeWorkflow:    &fakeOfflineNodeWorkflow{triggerID: workflowTriggerID},
		nodeDeployment:  new(fakeOfflineNodeDeployment),
		authorizer:      &fakeOfflineAuthorizer{authorizedBizIDs: allowed},
	}
}

func (f *offlineHandlerFixture) serve(
	t *testing.T, tt offlineHandlerTestCase,
) (*httptest.ResponseRecorder, restserver.Response) {
	t.Helper()

	h := &handler{
		storageWorkflow:   f.workflowStorage,
		daoNodeWorkflow:   f.nodeWorkflow,
		daoNodeDeployment: f.nodeDeployment,
		authorizer:        f.authorizer,
	}
	router := gin.New()
	router.Use(restserver.MiddlewareContext())
	tt.register(router, h)

	resp := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, tt.path, strings.NewReader(tt.body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(resp, req)

	var body restserver.Response
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	return resp, body
}

func (f *offlineHandlerFixture) assertNoSensitiveEffects(t *testing.T) {
	t.Helper()

	if f.nodeDeployment.nodeConfCalls != 0 || f.nodeDeployment.infoCalls != 0 {
		t.Fatalf("expected no deployment reads, got config=%d info=%d",
			f.nodeDeployment.nodeConfCalls, f.nodeDeployment.infoCalls)
	}
	if f.workflowStorage.lifecycleCalls != 0 {
		t.Fatalf("expected no lifecycle reads, got %d", f.workflowStorage.lifecycleCalls)
	}
	if f.workflowStorage.upsertCalls != 0 {
		t.Fatalf("expected no result writes, got %d", f.workflowStorage.upsertCalls)
	}
}

func TestOfflineHandlers_DenyCrossBusinessAccess(t *testing.T) {
	gin.SetMode(gin.TestMode)

	for _, tt := range offlineHandlerTestCases() {
		t.Run(tt.name, func(t *testing.T) {
			fixture := newOfflineHandlerFixture(testOfflineTriggerID, testOfflineAllowedBiz)
			resp, body := fixture.serve(t, tt)

			if resp.Code != http.StatusForbidden {
				t.Fatalf("expected status 403, got %d, body: %s", resp.Code, resp.Body.String())
			}
			if body.Code != resterrf.PermissionDenied {
				t.Fatalf("expected permission denied code, got %d", body.Code)
			}

			if fixture.authorizer.checkManyCalls != 1 {
				t.Fatalf("expected one business permission check, got %d", fixture.authorizer.checkManyCalls)
			}
			if len(fixture.authorizer.actionResources) != 1 {
				t.Fatalf("expected only proxy operate permission, got %v", fixture.authorizer.actionResources)
			}
			resources := fixture.authorizer.actionResources[auth.ActionProxyOperate]
			if len(resources) != 1 || resources[0].ID != testOfflineTargetBiz ||
				resources[0].Type != types.AuthResourceTypeBiz {
				t.Fatalf("expected proxy operate permission on target business 200, got %v", resources)
			}

			if fixture.nodeWorkflow.getCalls != 1 || fixture.nodeWorkflow.workflowID != testOfflineWorkflowID {
				t.Fatalf("expected workflow lookup by %q, got calls=%d id=%q",
					testOfflineWorkflowID, fixture.nodeWorkflow.getCalls, fixture.nodeWorkflow.workflowID)
			}
			fixture.assertNoSensitiveEffects(t)
		})
	}
}

func TestOfflineHandlers_RejectWorkflowOperationMismatch(t *testing.T) {
	gin.SetMode(gin.TestMode)

	for _, tt := range offlineHandlerTestCases() {
		t.Run(tt.name, func(t *testing.T) {
			fixture := newOfflineHandlerFixture("trig:another-workflow", testOfflineTargetBiz)
			resp, body := fixture.serve(t, tt)

			if resp.Code != http.StatusBadRequest {
				t.Fatalf("expected status 400, got %d, body: %s", resp.Code, resp.Body.String())
			}
			if body.Code != resterrf.InvalidParameter {
				t.Fatalf("expected invalid parameter code, got %d", body.Code)
			}
			if fixture.authorizer.checkManyCalls != 0 {
				t.Fatalf("expected no permission check for mismatched workflow, got %d", fixture.authorizer.checkManyCalls)
			}
			fixture.assertNoSensitiveEffects(t)
		})
	}
}
