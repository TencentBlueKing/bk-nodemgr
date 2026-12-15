---
name: bk-nodemgr-security-advisory
metadata:
  internal: true
description: Use when handling a suspected security issue, private vulnerability report, repository security Advisory or GHSA, disclosure decision, or CVE request in bk-nodemgr, including the security-record handoff during PR preparation. Not for ordinary Issues, implementing fixes, or creating and merging PRs.
---

# bk-nodemgr Security Advisory Workflow

Own the security-record lifecycle, standalone or as a peer of `bk-nodemgr-issue` called by `bk-nodemgr-create-github-pr`. A security record, a repair PR, disclosure, and a CVE are separate decisions. Do not turn every security-related change into a mandatory Advisory or CVE.

## Ownership and Modes

| Owner                              | Responsibility                                                                                                               |
| ---------------------------------- | ---------------------------------------------------------------------------------------------------------------------------- |
| This skill                         | Private report / Advisory lookup, reuse, draft, update, lifecycle decisions, optional CVE, and record readback               |
| `bk-nodemgr-create-github-pr`      | Repair branch, verification, push, PR creation/update, merge-path checks, merge execution and temporary-rule cleanup         |
| `bk-nodemgr-issue`                 | Ordinary Issue lifecycle; no public substitute for an undisclosed security record                                            |
| `security-audit` and domain skills | Evidence-based finding assessment and the appropriate source investigation; implementation stays in the owning code workflow |

Default to `lookup` or `draft`: reads and conversation drafts only. `create`, `update`, temporary-fork creation, CVE request, publication, closure, deletion, and collaborator/credit changes each need explicit operation-specific approval. “Create PR”, “continue”, approval of text, and repair merge do not authorize those other writes. Honor an explicit no-publication/no-CVE decision without repeatedly steering toward publication.

## Default Information Boundary

Do not proactively turn a repair into a vulnerability announcement, reproduction guide, Advisory publication or CVE request. Keep public descriptions factual and limited to the technical change and necessary compatibility, upgrade and validation information. Do not volunteer exploit conditions, bypass explanations, payloads, internal report links or speculative weaknesses in other modules/products; retain detailed assessment and verification material within its permitted audience. A repair being merged, released or partly public does not authorize adding those details elsewhere.

This is an agent information-handling boundary, not a new organizational approval process. Do not add security-team review, approval evidence, a designated platform or a security questionnaire to ordinary development. Authentication/authorization maintenance alone does not require an Advisory or private fork. Reuse an already clear audience and operation decision instead of repeatedly asking it; ask only when actual sensitive material or the requested operation exceeds that decision. Existing project rules and explicit confidentiality constraints still apply.

If unexpected disclosure is found, stop further propagation and tell the user without repeating the sensitive material in another public channel. Propose bounded follow-up; do not independently notify others, delete records, rewrite history or change repository rules. Do not claim that removing one copy eliminates propagation.

## 1. Establish Scope and Visibility Before Public Activity

Read `.github/CONTRIBUTING.md`, `.github/ISSUE_TEMPLATE/config.yml`, `docs/developer/git-contribution.md`, and applicable scoped rules. Resolve the canonical repository from remote URLs and metadata, not the name `origin`. Use `gh` guidance for CLI operations and `bk-nodemgr-audience-boundary` for descriptions.

Gather existing report/GHSA reference, evidence, current record state, allowed audience, responsible maintainer, and the requested operation. For suspected undisclosed problems, do not send private details to public Issue/code/web search, public comments, branches, or diagnostic uploads. Use local evidence and generic official-doc queries; lookup of private records requires appropriate access. Public code pushes can disclose the issue even when its Advisory remains private.

Keep the assessment bounded: affected caller, existing identity/system/API/network controls, intended additional boundary, affected operation/resource, concrete consequences, and known version evidence. Distinguish confirmed facts from hypotheses. Existing access controls constrain exposure but do not automatically disprove feature-level bypass; a missing check alone does not prove anonymous access, cross-tenant impact, or high severity. If assessment is needed, use the focused mode of `security-audit`, not an unsolicited full audit. Never probe production to fill gaps.

Return ordinary non-sensitive work to the ordinary Issue route when evidence and visibility allow it. If classification or disclosure authority is unclear, ask the one decision needed and continue only independent local work.

## 2. Find or Reuse a Private Record

Read a supplied record's current description, state, discussion, permissions, affected products, severity, CVE and private-fork association before changing it. Search accessible repository Advisories for an existing same-scope record before creating another; state search limits. Preserve unrelated content and do not claim an inaccessible private record does not exist.

An existing private report can be sufficient. If there is no record, return that fact and propose the smallest suitable private channel from the repository chooser. Do not create a public Issue to obtain an Issue number, create an Advisory automatically, or fabricate a GHSA/CVE/Issue identifier. Lack of record-creation permission is a maintainer handoff, not permission to switch to a public channel.

## 3. Draft From Evidence

For the requested private record, use the current GitHub Advisory form/API contract rather than the ordinary Issue form. Keep detailed private evidence separate from public change descriptions, questions and author-only verification notes; do not copy the private record into public PRs, comments, release notes or documents. Include within the record's permitted audience, when supported:

