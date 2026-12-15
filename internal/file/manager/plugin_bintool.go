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

package manager

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	fileiface "github.com/TencentBlueKing/bk-nodemgr/pkg/filex/iface"
	platfmt "github.com/TencentBlueKing/bk-nodemgr/pkg/format/platform"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/logger"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/criteria"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/gopool"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/tenant"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

// IPluginBinTool defines the interface for bin tool.
type IPluginBinTool interface {
	IReleasePluginBinTool

	// UploadOriginPluginBinTool upload origin plugin bintool package.
	UploadOriginPluginBinTool(nCtx contextx.IContext, binToolFile io.ReadCloser) (
		*types.OriginPluginBinToolPkgDetail, error)

	// PublishReleasePluginBinTool generate release plugin bintool package by upload-id and is-shared.
	PublishReleasePluginBinTool(nCtx contextx.IContext, uploadID string, isShared bool) error

	// EnsurePluginBinToolToLocal ensure plugin bintool to local.
	EnsurePluginBinToolToLocal(nCtx contextx.IContext, gen types.Generation, name string) (fileiface.File, string, error)
}

const (
	originPluginBinToolFileName    = "plugin_bintool-all.tgz"
	releasePluginBinToolV2FileName = "plugin_bintool_v2.tgz"
	releasePluginBinToolV3FileName = "plugin_bintool_v3.tgz"
)

// UploadOriginPluginBinTool upload generation2 origin plugin bintool package.
// nolint:funlen
// NOCC: golint/fnsize(func design is not suitable for splitting),golint/funcret(need reassign before return).
func (m *Manager) UploadOriginPluginBinTool(nCtx contextx.IContext, binToolFile io.ReadCloser) (_ *types.OriginPluginBinToolPkgDetail, retErr error) {
	// validation.
	if binToolFile == nil {
		logger.G.Biz(nCtx).Error("failed to upload origin plugin bintool package. bin tool file is nil")
		return nil, errors.New("bin tool file is nil")
	}

	// store file to temp.
	tempFileName, err := m.saveTempFile(nCtx, binToolFile)
	if err != nil {
		logger.G.Biz(nCtx).WithErr(err).Error("failed to upload origin plugin bintool package. failed to save temp file")
		return nil, err
	}

	checkingFile, err := m.getTempFile(nCtx, tempFileName)
	if err != nil {
		logger.G.Biz(nCtx).WithErr(err).Error("failed to upload origin plugin bintool package. failed to get temp file")
		return nil, err
	}
	defer func() {
		if errClose := checkingFile.Close(); errClose != nil {
			retErr = errors.Join(retErr, errClose)
		}
	}()

	detail, err := checkOriginPluginBinToolPkg(checkingFile)
	if err != nil {
		logger.G.Biz(nCtx).WithErr(err).Error("failed to upload origin plugin bintool package. failed to check origin plugin bintool package")
		return nil, err
	}

	uploadingFile, err := m.getTempFile(nCtx, tempFileName)
	if err != nil {
		logger.G.Biz(nCtx).WithErr(err).Error("failed to upload origin plugin bintool package. failed to get temp file")
		return nil, err
	}
	defer func() {
		if errClose := uploadingFile.Close(); errClose != nil {
			retErr = errors.Join(retErr, errClose)
		}
	}()

	pkgName := m.wrapOriginPackageName(originPluginBinToolFileName)

	// upload to upstream.
	if err := m.upstreamOriginPluginBinTool.Store(nCtx, fileiface.FileInfo{Name: pkgName}, uploadingFile, true); err != nil {
		logger.G.Biz(nCtx).WithErr(err).Error("failed to upload origin plugin bintool package, failed to upload to upstream")
		return nil, err
	}

	// get file.
	file, err := m.upstreamOriginPluginBinTool.GetFile(nCtx, pkgName)
	if err != nil {
		logger.G.Biz(nCtx).WithErr(err).Error("failed to upload origin plugin bintool package. failed to get file from upstream")
		return nil, err
	}

	// get info.
	detail.FileInfo = file.Info()

	// check if release existed.
	v2Exist, err := m.storageRelease.ExistReleasePluginBinTool(nCtx, types.Generation2, types.ReleaseNamePluginBinToolV2)
	if err != nil {
		logger.G.Biz(nCtx).WithErr(err).Error("failed to upload origin plugin bintool package. failed to check if release plugin bintool v2 existed")
		return nil, err
	}
	v3Exist, err := m.storageRelease.ExistReleasePluginBinTool(nCtx, types.Generation2, types.ReleaseNamePluginBinToolV3)
	if err != nil {
		logger.G.Biz(nCtx).WithErr(err).Error("failed to upload origin plugin bintool package. failed to check if release plugin bintool v3 existed")
		return nil, err
	}
	detail.Existed = v2Exist || v3Exist

	uploadID, err := m.storageUpload.CreatePluginBinToolUpload(nCtx, &types.Upload{
		Category:  types.UploadCategoryOriginPluginBinTool,
		SavedName: pkgName,
	})
	if err != nil {
		logger.G.Biz(nCtx).WithErr(err).Error("failed to upload origin plugin bintool package, failed to create upload")
		return nil, err
	}
	detail.UploadID = uploadID

	// upload file.
	m.recordUploadEvent(nCtx, types.ReleaseTypePluginBinTool, pkgName, types.ReleaseVersionPluginBinTool,
		[]platfmt.Platform{platfmt.UnknownPlatform()})

	logger.G.Biz(nCtx).With("filename", pkgName).Info("uploaded origin plugin bintool package to upstream")

	return detail, nil
}

