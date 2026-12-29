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
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/cache"
)

type topoTestClient struct{ calls int }

func (c *topoTestClient) Do(_ *http.Request) (*http.Response, error) {
	c.calls++
	body := fmt.Sprintf(`{"result":true,"data":{"biz":{"id":1,"nm":"biz-%d"}}}`, c.calls)

	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}, nil
}

type topoTestCache struct {
	*cache.MemoryCache
	reads  int
	writes []time.Duration
}

func (c *topoTestCache) Get(ctx context.Context, key string) ([]byte, error) {
	c.reads++

	return c.MemoryCache.Get(ctx, key)
}

func (c *topoTestCache) SetWithExpiration(ctx context.Context, key string, data []byte, ttl time.Duration) error {
	c.writes = append(c.writes, ttl)

	return c.MemoryCache.SetWithExpiration(ctx, key, data, ttl)
}

func TestBizBriefTopoCacheTTL(t *testing.T) {
	client := &topoTestClient{}
	h := newTestCMDBHandler(t, client)
	c := &topoTestCache{MemoryCache: cache.NewMemoryCache(time.Hour)}
	WithCache(c)(h)
	query := func(tenant, want string) {
		t.Helper()
		ctx := contextx.New(t.Context(), contextx.WithTenantID(tenant))
		nodes, err := h.GetBizBriefCacheTopo(ctx, 1)
		require.NoError(t, err)
		require.Len(t, nodes, 1)
		require.Equal(t, want, nodes[0].InstName)
	}
	query("a", "biz-1")
	ttl := time.Minute
	WithTopoCacheTTL(func(contextx.IContext) (time.Duration, error) { return ttl, nil })(h)
	query("a", "biz-1")
	query("b", "biz-2")
	require.Equal(t, []time.Duration{300 * time.Second, time.Minute}, c.writes)

	reads := c.reads
	ttl = 0
	query("a", "biz-3")
	query("a", "biz-4")
	require.Equal(t, reads, c.reads)
	require.Len(t, c.writes, 2)
	ttl = time.Minute
	query("a", "biz-1")
}

func TestBizBriefTopoCacheTTLCanceled(t *testing.T) {
	client := &topoTestClient{}
	h := newTestCMDBHandler(t, client)
	c := &topoTestCache{MemoryCache: cache.NewMemoryCache(time.Hour)}
	WithCache(c)(h)
	waiting := make(chan struct{})
	WithTopoCacheTTL(func(ctx contextx.IContext) (time.Duration, error) {
		close(waiting)
		<-ctx.Done()

		return 0, ctx.Err()
	})(h)
	ctx, cancel := contextx.WithCancel(contextx.New(t.Context(), contextx.WithTenantID("b")))
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := h.GetBizBriefCacheTopo(ctx, 1)
		done <- err
	}()
	<-waiting
	cancel()
	require.ErrorIs(t, <-done, context.Canceled)
	require.Zero(t, c.reads)
	require.Empty(t, c.writes)
	require.Zero(t, client.calls)
}
