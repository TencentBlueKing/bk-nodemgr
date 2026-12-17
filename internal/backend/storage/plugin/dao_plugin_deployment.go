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

package plugin

import (
	"errors"
	"fmt"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/basestorage"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	plugindeployment "github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/plugin-deployment"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/logger"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"go.mongodb.org/mongo-driver/mongo"
)

// createPluginDeployment plugin deployment.
func (s *Storage) createPluginDeployment(nCtx contextx.IContext, pluginDeployment *types.PluginDeployment) error {
	if nCtx == nil {
		return basestorage.ErrNilContent()
	}

	if pluginDeployment == nil {
		return errors.New("plugin deployment is nil")
	}
	if err := s.fillPluginDeploymentSnapshot(nCtx, pluginDeployment); err != nil {
		logger.G.Biz(nCtx).WithErr(err).Warn("failed to fill plugin deployment snapshot")
	}

	if err := s.daoPluginDeployment.Create(nCtx, pluginDeployment); err != nil {
		return err
	}

	return nil
}

func (s *Storage) fillPluginDeploymentSnapshot(nCtx contextx.IContext, deployment *types.PluginDeployment) error {
	if deployment.Info == nil {
		return errors.New("plugin deployment info is nil")
	}
	if deployment.Info.Snapshot != nil {
		return nil
	}

	hostID := deployment.Info.Process.HostID
	hostData, err := s.daoHost.Get(nCtx, hostID)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("failed to get host for plugin deployment snapshot: %w", err)
	}
	if hostData == nil {
		return nil
	}

	deployment.Info.Snapshot = types.NewPluginDeploymentSnapshot(hostData)

	return nil
}

// listPluginDeployment list plugin deployment.
func (s *Storage) listPluginDeployment(nCtx contextx.IContext, page types.Page, conditions ...*types.PluginDeploymentCondition) (
	[]*types.PluginDeployment, int64, error) {

	if nCtx == nil {
		return nil, 0, basestorage.ErrNilContent()
	}

	opts, err := convertPluginDeploymentConditionToOptions(conditions...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to convert plugin deployment condition to options: %w", err)
	}

	pluginDeployments, total, err := s.daoPluginDeployment.List(nCtx, page, opts...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list plugin deployment: %w", err)
	}

	return pluginDeployments, total, nil
}

// getPluginDeploymentInfo get plugin deployment info.
func (s *Storage) getPluginDeploymentInfo(nCtx contextx.IContext, token string) (*types.PluginDeploymentInfo, error) {
	if nCtx == nil {
		return nil, basestorage.ErrNilContent()
	}

	if token == "" {
		return nil, basestorage.ErrEmptyUniqueKey()
	}

	info, err := s.daoPluginDeployment.GetInfo(nCtx, token)
	if err != nil {
		return nil, err
	}

	return info, nil
}

// updatePluginDeploymentInfo update a node deployment info.
func (s *Storage) updatePluginDeploymentInfo(nCtx contextx.IContext, token string, pluginDeploymentInfo *types.PluginDeploymentInfo) error {
	if nCtx == nil {
		return basestorage.ErrNilContent()
	}

	if token == "" {
		return basestorage.ErrEmptyUniqueKey()
	}

	if pluginDeploymentInfo == nil {
		return errors.New("plugin deployment info is nil")
	}

	if err := s.daoPluginDeployment.UpdateInfo(nCtx, token, pluginDeploymentInfo); err != nil {
		return fmt.Errorf("update plugin deployment info failed: %w", err)
	}

	return nil
}

// getPluginDeploymentPluginConf get plugin deployment plugin conf.
func (s *Storage) getPluginDeploymentPluginConf(ctx contextx.IContext, token string) (*types.PluginDeploymentPluginConf, error) {
	if ctx == nil {
		return nil, basestorage.ErrNilContent()
	}

	if token == "" {
		return nil, basestorage.ErrEmptyUniqueKey()
	}

	pluginConf, err := s.daoPluginDeployment.GetPluginConf(ctx, token)
	if err != nil {
		return nil, fmt.Errorf("failed to get plugin deployment plugin conf: %w", err)
	}

	return pluginConf, nil
}