const (
	pluginBinToolDirNameRoot             = "plugin_bintool"
	pluginBinToolDirNameGenerationV2     = "v2"
	pluginBinToolDirNameGenerationV3     = "v3"
	pluginBinToolDirNamePlatLinuxAmd64   = "linux_amd64"
	pluginBinToolDirNamePlatLinuxArm64   = "linux_arm64"
	pluginBinToolDirNamePlatDarwinAmd64  = "darwin_amd64"
	pluginBinToolDirNamePlatWindowsAmd64 = "windows_amd64"
	pluginBinToolDirNamePlatAixPpc       = "aix_ppc"
	pluginBinToolDirNamePlatAixPpc64     = "aix_ppc64"
	pluginBinToolPlatformPathDepth       = 3
	pluginBinToolFilePathDepth           = 4
)

func checkOriginPluginBinToolPkg(file io.ReadCloser) (*types.OriginPluginBinToolPkgDetail, error) {
	platformsV2 := make(map[string]platfmt.Platform)
	platformsV3 := make(map[string]platfmt.Platform)
	tools := make(map[string]map[string]bool)
	if err := checkTgz(file, []tgzReadRule{{
		filePathRegex: []string{buildFullMatchRegex(pluginBinToolDirNameRoot), ".*"},
		callback: func(path []string, reader io.Reader) error {
			return checkPluginBinToolEntry(path, reader, tools, platformsV2, platformsV3)
		},
	}}); err != nil {
		return nil, fmt.Errorf("invalid origin plugin bintool package: %w", err)
	}
	if len(tools) == 0 {
		return nil, errors.New("invalid origin plugin bintool package: no platform tools")
	}
	for unit, files := range tools {
		for name, present := range files {
			if !present {
				return nil, fmt.Errorf("missing plugin bintool file %s/%s", unit, name)
			}
		}
	}

	detail := new(types.OriginPluginBinToolPkgDetail)
	detail.V2.Platforms = make([]platfmt.Platform, 0)
	detail.V3.Platforms = make([]platfmt.Platform, 0)
	for _, plat := range platformsV2 {
		detail.V2.Platforms = append(detail.V2.Platforms, plat)
	}

	for _, plat := range platformsV3 {
		detail.V3.Platforms = append(detail.V3.Platforms, plat)
	}

	return detail, nil
}

