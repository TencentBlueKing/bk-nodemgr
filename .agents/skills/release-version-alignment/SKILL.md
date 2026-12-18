---
name: release-version-alignment
metadata:
  internal: true
description: Use when preparing a bk-nodemgr release (准备新版本, 准备 alpha.N), checking or fixing alignment (补 helm, missing chart update, ready to tag), or refreshing an existing release PR. Includes rebase 到最新分支, 同步 master and 发布前复核 when the active task is a complete release PR. Not for ordinary PR rebases, explicit Git-only requests, unrelated Helm changes, CI/CD failures, tag surgery, rollback or general release explanations.
---

# Release Version Alignment

For a complete bk-nodemgr release, verify both version alignment and release content against the current release window.

This skill handles two scenarios:

1. **Primary (complete release PR)**: prepare a new version release by aligning Helm versions, API Gateway release metadata, versioned changelog files, conditional base-version overview updates, API Gateway resources only when resources changed, and PR metadata.
2. **Secondary (Helm-only follow-up)**: verify or fix missing Helm release-alignment fields for an already identified version.

## When to Use

**Primary scenario:**

- `我先要出一个新版本`
- `准备发布新版本`
- `准备 alpha.18`
- `开始准备下一个版本`
- `发布新版本`
- `准备一个新版本 release PR`

**Existing complete release PR (same primary scope):**

- `rebase 到最新分支`, `同步最新 master 到发布分支`, `更新这个版本的发布内容`, `发版前再核对一下范围`
- Use the active task and PR evidence; the user need not repeat the release context. Ordinary PR rebases and explicit Git-only requests (`只 rebase，不改内容`) skip release maintenance. Do not claim release readiness after Git-only work.

**Secondary scenario:**

- `给这个版本补一下 helm values`
- `release commit 还少 helm 改动`
- `把 alpha.17 的 chart 版本补上`
- `这个版本可以打 tag 了吗？`
- `helm 版本对齐了没？`
- `发版前检查一下 helm`
- `chart version、appVersion、image.tag 没对齐`
- `注意不要自动关闭这个 issue`
- `release 后补 helm PR`
- `chart 跟镜像版本没对齐`
- `补一下 release 遗漏的 helm 版本`
- `只补 install/helm 版本，不做别的`
- `发版尾差一个 helm follow-up`
- `检查下 helm 是不是漏了`
- `helm 版本号还没跟上`

Do not use this skill for tag surgery, CI/CD debugging, unrelated Helm configuration changes, rollback operations, or conceptual release-process explanations.

## Fastpath Rules

1. **Start from evidence, not guesswork.**
   Read `install/AGENTS.md`, then inspect the user-mentioned release commit, target version, or nearest recent release commit that shows the intended bump pattern.

2. **Separate complete release from Helm-only follow-up.**
   Do not apply the secondary 2-Helm-file constraint to a primary complete release PR. A complete release may legitimately include API Gateway files and versioned changelog files.

3. **Only touch release-alignment fields.**
   - `Chart.yaml`: `version`, `appVersion`
   - `install/helm/bk-nodemgr/values.yaml`: `image.tag`, `apiManagerImage.tag`; for complete release PRs, `apigwSync.config.release.version` and `apigwSync.config.release.comment`
   - for complete release PRs, `apigw/definition.yaml`: `release.version`, `release.comment`
   - `support-files/changelog/{en,zh}/`: add or refresh only the target version's detail files
   - for complete release PRs, `support-files/changelog/{en,zh}/overview/<base_version>.md`: initialize or update both locales via `bk-nodemgr-version-overview` only as needed (Step 7)

4. **Separate API Gateway release metadata from API Gateway resource sync.**
   For complete release PRs, always align `apigw/definition.yaml release.version/comment` and `apigwSync.config.release.version/comment` to the target system version without the leading `v`. For example, target `v3.0.1-alpha.65` means all four API Gateway metadata values are `3.0.1-alpha.65`. `apigw/resources.yaml` remains conditional and changes only when gateway-visible API resources changed.

5. **Do not carry unrelated history into the PR.**
   If the current branch contains unrelated commits against the target `master` branch, create a clean branch and carry only the release-alignment changes.

