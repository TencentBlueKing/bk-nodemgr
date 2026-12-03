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

package relayhandler

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/TencentBlueKing/bk-gse-sdk/go/types"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	protoRelay "github.com/TencentBlueKing/bk-nodemgr/pkg/proto/relay"
)

// fakeAgentClient is a minimal agentmessage.Client stub used to drive
// clientMessager.RequestCallback without a real GSE agent connection.
type fakeAgentClient struct {
	sendErr error
	onSend  func(messageID string)
}

func (f *fakeAgentClient) Launch(_ context.Context) error    { return nil }
func (f *fakeAgentClient) Terminate(_ context.Context) error { return nil }
func (f *fakeAgentClient) GetAgentInfo() (types.AgentInfo, error) {
	return types.AgentInfo{}, nil
}

func (f *fakeAgentClient) SendMessage(_ context.Context, messageID string, _ []byte) error {
	if f.onSend != nil {
		f.onSend(messageID)
	}

	return f.sendErr
}

// newTestClientMessager builds a clientMessager wired with a fake agent client,
// bypassing Start() so no real GSE connection is required.
func newTestClientMessager(client *fakeAgentClient) *clientMessager {
	return &clientMessager{
		messages: make(map[string]*synchronousData),
		client:   client,
	}
}

// TestRequestCallbackCleansUpMessages verifies that RequestCallback never leaves
// an entry behind in clientMessager.messages regardless of how it returns,
// covering the map leak fixed by deleteSynchronousData.
func TestRequestCallbackCleansUpMessages(t *testing.T) {
	t.Run("success response", func(t *testing.T) {
		var m *clientMessager
		m = newTestClientMessager(&fakeAgentClient{
			onSend: func(messageID string) {
				resp := protoRelay.CallbackResp{
					Base:     protoRelay.Base{MessageID: messageID, MessageType: protoRelay.MessageTypeCallbackResp},
					HTTPCode: 200,
					Body:     []byte("ok"),
				}
				respData, err := json.Marshal(resp)
				if err != nil {
					t.Fatalf("failed to marshal resp: %v", err)
				}
				go m.setSynchronousData(messageID, respData)
			},
		})

		body, code, err := m.RequestCallback(contextx.New(context.Background()), "GET", "/path", "", nil)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if code != 200 || string(body) != "ok" {
			t.Fatalf("unexpected response: code=%d body=%s", code, body)
		}

		assertMessagesEmpty(t, m)
	})

	t.Run("send failure", func(t *testing.T) {
		m := newTestClientMessager(&fakeAgentClient{sendErr: errors.New("send failed")})

		if _, _, err := m.RequestCallback(contextx.New(context.Background()), "GET", "/path", "", nil); err == nil {
			t.Fatal("expected error, got nil")
		}

		assertMessagesEmpty(t, m)
	})

	t.Run("context timeout", func(t *testing.T) {
		m := newTestClientMessager(&fakeAgentClient{})

		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()

		if _, _, err := m.RequestCallback(contextx.New(ctx), "GET", "/path", "", nil); err == nil {
			t.Fatal("expected error, got nil")
		}

		assertMessagesEmpty(t, m)
	})
}

func assertMessagesEmpty(t *testing.T, m *clientMessager) {
	t.Helper()

	m.messagesMutex.RLock()
	defer m.messagesMutex.RUnlock()

	if len(m.messages) != 0 {
		t.Fatalf("expected messages map to be empty, got %d entries", len(m.messages))
	}
}