func checkPluginBinToolEntry(path []string, reader io.Reader, tools map[string]map[string]bool,
	platformsV2, platformsV3 map[string]platfmt.Platform) error {

	var platforms map[string]platfmt.Platform
	switch path[1] {
	case pluginBinToolDirNameGenerationV2:
		platforms = platformsV2
	case pluginBinToolDirNameGenerationV3:
		platforms = platformsV3
	default:
		// Ignore ancillary entries, but reject unknown vN generations and platform units.
		if (len(path[1]) > 1 && path[1][0] == 'v' && strings.Trim(path[1][1:], "0123456789") == "") ||
			(len(path) >= pluginBinToolPlatformPathDepth && strings.Contains(path[2], "_") && !strings.Contains(path[2], ".")) {

			return fmt.Errorf("unknown plugin bintool generation %q", path[1])
		}

		return nil
	}
	if len(path) < pluginBinToolPlatformPathDepth {
		return nil
	}

	plat := convPluginBinToolDirNameToPlat(path[2])
	if plat.OS == criteria.OSUnknown {
		if !strings.Contains(path[2], "_") || strings.Contains(path[2], ".") {
			return nil
		}

		return fmt.Errorf("unknown plugin bintool platform directory %q", path[2])
	}
	unit := strings.Join(path[:pluginBinToolPlatformPathDepth], "/")
	if _, ok := tools[unit]; !ok {
		tools[unit] = pluginBinToolRequiredFiles(plat)
		platforms[plat.String()] = plat
	}
	if len(path) != pluginBinToolFilePathDepth {
		return nil
	}
	if _, ok := tools[unit][path[3]]; !ok {
		return nil
	}
	size, err := io.Copy(io.Discard, reader)
	if err != nil {
		return fmt.Errorf("failed to read plugin bintool file %s/%s: %w", unit, path[3], err)
	}
	if size == 0 {
		return fmt.Errorf("empty plugin bintool file %s/%s", unit, path[3])
	}
	tools[unit][path[3]] = true

	return nil
}

func pluginBinToolRequiredFiles(plat platfmt.Platform) map[string]bool {
	var suffix string
	switch plat.OS {
	case criteria.OSWindows:
		suffix = ".bat"
	case criteria.OSDarwin:
		suffix = ".zsh"
	case criteria.OSAix:
		suffix = ".ksh"
	default:
		suffix = ".sh"
	}
	files := map[string]bool{
		"start" + suffix:   false,
		"stop" + suffix:    false,
		"restart" + suffix: false,
	}
	if plat.OS != criteria.OSWindows {
		files["reload"+suffix] = false
	}

	return files
}

// PublishReleasePluginBinTool generates release plugin bintool by upload-id and is-shared.
// nolint: funlen
func (m *Manager) PublishReleasePluginBinTool(nCtx contextx.IContext, uploadID string, isShared bool) error {
	up, err := m.storageUpload.GetPluginBinToolUpload(nCtx, uploadID)
	if err != nil {
		logger.G.Biz(nCtx).WithErr(err).With("upload-id", uploadID).Error("failed to publish release plugin bintool, failed to get upload")
		return err
	}

	if up.Category != types.UploadCategoryOriginPluginBinTool {
		logger.G.Biz(nCtx).WithErr(err).With("category", up.Category).Error("failed to publish release plugin bintool, invalid category")
		return errors.New("invalid category")
	}

	// get origin file.
	file, err := m.upstreamOriginPluginBinTool.GetFile(nCtx, up.SavedName)
	if err != nil {
		logger.G.Biz(nCtx).WithErr(err).With("filename", up.SavedName).Error("failed to publish release plugin bintool, failed to get file")
		return err
	}

	checkingContent, err := file.Content(nCtx)
	if err != nil {
		return fmt.Errorf("failed to get origin plugin bintool content for validation: %w", err)
	}
	detail, checkErr := checkOriginPluginBinToolPkg(checkingContent)
	if err := errors.Join(checkErr, checkingContent.Close()); err != nil {
		return fmt.Errorf("failed to validate origin plugin bintool package before publishing: %w", err)
	}

	gp := gopool.NewPool()
	if len(detail.V2.Platforms) > 0 {
		gp.Go(func() error {
			return m.handlerPluginBinToolV2Pkg(nCtx, file, isShared)
		})
	}
	if len(detail.V3.Platforms) > 0 {
		gp.Go(func() error {
			return m.handlerPluginBinToolV3Pkg(nCtx, file, isShared)
		})
	}

	if err = gp.Wait(); err != nil {
		logger.G.Biz(nCtx).WithErr(err).Error("failed to publish release plugin bintool, failed to generate release package")
		return err
	}

	return nil
}

