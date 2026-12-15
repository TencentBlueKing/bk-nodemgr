---
name: bk-nodemgr-create-github-pr
metadata:
  internal: true
description: Use when preparing, creating, updating, replacing, or splitting a GitHub Pull Request in the bk-nodemgr repository, including routine CI, release, proto, frontend, and cross-layer changes. Trigger for “准备 PR”, “create PR”, “submit pull request”, “替代 PR”, or “提交 PR”.
---

# Create a bk-nodemgr Pull Request

This is the bk-nodemgr PR delivery workflow, not a generic GitHub PR tutorial. Read `docs/developer/git-contribution.md` as the project-owned source for branch, commit, Issue, PR title/body, and verification rules. This skill owns agent execution flow and remote-write safety; do not duplicate every developer rule here.

## Operating Modes

Choose the mode from the user's wording before any remote write:

| User intent                                           | Mode          | Allowed by default                                                                  |
| ----------------------------------------------------- | ------------- | ----------------------------------------------------------------------------------- |
| “准备”“draft”“整理 PR”“帮我看能不能提”                | `preflight`   | Local reads, existing remote metadata reads, draft output; no push or GitHub writes |
| “创建/提交 PR” with a resolved record path and branch | `create`      | Draft first, then separately confirm each remote write                              |
| “更新 PR”“补充描述”“修标题”                           | `update`      | Read the existing PR, draft a complete change, then confirm the specific edit       |
| “替代/恢复旧 PR”“replaces”                            | `replacement` | Preserve old facts and head context; migrate into the current template              |
| Multiple independent behaviors or partial delivery    | `split`       | Keep each PR reviewable and use non-closing Issue relations until complete          |

`preflight` is the default when intent is ambiguous. Draft confirmation is not authorization to push, create or edit an Issue/PR, change labels, assign reviewers, or modify milestones.

## 0. Classify the Record and Allowed Visibility

Before public Issue lookup, sensitive search queries, branch push or GitHub writes, distinguish ordinary work from a suspected/confirmed security issue and establish what may be public. This is a routing decision, not an automatic vulnerability verdict. Existing interface access controls limit exposure but do not alone settle feature-level authorization defects.

- Ordinary non-sensitive work uses `bk-nodemgr-issue`, including authentication/authorization maintenance with no concrete sensitive finding. Do not add security-team review, approval evidence, designated platforms or security questionnaires to the ordinary PR path.
- Suspected/confirmed security work uses **`bk-nodemgr-security-advisory`**, a peer record-lifecycle skill. Pass evidence, existing report/GHSA, audience and operation limits; do not run a parallel public Issue flow. Do not create an Advisory automatically.
- If visibility is unclear, keep sensitive work local/private and ask before any potentially disclosing action. Approval to create a PR is not approval to disclose security details or push to a personal public fork.

The record skill owns lookup/drafting/writes/readback; this PR workflow still owns scope, verification, branches, pushes, PR creation and the merge path. Reuse these shared steps after either handoff. A standalone Advisory request belongs to the record skill, not an unsolicited repair PR.

## 1. Read Rules and Determine Scope

Read these before drafting:

- `docs/developer/git-contribution.md` (project submission rules)
- `.github/CONTRIBUTING.md`
- `.github/PULL_REQUEST_TEMPLATE.md` (authoritative PR body structure)
- `.github/workflows/pr-title-lint.yml` (authoritative title regex)
- `.github/labeler.yml` (path-based label prediction)
- the selected record skill: `bk-nodemgr-issue` or `bk-nodemgr-security-advisory`, for the step 2 handoff
- nearest `AGENTS.md` files for every changed subtree

For code changes, apply the normal bk-nodemgr routing from `bk-nodemgr-how-to`. This workflow does not replace domain skills such as `bk-nodemgr-config-sync`, `bk-nodemgr-contextx`, `router-permission-supplement`, or `code-review`.

Resolve the canonical comparison base from remote URLs, not remote names:

```bash
git remote -v
git branch -vv
git fetch --prune <canonical-remote> master
git merge-base HEAD <canonical-remote>/master
```

Use freshly fetched canonical `master` when remote refresh is authorized. In `preflight`, do not assume a stale tracking ref is current; report its age or use the existing ref without pretending it was refreshed. Do not use a fork's `origin/master` merely because it is named `origin`. If no canonical base can be identified, stop and ask for the target remote and branch.