6. **Keep commits and PR text intentionally short.**
   This PR is about release alignment, not feature explanation.

7. **Default to `refs`, not `closes`.**
   Only use `closes #...` when the user explicitly wants the issue auto-closed after merge.

8. **Stop when the target version or scope is unclear.**
   If you cannot quickly confirm the release commit, target version, or expected file set, stop and ask instead of inventing a bump.

9. **Do not turn this into tag surgery.**
   If the request shifts to tag timing, remote tag movement, or release landing uncertainty, read `references/tag-workflow.md` and treat it as a different task.

10. **Reconcile release content whenever the baseline changes.**
    An unchanged patch or passing verifier does not prove that release notes cover the new base. Reassess every release surface, but edit only stale content. For a check-only request, report gaps without editing.

## Workflow

### Step 1 - Determine target version and mode

**Existing complete release PR: keep its target version, not the next bump.**

1. Before syncing, pin the previous release tag and its commit, the old base A used to prepare the PR, and the fresh upstream target B by SHA. If already rebased, recover A from prior PR evidence or history. If A is unavailable, review the full window and report that the delta is unknown.
2. Respect Steps 2–3 before changing the branch. Inspect additions, changes and reversions between A and B. Check their net effect against the full window from the previous tag to the refreshed release candidate, including conflict resolutions.
3. Recheck Helm and API Gateway release settings. Apply Steps 6–8 to the refreshed candidate, including existing notes and inherited Swagger changes. Use Step 9 to update the same PR.

**Scenario A: User requests a new version release**

1. Find the latest version tag:

   ```bash
   git tag --sort=-version:refname | head -1
   ```

2. Automatically infer the next version:
   - If latest is `v3.0.1-alpha.17` -> next is `v3.0.1-alpha.18`
   - If latest is `v3.0.1-beta.5` -> next is `v3.0.1-beta.6`
   - Pattern: increment the last numeric component

3. Confirm briefly with the user, then proceed without waiting for explicit confirmation:

   ```text
   准备 v3.0.1-alpha.18（当前最新：v3.0.1-alpha.17）
   ```

4. Use the **complete release PR** scope in Step 2.

**Scenario B: User provides a version or release/alignment commit**

Read `install/AGENTS.md`, then inspect the user-mentioned commit or version.

Extract only the facts you need:

- target app version string, such as `v3.0.1-alpha.40`
- whether the task is complete release PR or Helm-only follow-up
- which files were updated
- which fields changed: `version`, `appVersion`, `image.tag`, `apiManagerImage.tag`, `apigwSync.config.release.*`, `apigw/definition.yaml release.*`
- for complete release PRs, confirm whether gateway-visible API resources changed; API Gateway release metadata still aligns to the target system version without `v`

If you cannot extract the target version, mode, or expected field set from evidence, stop and ask the user.

### Step 2 - Confirm the minimal target diff

**Primary complete release PR expected files:**

- `install/helm/bk-nodemgr/Chart.yaml`
- `install/helm/bk-nodemgr/values.yaml`
- `support-files/changelog/en/<version>_<YYYY-MM-DD>.md`
- `support-files/changelog/zh/<version>_<YYYY-MM-DD>.md`

Conditional version overview files (base version `<base_version>`, stripping `-.*` suffix from target version):

- `support-files/changelog/en/overview/<base_version>.md`
- `support-files/changelog/zh/overview/<base_version>.md`
- Update both locales together via `bk-nodemgr-version-overview` when the release introduces overview-worthy highlights or changes existing overview statements (or initialize from all `<base_version>` detail changelogs when absent); otherwise leave both untouched.

Conditional API Gateway files:

- Include `apigw/resources.yaml` only when gateway-visible swagger/proto/resource evidence requires a resource sync.
- Include `apigw/definition.yaml` in complete release PRs to align release metadata, even when `apigw/resources.yaml` does not change.

Primary release field expectations:

- `bk-nodemgr/Chart.yaml`: `version`, `appVersion`
- `bk-nodemgr/values.yaml`: `image.tag`, `apiManagerImage.tag`
- changelog files: heading `## [Version: <target version>] - YYYY-MM-DD`
- API Gateway metadata: `apigw/definition.yaml release.version/comment` and `bk-nodemgr/values.yaml apigwSync.config.release.version/comment` all equal `<target version without v>`

