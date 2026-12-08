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

package jinja2x

import (
	"crypto/subtle"
	"errors"
	"fmt"
	"regexp"

	restheader "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/header"
	restserver "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/server"
)

const (
	headerAuthorization = "Authorization"
	callerName          = "jinja2x"
)

// nolint: gochecknoglobals
var tenantIDRegexp = regexp.MustCompile(restserver.TenantIDRegexp)

var _ restserver.IAuthIdentity = &TokenAuthIdentity{}

// TokenAuthIdentity authenticates embedded jinja2 renderer callbacks.
type TokenAuthIdentity struct {
	token []byte
}

// NewTokenAuthIdentity creates a TokenAuthIdentity.
func NewTokenAuthIdentity(token string) *TokenAuthIdentity {
	return &TokenAuthIdentity{token: []byte(token)}
}

// Verify checks the shared token and tenant header.
func (identity *TokenAuthIdentity) Verify(r restserver.IRequest) error {
	if len(identity.token) == 0 {
		return errors.New("jinja2x token is not configured")
	}

	authorization := []byte(r.GetRequest().Header.Get(headerAuthorization))
	if subtle.ConstantTimeCompare(authorization, identity.token) != 1 {
		return errors.New("invalid jinja2x token")
	}

	tenantID := restheader.BKTenantIDGetter(r.GetRequest())
	if !tenantIDRegexp.MatchString(tenantID) {
		return fmt.Errorf("invalid tenant id(%s)", tenantID)
	}

	r.Data().SetTenantID(tenantID)
	r.Data().SetLoginName(callerName)
	r.Data().SetBKUsername(callerName)

	return nil
}
