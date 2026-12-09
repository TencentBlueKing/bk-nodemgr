/*
 * TencentBlueKing is pleased to support the open source community by making
 * 蓝鲸智云 - 节点管理 (BlueKing - Node Management) available.
 * Copyright (C) Tencent. All rights reserved.
 * Licensed under the MIT License (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at http://opensource.org/licenses/MIT
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on
 * an "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND,
 * either express or implied. See the License for the
 * specific language governing permissions and limitations under the License.

 * We undertake not to change the open source license (MIT license) applicable

 * to the current version of the project delivered to anyone in the future.
 */

// Package messagetracker provides the message storage implementation for relay operations.
package messagetracker

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/identifier"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/logger"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/cache"
)

const (
	filePrefix           = "bkmgr_relay_"
	fileSuffix           = ".msg"
	fileRecoveryinterval = 4 * time.Hour
	storageDirMode       = 0750
	processedMarkerMode  = 0600

	// fileRetention is how long a processed marker file is kept before the periodic
	// sweep drops both the file and the in-memory entry backing it. The sweep only runs
	// every fileRecoveryinterval, so the actual retention is fileRetention plus up to one
	// more interval; keep fileRecoveryinterval well below fileRetention when tuning either.
	fileRetention = 24 * time.Hour

	// ackedTTL bounds how long a client push ack is remembered, expressing the same
	// window the sweep used to apply by hand.
	ackedTTL = 24 * time.Hour
	// ackedCleanupInterval is how often expired acked entries are purged. Acked IDs are
	// only polled for a few seconds each, so without a janitor they would accumulate for
	// the whole process lifetime instead of the ackedTTL window.
	ackedCleanupInterval = 1 * time.Hour

	// processedMarkerTTL keeps processed markers until their marker files are swept: an
	// entry expiring while its file survives would let a replayed message dispatch twice.
	processedMarkerTTL = 0
)

// FileTracker manages file storage for messages and implements MessageStore interface.
type FileTracker struct {
	storagePath string

	// processed holds server-pushed message IDs that own a marker file, so a message
	// replayed by the agent is dispatched once.
	processed cache.ICache
	// acked holds client-pushed message IDs the server has acknowledged.
	acked cache.ICache
}

// NewFileTracker creates a new FileTracker with the specified storage path.
// nolint: mnd
func NewFileTracker(ctx context.Context, storagePath string) (IMessageTracker, error) {
	_, err := os.Stat(storagePath)
	if err == nil {
		return initializeFileTracker(ctx, storagePath)
	}

	if !os.IsNotExist(err) {
		return nil, err
	}

	if mkdirErr := os.MkdirAll(storagePath, storageDirMode); mkdirErr != nil {
		return nil, mkdirErr
	}

	return initializeFileTracker(ctx, storagePath)
}

func initializeFileTracker(ctx context.Context, storagePath string) (*FileTracker, error) {
	fm := &FileTracker{
		storagePath: storagePath,
		processed:   cache.NewMemoryCache(processedMarkerTTL),
		acked:       cache.NewMemoryCacheWithConfig(ackedTTL, ackedCleanupInterval),
	}
	if err := fm.loadExistingFiles(ctx); err != nil {
		return nil, fmt.Errorf("failed to load existing message tracker marker: %w", err)
	}

	go func() {
		ticker := time.NewTicker(fileRecoveryinterval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := fm.cleanupExpired(ctx); err != nil {
					logger.G.Sys().WithErr(err).Warn("failed to process cleanup expired")
				}
			}
		}
	}()

	return fm, nil
}

// loadExistingFiles loads existing marker files into the processed set so messages
// delivered before a restart stay deduplicated.
func (fm *FileTracker) loadExistingFiles(ctx context.Context) error {
	files, err := filepath.Glob(filepath.Join(fm.storagePath, filePrefix+"*"+fileSuffix))
	if err != nil {
		return fmt.Errorf("failed to list existing message tracker marker: %w", err)
	}

	for _, file := range files {
		filename := filepath.Base(file)
		idStart := strings.LastIndex(filename, "_") + 1
		messageID := strings.TrimSuffix(filename[idStart:], fileSuffix)

		// The cache only rejects a nil context, which the constructor never passes.
		if err = fm.processed.Set(ctx, messageID, []byte(markedSigal)); err != nil {
			return fmt.Errorf("failed to load existing message tracker marker, message-id(%s): %w", messageID, err)
		}
	}

	return nil
}

