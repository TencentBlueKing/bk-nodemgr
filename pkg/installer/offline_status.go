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
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

const (
	// OfflineStatusMarkBeginPrefix is the prefix of the mark that opens the status payload in the
	// screen log of the offline wait-status script.
	OfflineStatusMarkBeginPrefix = "###BK_NODEMGR_STATUS_BEGIN:"

	// OfflineStatusMarkEndPrefix is the prefix of the mark that closes the status payload in the
	// screen log of the offline wait-status script.
	OfflineStatusMarkEndPrefix = "###BK_NODEMGR_STATUS_END:"

	// offlineStatusMarkTail terminates a mark so that a shorter instance id is never a prefix of
	// another instance id's mark.
	offlineStatusMarkTail = "###"
)

// OfflineStatus is the installer status payload reported through the screen log of the offline
// wait-status script.
type OfflineStatus struct {
	OperInstID string       `json:"oper_inst_id"`
	Status     ProcessState `json:"status"`
	Error      string       `json:"error"`
}

// NewOfflineStatusTimeout builds the status reported when the wait-status script produced no payload
// at all, for example the script was timed out or stopped by gse before it could print the marks.
// The caller must not treat such a wait as a script or parse failure, the installer outcome is
// simply unknown within the wait window, so it is reported as a timeout status.
func NewOfflineStatusTimeout(operInstID, reason string) *OfflineStatus {
	return &OfflineStatus{
		OperInstID: operInstID,
		Status:     ProcessStateTimeout,
		Error:      reason,
	}
}

// BuildOfflineStatusMarks builds the begin/end marks that wrap the status payload on the script
// side and locate it on the Go side. Marks are scoped by oper-inst-id, so a payload belonging to
// another instance is never accepted.
func BuildOfflineStatusMarks(operInstID string) (begin, end string) {
	begin = OfflineStatusMarkBeginPrefix + operInstID + offlineStatusMarkTail
	end = OfflineStatusMarkEndPrefix + operInstID + offlineStatusMarkTail

	return begin, end
}

// ExtractOfflineStatusContent extracts the status payload wrapped by the marks from the raw
// screen log, discarding any leading/trailing noise produced by the shell environment (login
// banner, motd, profile output, set -x traces, and so on).
func ExtractOfflineStatusContent(screenLog, operInstID string) (string, error) {
	beginMark, endMark := BuildOfflineStatusMarks(operInstID)

	beginIdx := strings.Index(screenLog, beginMark)
	if beginIdx == -1 {
		return "", fmt.Errorf("offline status begin mark is missing, begin-mark(%s), screen(%s)", beginMark, screenLog)
	}
	contentStart := beginIdx + len(beginMark)

	endIdx := strings.Index(screenLog[contentStart:], endMark)
	if endIdx == -1 {
		return "", fmt.Errorf("offline status end mark is missing, end-mark(%s), screen(%s)", endMark, screenLog)
	}

	content := strings.TrimSpace(screenLog[contentStart : contentStart+endIdx])
	if content == "" {
		return "", errors.New("offline status payload is empty")
	}

	return content, nil
}

// ParseOfflineStatus parses the status payload from the raw screen log of the offline wait-status
// script. The payload must be wrapped by the marks built from operInstID and must report the same
// oper-inst-id, otherwise an error is returned.
func ParseOfflineStatus(screenLog, operInstID string) (*OfflineStatus, error) {
	content, err := ExtractOfflineStatusContent(screenLog, operInstID)
	if err != nil {
		return nil, err
	}

	var status OfflineStatus
	if err := json.Unmarshal([]byte(content), &status); err != nil {
		return nil, fmt.Errorf("failed to unmarshal offline status: %w", err)
	}

	if status.OperInstID != operInstID {
		return nil, fmt.Errorf("offline status oper-inst-id mismatch, expect(%s), got(%s)", operInstID, status.OperInstID)
	}

	return &status, nil
}

// OfflineStatusScriptParams defines the params of the offline wait-status script.
type OfflineStatusScriptParams struct {
	// StatusFilePath is the absolute path of the status file written by the installer tool on the target host.
	//
	// The file must hold a single line of JSON carrying "oper_inst_id", "status" and "error" fields,
	// which is what the installer tool writes through json.Marshal. Both scripts read the file line by
	// line, so a pretty-printed or multi-line payload is never matched and the wait times out.
	StatusFilePath string

	// OperInstID is the operation instance id used for mark scoping and payload validation.
	OperInstID string

	// TimeoutSeconds is the total polling duration of the script.
	TimeoutSeconds int64
}

// Validate validates the offline wait-status script params.
func (params *OfflineStatusScriptParams) Validate() error {
	if params.StatusFilePath == "" {
		return errors.New("status file path is empty")
	}

	if params.OperInstID == "" {
		return errors.New("oper-inst-id is empty")
	}

	if params.TimeoutSeconds <= 0 {
		return fmt.Errorf("timeout seconds must be positive, got(%d)", params.TimeoutSeconds)
	}

	return nil
}