func (m *Manager) handlerPluginBinToolV2Pkg(nCtx contextx.IContext, sourceFile fileiface.File, isShared bool) (retErr error) {
	// get origin content.
	content, err := sourceFile.Content(nCtx)
	if err != nil {
		logger.G.Biz(nCtx).WithErr(err).With("filename", sourceFile.Info().Name).Error("failed to publish release plugin bintool, failed to get content")
		return err
	}
	defer func() {
		if errClose := content.Close(); errClose != nil {
			retErr = errors.Join(retErr, errClose)
		}
	}()

	// generate release file.
	generatedFile, err := m.generatePluginBinToolV2Pkg(nCtx, content)
	if err != nil {
		logger.G.Biz(nCtx).WithErr(err).Error("failed to publish release plugin bintool v2, failed to generate plugin bintool v2 pkg")
		return err
	}
	defer func() {
		if errClose := generatedFile.Close(); errClose != nil {
			retErr = errors.Join(retErr, errClose)
		}
	}()

	// upload to upstream.
	if err = m.upstreamReleasePluginBinTool.Store(
		nCtx, fileiface.FileInfo{Name: releasePluginBinToolV2FileName}, generatedFile, true); err != nil {
		logger.G.Biz(nCtx).WithErr(err).Error("failed to publish release plugin bintool v2, failed to upload to upstream")
		return err
	}

	// get release file.
	releaseFile, err := m.upstreamReleasePluginBinTool.GetFile(nCtx, releasePluginBinToolV2FileName)
	if err != nil {
		logger.G.Biz(nCtx).WithErr(err).Error("failed to publish release plugin bintool v2, failed to get release file")
		return err
	}

	// get release info.
	releaseInfo := releaseFile.Info()

	pluginBinToolInfo := &types.ReleasePluginBinTool{
		Release: types.Release{
			Name:         types.ReleaseNamePluginBinToolV2,
			Generation:   types.Generation2,
			Type:         types.ReleaseTypePluginBinTool,
			Version:      types.ReleaseVersionPluginBinTool,
			Platform:     platfmt.UnknownPlatform(),
			Labels:       nil,
			FileName:     releaseInfo.Name,
			MD5:          releaseInfo.MD5,
			Enabled:      true,
			AsDefault:    true,
			IsShared:     isShared && nCtx.TenantID() == tenant.SystemTenantID,
			IsSynced:     false,
			UpdatedAt:    time.Now(),
			Operator:     nCtx.BKUsername(),
			AdditionInfo: nil,
		},
	}
	// upsert release plugin bintool v2.
	if err = m.storageRelease.UpsertReleasePluginBinTool(nCtx, *pluginBinToolInfo); err != nil {
		logger.G.Biz(nCtx).WithErr(err).Error("failed to publish release plugin bintool v2, failed to upsert release plugin bintool v2")
		return err
	}

	// record publish event
	m.recordPublishEvent(nCtx, &pluginBinToolInfo.Release)

	logger.G.Biz(nCtx).With("filename", releaseInfo.Name, "md5", releaseInfo.MD5).Info("generated and published release plugin bintool v2")

	return nil
}

