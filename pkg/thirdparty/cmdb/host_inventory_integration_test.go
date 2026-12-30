//go:build integration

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

package cmdb

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	restclient "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/client"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/TencentBlueKing/bk-nodemgr/testsuite/support"
)

const (
	cmdbCodeDiscoveryNotReady      = 1199037
	cmdbCodeQueryHostFailed        = 1110001
	cmdbCodeResourcePoolBizMissing = 1199079
)

// inventoryStartupErrorCode reports CMDB errors that are transient while the
// standalone apiserver finishes initializing its business and host services.
func inventoryStartupErrorCode(code int) bool {
	return code == cmdbCodeQueryHostFailed || code == cmdbCodeResourcePoolBizMissing
}

// newInventoryClient skips the readiness probe used by other integration tests: that
// probe calls search_business and is incompatible with the standalone CMDB image here.
// It also returns the capability's HTTP client so the test can send a minimal create
// request without depending on production request structs.
func newInventoryClient(t *testing.T, target support.CMDBTarget) (*cli, restclient.HTTPClient) {
	t.Helper()
	clientCap := newIntegrationCapability(t, target)
	client, err := newClient(clientCap, newIntegrationConfig(target))
	require.NoError(t, err)

	return client, clientCap.HTTPClient
}

// createInventoryHost adds a disposable host to the resource pool using the minimal
// body accepted by the standalone apiserver. The production CreateHostInfo struct has
// no omitempty on optional fields, and an empty bk_cpu_architecture is rejected by
// this image's attribute validation, so the integration test builds the body itself.
func createInventoryHost(
	t *testing.T, nCtx contextx.IContext, target support.CMDBTarget, httpClient restclient.HTTPClient, ip string,
) int64 {
	t.Helper()

	var hostID int64
	require.NoError(t, waitForCMDBReady(nCtx, func(nCtx contextx.IContext) error {
		id, err := tryCreateInventoryHost(nCtx, target, httpClient, ip)
		if err != nil {
			return err
		}
		hostID = id

		return nil
	}))
	require.Positive(t, hostID)

	return hostID
}

func tryCreateInventoryHost(
	nCtx contextx.IContext, target support.CMDBTarget, httpClient restclient.HTTPClient, ip string,
) (int64, error) {
	body := []byte(fmt.Sprintf(`{"host_info":[{"bk_host_innerip":%q,"bk_cloud_id":0}]}`, ip))
	req, err := http.NewRequestWithContext(
		nCtx, http.MethodPost, target.Endpoint+"/api/v3/hosts/add/resource", bytes.NewReader(body))
	if err != nil {
		return 0, fmt.Errorf("create add host request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("send add host request: %w", err)
	}
	defer resp.Body.Close()

	result := new(struct {
		Result  bool   `json:"result"`
		Code    int    `json:"bk_error_code"`
		Message string `json:"bk_error_msg"`
		Data    struct {
			Success []struct {
				BKHostID int64 `json:"bk_host_id"`
			} `json:"success"`
		} `json:"data"`
	})
	if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
		return 0, fmt.Errorf("decode add host response: %w", err)
	}
	if !result.Result {
		code := result.Code
		if inventoryStartupErrorCode(code) {
			code = cmdbCodeDiscoveryNotReady
		}

		return 0, &cmdbReadinessError{
			code: code, message: fmt.Sprintf("create resource pool host: %s", result.Message)}
	}
	if len(result.Data.Success) != 1 {
		return 0, fmt.Errorf("create resource pool host: got %d success entries", len(result.Data.Success))
	}

	return result.Data.Success[0].BKHostID, nil
}