**Secondary Helm-only follow-up allowed files:**

- `install/helm/bk-nodemgr/Chart.yaml`
- `install/helm/bk-nodemgr/values.yaml`

Most Helm-only follow-ups update:

- `bk-nodemgr/Chart.yaml`: `version`, `appVersion`
- `bk-nodemgr/values.yaml`: `image.tag`, and `apiManagerImage.tag` when release evidence shows the apigw-sync image lagging

If evidence says the follow-up should touch fewer files, that is acceptable as long as every touched field is release-alignment-only. For example, a follow-up may only bump `install/helm/bk-nodemgr/values.yaml apiManagerImage.tag` when that is the sole lagging field.

If evidence says the task should touch files outside the mode-specific scope, stop and confirm with the user before expanding scope.

### Step 3 - Check branch cleanliness before editing

Check:

- current branch name
- working tree contents
- diff against the target `master` branch
- whether unrelated commits are already present

Use this rule:

- **Only target release-alignment changes in working tree, no unrelated commits** -> continue on current branch
- **Unrelated commits exist, or working tree has non-alignment changes** -> create clean branch

Unrelated commits means: commits that touch files outside the mode-specific scope or touch allowed files for reasons other than release alignment.

If a clean branch is needed, prefer a stable branch name such as:

- `pr/helm-release-alpha17`
- `pr/helm-release-alpha18`

### Step 4 - Edit alignment fields only

Apply the smallest possible alignment change. Do not modify chart dependency structure, unrelated values, templates, runtime settings, API Gateway routing policy, or changelog content unrelated to the target version.

Respect `install/AGENTS.md`:

- keep chart value naming backward-compatible when possible
- do not change chart dependency structure casually
- do not reintroduce deprecated Helm fields

### Step 5 - Commit in atomic units

Recommended Helm-only commit message:

- `feat: bump bk-nodemgr helm chart to vX.Y.Z-alpha.N --issue=#1234`

For a single lagging field, use a narrow message:

- `chore: bump bk-nodemgr-apigw-sync image to vX.Y.Z-alpha.N`

For a complete release PR, keep release-alignment changes together unless the user asks for a different split.

Read `references/example-pr.md` when you need concrete branch, commit, or PR wording examples.

### Step 6 - Verify only what matters

Run the bundled verifier when the working tree represents the intended release-alignment diff:

```bash
bash .agents/skills/release-version-alignment/scripts/verify-alignment.sh <target-version> master
```

For a refreshed PR, replace `master` with the pinned new base SHA (B). Rerun after the last change. The script inspects the release diff against that base, not all upstream changes since the previous release. Check the full window separately for content coverage (Step 7) and actual resource mappings (Step 8), even if another endpoint already changed `apigw/resources.yaml`.

Verification checklist:

1. **File scope check**

   Expected:
   - complete release PR: only the primary file set listed in Step 2
   - Helm-only follow-up: only allowed Helm files, possibly a subset

2. **Version alignment check**

   Confirm every touched release field matches the appropriate version:
   - app version fields equal `X.Y.Z-alpha.N` or `vX.Y.Z-alpha.N`
   - `apiManagerImage.tag` is checked when present in the diff or when validating complete release alignment
   - for complete release PRs, API Gateway `release.version` and `release.comment` fields in `apigw/definition.yaml` and `apigwSync.config.release.*` all equal the target system version without the leading `v`

3. **Diff sanity check**

   Expected: Helm diffs only change version/appVersion/tag lines plus complete-release API Gateway metadata lines, with no template, dependency, or runtime setting changes.

4. **Changelog check**

   Expected for complete release PRs: both localized changelog files exist and contain the target version heading:

   ```bash
   support-files/changelog/en/<target-version>_*.md
   support-files/changelog/zh/<target-version>_*.md
   ```

   If base-version overview files (`support-files/changelog/{en,zh}/overview/<base_version>.md`) are touched, both `en` and `zh` must be updated together. Leave both unchanged when no highlights or existing claims need updating.

   `release.md` is historical and is not the default changelog target for this skill.

