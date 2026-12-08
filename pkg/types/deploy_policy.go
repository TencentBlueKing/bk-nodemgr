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

package types

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// DeployPolicy defines the deploy policy.
type DeployPolicy struct {
	DeployPolicyID int64
	DsuID          int64

	Meta DeployPolicyMeta

	Scopes []*Scope
	Specs  []*DeploySpec

	Operator string
	Enabled  bool
	// EnsureAbsent declares absence for all specs; false preserves forward behavior.
	EnsureAbsent bool

	LifeCycle DeployPolicyLifeCycle
}

// DeployPolicyMeta defines the deploy policy meta.
type DeployPolicyMeta struct {
	Name        string
	Description string
}

// DeployPolicyLifeCycle defines the deploy policy life cycle.
type DeployPolicyLifeCycle struct {
	CreatedAt  time.Time
	UpdatedAt  time.Time
	ExecutedAt time.Time
}

// DeploySpecType defines the deploy spec type.
type DeploySpecType string

const (
	// DeploySpecTypeSpecifyAgent defines specify agent.
	DeploySpecTypeSpecifyAgent DeploySpecType = "specify_agent"

	// DeploySpecTypeSpecifyProxy defines specify proxy.
	DeploySpecTypeSpecifyProxy DeploySpecType = "specify_proxy"

	// DeploySpecTypeSpecifyPlugin defines specify plugin.
	DeploySpecTypeSpecifyPlugin DeploySpecType = "specify_plugin"

	// DeploySpecTypeSpecifyPluginPkg defines specify plugin pkg.
	DeploySpecTypeSpecifyPluginPkg DeploySpecType = "specify_plugin_pkg"

	// DeploySpecTypeProjectPluginPkgToHosts defines project plugin pkg to hosts.
	DeploySpecTypeProjectPluginPkgToHosts DeploySpecType = "project_plugin_pkg_to_hosts"

	// DeploySpecTypeProjectPluginConfigTemplateToHosts defines project plugin config template to hosts.
	DeploySpecTypeProjectPluginConfigTemplateToHosts DeploySpecType = "project_plugin_config_template_to_hosts"

	// DeploySpecTypeSpecifyPluginPkgAndApplySubConfig defines the composite plugin package deployment.
	DeploySpecTypeSpecifyPluginPkgAndApplySubConfig DeploySpecType = "specify_plugin_pkg_and_apply_sub_config"

	// DeploySpecTypeProjectPluginPkgToHostsAndApplySubConfig defines the projected composite deployment.
	DeploySpecTypeProjectPluginPkgToHostsAndApplySubConfig DeploySpecType = "project_plugin_pkg_to_hosts_and_apply_sub_config"

	// DeploySpecTypeSpecifyPluginSubConfig defines specify plugin sub config.
	DeploySpecTypeSpecifyPluginSubConfig DeploySpecType = "specify_plugin_sub_config"

	// DeploySpecTypeSpecifyPluginSubConfigTemplate defines specify plugin sub config template.
	DeploySpecTypeSpecifyPluginSubConfigTemplate DeploySpecType = "specify_plugin_sub_config_template"
)

// Validate validates the deploy spec type.
func (deploySpecType DeploySpecType) Validate() error {
	switch deploySpecType {
	case DeploySpecTypeSpecifyAgent, DeploySpecTypeSpecifyProxy, DeploySpecTypeSpecifyPlugin,
		DeploySpecTypeSpecifyPluginPkg, DeploySpecTypeProjectPluginPkgToHosts,
		DeploySpecTypeProjectPluginConfigTemplateToHosts,
		DeploySpecTypeSpecifyPluginPkgAndApplySubConfig,
		DeploySpecTypeProjectPluginPkgToHostsAndApplySubConfig,
		DeploySpecTypeSpecifyPluginSubConfig,
		DeploySpecTypeSpecifyPluginSubConfigTemplate:
		return nil
	default:
		return fmt.Errorf("invalid deploy spec type(%s)", deploySpecType)
	}
}

