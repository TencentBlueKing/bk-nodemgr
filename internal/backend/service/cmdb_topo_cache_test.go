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

package service

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/globalsettings"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/logger"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/cache"
)

// The settings registry is process-wide. Keep each test's lookup in its own context.
type topoSettingStore struct{ globalsettings.IStorage }
type topoSettingKey struct{}

func (topoSettingStore) ExistGlobalSettings(contextx.IContext, string) (bool, error) {
	return true, nil
}

func (topoSettingStore) GetGlobalSetting(ctx contextx.IContext, name string) (string, error) {
	read, ok := ctx.Value(topoSettingKey{}).(func(context.Context) string)
	if !ok || name != globalsettings.CMDBTopoCacheTTLSeconds {
		return "", errors.New("setting not found")
	}

	return read(ctx), nil
}

func topoSettingContext(t *testing.T, read func(context.Context) string) contextx.IContext {
	t.Helper()
	require.NoError(t, globalsettings.Register(contextx.Background(), topoSettingStore{}))

	return contextx.New(context.WithValue(t.Context(), topoSettingKey{}, read), contextx.WithTenantID("a"))
}

type topoWarningLog struct {
	logger.ILogger
	logger.ILoggerOption
	warnings int
}

func (l *topoWarningLog) Sys() logger.ILoggerOption                { return l }
func (l *topoWarningLog) With(...interface{}) logger.ILoggerOption { return l }
func (l *topoWarningLog) Warn(string, ...interface{})              { l.warnings++ }

func TestCMDBTopoCacheTTLFallback(t *testing.T) {
	previous := logger.G
	log := &topoWarningLog{ILogger: previous}
	logger.G = log
	t.Cleanup(func() { logger.G = previous })

	for _, value := range []string{"", "invalid", "-1", "9223372037"} {
		ctx := topoSettingContext(t, func(context.Context) string { return value })
		if value == "" {
			ctx = contextx.Background()
		}
		before := log.warnings
		data, err := loadCMDBTopoCacheTTL(ctx)
		require.NoError(t, err)
		require.Equal(t, "300", string(data), value)
		require.Equal(t, before+1, log.warnings, value)
	}
}

func TestCMDBTopoCacheTTLRefresh(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		value := globalsettings.CMDBTopoCacheTTLSecondsDefault
		ctx := topoSettingContext(t, func(context.Context) string { return value })
		ttlCache := cache.NewMemoryCache(cmdbTopoTTLRefreshInterval)
		check := func(want string) {
			t.Helper()
			got, err := ttlCache.GetOrLoad(ctx, globalsettings.CMDBTopoCacheTTLSeconds, loadCMDBTopoCacheTTL)
			require.NoError(t, err)
			require.Equal(t, want, string(got))
		}
		check("300")
		value = "60"
		check("300")
		time.Sleep(5*time.Second + time.Nanosecond)
		check("60")
		value = "0"
		time.Sleep(5*time.Second + time.Nanosecond)
		check("0")
	})
}

func TestCMDBTopoCacheTTLCancellation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		release := make(chan struct{})
		started := make(chan struct{}, 1)
		ctx := topoSettingContext(t, func(ctx context.Context) string {
			started <- struct{}{}
			select {
			case <-release:
				return "60"
			case <-ctx.Done():
				return "0"
			}
		})
		ttlCache := cache.NewMemoryCache(cmdbTopoTTLRefreshInterval)
		type result struct {
			ttl string
			err error
		}
		request := func(ctx contextx.IContext) <-chan result {
			done := make(chan result, 1)
			go func() {
				data, err := ttlCache.GetOrLoad(ctx, globalsettings.CMDBTopoCacheTTLSeconds, loadCMDBTopoCacheTTL)
				done <- result{string(data), err}
			}()

			return done
		}
		firstCtx, cancelFirst := contextx.WithCancel(ctx)
		defer cancelFirst()
		first := request(firstCtx)
		<-started
		other := contextx.From(ctx, contextx.WithTenantID("b"))
		waitCtx, cancelWait := contextx.WithCancel(other)
		defer cancelWait()
		waiter := request(waitCtx)
		survivor := request(other)
		synctest.Wait()
		cancelWait()
		synctest.Wait()
		require.Len(t, waiter, 1)
		require.ErrorIs(t, (<-waiter).err, context.Canceled)
		cancelFirst()
		synctest.Wait()
		require.Len(t, first, 1)
		require.ErrorIs(t, (<-first).err, context.Canceled)
		require.Empty(t, survivor)
		close(release)
		got := <-survivor
		require.NoError(t, got.err)
		require.Equal(t, "60", got.ttl)
		require.Empty(t, started)
	})
}
