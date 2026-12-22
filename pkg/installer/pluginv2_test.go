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

package installer

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPluginV2UnixScriptsQuoteLiteralData(t *testing.T) {
	const value = "space ' $(id) `id` ; & $TOKEN"
	const escaped = `space '\'' $(id) ` + "`id`" + ` ; & $TOKEN`
	const quoted = "'" + escaped + "'"
	const escapedWorkDir = "/tmp/" + escaped
	common := PluginV2CommonParams{InstallerWorkDir: "/tmp/" + value, InstallerFileName: "installer",
		BaseDeployDir: value, BaseWorkDir: "/tmp", DeployEnv: value, HTTPProxyOverride: true, HTTPProxyAddress: value}
	install := &PluginV2InstallParams{PluginV2CommonParams: common, PluginGroup: value, PluginName: value,
		PluginVersion: value, PluginPkgName: value, DownloadSvrAddr: value, CallbackSvrAddr: value, DeployToken: value, OperInstID: value}
	upgrade := &PluginV2UpgradeParams{PluginV2CommonParams: common, PluginGroup: value, PluginName: value,
		PluginVersion: value, PluginPkgName: value, DownloadSvrAddr: value, CallbackSvrAddr: value, DeployToken: value, OperInstID: value}
	uninstall := &PluginV2UninstallParams{PluginV2CommonParams: common, PluginGroup: value, PluginName: value,
		CallbackSvrAddr: value, DeployToken: value, OperInstID: value}
	tests := []struct {
		name   string
		render func() (string, string, error)
	}{
		{name: "install", render: install.ToUnixScript},
		{name: "upgrade", render: upgrade.ToUnixScript},
		{name: "uninstall", render: uninstall.ToUnixScript},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, script, err := tt.render()
			require.NoError(t, err)
			require.Contains(t, script, "'"+escapedWorkDir+"/installer' pluginv2 ")
			require.Contains(t, script, "--work_dir '"+escapedWorkDir+"' ")
			flags := []string{
				"--base_deploy_dir ", "--plugin_group ", "--plugin_name ", "--deploy_env ",
				"--cbsvr_addr ", "--deploy_token ", "--oper_inst_id ", "--http_proxy=",
			}
			if tt.name == "install" || tt.name == "upgrade" {
				flags = append(flags, "--plugin_version ", "--plugin_pkg_name ", "--dlsvr_addr ")
			}
			for _, flag := range flags {
				require.Contains(t, script, flag+quoted)
			}
			stdoutPath := escapedWorkDir + "/pluginv2_" + tt.name + "_" + escaped + "_" + escaped + ".sh.stdout"
			require.Contains(t, script, " >'"+stdoutPath+"' 2>&1 &")
		})
	}
}

func TestPluginV2NativeWindowsScriptOutputUnchanged(t *testing.T) {
	params := PluginV2InstallParams{PluginV2CommonParams: PluginV2CommonParams{
		InstallerWorkDir: `C:\work`, InstallerFileName: "installer.exe", BaseDeployDir: `C:\gse`,
		BaseWorkDir: `C:\work`, DeployEnv: "test", HTTPProxyOverride: true},
		PluginGroup: "group", PluginName: "demo", PluginVersion: "1", PluginPkgName: "demo.tar.gz",
		SkipCallback: true, SkipDownload: true, DeployToken: "token", OperInstID: "operation"}
	_, script, err := params.ToWindowsScript()
	require.NoError(t, err)
	require.Equal(t, `C:\work\installer.exe pluginv2 full-install --base_deploy_dir C:\gse --work_dir C:\work --plugin_group group --plugin_name demo --plugin_version 1 --plugin_pkg_name demo.tar.gz --deploy_env test --deploy_token token --oper_inst_id operation --skip_callback --skip_download --http_proxy=""`, script)
}
