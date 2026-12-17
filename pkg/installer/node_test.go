/*
 * TencentBlueKing is pleased to support the open source community by making
 * 蓝鲸智云 - 节点管理 (BlueKing - Node Management) available.
 * Copyright (C) Tencent. All rights reserved.
 * Licensed under the MIT License (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at http://opensource.org/licenses/MIT
 * Unless required by applicable law or agreed to in writing,
 * software distributed under the License is distributed on
 * an "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express
 * or implied. See the License for the specific language governing permissions and
 * limitations under the License.

 * We undertake not to change the open source license (MIT license) applicable

 * to the current version of the project delivered to anyone in the future.
 */

package installer

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func newTestNodeInstallParams(sudoInstall bool) *NodeInstallParams {
	return &NodeInstallParams{
		NodeCommonParams: NodeCommonParams{
			DeployEnv:     "test",
			Generation:    2,
			NodeRole:      "agent",
			BaseWorkDir:   "/tmp/nodemgr",
			BaseDeployDir: "/usr/local/gse",
		},
		InstallerPath:   "/tmp/nodemgr/installer",
		DownloadSvrAddr: "http://127.0.0.1:8080",
		CallbackSvrAddr: "http://127.0.0.1:8081",
		NodeVersion:     "1.0.0",
		DeployToken:     "token",
		OperInstID:      "oper-inst-id",
		SudoInstall:     sudoInstall,
	}
}

func TestNodeInstallParamsToUnixScriptSudoInstall(t *testing.T) {
	_, script, err := newTestNodeInstallParams(false).ToUnixScript()
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(script, "'/tmp/nodemgr/installer' "+NodeCmdFullInstall))
	require.NotContains(t, script, "sudo")

	_, script, err = newTestNodeInstallParams(true).ToUnixScript()
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(script, "sudo -n '/tmp/nodemgr/installer' "+NodeCmdFullInstall))
}

func TestNodeInstallParamsToUnixScriptManualSudoInstall(t *testing.T) {
	_, script, err := newTestNodeInstallParams(false).ToUnixScriptManual()
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(script, "'/tmp/nodemgr/installer' "+NodeCmdFullInstall))

	_, script, err = newTestNodeInstallParams(true).ToUnixScriptManual()
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(script, "sudo -n '/tmp/nodemgr/installer' "+NodeCmdFullInstall))
}

func TestNodeOfflineInstallParamsToUnixScriptOfflineSudoInstall(t *testing.T) {
	newParams := func(sudoInstall bool) *NodeOfflineInstallParams {
		return &NodeOfflineInstallParams{
			NodeCommonParams: NodeCommonParams{
				DeployEnv:     "test",
				Generation:    2,
				NodeRole:      "proxy",
				BaseWorkDir:   "/tmp/nodemgr",
				BaseDeployDir: "/usr/local/gse",
			},
			InstallerFileName: "installer",
			NodeVersion:       "1.0.0",
			DeployToken:       "token",
			OperInstID:        "oper-inst-id",
			SudoInstall:       sudoInstall,
		}
	}

	installerCall := `"${SCRIPT_DIR}/"'installer' ` + NodeCmdFullInstall + " \\"

	_, script, err := newParams(false).ToUnixScriptOffline()
	require.NoError(t, err)
	require.Contains(t, script, "\n"+installerCall)
	require.NotContains(t, script, "sudo")

	_, script, err = newParams(true).ToUnixScriptOffline()
	require.NoError(t, err)
	require.Contains(t, script, "\nsudo -n "+installerCall)
}