func conflictDeploySpecTypes(specType DeploySpecType) []DeploySpecType {
	switch specType {
	case DeploySpecTypeSpecifyAgent:
		return []DeploySpecType{DeploySpecTypeSpecifyProxy}
	case DeploySpecTypeSpecifyPlugin:
		return []DeploySpecType{DeploySpecTypeSpecifyPluginPkg}
	case DeploySpecTypeSpecifyProxy:
		return []DeploySpecType{}
	case DeploySpecTypeSpecifyPluginPkg:
		return []DeploySpecType{}
	case DeploySpecTypeProjectPluginPkgToHosts:
		return []DeploySpecType{}
	case DeploySpecTypeProjectPluginConfigTemplateToHosts:
		return []DeploySpecType{}
	case DeploySpecTypeSpecifyPluginSubConfig:
		return []DeploySpecType{DeploySpecTypeSpecifyPluginSubConfigTemplate}
	case DeploySpecTypeSpecifyPluginSubConfigTemplate:
		return []DeploySpecType{DeploySpecTypeSpecifyPluginSubConfig}
	default:
		return nil
	}
}

// IsConflict returns whether the deploy spec type is conflict with other.
func (deploySpecType DeploySpecType) IsConflict(other DeploySpecType) bool {
	if deploySpecType == other {
		return true
	}

	conflictTypes := conflictDeploySpecTypes(deploySpecType)
	for _, conflictType := range conflictTypes {
		if conflictType == other {
			return true
		}
	}

	return false
}

// DeploySpec defines the deploy spec of the deploy policy.
type DeploySpec struct {
	specType                                      DeploySpecType
	paramSpecifyAgent                             *SpecifyAgentParam
	paramSpecifyProxy                             *SpecifyProxyParam
	paramSpecifyPlugin                            *SpecifyPluginParam
	paramSpecifyPluginPkg                         *SpecifyPluginPkgParam
	paramProjectPluginPkgToHosts                  *ProjectPluginPkgToHostsParam
	paramProjectPluginConfigTemplateToHosts       *ProjectPluginConfigTemplateToHostsParam
	paramSpecifyPluginSubConfig                   *SpecifyPluginSubConfigParam
	paramSpecifyPluginSubConfigTemplate           *SpecifyPluginSubConfigTemplateParam
	paramSpecifyPluginPkgAndApplySubConfig        *SpecifyPluginPkgAndApplySubConfigParam
	paramProjectPluginPkgToHostsAndApplySubConfig *ProjectPluginPkgToHostsAndApplySubConfigParam
}

// Type returns the deploy spec type.
func (spec *DeploySpec) Type() DeploySpecType {
	return spec.specType
}

// NewDeploySpecWithSpecifyAgent creates a new DeploySpec with SpecifyAgent type.
func NewDeploySpecWithSpecifyAgent(param *SpecifyAgentParam) (*DeploySpec, error) {
	if param == nil {
		return nil, fmt.Errorf("param cannot be nil for DeploySpecTypeSpecifyAgent")
	}

	return &DeploySpec{
		specType:          DeploySpecTypeSpecifyAgent,
		paramSpecifyAgent: param,
	}, nil
}

// NewDeploySpecWithSpecifyPlugin creates a new DeploySpec with SpecifyPlugin type.
func NewDeploySpecWithSpecifyPlugin(param *SpecifyPluginParam) (*DeploySpec, error) {
	if param == nil {
		return nil, fmt.Errorf("param cannot be nil for DeploySpecTypeSpecifyPlugin")
	}

	return &DeploySpec{
		specType:           DeploySpecTypeSpecifyPlugin,
		paramSpecifyPlugin: param,
	}, nil
}

// NewDeploySpecWithSpecifyPluginPkg creates a new DeploySpec with SpecifyPluginPkg type.
func NewDeploySpecWithSpecifyPluginPkg(param *SpecifyPluginPkgParam) (*DeploySpec, error) {
	if param == nil {
		return nil, fmt.Errorf("param cannot be nil for DeploySpecTypeSpecifyPluginPkg")
	}

	return &DeploySpec{
		specType:              DeploySpecTypeSpecifyPluginPkg,
		paramSpecifyPluginPkg: param,
	}, nil
}

// NewDeploySpecWithProjectPluginPkgToHosts creates a new DeploySpec with ProjectPluginPkgToHosts type.
func NewDeploySpecWithProjectPluginPkgToHosts(param *ProjectPluginPkgToHostsParam) (*DeploySpec, error) {
	if param == nil {
		return nil, fmt.Errorf("param cannot be nil for DeploySpecTypeProjectPluginPkgToHosts")
	}

	return &DeploySpec{
		specType:                     DeploySpecTypeProjectPluginPkgToHosts,
		paramProjectPluginPkgToHosts: param,
	}, nil
}