Capture branch, target base, fork/direct-push topology, pushed status, merge base, commits, changed paths, behavior changes, and existing Issue/PR references. Do not turn unrelated dirty-worktree changes into scope. If the user gives an explicit commit range, analyze that range rather than the whole branch.

## 2. Resolve the Record and Decide the PR Relationship

### Ordinary Issue handoff

Apply the current rules in `docs/developer/git-contribution.md`. If this skill and the document disagree, use the repository source file named by that document for the exact constraint and report the conflict; keep the agent-only safety gate below.

**Required skill: `bk-nodemgr-issue`.** Pass the user's Issue reference, actual behavior and changed scope, and the current mode/remote-write limits. Delegate Issue lookup and reuse, form selection, drafting, creation, updates, and readback to that workflow; do not run a parallel generic Issue flow. Preparation alone does not authorize creating or editing an Issue.

Receive the Issue handoff: repository, number/URL (or no confirmed match), state, covered scope and acceptance, long-lived tracking status, unresolved gaps, and writes performed or still requiring approval. Confirm that it covers this PR's behavior rather than binding a keyword match.

This PR workflow owns the relationship decision: compare the actual delivered scope with the Issue handoff and apply `docs/developer/git-contribution.md` to choose non-closing `refs` or a closing relationship. Keep routine, umbrella, replacement-only, and partial delivery non-closing; replacement context does not itself prove Issue completion. If no matching Issue is confirmed, follow the guide's `N/A`/title-CI handling and ask rather than fabricate a number or force a new Issue.

### Security-record handoff

**Required skill: `bk-nodemgr-security-advisory`.** Receive the canonical repository, existing private record or no record, evidence limits, publication/CVE decisions, permitted audience, verified private-fork target or pending target, and completed versus pending approvals. Do not create a public Issue to satisfy `--issue=#N`, use a GHSA as an Issue number, or expose private links/details in a public PR. For authorized public delivery without an Issue, use the guide's `N/A` handling and resolve title-CI policy with maintainers rather than fabricating a number or silently relaxing CI.

Private code delivery needs a separately approved private destination. Have the record skill create/reuse and verify any temporary private fork; inspect its exact repository, base, head and private visibility before push/PR creation. Do not assume ordinary cross-fork `--head owner:branch` topology: confirm GitHub's temporary-fork workflow and create the repair PR inside the verified temporary fork against its corresponding base. Private-fork constraints are handled below, not by duplicating the PR workflow in the record skill.

## 3. Build the Verification Matrix

Use the changed-path matrix and cross-layer checklist in `docs/developer/git-contribution.md`. Only claim checks run against the analyzed HEAD. An old PR, old commit, or old CI result is historical evidence, not current validation. Do not mark a checkbox passed until the command or manual check ran; if a check did not run, state the exact reason and boundary.

For a temporary private fork, explain before choosing that path that integrations/CI and status checks do not run there. Arrange appropriate controlled verification and record missing evidence; `MERGEABLE`, `CLEAN`, signed commits or a permitted bypass are not test results. A verification environment blocker stays a blocker, not a passed checkbox. If an authorized maintainer accepts a validation gap, identify the accepted gap and follow-up responsibility without claiming validation complete.

## 4. Draft the Current PR Body

Always start from `.github/PULL_REQUEST_TEMPLATE.md` and apply the section guidance in `docs/developer/git-contribution.md`. Do not use an old `Summary/Changes/Motivation` body as structure. Labels do not replace `Affected Areas`.

For a replacement PR, migrate facts from the old PR into this template. Preserve original head/commit context, Issue links, test notes, risk notes, and replacement reference. If tests were not rerun on current HEAD, say so instead of reusing a historical “passed” claim. Preserve an intentional `[WIP]` marker, but report that it may conflict with title lint; never silently remove it.

### Check the Material That Will Become Public

As part of the normal diff/draft review before public push or publication, inspect the whole outgoing commit range, not only the final diff or PR body. Include branch names, commit messages, comments, test names/fixtures, PR/review comments and attachments, and any release notes, documents, CI logs or artifacts being included or linked. Do not turn this into an unrelated repository-wide historical audit; inspect older material when it is part of the outgoing history or there is a concrete disclosure concern.

Describe technical changes objectively. Do not proactively add unnecessary defect causes, exploit prerequisites, bypass paths, payloads, attack-validation results, internal report links or speculative cross-product findings. A neutral title/body alone does not clear the code, tests or history for publication; a merged repair does not authorize expanding disclosure. Apply the security-record handoff where sensitive material exists, and reuse clear audience decisions without repetitive questions.

