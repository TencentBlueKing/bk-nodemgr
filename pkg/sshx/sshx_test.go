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

package sshx

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/ssh"
)

func TestConfig_getAddr(t *testing.T) {
	for _, tt := range []struct {
		name string
		ip   string
		want string
	}{
		{name: "IPv4", ip: "192.0.2.1", want: "192.0.2.1:2222"},
		{name: "IPv6", ip: "2001:db8::1", want: "[2001:db8::1]:2222"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			conf := Config{IP: tt.ip, Port: 2222}
			if got := conf.getAddr(); got != tt.want {
				t.Errorf("getAddr() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestApplyAllAlgorithms(t *testing.T) {
	var client ssh.ClientConfig
	applyAllAlgorithms(&client)
	secure := ssh.SupportedAlgorithms()
	insecure := ssh.InsecureAlgorithms()
	for _, tc := range []struct {
		name string
		got  []string
		want []string
	}{
		{name: "key exchanges", got: client.KeyExchanges, want: append(secure.KeyExchanges, insecure.KeyExchanges...)},
		{name: "ciphers", got: client.Ciphers, want: append(secure.Ciphers, insecure.Ciphers...)},
		{name: "MACs", got: client.MACs, want: append(secure.MACs, insecure.MACs...)},
		{name: "host key algorithms", got: client.HostKeyAlgorithms, want: append(secure.HostKeys, insecure.HostKeys...)},
	} {
		if !slices.Equal(tc.got, tc.want) {
			t.Errorf("unexpected %s: %v", tc.name, tc.got)
		}
	}
}

func TestSetAllowInsecureAlgorithms(t *testing.T) {
	algorithmPolicy.Lock()
	configured, allowInsecure := algorithmPolicy.configured, algorithmPolicy.allowInsecure
	algorithmPolicy.configured = false
	algorithmPolicy.allowInsecure = false
	algorithmPolicy.Unlock()
	t.Cleanup(func() {
		algorithmPolicy.Lock()
		algorithmPolicy.configured = configured
		algorithmPolicy.allowInsecure = allowInsecure
		algorithmPolicy.Unlock()
	})
	require.NoError(t, SetAllowInsecureAlgorithms(true))
	var windows ssh.ClientConfig
	applyConfiguredAlgorithms(&windows, true)
	require.True(t, slices.Contains(windows.Ciphers, ssh.InsecureCipherAES128CBC))
	wantMACs := []string{ssh.HMACSHA256, ssh.HMACSHA512, ssh.HMACSHA1}
	for _, mac := range append(ssh.SupportedAlgorithms().MACs, ssh.InsecureAlgorithms().MACs...) {
		if !slices.Contains(wantMACs, mac) {
			wantMACs = append(wantMACs, mac)
		}
	}
	require.Equal(t, wantMACs, windows.MACs)
	require.ErrorContains(t, SetAllowInsecureAlgorithms(false), "already initialized")
	var client ssh.ClientConfig
	applyConfiguredAlgorithms(&client, false)
	require.True(t, slices.Equal(client.Ciphers, append(ssh.SupportedAlgorithms().Ciphers, ssh.InsecureAlgorithms().Ciphers...)))
	require.True(t, slices.Equal(client.KeyExchanges, append(ssh.SupportedAlgorithms().KeyExchanges, ssh.InsecureAlgorithms().KeyExchanges...)))
	require.True(t, slices.Equal(client.MACs, append(ssh.SupportedAlgorithms().MACs, ssh.InsecureAlgorithms().MACs...)))
	require.True(t, slices.Equal(client.HostKeyAlgorithms, append(ssh.SupportedAlgorithms().HostKeys, ssh.InsecureAlgorithms().HostKeys...)))

	algorithmPolicy.Lock()
	algorithmPolicy.configured = false
	algorithmPolicy.allowInsecure = false
	algorithmPolicy.Unlock()
	require.NoError(t, SetAllowInsecureAlgorithms(false))
	require.NoError(t, SetAllowInsecureAlgorithms(false))
	require.ErrorContains(t, SetAllowInsecureAlgorithms(true), "already initialized")
	applyConfiguredAlgorithms(&client, false)
	require.True(t, slices.Equal(client.Ciphers, ssh.SupportedAlgorithms().Ciphers))
	require.True(t, slices.Equal(client.MACs, ssh.SupportedAlgorithms().MACs))
	applyConfiguredAlgorithms(&windows, true)
	require.True(t, slices.Equal(windows.MACs, client.MACs))
	require.True(t, slices.Equal(windows.Ciphers, client.Ciphers))
}

func TestApplySecureAlgorithms(t *testing.T) {
	var client ssh.ClientConfig
	applySecureAlgorithms(&client)
	want := ssh.SupportedAlgorithms()
	if !slices.Equal(client.KeyExchanges, want.KeyExchanges) {
		t.Errorf("unexpected key exchanges: %v", client.KeyExchanges)
	}
	if !slices.Equal(client.Ciphers, want.Ciphers) {
		t.Errorf("unexpected ciphers: %v", client.Ciphers)
	}
	if !slices.Equal(client.MACs, want.MACs) {
		t.Errorf("unexpected MACs: %v", client.MACs)
	}
	if !slices.Equal(client.HostKeyAlgorithms, want.HostKeys) {
		t.Errorf("unexpected host key algorithms: %v", client.HostKeyAlgorithms)
	}
}