func TestNodeInstallParamsToWindowsShellScriptNormalizesInstallerWorkDir(t *testing.T) {
	params := newTestNodeInstallParams(false)
	params.BaseWorkDir = `c:\tmp\bknm\`
	params.BaseDeployDir = `c:\`
	params.InstallerWorkDir = `c:\tmp\bknm\gse2_bkte\administrator`
	params.InstallerPath = `c:\tmp\bknm\gse2_bkte\administrator\installer_windows_amd64.exe`

	_, script, err := params.ToWindowsShellScript()
	require.NoError(t, err)
	require.Contains(t, script, `--work_dir 'c:/tmp/bknm/gse2_bkte/administrator'`)
	require.NotContains(t, script, `--work_dir c:\tmp\bknm\gse2_bkte\administrator`)
}

func TestNodeUnixScriptsQuoteLiteralData(t *testing.T) {
	const value = "space ' $(id) `id` ; & $TOKEN \\\"\nline"
	const quoted = "'space '\\'' $(id) `id` ; & $TOKEN \\\"\nline'"
	params := newTestNodeInstallParams(false)
	params.DeployEnv = value
	params.NodeRole = value
	params.BaseDeployDir = value
	params.InstallerWorkDir = "/tmp/" + value
	params.InstallerPath = filepath.Join(params.InstallerWorkDir, "installer")
	params.DeployToken, params.NodeVersion, params.OperInstID = value, value, value
	params.DownloadSvrAddr, params.CallbackSvrAddr, params.AgentID = value, value, value
	params.HTTPProxyOverride, params.HTTPProxyAddress = true, value
	params.FirewallFeatures, params.FirewallRemoteIPs = value, value
	params.AdditionArgs = []string{"--trusted-fragment=value"}
	upgrade := &NodeUpgradeParams{NodeCommonParams: params.NodeCommonParams, InstallerFileName: "installer",
		DownloadSvrAddr: value, CallbackSvrAddr: value, NodeVersion: value, DeployToken: value, OperInstID: value}
	reconfig := &NodeReconfigParams{NodeCommonParams: params.NodeCommonParams, InstallerFileName: "installer",
		CallbackSvrAddr: value, DeployToken: value, OperInstID: value}
	uninstall := &NodeUninstallParams{NodeCommonParams: params.NodeCommonParams, InstallerFileName: "installer",
		CallbackSvrAddr: value, DeployToken: value, OperInstID: value}
	restart := &NodeStepRestartParams{NodeCommonParams: params.NodeCommonParams, InstallerFileName: "installer"}
	cleanup := &NodeStepCleanTmpParams{NodeCommonParams: params.NodeCommonParams, InstallerFileName: "installer"}
	tests := []struct {
		name   string
		render func() (string, string, error)
		manual bool
	}{
		{name: "install", render: params.ToUnixScript},
		{name: "download before callback", render: params.ToUnixScriptDownloadBeforeCallback},
		{name: "manual", render: params.ToUnixScriptManual, manual: true},
		{name: "upgrade", render: upgrade.ToUnixScript},
		{name: "reconfig", render: reconfig.ToUnixScript},
		{name: "uninstall", render: uninstall.ToUnixScript},
		{name: "restart", render: restart.ToUnixScript},
		{name: "cleanup", render: cleanup.ToUnixScript},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, script, err := tt.render()
			require.NoError(t, err)
			require.Contains(t, script, "'/tmp/space '\\'' $(id) `id` ; & $TOKEN \\\"\nline/installer'")
			if !tt.manual {
				require.Contains(t, script, "/installer.stdout' 2>&1 &")
			}
			for _, flag := range []string{"--deploy_env ", "--node_role ", "--base_deploy_dir ", "--http_proxy="} {
				require.Contains(t, script, flag+quoted)
			}
			require.Contains(t, script, "--trusted-fragment=value")
		})
	}
	_, script, err := params.ToUnixScript()
	require.NoError(t, err)
	for _, flag := range []string{"--deploy_token ", "--node_version ", "--oper_inst_id ", "--dlsvr_addr ", "--cbsvr_addr ", "--agent_id ", "--firewall_features=", "--firewall_remote_ips="} {
		require.Contains(t, script, flag+quoted)
	}
}

func TestNodeOfflineScriptPreservesExpansionAndQuotesData(t *testing.T) {
	params := NodeOfflineInstallParams{
		NodeCommonParams: NodeCommonParams{DeployEnv: "test", Generation: 2, NodeRole: "agent",
			BaseWorkDir: "/tmp/work", BaseDeployDir: "/data", InstallerWorkDir: "/data/it's $(id)"},
		InstallerFileName: "installer'$(id)", NodeVersion: "1", DeployToken: "token'$(id)", OperInstID: "operation",
	}
	_, script, err := params.ToUnixScriptOffline()
	require.NoError(t, err)
	require.Contains(t, script, `DATA_DIR='/data/it'\''s $(id)/data'`)
	require.Contains(t, script, `chmod +x -- "${SCRIPT_DIR}/"'installer'\''$(id)'`)
	require.Contains(t, script, `"${SCRIPT_DIR}/"'installer'\''$(id)' `+NodeCmdFullInstall)
	require.Contains(t, script, `--deploy_token 'token'\''$(id)'`)
	require.Contains(t, script, `cat '/data/it'\''s $(id)/data/`+DataFileName+`'`)
}

func TestNodeNativeWindowsScriptOutputUnchanged(t *testing.T) {
	params := newTestNodeInstallParams(false)
	params.BaseWorkDir, params.BaseDeployDir, params.InstallerPath = `C:\work`, `C:\gse`, `C:\work\installer.exe`
	params.HTTPProxyOverride = true
	params.FirewallFeatures, params.AgentID = "gse", "agent"
	_, script, err := params.ToWindowsScript()
	require.NoError(t, err)
	require.Equal(t, `cd C:\work\test && C:\work\installer.exe node full-install --deploy_env test --generation 2 --node_role agent --base_deploy_dir C:\gse --http_proxy="" --dlsvr_addr http://127.0.0.1:8080 --cbsvr_addr http://127.0.0.1:8081 --deploy_token token --node_version 1.0.0 --oper_inst_id oper-inst-id --agent_id agent --firewall_features="gse" >C:\work\installer.exe.stdout 2>&1`, script)
}

func TestNodeWindowsShellScriptQuotesPOSIXData(t *testing.T) {
	params := newTestNodeInstallParams(false)
	params.InstallerWorkDir = `C:\work's $(id)`
	params.InstallerPath = params.InstallerWorkDir + `\installer.exe`
	params.DeployToken = "token'$(id)"
	_, script, err := params.ToWindowsShellScript()
	require.NoError(t, err)
	require.Contains(t, script, `cd 'C:/work'\''s $(id)' && 'C:/work'\''s $(id)/installer.exe'`)
	require.Contains(t, script, `--work_dir 'C:/work'\''s $(id)'`)
	require.Contains(t, script, `--deploy_token 'token'\''$(id)'`)
	require.Contains(t, script, `>'C:/work'\''s $(id)/installer.exe.stdout'`)
}