// NewDeploySpecWithProjectPluginConfigTemplateToHosts creates a new DeploySpec with ProjectPluginConfigTemplateToHosts type.
func NewDeploySpecWithProjectPluginConfigTemplateToHosts(
	param *ProjectPluginConfigTemplateToHostsParam,
) (*DeploySpec, error) {

	if param == nil {
		return nil, fmt.Errorf("param cannot be nil for DeploySpecTypeProjectPluginConfigTemplateToHosts")
	}

	return &DeploySpec{
		specType:                                DeploySpecTypeProjectPluginConfigTemplateToHosts,
		paramProjectPluginConfigTemplateToHosts: param,
	}, nil
}

// NewDeploySpecWithSpecifyPluginSubConfig creates a new DeploySpec with SpecifyPluginSubConfig type.
func NewDeploySpecWithSpecifyPluginSubConfig(param *SpecifyPluginSubConfigParam) (*DeploySpec, error) {
	if param == nil {
		return nil, fmt.Errorf("param cannot be nil for DeploySpecTypeSpecifyPluginSubConfig")
	}

	return &DeploySpec{
		specType:                    DeploySpecTypeSpecifyPluginSubConfig,
		paramSpecifyPluginSubConfig: param,
	}, nil
}

// NewDeploySpecWithSpecifyPluginSubConfigTemplate creates a new DeploySpec with SpecifyPluginSubConfigTemplate type.
func NewDeploySpecWithSpecifyPluginSubConfigTemplate(param *SpecifyPluginSubConfigTemplateParam) (*DeploySpec, error) {
	if param == nil {
		return nil, fmt.Errorf("param cannot be nil for DeploySpecTypeSpecifyPluginSubConfigTemplate")
	}

	return &DeploySpec{
		specType:                            DeploySpecTypeSpecifyPluginSubConfigTemplate,
		paramSpecifyPluginSubConfigTemplate: param,
	}, nil
}

// NewDeploySpecWithSpecifyProxy creates a new DeploySpec with SpecifyProxy type.
func NewDeploySpecWithSpecifyProxy(param *SpecifyProxyParam) (*DeploySpec, error) {
	if param == nil {
		return nil, fmt.Errorf("param cannot be nil for DeploySpecTypeSpecifyProxy")
	}

	return &DeploySpec{
		specType:          DeploySpecTypeSpecifyProxy,
		paramSpecifyProxy: param,
	}, nil
}

// UniqueID returns the unique id of the deploy spec.
func (spec *DeploySpec) UniqueID() (string, error) {
	switch spec.specType {
	case DeploySpecTypeSpecifyPluginPkgAndApplySubConfig:
		if spec.paramSpecifyPluginPkgAndApplySubConfig == nil {
			return "", fmt.Errorf("param_specify_plugin_pkg_and_apply_sub_config is nil")
		}

		return uuid.NewString(), nil
	case DeploySpecTypeProjectPluginPkgToHostsAndApplySubConfig:
		if spec.paramProjectPluginPkgToHostsAndApplySubConfig == nil {
			return "", fmt.Errorf("param_project_plugin_pkg_to_hosts_and_apply_sub_config is nil")
		}

		return uuid.NewString(), nil
	case DeploySpecTypeSpecifyPlugin:
		if spec.paramSpecifyPlugin == nil {
			return "", fmt.Errorf("param_specify_plugin is nil")
		}

		return spec.paramSpecifyPlugin.PluginName, nil
	case DeploySpecTypeSpecifyPluginPkg:
		if spec.paramSpecifyPluginPkg == nil {
			return "", fmt.Errorf("param_specify_plugin_pkg is nil")
		}

		// notice: pkg plugin has their own unique conflict group, so we use uuid to generate unique id.
		return uuid.NewString(), nil
	case DeploySpecTypeProjectPluginPkgToHosts:
		if spec.paramProjectPluginPkgToHosts == nil {
			return "", fmt.Errorf("param_project_plugin_pkg_to_hosts is nil")
		}

		return uuid.NewString(), nil
	case DeploySpecTypeProjectPluginConfigTemplateToHosts:
		if spec.paramProjectPluginConfigTemplateToHosts == nil {
			return "", fmt.Errorf("param_project_plugin_config_template_to_hosts is nil")
		}

		return uuid.NewString(), nil
	case DeploySpecTypeSpecifyPluginSubConfig:
		if spec.paramSpecifyPluginSubConfig == nil {
			return "", fmt.Errorf("param_specify_plugin_sub_config is nil")
		}

		return spec.paramSpecifyPluginSubConfig.PluginName, nil
	case DeploySpecTypeSpecifyPluginSubConfigTemplate:
		if spec.paramSpecifyPluginSubConfigTemplate == nil {
			return "", fmt.Errorf("param_specify_plugin_sub_config_template is nil")
		}

		return spec.paramSpecifyPluginSubConfigTemplate.PluginName, nil
	default:
		return "", fmt.Errorf("unsupported deploy spec type(%s)", spec.specType)
	}
}