func (m *Manager) handlerPluginBinToolV3Pkg(nCtx contextx.IContext, sourceFile fileiface.File, isShared bool) (retErr error) {
	// get origin content.
	content, err := sourceFile.Content(nCtx)
	if err != nil {
		logger.G.Biz(nCtx).WithErr(err).With("filename", sourceFile.Info().Name).Error("failed to publish release plugin bintool, failed to get content")
		return err
	}
	defer func() {
		if errClose := content.Close(); errClose != nil {
			retErr = errors.Join(retErr, errClose)
		}
	}()

	// generate release file.
	generatedFile, err := m.generatePluginBinToolV3Pkg(nCtx, content)
	if err != nil {
		logger.G.Biz(nCtx).WithErr(err).Error("failed to publish release plugin bintool v3, failed to generate plugin bintool v3 pkg")
		return err
	}
	defer func() {
		if errClose := generatedFile.Close(); errClose != nil {
			retErr = errors.Join(retErr, errClose)
		}
	}()

	// upload to upstream.
	if err = m.upstreamReleasePluginBinTool.Store(
		nCtx, fileiface.FileInfo{Name: releasePluginBinToolV3FileName}, generatedFile, true); err != nil {
		logger.G.Biz(nCtx).WithErr(err).Error("failed to publish release plugin bintool v3, failed to upload to upstream")
		return err
	}

	// get release file.
	releaseFile, err := m.upstreamReleasePluginBinTool.GetFile(nCtx, releasePluginBinToolV3FileName)
	if err != nil {
		logger.G.Biz(nCtx).WithErr(err).Error("failed to publish release plugin bintool v3, failed to get release file")
		return err
	}

	// get release info.
	releaseInfo := releaseFile.Info()

	pluginBinToolInfo := &types.ReleasePluginBinTool{
		Release: types.Release{
			Name:         types.ReleaseNamePluginBinToolV3,
			Generation:   types.Generation2,
			Type:         types.ReleaseTypePluginBinTool,
			Version:      types.ReleaseVersionPluginBinTool,
			Platform:     platfmt.UnknownPlatform(),
			Labels:       nil,
			FileName:     releaseInfo.Name,
			MD5:          releaseInfo.MD5,
			Enabled:      true,
			AsDefault:    true,
			IsShared:     isShared && nCtx.TenantID() == tenant.SystemTenantID,
			IsSynced:     false,
			UpdatedAt:    time.Now(),
			Operator:     nCtx.BKUsername(),
			AdditionInfo: nil,
		},
	}
	// upsert release plugin bintool v3.
	if err = m.storageRelease.UpsertReleasePluginBinTool(nCtx, *pluginBinToolInfo); err != nil {
		logger.G.Biz(nCtx).WithErr(err).Error("failed to publish release plugin bintool v3, failed to upsert release plugin bintool v3")
		return err
	}

	// record publish event
	m.recordPublishEvent(nCtx, &pluginBinToolInfo.Release)

	logger.G.Biz(nCtx).With("filename", releaseInfo.Name, "md5", releaseInfo.MD5).Info("generated and published release plugin bintool v3")

	return nil
}

// EnsurePluginBinToolToLocal ensure plugin bintool to local.
func (m *Manager) EnsurePluginBinToolToLocal(nCtx contextx.IContext, gen types.Generation, name string) (fileiface.File, string, error) {
	// get plugin bintool from storage.
	pluginBinTool, err := m.storageRelease.GetReleasePluginBinTool(nCtx, gen, name)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get release plugin bintool: %w", err)
	}

	return m.ensureReleaseToLocal(nCtx, pluginBinTool.Release)
}