5. **Gateway resource sync check**

   Compare the previous release version and target release version as release evidence, not as permission to silently expand a Helm-only PR.

   Expected rule:
   - list every changed file matching `docs/api/swagger/backend/api/v3/*.swagger.json` in that version window
   - if any changed backend swagger file changes a gateway-visible contract (path, method, operationId, request/response schema, auth/resource extension, permission metadata, or description published through `apigw/resources.yaml`), then `apigw/resources.yaml` must also be updated in the same version window
   - `topo.swagger.json` is only one example; do not treat it as the only swagger file that can require API Gateway sync

   Important:
   - first report changed backend swagger files and the exact API Gateway impact decision
   - if a gateway-visible swagger change lacks an `apigw/resources.yaml` update, stop and report the release follow-up as incomplete
   - only add `apigw/resources.yaml` after the user confirms the scope or the user already asked for a complete release PR

If any check fails:

- For file scope, version alignment, diff sanity, or gateway resource sync failures: stop and report the mismatch.
- For changelog failures: delegate changelog generation using `bk-nodemgr-changelog-doc`, wait for user confirmation, then resume verification.

Do not over-expand verification into unrelated Helm template analysis unless edited files themselves show a real problem.

### Step 7 - Handle changelog and base-version overview

For a complete release PR with both detail files already present, use `bk-nodemgr-changelog-doc` to compare them with the final release window, even when Step 6 passes. Add missing user-visible changes and correct or remove claims invalidated by changes or reversions. Preserve accurate entries and prior releases. Wait for user confirmation of bilingual edits before evaluating the overview. Internal renames alone need no release note.

If Step 6 Check 4 fails because target-version changelog files are missing for a complete release PR:

1. Stop the current workflow; do not proceed to PR creation.
2. Delegate changelog generation:

   ```text
   task(
     category="writing",
     load_skills=["bk-nodemgr-changelog-doc"],
     run_in_background=false,
     description="Generate changelog for version",
     prompt="Generate zh/en versioned changelog files for {TARGET_VERSION} under support-files/changelog/{zh,en}/. Use the bk-nodemgr-changelog-doc skill."
   )
   ```

3. Wait for user confirmation of the generated changelog.

Once the localized detail changelogs for `{TARGET_VERSION}` exist (whether generated above or already present in the working tree), evaluate the base-version overview (`<base_version>` = `{TARGET_VERSION}` without `-.*` suffix):

1. Delegate overview evaluation and conditional update using `bk-nodemgr-version-overview`:

   ```text
   task(
     category="writing",
     load_skills=["bk-nodemgr-version-overview"],
     run_in_background=false,
     description="Evaluate and update base version overview",
     prompt="Using the bk-nodemgr-version-overview skill, evaluate {TARGET_VERSION}'s zh/en detail changelogs against support-files/changelog/{zh,en}/overview/{BASE_VERSION}.md. Initialize from all {BASE_VERSION} detail changelogs if the overview does not exist yet, update both locales for new highlights or changed or withdrawn claims, otherwise leave the overview untouched."
   )
   ```

2. If `overview/{BASE_VERSION}.md` is created or updated, wait for user confirmation of the bilingual overview changes. If no update is needed, record the skip reason for the final report.
3. Resume from Step 6 and re-run verification.

### Step 8 - API Gateway metadata and resource sync

For complete release PRs, always align API Gateway release metadata to the system release version without the leading `v`:

- `apigw/definition.yaml`: update `release.version` and `release.comment`
- `install/helm/bk-nodemgr/values.yaml`: update `apigwSync.config.release.version` and `apigwSync.config.release.comment`

For example, target `v3.0.1-alpha.65` means these four metadata fields are all `3.0.1-alpha.65`.

Keep API Gateway resource sync separate:

- `apigw/resources.yaml`: update gateway-visible resource contracts when swagger/proto evidence requires it

If Step 6 Check 5 detects swagger changes that require `apigw/resources.yaml` updates:

1. Run the extraction script:

   ```bash
   bash .agents/skills/release-version-alignment/scripts/extract-backend-swagger-changes.sh {FROM_VERSION} {TO_VERSION}
   ```

2. Report the changed swagger files and exact API Gateway impact decision.