// SpecifyPluginParam defines the specify plugin version param.
type SpecifyPluginParam struct {
	PluginName          string
	Version             string
	CustomConfigContext map[string]any
}

// GetSpecifyPluginParam returns the specify plugin param.
func (spec *DeploySpec) GetSpecifyPluginParam() (*SpecifyPluginParam, error) {
	if spec.paramSpecifyPlugin == nil {
		return nil, fmt.Errorf("param_specify_plugin is nil")
	}

	if err := spec.paramSpecifyPlugin.Validate(); err != nil {
		return nil, fmt.Errorf("failed to validate specify plugin param: %w", err)
	}

	return spec.paramSpecifyPlugin, nil
}

// Validate validates the specify plugin param.
func (param *SpecifyPluginParam) Validate() error {
	if param.PluginName == "" {
		return fmt.Errorf("plugin_name is required")
	}

	if param.Version == "" {
		return fmt.Errorf("version is required")
	}

	return nil
}

// SpecifyAgentParam defines the specify plugin version param.
type SpecifyAgentParam struct {
	NodeVersion string
}

// GetSpecifyAgentParam returns the specify agent param.
func (spec *DeploySpec) GetSpecifyAgentParam() (*SpecifyAgentParam, error) {
	if spec.paramSpecifyAgent == nil {
		return nil, fmt.Errorf("param_specify_agent is nil")
	}

	if err := spec.paramSpecifyAgent.Validate(); err != nil {
		return nil, fmt.Errorf("failed to validate specify agent param: %w", err)
	}

	return spec.paramSpecifyAgent, nil
}

// Validate validates the specify agent param.
func (param *SpecifyAgentParam) Validate() error {
	if param.NodeVersion == "" {
		return fmt.Errorf("node_version is required")
	}

	return nil
}

// SpecifyProxyParam defines the specify proxy param.
type SpecifyProxyParam struct {
	NodeVersion string
}

// GetSpecifyProxyParam returns the specify proxy param.
func (spec *DeploySpec) GetSpecifyProxyParam() (*SpecifyProxyParam, error) {
	if spec.paramSpecifyProxy == nil {
		return nil, fmt.Errorf("param_specify_proxy is nil")
	}

	if err := spec.paramSpecifyProxy.Validate(); err != nil {
		return nil, fmt.Errorf("failed to validate specify proxy param: %w", err)
	}

	return spec.paramSpecifyProxy, nil
}

// Validate validates the specify proxy param.
func (param *SpecifyProxyParam) Validate() error {
	if param.NodeVersion == "" {
		return fmt.Errorf("node_version is required")
	}

	return nil
}

// SpecifyPluginSubConfigParam defines the specify plugin sub config param.
type SpecifyPluginSubConfigParam struct {
	PluginName          string
	ConfigFilesDetail   []*PluginConfigDetail
	CustomConfigContext map[string]any
}

// GetSpecifyPluginSubConfigParam returns the specify plugin param.
func (spec *DeploySpec) GetSpecifyPluginSubConfigParam() (*SpecifyPluginSubConfigParam, error) {
	if spec.paramSpecifyPluginSubConfig == nil {
		return nil, fmt.Errorf("param_specify_plugin_sub_config is nil")
	}

	if err := spec.paramSpecifyPluginSubConfig.Validate(); err != nil {
		return nil, fmt.Errorf("failed to validate specify plugin sub config param: %w", err)
	}

	return spec.paramSpecifyPluginSubConfig, nil
}