// nolint: lll,nonamedreturns // Deferred cleanup must clear content when closing a file fails.
func (m *Manager) generatePluginBinToolV2Pkg(nCtx contextx.IContext, sourceFile io.ReadCloser) (content io.ReadCloser, err error) {
	defer func() {
		// Target cleanup may fail after the output stream is opened.
		if err != nil && content != nil {
			if errClose := content.Close(); errClose != nil {
				err = errors.Join(err, errClose)
			}
			content = nil
		}
	}()

	tempFileName, err := m.createTempFile(nCtx)
	if err != nil {
		return nil, err
	}

	targetFile, err := m.openTempFile(nCtx, tempFileName)
	if err != nil {
		return nil, err
	}
	defer func() {
		if errClose := targetFile.Close(); errClose != nil {
			err = errors.Join(err, errClose)
		}
	}()

	if err = generateTgz(targetFile,
		[]tgzWriteRuleDir{
			{targetFilePath: []string{pluginBinToolDirNameRoot}, targetFileMode: tgzModeDir},
			{targetFilePath: []string{pluginBinToolDirNameRoot, pluginBinToolDirNamePlatLinuxAmd64}, targetFileMode: tgzModeDir},
			{targetFilePath: []string{pluginBinToolDirNameRoot, pluginBinToolDirNamePlatLinuxArm64}, targetFileMode: tgzModeDir},
			{targetFilePath: []string{pluginBinToolDirNameRoot, pluginBinToolDirNamePlatDarwinAmd64}, targetFileMode: tgzModeDir},
			{targetFilePath: []string{pluginBinToolDirNameRoot, pluginBinToolDirNamePlatWindowsAmd64}, targetFileMode: tgzModeDir},
			{targetFilePath: []string{pluginBinToolDirNameRoot, pluginBinToolDirNamePlatAixPpc}, targetFileMode: tgzModeDir},
			{targetFilePath: []string{pluginBinToolDirNameRoot, pluginBinToolDirNamePlatAixPpc64}, targetFileMode: tgzModeDir},
		},
		[]*tgzWriteRuleStream{{
			sourceFile: sourceFile,
			fileRules: []tgzWriteRuleFile{
				{
					sourceFilePath: []string{pluginBinToolDirNameRoot, pluginBinToolDirNameGenerationV2, pluginBinToolDirNamePlatLinuxAmd64, tgzPathMatchingSegment1},
					targetFilePath: []string{pluginBinToolDirNameRoot, pluginBinToolDirNamePlatLinuxAmd64, tgzPathMatchingSegment1},
					targetFileMode: tgzModeFile,
				},
				{
					sourceFilePath: []string{pluginBinToolDirNameRoot, pluginBinToolDirNameGenerationV2, pluginBinToolDirNamePlatLinuxArm64, tgzPathMatchingSegment1},
					targetFilePath: []string{pluginBinToolDirNameRoot, pluginBinToolDirNamePlatLinuxArm64, tgzPathMatchingSegment1},
					targetFileMode: tgzModeFile,
				},
				{
					sourceFilePath: []string{pluginBinToolDirNameRoot, pluginBinToolDirNameGenerationV2, pluginBinToolDirNamePlatDarwinAmd64, tgzPathMatchingSegment1},
					targetFilePath: []string{pluginBinToolDirNameRoot, pluginBinToolDirNamePlatDarwinAmd64, tgzPathMatchingSegment1},
					targetFileMode: tgzModeFile,
				},
				{
					sourceFilePath: []string{pluginBinToolDirNameRoot, pluginBinToolDirNameGenerationV2, pluginBinToolDirNamePlatWindowsAmd64, tgzPathMatchingSegment1},
					targetFilePath: []string{pluginBinToolDirNameRoot, pluginBinToolDirNamePlatWindowsAmd64, tgzPathMatchingSegment1},
					targetFileMode: tgzModeFile,
				},
				{
					sourceFilePath: []string{pluginBinToolDirNameRoot, pluginBinToolDirNameGenerationV2, pluginBinToolDirNamePlatAixPpc, tgzPathMatchingSegment1},
					targetFilePath: []string{pluginBinToolDirNameRoot, pluginBinToolDirNamePlatAixPpc, tgzPathMatchingSegment1},
					targetFileMode: tgzModeFile,
				},
				{
					sourceFilePath: []string{pluginBinToolDirNameRoot, pluginBinToolDirNameGenerationV2, pluginBinToolDirNamePlatAixPpc64, tgzPathMatchingSegment1},
					targetFilePath: []string{pluginBinToolDirNameRoot, pluginBinToolDirNamePlatAixPpc64, tgzPathMatchingSegment1},
					targetFileMode: tgzModeFile,
				},
			},
		}},
	); err != nil {
		return nil, err
	}

	file, err := m.tempFileGroup.GetFile(nCtx, tempFileName)
	if err != nil {
		return nil, err
	}

	return file.Content(nCtx)
}