// inventoryReadinessProbe sends a raw list_hosts_without_app request so the probe can
// read the standalone apiserver's bk_error_code. BaseBroker decodes code/message only,
// which hides discovery-not-ready errors behind result(false), code(0).
func inventoryReadinessProbe(
	nCtx contextx.IContext, target support.CMDBTarget, httpClient restclient.HTTPClient, reqBody []byte,
) error {
	req, err := http.NewRequestWithContext(
		nCtx, http.MethodPost, target.Endpoint+"/api/v3/hosts/list_hosts_without_app", bytes.NewReader(reqBody))
	if err != nil {
		return fmt.Errorf("create inventory readiness request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("send inventory readiness request: %w", err)
	}
	defer resp.Body.Close()

	result := new(cmdbReadinessResponse)
	if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
		return fmt.Errorf("decode inventory readiness response: %w", err)
	}
	if !result.Result {
		// A freshly started standalone apiserver answers startup errors until its
		// internal services settle. Reuse the discovery-not-ready code so the shared
		// waitForCMDBReady keeps polling instead of failing the test immediately.
		code := result.Code
		if inventoryStartupErrorCode(code) {
			code = cmdbCodeDiscoveryNotReady
		}

		return &cmdbReadinessError{code: code, message: result.Message}
	}

	return nil
}

func inventoryProbeReq(ids ...int64) *ListHostsWithoutBusinessReq {
	return &ListHostsWithoutBusinessReq{
		Fields: []ccField{ccFieldBKHostID},
		Page:   newHostQueryPage(types.Page{Limit: CCPageSizeLimit}),
		HostPropertyFilter: convHostStaticExactConditionToFilter(&types.HostStaticExactCondition{
			StaticExactInclude: &types.HostStaticExactFields{HostID: ids},
		}),
	}
}

// TestIntegrationHostInventoryContract verifies on a disposable CMDB apiserver that
// list_hosts_without_app is readable by the configured virtual user, that count is
// present for both empty and non-empty results, and that a host without a real business
// is visible to both the inventory query and the host-module relation query.
func TestIntegrationHostInventoryContract(t *testing.T) {
	target := newIntegrationTarget(t)
	client, httpClient := newInventoryClient(t, target)
	handler := &Handler{cli: client}
	nCtx := contextx.New(
		context.Background(),
		contextx.WithTenantID(target.TenantID),
		contextx.WithBKUsername(target.VirtualUser),
	)

	// max int64 cannot be a real host ID.
	unknownID := int64(^uint64(0) >> 1)
	probeBody, err := json.Marshal(inventoryProbeReq(unknownID))
	require.NoError(t, err)
	require.NoError(t, waitForCMDBReady(nCtx, func(nCtx contextx.IContext) error {
		return inventoryReadinessProbe(nCtx, target, httpClient, probeBody)
	}))

	// Read permission and count behavior for an empty result.
	resp, err := client.listHostsWithoutBusiness(nCtx, inventoryProbeReq(unknownID))
	require.NoError(t, err, "list_hosts_without_app must be readable by the configured virtual user")
	require.NotNil(t, resp)
	require.NotNil(t, resp.Count, "list_hosts_without_app must return count for an empty result")
	require.Equal(t, 0, *resp.Count)
	require.Empty(t, resp.Info)

	existing, err := handler.ListExistingHostIDs(nCtx, []int64{unknownID})
	require.NoError(t, err)
	require.Empty(t, existing)

	// Create a disposable host in the resource pool to verify a non-empty result.
	hostID := createInventoryHost(t, nCtx, target, httpClient, "10.99.99.99")

	resp, err = client.listHostsWithoutBusiness(nCtx, inventoryProbeReq(hostID))
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.NotNil(t, resp.Count, "list_hosts_without_app must return count for a non-empty result")
	require.Equal(t, len(resp.Info), *resp.Count)
	require.Len(t, resp.Info, 1)
	require.Equal(t, hostID, resp.Info[0].BKHostID)

	existing, err = handler.ListExistingHostIDs(nCtx, []int64{hostID, unknownID})
	require.NoError(t, err)
	require.Len(t, existing, 1)
	require.True(t, existing[hostID], "host present in CMDB must be confirmed by ListExistingHostIDs")

	// The inventory query and the host-module relation query must both see the host.
	relations, err := handler.FindHostBizRelations(nCtx, []int64{hostID})
	require.NoError(t, err)
	require.Contains(t, relations, hostID,
		"a host without a real business must be visible to both queries")
}