3. If the current task is Helm-only follow-up, stop and ask before adding API Gateway files. If the current task is a complete release PR, proceed only after confirming the required `apigw/resources.yaml` update.

Important:

- Not all swagger changes need to be synced to API Gateway.
- If `apigw/resources.yaml` does not change, still align API Gateway release metadata to the target system version in complete release PRs.
- If `apigw/resources.yaml` changes, update resources and keep API Gateway release metadata aligned to the final target system version.
- Users may need to adjust descriptions, permissions, or routing policies.
- If no gateway-visible swagger changes were detected, skip only `apigw/resources.yaml` edits.

### Step 9 - Create or update the PR

Use `bk-nodemgr-create-github-pr` for the current template and authorization gates. A rebase does not authorize a push, force-push or PR edit. Confirm each remote action separately and verify the result by reading it back.

**Existing PR:** Read the current body and draft corrections to stale summary, release range, verification baseline, results and risks. Do not carry forward old test results as current. Preserve the existing PR and issue relationship; skip the creation instructions below. Report pending remote changes separately from completed local work.

**New PR:** Before creating the PR, read:

- `.github/workflows/pr-title-lint.yml`
- `.github/labeler.yml`

Current repo constraints that matter here:

- base branch is `master`
- PR title must match `type: subject --issue=#...`
- subject must be English
- `install/**/*` changes auto-apply `kind/core`

If a fork remote exists, push the branch to the fork and open the PR from fork -> upstream. Do not push release branches to the upstream repository for PR heads unless the user explicitly asks or no fork remote is available.

Default Helm-only PR title:

- `feat: bump helm release version to vX.Y.Z-alpha.N --issue=#1234`

Default complete-release PR title:

- `feat: bump release version to vX.Y.Z-alpha.N --issue=#1234`

Default PR body:

```md
## Summary

- align release version to vX.Y.Z-alpha.N

refs #1234
```

Keep the body short unless the user asks for more detail.

## Output Expectations

For a complete release PR, report two independent results. Do not declare the PR ready until both pass:

- **Version alignment:** Step 6 passes against the intended base.
- **Release completeness:** bilingual details, overview, gateway resources and PR description match the final release window. Report the pinned revisions, any unresolved gaps and why assessed files stayed unchanged.

Report at least:

1. the reference release commit or release evidence used
2. the target version
3. the mode: complete release PR or Helm-only follow-up
4. which Helm files and fields were changed
5. whether `apiManagerImage.tag` was checked or changed
6. which API Gateway files and fields were changed, if any
7. which changelog files were created or verified
8. whether `support-files/changelog/{en,zh}/overview/<base_version>.md` was initialized, incrementally updated, or left unchanged (and why)
9. which backend swagger files changed, whether they require an `apigw/resources.yaml` sync check, the result, and whether the sync was completed
10. whether a clean branch was created
11. the commit list
12. the final branch name
13. the PR title / base / head
14. the PR URL
15. whether the issue reference uses `refs` or `closes`

## When Not to Use

Do not use this skill when:

- the user wants broad release-process explanation without preparing or checking a concrete version
- the request is really about tag rewrite, moving a pushed remote tag, or release landing recovery
- the request is really about CI/CD or pipeline failure diagnosis
- the target version or release evidence cannot be confirmed quickly
- the user's request mixes version alignment with unrelated Helm changes, such as ingress config changes
- the user wants to understand why version alignment is needed rather than execute or verify it

In those cases, switch to broader research, tag workflow, or debugging instead of forcing the fast path.

## References

Read these as needed:

- `install/AGENTS.md` - Helm scope constraints and anti-patterns
- `references/example-pr.md` - branch, commit, and PR wording examples
- `.github/workflows/pr-title-lint.yml` - PR title regex and English-subject requirement
- `.github/labeler.yml` - auto-label expectations for `install/**/*`
- `references/tag-workflow.md` - tag timing, landing order, and tag-move caution
- `bk-nodemgr-version-overview/SKILL.md` - base-version overview initialization and incremental update workflow
- `bk-nodemgr-changelog-doc/SKILL.md` - bilingual release details and release-window evidence
- `bk-nodemgr-create-github-pr/SKILL.md` - PR creation, updates and remote action approvals