// IsAcked checks if a message ID has been acknowledged.
func (fm *FileTracker) IsAcked(ctx context.Context, mid string) (bool, error) {
	return fm.acked.Exists(ctx, mid)
}

// MarkAcked marks a message ID as acked.
func (fm *FileTracker) MarkAcked(ctx context.Context, mid string) error {
	return fm.acked.Set(ctx, mid, []byte(markedSigal))
}

// TryMarkProcessed tries to mark a message ID as processed.
func (fm *FileTracker) TryMarkProcessed(ctx context.Context, mid string) (bool, error) {
	if !identifier.IsValidMessageID(mid) {
		return false, fmt.Errorf("invalid message id %q", mid)
	}

	// Reserve the ID before writing anything: the check and the claim happen atomically,
	// so a duplicate delivered meanwhile returns early instead of writing a second marker,
	// and no lock is held while the disk write runs.
	reserved, err := fm.processed.SetNX(ctx, mid, []byte(markedSigal))
	if err != nil {
		return false, fmt.Errorf("failed to reserve message tracker marker. message-id(%s): %w", mid, err)
	}

	if !reserved {
		return false, nil
	}

	filePath := filepath.Join(fm.storagePath, fm.generateFilename(mid))

	if err := os.MkdirAll(fm.storagePath, storageDirMode); err != nil {
		fm.releaseProcessedMarker(ctx, mid)

		return false, fmt.Errorf(
			"failed to ensure message tracker storage dir for try mark processed, path(%s): %w", fm.storagePath, err)
	}

	if err := os.WriteFile(filePath, []byte(mid+"\n"), processedMarkerMode); err != nil {
		fm.releaseProcessedMarker(ctx, mid)

		return false, fmt.Errorf("failed to write message tracker marker, path(%s): %w", filePath, err)
	}

	return true, nil
}

// releaseProcessedMarker gives the reservation back when the marker file could not be
// written, so a later delivery of the same message is processed rather than dropped.
func (fm *FileTracker) releaseProcessedMarker(ctx context.Context, mid string) {
	// A failing delete only means the reservation outlives this attempt; the caller
	// already reports the write error that caused it.
	_, _ = fm.processed.Delete(ctx, mid)
}

// cleanupExpired deletes files older than the retention window and drops the matching
// processed entries. Acked entries expire through their own TTL instead, because they
// track a different message flow with a disjoint message-ID namespace.
func (fm *FileTracker) cleanupExpired(ctx context.Context) error {
	cutoff := time.Now().Add(-fileRetention)
	files, err := filepath.Glob(filepath.Join(fm.storagePath, filePrefix+"*"+fileSuffix))
	if err != nil {
		return err
	}

	loc, _ := time.LoadLocation("Local")

	for _, file := range files {
		filename := filepath.Base(file)
		parts := strings.Split(filename, "_")
		if len(parts) < 4 { //nolint: mnd
			continue
		}

		fileTime, parseErr := time.ParseInLocation("20060102-1504", parts[2], loc)
		if parseErr != nil {
			continue
		}

		if !fileTime.Before(cutoff) {
			continue
		}

		messageID := strings.TrimSuffix(parts[3], fileSuffix)

		// Drop the file and its marker outside any shared critical section, so a long
		// sweep cannot stall message deduplication.
		_ = os.Remove(file)
		_, _ = fm.processed.Delete(ctx, messageID)
	}

	return nil
}

// generateFilename generates a filename for the message based on the current timestamp and message ID.
func (fm *FileTracker) generateFilename(messageID string) string {
	timestamp := time.Now().Format("20060102-1504")
	return filePrefix + fmt.Sprintf("%s_%s", timestamp, messageID) + fileSuffix
}