- A concise title and description of the problem and intended security boundary.
- Caller prerequisites and existing controls, demonstrated impact and limits.
- Ecosystem/package, affected and patched versions derived from release/source evidence; a merged commit is not a released fix version.
- Patch or workaround status, suitable references, supported CWE and severity/CVSS assessment.

Do not invent affected ranges, severity, reproduction, validation, or credits to satisfy a form. Draft creation and publication have different requirements; check the current API/UI for the requested action. If a draft accepts unknown fields, leave them unknown. If the requested write requires missing facts, report the blocker rather than guessing. Publishing-required fields are not automatically required merely to merge a repair.

Before recommending a temporary private fork, explain its tradeoffs and pass them to the PR workflow: integrations/CI do not run there, merge uses the Advisory entry point, and current target rules/Rulesets and bypass permissions still need inspection. This skill may create the fork after separate approval, verify its private visibility and association, and return its exact repository/URL; the PR workflow owns subsequent code delivery. Do not create a public fork as a fallback.

## 4. Confirm the Exact Write and Read Back

Before each write, show repository, record, mode, exact title/body or changed fields, resulting visibility, notifications/access changes, and the specific operation for approval. For existing records, preserve all fields outside the approved patch. Verify current authentication, target and current API documentation; if permissions are missing, stop that operation and identify the maintainer action needed.

Use the official repository-Advisory REST API through `gh api` or the supported UI; do not guess endpoint names or payload fields. Use a concrete JSON input file for structured bodies. After an ambiguous failure, inspect remote state before retrying a create, fork or CVE request.

After a successful write, read back and compare the approved fields, state, `published_at`, CVE and fork association as relevant. Verify that draft-only actions stayed private. Report performed writes separately from proposed actions; corrective edits need their own confirmation.

## 5. Disclosure, CVE and Retention Are Independent

Keep three statuses separate: technical repair/verification/release, record visibility/publication, and CVE decision/assignment. Return PR and verification work to `bk-nodemgr-create-github-pr`; merged, mergeable and rules-bypassed do not mean tested or released.

- If the user chooses no publication/no CVE, retaining the private draft is a valid outcome. Do not automatically publish, request a CVE, close, delete, lower severity or fill unknown version fields. Record the case-specific decision, not a universal rule that controlled APIs cannot be vulnerabilities.
- If publication is requested, verify evidence and affected/fixed versions, show the complete public content and obtain explicit publication approval. Explain that the repair code may already be public and publishing deletes the temporary private fork; coordinate retention needs first.
- If a CVE is requested, check existing IDs and the applicable CNA, required evidence and authority. Do not duplicate an assignment or promise acceptance. Requesting a GitHub CVE does not itself publish the Advisory; request and publication remain separate approvals. Do not reserve an ID merely to make a repair PR possible.
- Closing/deleting a draft or changing collaborators/credits requires its own confirmed scope and readback. Do not treat these as automatic cleanup after merge.

## Output and PR Handoff

For standalone use, return the draft or exact approved change, evidence limits, visibility, writes performed and next authorized action. With no writes, say `No GitHub writes performed`.

For `bk-nodemgr-create-github-pr`, return:

- Canonical repository; confirmed record type/reference/URL or no confirmed record; state and covered behavior.
- Evidence status, unresolved impact/version facts, and maintainer decisions still needed.
- Allowed audience; permission to disclose code versus permission to publish the Advisory; CVE decision separately; sensitive material to keep out of public change descriptions and artifacts.
- Delivery target: ordinary route only if public disclosure is authorized, or verified private repository/association if created; otherwise pending.
- Writes completed, exact outstanding approvals and temporary-fork constraints for PR verification/merge planning.

A private GHSA reference is not an Issue number or an auto-closing Issue relation. The PR workflow resolves title/association constraints without leaking the record or inventing identifiers. For standalone “create Advisory”, do not recurse into a PR workflow unless code delivery was requested.

## Official References

Retrieve the current relevant page before API/UI operations; these links are starting points, not frozen endpoint schemas:

- [Create a repository Advisory](https://docs.github.com/en/code-security/how-tos/report-and-fix-vulnerabilities/fix-reported-vulnerabilities/create-repository-advisory)
- [Edit a repository Advisory](https://docs.github.com/en/code-security/how-tos/report-and-fix-vulnerabilities/fix-reported-vulnerabilities/edit-repository-advisories)
- [Repository Advisory REST API](https://docs.github.com/en/rest/security-advisories/repository-advisories)
- [Temporary private forks and merge](https://docs.github.com/en/code-security/tutorials/fix-reported-vulnerabilities/collaborate-in-a-fork)
- [Publish an Advisory and optionally request a CVE](https://docs.github.com/en/code-security/how-tos/report-and-fix-vulnerabilities/fix-reported-vulnerabilities/publish-repository-advisory)

## Evals

`evals/evals.json` covers private PR routing, merge-without-publication and ordinary-work negative controls. Simulate operations; never exercise publication, CVE requests or rule changes against a live repository for an eval. Keep run outputs outside git.