// ToUnixScript renders the offline wait-status script used to poll the status file written by the
// installer tool. The script prints the status content wrapped by the marks, so the caller can
// locate the payload in the screen log even when the shell environment pollutes stdout. Timeout is
// reported as a normal payload with exit code 0, so it stays distinguishable from a script failure.
//
// The script only uses POSIX sh builtins (printf, test, case, while, read) with no external command
// dependency, and runs the same on any CPU architecture.
func (params *OfflineStatusScriptParams) ToUnixScript() (string, error) {
	if err := params.Validate(); err != nil {
		return "", err
	}

	beginMark, endMark := BuildOfflineStatusMarks(params.OperInstID)

	// nolint: dupword
	return fmt.Sprintf(`#!/bin/sh
STATUS_FILE=%s
OPER_INST_ID=%s
TIMEOUT=%d
BEGIN_MARK=%s
END_MARK=%s

# The status file holds a single line of JSON, read it as a whole line so the payload is never
# split, and only emit the content wrapped by the begin/end marks, so any noise produced by the
# shell environment before this script runs (login banner, motd, profile output) is never confused
# with the payload.
i=0
while [ "$i" -lt "$TIMEOUT" ]; do
    if [ -f "$STATUS_FILE" ]; then
        STATUS_CONTENT=
        IFS= read -r STATUS_CONTENT 2>/dev/null < "$STATUS_FILE"
        if [ -n "$STATUS_CONTENT" ]; then
            case "$STATUS_CONTENT" in
                *'"oper_inst_id":"'"$OPER_INST_ID"'"'*)
                    case "$STATUS_CONTENT" in
                        *'"status":"success"'*|*'"status":"failed"'*|*'"status":"timeout"'*)
                            printf '%%s' "$BEGIN_MARK"
                            printf '%%s' "$STATUS_CONTENT"
                            printf '%%s' "$END_MARK"
                            exit 0
                            ;;
                    esac
                    ;;
            esac
        fi
    fi
    i=$((i + 1))
    sleep 1
done

# Timeout reached: report it as a normal payload so the caller can tell timeout apart from
# script execution failure. Exiting 0 keeps the payload readable on the Go side.
printf '%%s' "$BEGIN_MARK"
printf '{"oper_inst_id":"%%s","status":"timeout","error":"wait status file timeout after %%s seconds"}' "$OPER_INST_ID" "$TIMEOUT"
printf '%%s' "$END_MARK"
exit 0
`, unixShellSingleQuote(params.StatusFilePath), unixShellSingleQuote(params.OperInstID), params.TimeoutSeconds,
		unixShellSingleQuote(beginMark), unixShellSingleQuote(endMark)), nil
}

// ToWindowsScript renders the offline wait-status script for windows hosts. It mirrors
// ToUnixScript: the status file holds the same single line of JSON, the status content is wrapped
// by the same marks and a timeout is reported as a normal payload with exit code 0. The payload is
// written as raw UTF-8 bytes, so a non-ASCII installer error survives the console code page.
//
// The script only relies on PowerShell 2.0 features (Test-Path, Start-Sleep, IO.File, Contains)
// with no module or external command dependency, and runs the same on any CPU architecture.
func (params *OfflineStatusScriptParams) ToWindowsScript() (string, error) {
	if err := params.Validate(); err != nil {
		return "", err
	}

	beginMark, endMark := BuildOfflineStatusMarks(params.OperInstID)

	// nolint: dupword
	return fmt.Sprintf(`$StatusFile = %s
$OperInstID = %s
$Timeout = %d
$BeginMark = %s
$EndMark = %s
$IdPattern = '"oper_inst_id":"' + $OperInstID + '"'

function Write-RawText([string]$Text) {
    $Bytes = [Text.Encoding]::UTF8.GetBytes($Text)
    $Stream = [Console]::OpenStandardOutput()
    $Stream.Write($Bytes, 0, $Bytes.Length)
    $Stream.Flush()
}

# Poll the status file written by the installer tool. Only the status content wrapped by the
# begin/end marks is emitted, so any noise produced by the console environment before this script
# runs is never confused with the payload.
$Elapsed = 0
while ($Elapsed -lt $Timeout) {
    if (Test-Path -LiteralPath $StatusFile -PathType Leaf) {
        $StatusContent = ''
        try {
            $StatusContent = [IO.File]::ReadAllText($StatusFile, [Text.Encoding]::UTF8).Trim()
        } catch {
            # The installer tool may still be writing the file, retry on the next round.
            $StatusContent = ''
        }

        if ($StatusContent.Length -gt 0 -and $StatusContent.Contains($IdPattern)) {
            $IsTerminal = $StatusContent.Contains('"status":"success"') -or
                $StatusContent.Contains('"status":"failed"') -or
                $StatusContent.Contains('"status":"timeout"')
            if ($IsTerminal) {
                Write-RawText ($BeginMark + $StatusContent + $EndMark)
                exit 0
            }
        }
    }

    $Elapsed = $Elapsed + 1
    Start-Sleep -Seconds 1
}

# Timeout reached: report it as a normal payload so the caller can tell timeout apart from
# script execution failure. Exiting 0 keeps the payload readable on the Go side.
$TimeoutPayload = '{"oper_inst_id":"' + $OperInstID + '","status":"timeout","error":"wait status file timeout after ' + $Timeout + ' seconds"}'
Write-RawText ($BeginMark + $TimeoutPayload + $EndMark)
exit 0
`, powerShellSingleQuote(params.StatusFilePath), powerShellSingleQuote(params.OperInstID),
		params.TimeoutSeconds, powerShellSingleQuote(beginMark), powerShellSingleQuote(endMark)), nil
}
