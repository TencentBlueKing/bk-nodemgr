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

// Package identifier provides identifier definition for runtime.
package identifier

import (
	"regexp"
	"strings"

	"github.com/google/uuid"
)

const (
	tagRequestID           = "rid"
	tagMessageID           = "mid"
	tagWorkflowID          = "wf"
	tagTriggerID           = "trig"
	tagOperationID         = "oper"
	tagOperationInstanceID = "oper-inst"
	tagActionInstanceID    = "act-inst"
	tagServiceID           = "svc"
	tagUploadID            = "up"
	tagExportID            = "ep"
	tagOpsOperateID        = "ops-oper"
)

var idSuffixPattern = regexp.MustCompile(`^[0-9a-f]{32}$`)

func generateID(tag string) string {
	return tag + ":" + strings.ReplaceAll(uuid.New().String(), "-", "")
}

func isValidID(id, tag string) bool {
	suffix, ok := strings.CutPrefix(id, tag+":")
	return ok && idSuffixPattern.MatchString(suffix)
}

// GenRequestID generates a request id.
func GenRequestID() string {
	return generateID(tagRequestID)
}

// IsValidRequestID reports whether id has the format produced by GenRequestID.
func IsValidRequestID(id string) bool {
	return isValidID(id, tagRequestID)
}

// GenMessageID generates a message id.
func GenMessageID() string {
	return generateID(tagMessageID)
}

// IsValidMessageID reports whether id has the format produced by GenMessageID.
func IsValidMessageID(id string) bool {
	return isValidID(id, tagMessageID)
}

// GenWorkflowID generates a workflow id.
func GenWorkflowID() string {
	return generateID(tagWorkflowID)
}

// IsValidWorkflowID reports whether id has the format produced by GenWorkflowID.
func IsValidWorkflowID(id string) bool {
	return isValidID(id, tagWorkflowID)
}

// GenTriggerID generates a trigger id.
func GenTriggerID() string {
	return generateID(tagTriggerID)
}

// IsValidTriggerID reports whether id has the format produced by GenTriggerID.
func IsValidTriggerID(id string) bool {
	return isValidID(id, tagTriggerID)
}

// GenOperationID generates a operation id.
func GenOperationID() string {
	return generateID(tagOperationID)
}

// IsValidOperationID reports whether id has the format produced by GenOperationID.
func IsValidOperationID(id string) bool {
	return isValidID(id, tagOperationID)
}

// GenOperationInstanceID generates a operation instance id.
func GenOperationInstanceID() string {
	return generateID(tagOperationInstanceID)
}

// IsValidOperationInstanceID reports whether id has the format produced by GenOperationInstanceID.
func IsValidOperationInstanceID(id string) bool {
	return isValidID(id, tagOperationInstanceID)
}

// GenActionInstanceID generates a action instance id.
func GenActionInstanceID() string {
	return generateID(tagActionInstanceID)
}

// IsValidActionInstanceID reports whether id has the format produced by GenActionInstanceID.
func IsValidActionInstanceID(id string) bool {
	return isValidID(id, tagActionInstanceID)
}

// GenServiceID generates a service id.
func GenServiceID() string {
	return generateID(tagServiceID)
}

// IsValidServiceID reports whether id has the format produced by GenServiceID.
func IsValidServiceID(id string) bool {
	return isValidID(id, tagServiceID)
}

// GenUploadID generates a upload id.
func GenUploadID() string {
	return generateID(tagUploadID)
}

// IsValidUploadID reports whether id has the format produced by GenUploadID.
func IsValidUploadID(id string) bool {
	return isValidID(id, tagUploadID)
}

// GenExportID generates a export id.
func GenExportID() string {
	return generateID(tagExportID)
}

// IsValidExportID reports whether id has the format produced by GenExportID.
func IsValidExportID(id string) bool {
	return isValidID(id, tagExportID)
}

// GenOpsOperateID generates an ops history operation id.
func GenOpsOperateID() string {
	return generateID(tagOpsOperateID)
}

// IsValidOpsOperateID reports whether id has the format produced by GenOpsOperateID.
func IsValidOpsOperateID(id string) bool {
	return isValidID(id, tagOpsOperateID)
}