// Validate validates the specify plugin sub config param.
func (param *SpecifyPluginSubConfigParam) Validate() error {
	if param.PluginName == "" {
		return fmt.Errorf("plugin_name is required")
	}

	return nil
}

// SpecifyPluginSubConfigTemplateParam defines the specify plugin sub config template param.
type SpecifyPluginSubConfigTemplateParam struct {
	PluginName          string
	ConfigFilesDetail   []*PluginConfigDetail
	CustomConfigContext map[string]any
}

// GetSpecifyPluginSubConfigTemplateParam returns the specify plugin sub config template param.
func (spec *DeploySpec) GetSpecifyPluginSubConfigTemplateParam() (*SpecifyPluginSubConfigTemplateParam, error) {
	if spec.paramSpecifyPluginSubConfigTemplate == nil {
		return nil, fmt.Errorf("param_specify_plugin_sub_config_template is nil")
	}

	if err := spec.paramSpecifyPluginSubConfigTemplate.Validate(); err != nil {
		return nil, fmt.Errorf("failed to validate specify plugin sub config template param: %w", err)
	}

	return spec.paramSpecifyPluginSubConfigTemplate, nil
}

// Validate validates the specify plugin sub config template param.
func (param *SpecifyPluginSubConfigTemplateParam) Validate() error {
	if param.PluginName == "" {
		return fmt.Errorf("plugin_name is required")
	}

	return nil
}

// SpecifyPluginPkgParam defines the specify plugin pkg param.
type SpecifyPluginPkgParam struct {
	PluginPkgName       string
	Version             string
	CustomConfigContext map[string]any
}

// GetSpecifyPluginPkgParam returns the specify plugin pkg param.
func (spec *DeploySpec) GetSpecifyPluginPkgParam() (*SpecifyPluginPkgParam, error) {
	if spec.paramSpecifyPluginPkg == nil {
		return nil, fmt.Errorf("param_specify_plugin_pkg is nil")
	}

	if err := spec.paramSpecifyPluginPkg.Validate(); err != nil {
		return nil, fmt.Errorf("failed to validate specify plugin pkg param: %w", err)
	}

	return spec.paramSpecifyPluginPkg, nil
}

// Validate validates the specify plugin pkg param.
func (param *SpecifyPluginPkgParam) Validate() error {
	if param.PluginPkgName == "" {
		return fmt.Errorf("plugin_pkg_name is required")
	}

	if param.Version == "" {
		return fmt.Errorf("version is required")
	}

	return nil
}

// ProjectPluginPkgToHostsParam defines the project plugin pkg to hosts param.
type ProjectPluginPkgToHostsParam struct {
	PluginPkgName       string
	Version             string
	CustomConfigContext map[string]any
	PlacementHostIDs    []int64
}

// GetProjectPluginPkgToHostsParam returns the project plugin pkg to hosts param.
func (spec *DeploySpec) GetProjectPluginPkgToHostsParam() (*ProjectPluginPkgToHostsParam, error) {
	if spec.paramProjectPluginPkgToHosts == nil {
		return nil, fmt.Errorf("param_project_plugin_pkg_to_hosts is nil")
	}

	if err := spec.paramProjectPluginPkgToHosts.Validate(); err != nil {
		return nil, fmt.Errorf("failed to validate project plugin pkg to hosts param: %w", err)
	}

	return spec.paramProjectPluginPkgToHosts, nil
}

// Validate validates the project plugin pkg to hosts param.
func (param *ProjectPluginPkgToHostsParam) Validate() error {
	if param.PluginPkgName == "" {
		return fmt.Errorf("plugin_pkg_name is required")
	}

	if param.Version == "" {
		return fmt.Errorf("version is required")
	}

	if len(param.PlacementHostIDs) == 0 {
		return fmt.Errorf("placement_host_ids is required")
	}

	for idx, hostID := range param.PlacementHostIDs {
		if hostID <= 0 {
			return fmt.Errorf("placement_host_ids[%d] is invalid: %d", idx, hostID)
		}
	}

	return nil
}