// nolint: lll,nonamedreturns // Deferred cleanup must clear content when closing a file fails.
func (m *Manager) generatePluginBinToolV3Pkg(nCtx contextx.IContext, sourceFile io.ReadCloser) (content io.ReadCloser, err error) {
	defer func() {
		// Target cleanup may fail after the output stream is opened.
		if err != nil && content != nil {
			if errClose := content.Close(); errClose != nil {
				err = errors.Join(err, errClose)
			}
			content = nil
		}
	}()

	tempFileName, err := m.createTempFile(nCtx)
	if err != nil {
		return nil, err
	}

	targetFile, err := m.openTempFile(nCtx, tempFileName)
	if err != nil {
		return nil, err
	}
	defer func() {
		if errClose := targetFile.Close(); errClose != nil {
			err = errors.Join(err, errClose)
		}
	}()

	if err = generateTgz(targetFile,
		[]tgzWriteRuleDir{
			{targetFilePath: []string{pluginBinToolDirNameRoot}, targetFileMode: tgzModeDir},
			{targetFilePath: []string{pluginBinToolDirNameRoot, pluginBinToolDirNamePlatLinuxAmd64}, targetFileMode: tgzModeDir},
			{targetFilePath: []string{pluginBinToolDirNameRoot, pluginBinToolDirNamePlatLinuxArm64}, targetFileMode: tgzModeDir},
			{targetFilePath: []string{pluginBinToolDirNameRoot, pluginBinToolDirNamePlatDarwinAmd64}, targetFileMode: tgzModeDir},
			{targetFilePath: []string{pluginBinToolDirNameRoot, pluginBinToolDirNamePlatWindowsAmd64}, targetFileMode: tgzModeDir},
			{targetFilePath: []string{pluginBinToolDirNameRoot, pluginBinToolDirNamePlatAixPpc}, targetFileMode: tgzModeDir},
			{targetFilePath: []string{pluginBinToolDirNameRoot, pluginBinToolDirNamePlatAixPpc64}, targetFileMode: tgzModeDir},
		},
		[]*tgzWriteRuleStream{{
			sourceFile: sourceFile,
			fileRules: []tgzWriteRuleFile{
				{
					sourceFilePath: []string{pluginBinToolDirNameRoot, pluginBinToolDirNameGenerationV3, pluginBinToolDirNamePlatLinuxAmd64, tgzPathMatchingSegment1},
					targetFilePath: []string{pluginBinToolDirNameRoot, pluginBinToolDirNamePlatLinuxAmd64, tgzPathMatchingSegment1},
					targetFileMode: tgzModeFile,
				},
				{
					sourceFilePath: []string{pluginBinToolDirNameRoot, pluginBinToolDirNameGenerationV3, pluginBinToolDirNamePlatLinuxArm64, tgzPathMatchingSegment1},
					targetFilePath: []string{pluginBinToolDirNameRoot, pluginBinToolDirNamePlatLinuxArm64, tgzPathMatchingSegment1},
					targetFileMode: tgzModeFile,
				},
				{
					sourceFilePath: []string{pluginBinToolDirNameRoot, pluginBinToolDirNameGenerationV3, pluginBinToolDirNamePlatDarwinAmd64, tgzPathMatchingSegment1},
					targetFilePath: []string{pluginBinToolDirNameRoot, pluginBinToolDirNamePlatDarwinAmd64, tgzPathMatchingSegment1},
					targetFileMode: tgzModeFile,
				},
				{
					sourceFilePath: []string{pluginBinToolDirNameRoot, pluginBinToolDirNameGenerationV3, pluginBinToolDirNamePlatWindowsAmd64, tgzPathMatchingSegment1},
					targetFilePath: []string{pluginBinToolDirNameRoot, pluginBinToolDirNamePlatWindowsAmd64, tgzPathMatchingSegment1},
					targetFileMode: tgzModeFile,
				},
				{
					sourceFilePath: []string{pluginBinToolDirNameRoot, pluginBinToolDirNameGenerationV3, pluginBinToolDirNamePlatAixPpc, tgzPathMatchingSegment1},
					targetFilePath: []string{pluginBinToolDirNameRoot, pluginBinToolDirNamePlatAixPpc, tgzPathMatchingSegment1},
					targetFileMode: tgzModeFile,
				},
				{
					sourceFilePath: []string{pluginBinToolDirNameRoot, pluginBinToolDirNameGenerationV3, pluginBinToolDirNamePlatAixPpc64, tgzPathMatchingSegment1},
					targetFilePath: []string{pluginBinToolDirNameRoot, pluginBinToolDirNamePlatAixPpc64, tgzPathMatchingSegment1},
					targetFileMode: tgzModeFile,
				},
			},
		}},
	); err != nil {
		return nil, err
	}

	file, err := m.tempFileGroup.GetFile(nCtx, tempFileName)
	if err != nil {
		return nil, err
	}

	return file.Content(nCtx)
}