// updatePluginDeploymentPluginConf set plugin deployment plugin conf.
func (s *Storage) updatePluginDeploymentPluginConf(ctx contextx.IContext, token string, pluginConf *types.PluginDeploymentPluginConf) error {
	if ctx == nil {
		return basestorage.ErrNilContent()
	}

	if token == "" {
		return basestorage.ErrEmptyUniqueKey()
	}

	if pluginConf == nil {
		return errors.New("plugin conf is nil")
	}

	if err := s.daoPluginDeployment.UpdatePluginConf(ctx, token, pluginConf); err != nil {
		return fmt.Errorf("failed to set plugin deployment plugin conf: %w", err)
	}

	return nil
}

// getPluginDeploymentPluginConfConfigFilesDetail get plugin deployment plugin conf config files detail.
func (s *Storage) getPluginDeploymentPluginConfConfigFilesDetail(ctx contextx.IContext, token string) ([]*types.PluginConfigDetail, error) {
	if ctx == nil {
		return nil, basestorage.ErrNilContent()
	}

	if token == "" {
		return nil, basestorage.ErrEmptyUniqueKey()
	}

	configs, err := s.daoPluginDeployment.GetPluginConfConfigFilesDetail(ctx, token)
	if err != nil {
		return nil, fmt.Errorf("failed to get plugin deployment config: %w", err)
	}

	return configs, nil
}

// upsertPluginDeploymentPluginConfConfigFilesDetail update plugin deployment plugin conf config files detail.
func (s *Storage) upsertPluginDeploymentPluginConfConfigFilesDetail(
	ctx contextx.IContext, token string, configDetails ...*types.PluginConfigDetail) error {

	if ctx == nil {
		return basestorage.ErrNilContent()
	}

	if token == "" {
		return basestorage.ErrEmptyUniqueKey()
	}

	if len(configDetails) == 0 {
		return errors.New("config details is empty")
	}

	if err := s.daoPluginDeployment.UpsertPluginConfConfigFilesDetail(ctx, token, configDetails...); err != nil {
		return fmt.Errorf("failed to upsert plugin deployment config details: %w", err)
	}

	return nil
}

func convertPluginDeploymentConditionToOptions(conditions ...*types.PluginDeploymentCondition) ([]plugindeployment.OptFn, error) {
	var opts []plugindeployment.OptFn
	for _, condition := range conditions {
		if condition == nil {
			continue
		}

		if condition.ExactInclude != nil {
			opts = append(opts,
				plugindeployment.WithToken(condition.ExactInclude.Token...),
				plugindeployment.WithHostID(condition.ExactInclude.HostID...),
				plugindeployment.WithSnapshotInnerIP(condition.ExactInclude.InnerIP...),
				plugindeployment.WithSnapshotInnerIPV6(condition.ExactInclude.InnerIPv6...),
				plugindeployment.WithSnapshotBizID(condition.ExactInclude.BizID...),
				plugindeployment.WithSnapshotNetworkAreaID(condition.ExactInclude.NetworkAreaID...),
				plugindeployment.WithSnapshotNetworkUnitID(condition.ExactInclude.NetworkUnitID...),
				plugindeployment.WithPluginName(condition.ExactInclude.PluginName...),
				plugindeployment.WithPluginVersion(condition.ExactInclude.PluginVersion...),
			)
		}

		if condition.FuzzyInclude != nil {
			return nil, errors.New("fuzzy include is not supported")
		}

		if condition.ExactExclude != nil {
			return nil, errors.New("exact exclude is not supported")
		}

		if condition.FuzzyExclude != nil {
			return nil, errors.New("fuzzy exclude is not supported")
		}
	}

	return opts, nil
}