// ProjectPluginConfigTemplateToHostsParam defines the project plugin config template to hosts param.
type ProjectPluginConfigTemplateToHostsParam struct {
	PluginName          string
	ConfigFilesDetail   []*PluginConfigDetail
	CustomConfigContext map[string]any
}

// GetProjectPluginConfigTemplateToHostsParam returns the project plugin config template to hosts param.
func (spec *DeploySpec) GetProjectPluginConfigTemplateToHostsParam() (*ProjectPluginConfigTemplateToHostsParam, error) {
	if spec.paramProjectPluginConfigTemplateToHosts == nil {
		return nil, fmt.Errorf("param_project_plugin_config_template_to_hosts is nil")
	}

	if err := spec.paramProjectPluginConfigTemplateToHosts.Validate(); err != nil {
		return nil, fmt.Errorf("failed to validate project plugin config template to hosts param: %w", err)
	}

	return spec.paramProjectPluginConfigTemplateToHosts, nil
}

// Validate validates the project plugin config template to hosts param.
func (param *ProjectPluginConfigTemplateToHostsParam) Validate() error {
	if param.PluginName == "" {
		return fmt.Errorf("plugin_name is required")
	}

	if len(param.ConfigFilesDetail) != 1 {
		return fmt.Errorf("config_files_detail must contain exactly one item")
	}

	if param.ConfigFilesDetail[0] == nil {
		return fmt.Errorf("config_files_detail[0] is required")
	}

	if param.ConfigFilesDetail[0].TemplateName == "" {
		return fmt.Errorf("config_files_detail[0].template_name is required")
	}

	return nil
}

// DeploySpecApplyPluginSubConfigParam defines the target plugin's template-based sub configurations.
type DeploySpecApplyPluginSubConfigParam struct {
	PluginName             string
	ConfigFilesDetail      []*PluginConfigDetail
	CustomConfigContext    map[string]any
	PluginInfoFieldMapping PluginInfoFieldMapping
}

// Validate validates the apply plugin sub config param.
func (param *DeploySpecApplyPluginSubConfigParam) Validate() error {
	if param.PluginName == "" {
		return fmt.Errorf("plugin_name is required")
	}

	if len(param.ConfigFilesDetail) == 0 {
		return fmt.Errorf("config_files_detail is required")
	}

	templates := make(map[string]struct{}, len(param.ConfigFilesDetail))
	for idx, detail := range param.ConfigFilesDetail {
		if detail == nil {
			return fmt.Errorf("config_files_detail[%d] is required", idx)
		}
		if detail.TemplateName == "" {
			return fmt.Errorf("config_files_detail[%d].template_name is required", idx)
		}
		if detail.IsMainConfig {
			return fmt.Errorf("config_files_detail[%d] must be a sub config", idx)
		}
		if _, exists := templates[detail.TemplateName]; exists {
			return fmt.Errorf("duplicate composite config template: %s", detail.TemplateName)
		}
		templates[detail.TemplateName] = struct{}{}
	}

	return nil
}

// SpecifyPluginPkgAndApplySubConfigParam defines a plugin package deployment with target sub configurations.
type SpecifyPluginPkgAndApplySubConfigParam struct {
	PluginPkgName        string
	Version              string
	CustomConfigContext  map[string]any
	ApplyPluginSubConfig *DeploySpecApplyPluginSubConfigParam
}

// NewDeploySpecWithSpecifyPluginPkgAndApplySubConfig creates a composite plugin package spec.
func NewDeploySpecWithSpecifyPluginPkgAndApplySubConfig(
	param *SpecifyPluginPkgAndApplySubConfigParam,
) (*DeploySpec, error) {

	if param == nil {
		return nil, fmt.Errorf("param cannot be nil for DeploySpecTypeSpecifyPluginPkgAndApplySubConfig")
	}

	return &DeploySpec{
		specType:                               DeploySpecTypeSpecifyPluginPkgAndApplySubConfig,
		paramSpecifyPluginPkgAndApplySubConfig: param,
	}, nil
}