func convPlatToPluginBinToolDirName(plat platfmt.Platform) string {
	switch plat {
	case platfmt.NewPlatform(criteria.OSLinux, criteria.CPUArchAmd64):
		return pluginBinToolDirNamePlatLinuxAmd64
	case platfmt.NewPlatform(criteria.OSLinux, criteria.CPUArchArm64):
		return pluginBinToolDirNamePlatLinuxArm64
	case platfmt.NewPlatform(criteria.OSDarwin, criteria.CPUArchAmd64):
		return pluginBinToolDirNamePlatDarwinAmd64
	case platfmt.NewPlatform(criteria.OSWindows, criteria.CPUArchAmd64):
		return pluginBinToolDirNamePlatWindowsAmd64
	case platfmt.NewPlatform(criteria.OSAix, criteria.CPUArchPpc):
		return pluginBinToolDirNamePlatAixPpc
	case platfmt.NewPlatform(criteria.OSAix, criteria.CPUArchPpc64):
		return pluginBinToolDirNamePlatAixPpc64
	default:
		return ""
	}
}

func convPluginBinToolDirNameToPlat(dirName string) platfmt.Platform {
	switch dirName {
	case pluginBinToolDirNamePlatLinuxAmd64:
		{
			return platfmt.NewPlatform(criteria.OSLinux, criteria.CPUArchAmd64)
		}
	case pluginBinToolDirNamePlatLinuxArm64:
		{
			return platfmt.NewPlatform(criteria.OSLinux, criteria.CPUArchArm64)
		}
	case pluginBinToolDirNamePlatWindowsAmd64:
		{
			return platfmt.NewPlatform(criteria.OSWindows, criteria.CPUArchAmd64)
		}
	case pluginBinToolDirNamePlatDarwinAmd64:
		{
			return platfmt.NewPlatform(criteria.OSDarwin, criteria.CPUArchAmd64)
		}
	case pluginBinToolDirNamePlatAixPpc:
		return platfmt.NewPlatform(criteria.OSAix, criteria.CPUArchPpc)
	case pluginBinToolDirNamePlatAixPpc64:
		return platfmt.NewPlatform(criteria.OSAix, criteria.CPUArchPpc64)
	default:
		{
			return platfmt.NewPlatform(criteria.OSUnknown, criteria.CPUArchUnknown)
		}
	}
}