Preserve necessary regression coverage, accurate validation outcomes, compatibility risks and upgrade instructions. Do not delete needed tests, invent a harmless rationale or claim success to make the public material appear clean. Separate detailed sensitive evidence from the public description; when they cannot be separated safely, identify the specific material and pause only the affected public action. Changing wording does not prove that a code/fixture disclosure risk is resolved. History edits, record deletion and notifications remain separately authorized operations, not automatic sanitization.

## 5. Validate Title and Draft Output

For PRs targeting `master`, validate against the title rule in `docs/developer/git-contribution.md` and `.github/workflows/pr-title-lint.yml`. Keep Issue titles separate from PR title rules; Issue forms own their prefixes.

Before any write, show mode and scope/base/head, selected record and relation (or no record), allowed visibility and verified delivery repository, exact title, complete current-template body, predicted path labels, affected areas, verification matrix, unverified items, and remote actions still pending. In a private PR, reference the private record without pretending it is a public Issue or that merging closes/publishes it.

In `preflight`, finish with `No GitHub writes performed` and list later actions requiring authorization. Do not push merely to make a draft complete.

## 6. Execute Remote Actions Only After Explicit Confirmation

Treat each as a separate gate:

1. push branch to the intended fork or same-repository remote
2. create or edit the selected record through `bk-nodemgr-issue` or `bk-nodemgr-security-advisory`, using its own confirmation and readback gates; private-fork creation is a separate record-skill operation
3. create or edit the PR
4. change labels, assignees, reviewers, or milestones

Confirmation to review text does not authorize all four, or merge, rule changes, Advisory publication or CVE requests. For ordinary fork PRs, use `head=<fork-owner>:<branch>` and target the canonical repository. For same-repository branches, use `gh pr create` with explicit `--repo`, `--base`, and `--head`.

Use `gh pr create --body-file` or `gh pr edit --body-file` for multiline bodies. Do not use `gh api -f body=@file`; it can submit the literal path. Do not treat `--dry-run` as a no-write guarantee because command behavior may still push. After each successful PR write, read back with `gh pr view`; correct only after another explicit edit confirmation. Record readback belongs to the selected record skill.

If a command fails after possibly creating a resource, query its state before retrying. Never blindly repeat a create request.

### Advisory merge and temporary-rule cleanup

Creating a PR does not authorize merging it. For a requested private-repair merge, consult the current official temporary-fork documentation and inspect the main repository's actual target rules/Rulesets and bypass permissions before giving instructions. Merge uses the Advisory's **Merge pull request(s)** entry point, not individual private-PR merge; review every open PR in that temporary fork. No conflicts or a clean private PR does not establish that the main repository allows the update.

A list of matching rules is not a list of failed CI jobs; required status checks do not trigger workflows. Do not assume administrator status guarantees bypass, or disable protections to obtain a green result. Any rule/bypass exception needs separate explicit approval with exact scope, recorded prior state and a restoration plan. After an approved merge, verify the commit reached the canonical target, report CI/behavior/release gaps, and propose restoring only the temporary exception; restoration is another confirmed write, not implicit cleanup.

Merging into a public repository discloses the repair code even if the Advisory remains draft. Tell the record skill the merge result; do not publish, request CVE, close or delete its record. Keep technical delivery, public disclosure and CVE statuses separate.

## Output Contract

Return a concise delivery report containing the selected record reference and relation (or no record), PR URL/repository/base/head/title and visibility, changed scope and affected areas, actual verification commands/results and untested items, risks/rollback, observed versus predicted labels, and remote actions performed or skipped. For security work, include Advisory publication and CVE decisions separately and any unresolved temporary-rule restoration or release verification.

For drafting-only work, return the appropriate record/PR drafts and verification matrix, not an ordinary Issue draft for a private security case; include no fabricated URL, “created successfully” claim, or remote-write implication.

## Common Failure Modes

- Creating a duplicate Issue instead of reusing the matching open or `[DAILY]` Issue.
- Using `closes` for routine, umbrella, replacement, or partial work.
- Reusing a stale PR body or old test result without mapping it to current HEAD.
- Treating path labels as a substitute for affected-area and risk analysis.
- Reporting proto regeneration, frontend checks, or manual verification that did not run.
- Hand-editing generated `pkg/proto/**/*.pb.go` files.
- Treating one confirmation as permission to mutate multiple GitHub resources.
- Retrying `gh` create after an ambiguous failure without checking resource state.