// GetSpecifyPluginPkgAndApplySubConfigParam returns the validated composite plugin package param.
func (spec *DeploySpec) GetSpecifyPluginPkgAndApplySubConfigParam() (*SpecifyPluginPkgAndApplySubConfigParam, error) {
	param := spec.paramSpecifyPluginPkgAndApplySubConfig
	if param == nil {
		return nil, fmt.Errorf("param_specify_plugin_pkg_and_apply_sub_config is nil")
	}
	if err := param.Validate(); err != nil {
		return nil, fmt.Errorf("failed to validate specify plugin pkg and apply sub config param: %w", err)
	}

	return param, nil
}

// Validate validates the composite plugin package param.
func (param *SpecifyPluginPkgAndApplySubConfigParam) Validate() error {
	source := SpecifyPluginPkgParam{
		PluginPkgName:       param.PluginPkgName,
		Version:             param.Version,
		CustomConfigContext: param.CustomConfigContext,
	}
	if err := source.Validate(); err != nil {
		return fmt.Errorf("invalid source plugin pkg: %w", err)
	}
	if param.ApplyPluginSubConfig == nil {
		return fmt.Errorf("apply_plugin_sub_config is required")
	}
	if err := param.ApplyPluginSubConfig.Validate(); err != nil {
		return fmt.Errorf("invalid apply_plugin_sub_config: %w", err)
	}

	return nil
}

// ProjectPluginPkgToHostsAndApplySubConfigParam defines projected plugin packages with target sub configurations.
type ProjectPluginPkgToHostsAndApplySubConfigParam struct {
	PluginPkgName        string
	Version              string
	CustomConfigContext  map[string]any
	PlacementHostIDs     []int64
	ApplyPluginSubConfig *DeploySpecApplyPluginSubConfigParam
}

// NewDeploySpecWithProjectPluginPkgToHostsAndApplySubConfig creates a projected composite spec.
func NewDeploySpecWithProjectPluginPkgToHostsAndApplySubConfig(
	param *ProjectPluginPkgToHostsAndApplySubConfigParam,
) (*DeploySpec, error) {

	if param == nil {
		return nil, fmt.Errorf("param cannot be nil for DeploySpecTypeProjectPluginPkgToHostsAndApplySubConfig")
	}

	return &DeploySpec{
		specType: DeploySpecTypeProjectPluginPkgToHostsAndApplySubConfig,
		paramProjectPluginPkgToHostsAndApplySubConfig: param,
	}, nil
}

// GetProjectPluginPkgToHostsAndApplySubConfigParam returns the validated projected composite param.
func (spec *DeploySpec) GetProjectPluginPkgToHostsAndApplySubConfigParam() (
	*ProjectPluginPkgToHostsAndApplySubConfigParam, error,
) {

	param := spec.paramProjectPluginPkgToHostsAndApplySubConfig
	if param == nil {
		return nil, fmt.Errorf("param_project_plugin_pkg_to_hosts_and_apply_sub_config is nil")
	}
	if err := param.Validate(); err != nil {
		return nil, fmt.Errorf("failed to validate project plugin pkg to hosts and apply sub config param: %w", err)
	}

	return param, nil
}

// Validate validates the projected composite param.
func (param *ProjectPluginPkgToHostsAndApplySubConfigParam) Validate() error {
	source := ProjectPluginPkgToHostsParam{
		PluginPkgName:       param.PluginPkgName,
		Version:             param.Version,
		CustomConfigContext: param.CustomConfigContext,
		PlacementHostIDs:    param.PlacementHostIDs,
	}
	if err := source.Validate(); err != nil {
		return fmt.Errorf("invalid source plugin pkg: %w", err)
	}
	if param.ApplyPluginSubConfig == nil {
		return fmt.Errorf("apply_plugin_sub_config is required")
	}
	if err := param.ApplyPluginSubConfig.Validate(); err != nil {
		return fmt.Errorf("invalid apply_plugin_sub_config: %w", err)
	}

	return nil
}

// DeployPolicyFields represents the fields of DeployPolicy.
type DeployPolicyFields struct {
	Meta         bool
	Scopes       bool
	Specs        bool
	Enabled      bool
	EnsureAbsent bool
}

// NewAllDeployPolicyFields returns all fields of DeployPolicy.
func NewAllDeployPolicyFields() DeployPolicyFields {
	return DeployPolicyFields{
		Meta:         true,
		Scopes:       true,
		Specs:        true,
		Enabled:      true,
		EnsureAbsent: true,
	}
}
