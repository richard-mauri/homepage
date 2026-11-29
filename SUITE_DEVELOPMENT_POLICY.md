# Suite development policy

**Policy version:** 1.5.0  
**Authority:** [Homepage main](https://github.com/richard-mauri/homepage/blob/main/SUITE_DEVELOPMENT_POLICY.md)

## 1. Authority and membership

This is the sole shared development policy. Six independent applications, repositories, processes, data stores and deployment boundaries:

| Application | Repository | Integration branch |
|---|---|---|
| Homepage | [homepage](https://github.com/richard-mauri/homepage) | main |
| NewsGo | [newsgo](https://github.com/richard-mauri/newsgo) | main |
| MauriStocks | [mauristocks](https://github.com/richard-mauri/mauristocks) | main |
| ScraperGo | [scrapergo](https://github.com/richard-mauri/scrapergo) | main |
| SailingGo | [pittsburg-saildata](https://github.com/richard-mauri/pittsburg-saildata) | main |
| Sailing GPS Map | [sailing-gps-map](https://github.com/richard-mauri/sailing-gps-map) | gh-pages |

Suite membership alone changes no runtime, login, launcher, hosting, storage or deployment behavior. Preserve each app's architecture, including Sailing GPS Map's static PWA, browser/offline storage and Cloudflare services.

### Intended use and scope

All six applications are private, noncommercial projects for the owner, friends and family. Commercial distribution, commercial product readiness and unrestricted public redistribution are not development objectives. Evaluate legal, licensing, security and architecture requirements proportionately to the actual intended use, access model and data flows. A service reachable from the public internet is not necessarily restricted to the intended audience; distinguish authenticated or otherwise restricted use from an anonymously accessible endpoint. Private/noncommercial use does not waive applicable law, licenses, attribution, redistribution conditions, privacy or source terms. Preserve existing security and per-user isolation; do not change access controls or publish data as an incidental policy change. Distinguish verified personal/guest application access from intentionally unauthenticated supporting resources (for example, approved map tiles and POI read APIs for Sailing GPS Map, health endpoints and sign-in/bootstrap resources). Document actual exceptions in the owning project's architecture; never infer anonymous access to protected application functions from those exceptions. Preserve Sailing GPS Map's established browser-local functionality.

Reuse established data sources, existing implemented capabilities and accepted architecture within the approved scope. Do not reopen settled decisions, repeat completed evaluations, invent commercial requirements or expand coverage/features without material new evidence or explicit owner direction. If a concrete obligation or risk remains, identify the actual source, affected data/use, applicable requirement and least disruptive proportionate resolution; do not turn speculative commercial concerns into additional project requirements. Material scope changes still require owner authorization.

Read the **full current merged Homepage main policy** before development. A proposal, cached copy or remembered version is not authoritative. Consumer AGENTS.md files link to it; never duplicate it. If access/provenance cannot be verified after bounded retries, stop changes/promotion; non-mutating diagnostics may continue. An explicit owner exception must be recorded in the Issue/PR; durable exceptions require a policy amendment.

This policy governs shared workflow; local docs govern app-specific architecture, builds, tests and operations. If a local rule contradicts shared policy, shared policy prevails. Identify the exact conflicting instructions and resolution; if a genuine safety, scope or authority conflict remains, report the blocker and request a specific decision. Never silently ignore NEXT or invent ambiguity.

## 2. Repository documents and agent bootstrap

Every project maintains AGENTS.md (entry point), README.md (user behavior), ARCHITECTURE.md (implemented contracts), DEVELOPMENT.md (app-specific procedures), CURRENT_WORK.md (current checkpoint). Review all five in full and all affected supporting Markdown documents. Edit documents that require correction, not unaffected documents. History belongs in Git.

### Mandatory documentation reconciliation

**NEXT and FINISH both require Markdown documentation to be up to date AND reconciled, not merely appended.** Compare the documents with each other, actual source and configuration contracts, verified GitHub state and the latest explicit owner decisions. Replace or remove superseded requirements, rejected proposals, completed steps, obsolete commands, stale version/branch/status statements and resolved problems in place. Preserve current constraints, outstanding acceptance and unresolved decisions; distinguish implemented behavior, approved work, proposals and verified deployment. Retain only history essential to current operation or preventing a known regression; Git and Issue/PR history preserve the rest. Never leave conflicting instructions and expect the next agent to infer precedence from dates or appended notes.

Reconcile the five standard documents as a set and affected supporting Markdown, including plans, API and acceptance guides. Update affected Issue/PR scope and acceptance metadata so it does not contradict the reconciled documents. Verify the resulting content and exact committed diff for cross-document consistency, current paths/links/commands, scope, source and verification evidence. Record which documents were corrected, which were checked and needed no change, and any remaining conflict or unreadable material. Any known contradiction, stale instruction, incomplete required review or unresolved inconsistency in the five standard documents or affected supporting Markdown blocks successful NEXT and FINISH unless the owner explicitly authorizes a specific documented exception. Agents must correct documentation to reflect verified implementation and owner decisions; this is mandatory documentation work within NEXT and FINISH, not new runtime scope. Do not change runtime behavior merely to make documentation consistent. If evidence or owner intent is genuinely insufficient, report the exact conflict and blocker; do not unilaterally defer it as unrelated. Passing CI is not proof of documentation reconciliation.

Every development Issue MUST include the following bootstrap, with actual PR/branch links as soon as they exist:

> Read and follow the [current Homepage suite policy](https://github.com/richard-mauri/homepage/blob/main/SUITE_DEVELOPMENT_POLICY.md). Read this Issue, its linked active PR and discussion, and the five project documents from the active branch, especially CURRENT_WORK.md. Reconcile source, commits, CI, owner decisions and next actions. Resume unfinished authorized work; disclose blockers.
>
> Active PR: (link or not yet created). Development branch: (link or not yet created).

The owner's instruction **`Read and follow <Issue URL>`** is sufficient to initiate BEGIN or recover an interrupted session. It does not authorize new scope or promotion.

CURRENT_WORK.md is persistent working memory, not an archive. Rewrite the current snapshot as work progresses rather than accumulating phase narratives. Keep one factual snapshot: objective, approved scope, Issue/PR/branch/base, implementation and affected files, decisions/owner feedback, failed approaches to avoid, verification/CI, unresolved problems, exact next action, safety constraints and approval boundary. Record material progress before moving on; commit/push checkpoint updates with the associated work, including interrupted or failed work. Do not embed secrets. Record CI evidence by actual tested SHA; a checkpoint commit does not inherit a green run from its parent. Keep terminal CI result in PR metadata if recording it in the checkpoint would trigger an endless new-head cycle; the checkpoint must direct the next agent to that exact-head evidence.

## 3. Shared execution and safety

The remote agent uses approved GitHub connector operations; the owner operates the actual Mac checkout, browser, data and services. Lack of access to that Mac, a clone or staging area alone is not a blocker. Disclose unavailable checks. Never claim a local test ran unless observed. The owner checks dirty/untracked/unpushed work before checkout and performs applicable acceptance.

Use Go for new backend services, utilities, data acquisition, conversion and CLI tools; JavaScript/HTML/CSS for browser work. No Python development or helpers without explicit owner approval. Prefer standard libraries/existing tools; new dependencies or toolchain installation/reconfiguration require demonstrated need and owner approval where toolchain changes are involved. Containers and isolated environments are permitted.

Use a new Issue-linked short-lived branch from the verified integration branch and one draft PR targeting that integration branch. Reuse the active branch/PR for related work the owner wants tested together; never repurpose unrelated or legacy branches. Reproducible bugs belong in Issues with observed/expected behavior, reproduction, build, redacted diagnostics and regression risks. Link Issues accurately; close only completed work. Separate cross-repository work or scope expansion requires approval.

### Issue-linked branch names

All six repositories, including Homepage, MUST name new Issue-linked development branches `feature/issue-N` for additive features or new requirements and `fix/issue-N` for corrective work, where N is the positive decimal number of the Issue in the owning repository (canonical regex `^(feature|fix)/issue-[1-9][0-9]*# Suite development policy

**Policy version:** 1.5.0  
**Authority:** [Homepage main](https://github.com/richard-mauri/homepage/blob/main/SUITE_DEVELOPMENT_POLICY.md)

## 1. Authority and membership

This is the sole shared development policy. Six independent applications, repositories, processes, data stores and deployment boundaries:

| Application | Repository | Integration branch |
|---|---|---|
| Homepage | [homepage](https://github.com/richard-mauri/homepage) | main |
| NewsGo | [newsgo](https://github.com/richard-mauri/newsgo) | main |
| MauriStocks | [mauristocks](https://github.com/richard-mauri/mauristocks) | main |
| ScraperGo | [scrapergo](https://github.com/richard-mauri/scrapergo) | main |
| SailingGo | [pittsburg-saildata](https://github.com/richard-mauri/pittsburg-saildata) | main |
| Sailing GPS Map | [sailing-gps-map](https://github.com/richard-mauri/sailing-gps-map) | gh-pages |

Suite membership alone changes no runtime, login, launcher, hosting, storage or deployment behavior. Preserve each app's architecture, including Sailing GPS Map's static PWA, browser/offline storage and Cloudflare services.

### Intended use and scope

All six applications are private, noncommercial projects for the owner, friends and family. Commercial distribution, commercial product readiness and unrestricted public redistribution are not development objectives. Evaluate legal, licensing, security and architecture requirements proportionately to the actual intended use, access model and data flows. A service reachable from the public internet is not necessarily restricted to the intended audience; distinguish authenticated or otherwise restricted use from an anonymously accessible endpoint. Private/noncommercial use does not waive applicable law, licenses, attribution, redistribution conditions, privacy or source terms. Preserve existing security and per-user isolation; do not change access controls or publish data as an incidental policy change. Distinguish verified personal/guest application access from intentionally unauthenticated supporting resources (for example, approved map tiles and POI read APIs for Sailing GPS Map, health endpoints and sign-in/bootstrap resources). Document actual exceptions in the owning project's architecture; never infer anonymous access to protected application functions from those exceptions. Preserve Sailing GPS Map's established browser-local functionality.

Reuse established data sources, existing implemented capabilities and accepted architecture within the approved scope. Do not reopen settled decisions, repeat completed evaluations, invent commercial requirements or expand coverage/features without material new evidence or explicit owner direction. If a concrete obligation or risk remains, identify the actual source, affected data/use, applicable requirement and least disruptive proportionate resolution; do not turn speculative commercial concerns into additional project requirements. Material scope changes still require owner authorization.

Read the **full current merged Homepage main policy** before development. A proposal, cached copy or remembered version is not authoritative. Consumer AGENTS.md files link to it; never duplicate it. If access/provenance cannot be verified after bounded retries, stop changes/promotion; non-mutating diagnostics may continue. An explicit owner exception must be recorded in the Issue/PR; durable exceptions require a policy amendment.

This policy governs shared workflow; local docs govern app-specific architecture, builds, tests and operations. If a local rule contradicts shared policy, shared policy prevails. Identify the exact conflicting instructions and resolution; if a genuine safety, scope or authority conflict remains, report the blocker and request a specific decision. Never silently ignore NEXT or invent ambiguity.

## 2. Repository documents and agent bootstrap

Every project maintains AGENTS.md (entry point), README.md (user behavior), ARCHITECTURE.md (implemented contracts), DEVELOPMENT.md (app-specific procedures), CURRENT_WORK.md (current checkpoint). Review all five in full and all affected supporting Markdown documents. Edit documents that require correction, not unaffected documents. History belongs in Git.

### Mandatory documentation reconciliation

**NEXT and FINISH both require Markdown documentation to be up to date AND reconciled, not merely appended.** Compare the documents with each other, actual source and configuration contracts, verified GitHub state and the latest explicit owner decisions. Replace or remove superseded requirements, rejected proposals, completed steps, obsolete commands, stale version/branch/status statements and resolved problems in place. Preserve current constraints, outstanding acceptance and unresolved decisions; distinguish implemented behavior, approved work, proposals and verified deployment. Retain only history essential to current operation or preventing a known regression; Git and Issue/PR history preserve the rest. Never leave conflicting instructions and expect the next agent to infer precedence from dates or appended notes.

Reconcile the five standard documents as a set and affected supporting Markdown, including plans, API and acceptance guides. Update affected Issue/PR scope and acceptance metadata so it does not contradict the reconciled documents. Verify the resulting content and exact committed diff for cross-document consistency, current paths/links/commands, scope, source and verification evidence. Record which documents were corrected, which were checked and needed no change, and any remaining conflict or unreadable material. Any known contradiction, stale instruction, incomplete required review or unresolved inconsistency in the five standard documents or affected supporting Markdown blocks successful NEXT and FINISH unless the owner explicitly authorizes a specific documented exception. Agents must correct documentation to reflect verified implementation and owner decisions; this is mandatory documentation work within NEXT and FINISH, not new runtime scope. Do not change runtime behavior merely to make documentation consistent. If evidence or owner intent is genuinely insufficient, report the exact conflict and blocker; do not unilaterally defer it as unrelated. Passing CI is not proof of documentation reconciliation.

Every development Issue MUST include the following bootstrap, with actual PR/branch links as soon as they exist:

> Read and follow the [current Homepage suite policy](https://github.com/richard-mauri/homepage/blob/main/SUITE_DEVELOPMENT_POLICY.md). Read this Issue, its linked active PR and discussion, and the five project documents from the active branch, especially CURRENT_WORK.md. Reconcile source, commits, CI, owner decisions and next actions. Resume unfinished authorized work; disclose blockers.
>
> Active PR: (link or not yet created). Development branch: (link or not yet created).

The owner's instruction **`Read and follow <Issue URL>`** is sufficient to initiate BEGIN or recover an interrupted session. It does not authorize new scope or promotion.

CURRENT_WORK.md is persistent working memory, not an archive. Rewrite the current snapshot as work progresses rather than accumulating phase narratives. Keep one factual snapshot: objective, approved scope, Issue/PR/branch/base, implementation and affected files, decisions/owner feedback, failed approaches to avoid, verification/CI, unresolved problems, exact next action, safety constraints and approval boundary. Record material progress before moving on; commit/push checkpoint updates with the associated work, including interrupted or failed work. Do not embed secrets. Record CI evidence by actual tested SHA; a checkpoint commit does not inherit a green run from its parent. Keep terminal CI result in PR metadata if recording it in the checkpoint would trigger an endless new-head cycle; the checkpoint must direct the next agent to that exact-head evidence.

## 3. Shared execution and safety

The remote agent uses approved GitHub connector operations; the owner operates the actual Mac checkout, browser, data and services. Lack of access to that Mac, a clone or staging area alone is not a blocker. Disclose unavailable checks. Never claim a local test ran unless observed. The owner checks dirty/untracked/unpushed work before checkout and performs applicable acceptance.

Use Go for new backend services, utilities, data acquisition, conversion and CLI tools; JavaScript/HTML/CSS for browser work. No Python development or helpers without explicit owner approval. Prefer standard libraries/existing tools; new dependencies or toolchain installation/reconfiguration require demonstrated need and owner approval where toolchain changes are involved. Containers and isolated environments are permitted.

). Classify policy/documentation work by purpose: new requirements use feature, correction of existing requirements or documentation uses fix. No other development prefix without owner agreement. Put descriptions in Issue/PR titles, not branch names. Before creation, validate the name, verify the Issue exists and is open in that repository (not a PR), verify the integration SHA, and check for an existing related branch/PR. Before proceeding, verify the PR head, owning repository and integration base; include a standalone `Refs #N` line (or `Closes #N` when completion is appropriate) in the PR description and link the branch/PR in the Issue bootstrap. CI may validate the same association independently.

Existing active branches/PRs at adoption, integration branches (main or gh-pages), and retained historical/archive/release branches are exempt from renaming or deletion. Record any grandfathered active PR by exact branch and PR/Issue in the owning repository's adoption evidence; never use a historical branch for new development. Legitimate non-development branches/automation are not Issue-linked development; if they need to open integration PRs, document narrowly scoped owner-approved exceptions (exact purpose and branch/PR or verified automation identity) before configuring a check. Do not allow generic prefix bypasses. No bulk renaming or deletion.

Each repository should adopt a focused PR-head naming/Issue-association CI check with positive and negative tests through separately authorized work. Inspect GitHub plan, repository settings and existing triggers before choosing enforcement. Distinguish agent pre-creation validation, CI detection, a configured required merge check, and actual branch-creation rejection; claim only verified capabilities. Do not change repository protection/settings without separate owner authorization. Consumer rollout is separate from shared policy adoption. Short names also make Pages aliases predictable: feature/issue-64 and fix/issue-66 normalize to feature-issue-64 and fix-issue-66; verify actual alias normalization/length in the owning deployment project before relying on it. Branch naming alone never authorizes a preview origin or CORS change.

### Production configuration hygiene

Do not merge temporary development-branch-specific origins, deployment hash URLs, preview tokens, temporary endpoints, test-only credentials or other ephemeral environment-specific values into production source defaults, launchers or committed operational configuration. Fixed intentional production service origins, historical Issue/PR records, explicitly synthetic test fixtures and clearly marked documentation examples are not prohibited production defaults. Any development exception must be operator-controlled, narrowly scoped, externally configured, documented, revocable and absent by default where appropriate. Preserve exact CORS allowlists, authentication and per-user isolation; do not replace exact origins with broad wildcards. No implicit authorization for another repository or live configuration.

During NEXT and FINISH inspect changed runtime source, launchers/config defaults, tests and current operational documentation for temporary development assumptions. Verify integrated normal production behavior independently of preview success before merge, with preview configuration absent where appropriate; document how temporary values are enabled and removed, and identify owner-only operational actions separately. Tests encoding obsolete temporary values are not sufficient evidence. Use focused automated regression checks in the owning repository where practical, plus semantic review; string scans alone are insufficient and must not prohibit legitimate synthetic fixtures. Record exact evidence and any limits in the PR/checkpoint. An unresolved production-source temporary dependency blocks FINISH unless the owner explicitly authorizes a specific documented exception. Do not claim live acceptance from source or CI; for policy/CI-only changes verify the diff preserves existing runtime defaults and behavior without requiring an unrelated deployment.

Before writes review actual tree, dependencies, exact base/head and intended diff. Local Git: review status (including untracked/ahead/behind), staged/unstaged diff, diff --check, exact staged paths and unpushed commits. Connector: inspect current source/head and proposed paths; verify actual committed diff/head afterward. Preserve tests and security controls; never weaken tests just to pass.

Preserve local work, subscriptions/exclusions, feeds/watchlists, preferences, accounts and per-user records, browser history/session state, offline archives, credentials/tokens, persistent data, private activity configuration, binaries, Git-private counters and DNS/Cloudflare/tunnel settings. Never expose or commit secrets/private logs or settings. Server-side authorization and per-user isolation remain mandatory where implemented; UI is not authorization. No force push, destructive reset, unsafe checkout, silent migration or unapproved deletion. Live data/auth changes, deployment, release/tag, restart and operational reconfiguration require separate explicit approval. No release-mode build scripts in ordinary development.

### Verification and recovery

Check relevant regressions, formatting/builds, or documentation content/links/paths/commands; use required GitHub CI for executable checks unavailable remotely. CI success must match the **exact latest PR head**. Missing, pending, stale or inaccessible CI is not a pass; CI does not establish owner Mac, Safari, upstream/live or tunnel acceptance.

During NEXT and FINISH the agent owns CI monitoring and correction. Use available synchronous polling/waiting until terminal results; pending CI alone is not a completion condition. For transient infrastructure failures retry at least three times where supported, with bounded increasing delays (e.g. 5/15/30 seconds), respecting rate limits. Verify remote state before retrying writes to avoid duplicate Issues/PRs/commits. If failure persists, capability/time limits prevent continuation, or a genuine permission/safety blocker exists, persist the checkpoint where possible and report the specific obstacle and required action. No background-work promises or repeated owner authorization for routine retries.

## 4. BEGIN — establish or recover

Only the owner authorizes scope. `BEGIN <project>` or an Issue bootstrap requires reading the merged policy and all five project docs in full (active branch if resuming), active Issue(s), PR description/discussion/reviews, actual source/commits, integration branch, exact head and checks. Inspect accessible owner-local divergence; otherwise assign inspection to the owner. Identify scope, tests, operational constraints and approvals before edits. Resolve conflicts against verified source and explicit owner decisions; distinguish settled choices from open decisions before proposing work.

For an interrupted authorized phase, resume the existing branch/PR from the checkpoint without another NEXT. For new work, report readiness/blockers and propose the next scoped phase. BEGIN alone does not authorize unspecified implementation or promotion.

## 5. NEXT — execute and verify

NEXT accepts the immediately preceding clearly identified proposed phase; implement it without asking again. If scope/PR truly ambiguous, ask one targeted question. Implement, test, update and reconcile affected Markdown in place under section 2, **maintain/commit/push CURRENT_WORK.md throughout**, and push to the scoped draft PR. Keep accepted related work together. Apply the production configuration hygiene review in section 3 during NEXT and record evidence and outstanding operations. Before declaring NEXT complete, verify that the five standard documents and affected supporting Markdown are current and reconciled, and that the committed/pushed checkpoint and PR metadata reflect the same state. Unreconciled documentation is a completion blocker even if CI passes; only a specific owner-authorized exception under section 2 permits deferral.

Monitor required CI, diagnose failures, correct, checkpoint, commit/push and recheck within scope until exact-head CI passes or a concrete blocker prevents continuation. Routine pending CI, failure correction or retry requires no new NEXT. Refresh and verify PR metadata with scope, changed files, risks, tests, exact base/head and CI evidence, remaining acceptance and expected semantic increment. Present the six-item checklist and complete owner handoff only as successful when required exact-head CI passes and the documentation reconciliation gate passes; otherwise report the blocker and actual status.

NEXT accepts development scope, not delivered quality or local acceptance. No merge, Issue closure, branch deletion, semantic version increment, deployment/restart/tag/release. Normal app-specific development build lineage is allowed; Git-private counters are not remotely modified. Owner-run launcher commands are not authorization to execute them.

## 6. FINISH — consolidate, verify, merge and clean

Only explicit owner FINISH for an identified PR authorizes this sequence:

1. Verify scope, integration base/head, required passing exact-head CI, owner acceptance, reviews/protection and absence of blockers. Apply the section 3 production configuration hygiene gate, including independent normal-production verification, documented removal/owner operations and any explicit owner exception. Do not bypass protection.
2. **Before merge, update AND reconcile all five standard Markdown documents and affected supporting Markdown** under section 2 into the intended integrated baseline, not just CURRENT_WORK.md. Replace or remove obsolete content and contradictory instructions rather than append a FINISH summary to them. Retain current application state, applicable regression safeguards, unresolved limits, operational constraints and outstanding work. Do not claim a merge/closure/deployment not yet observed; use PR/GitHub for those results. Document the reconciliation evidence in the PR. Any known documentation inconsistency, incomplete required read or obsolete instruction in the required documentation set blocks FINISH unless specifically excepted by the owner under section 2.
3. Runtime PRs MUST update source-controlled semantic version relative to the actual integration version: PATCH backward-compatible fix, MINOR backward-compatible feature, MAJOR breaking change (highest applicable). Update all authoritative declarations and affected cache revisions consistently; verify an already-correct increment rather than double-bump. Record classification and old/new versions in PR and checkpoint as appropriate. Docs-only changes (including policy amendments) change no app version, build counter or runtime cache revision; verify and record exemption. Policy revision is independent. FINISH authorizes these scoped metadata/checkpoint edits; other substantive changes require renewed owner acceptance.
4. Commit/push FINISH changes to the same PR. Run applicable checks and monitor/retry through passing exact latest-head CI. Reconfirm merge safety, acceptance and documentation reconciliation on the exact final head, including version/status changes made during FINISH. Stop if version/classification, safety or documentation blockers cannot be resolved.
5. Merge only the authorized PR using an allowed normal method with verified head; verify actual merge and integration result. Close only completed associated Issues and verify closure. Do not close ongoing suite coordination while consumer work remains.
6. Verify the exact head branch is integrated (ancestry, or exact merged PR head and verified squash/rebase equivalence), unchanged and has no open PR dependency or unique unmerged work. Delete only that short-lived branch without force, or verify automatic deletion. Never delete integration, retained archive/release or unrelated branches. Historical/bulk cleanup requires separate approval. If connector deletion unavailable, provide exact owner remote-delete command only for verified-safe branch; report pending. If safety cannot be verified, stop.
7. Report observed merge SHA, versions/exemption, CI, acceptance, Issue and branch results and outstanding operations. Provide safe Mac restoration below. FINISH does not authorize deployment, restart, tags/releases, other PRs, data loss or private counter changes.

### Owner Mac commands

Use actual checkout directory, branch names and commands from DEVELOPMENT.md. Use git checkout (not switch). Stop on dirty state, failure or unmerged local work. For runtime handoff inspect devbuild.sh; if it tests/builds, invoke once, no redundant standalone commands unless diagnostically necessary. Separate module checks as applicable. Docs-only handoff requires review, not build/restart. Launch/restart only with separate approval.

FINISH cleanup template (substitute actual values; omit remote checks/deletion if verified already deleted):

```bash
(
  set -e
  cd ~/projects/ACTUAL-REPO
  git status --short --branch
  if [ -n "$(git status --porcelain)" ]; then
    echo "STOP: working tree is not clean" >&2
    exit 1
  fi
  git fetch --prune origin
  git checkout ACTUAL-INTEGRATION
  git pull --ff-only origin ACTUAL-INTEGRATION
  if git show-ref --verify --quiet refs/heads/ACTUAL-BRANCH; then
    git merge-base --is-ancestor ACTUAL-BRANCH ACTUAL-INTEGRATION
    git branch -d ACTUAL-BRANCH
  fi
  test "$(git rev-parse origin/ACTUAL-BRANCH)" = "VERIFIED-HEAD-SHA"
  git merge-base --is-ancestor origin/ACTUAL-BRANCH origin/ACTUAL-INTEGRATION
  git push origin --delete ACTUAL-BRANCH
  git fetch --prune origin
  git status --short --branch
)
```

Before remote deletion reverify no open PR dependency. For squash/rebase, replace ancestry guard only with verified exact-head integration equivalence checks; never force-delete local work. If local safety cannot be established, retain it and report. Remote deletion command is mandatory when safe but connector unavailable.

## 7. Six-item reporting checklist

For development status/handoff/FINISH report a concise factual table:

| Item | Required evidence |
|---|---|
| Baseline and scope | Integration SHA, Issue, actual branch/PR/base/head and accepted scope. |
| Data safety | Preserved data/work/config; inaccessible local state and owner responsibility. |
| Documentation | Authoritative policy access; five standard docs and affected supporting Markdown reviewed in full, current and reconciled in place; exact changed/unchanged documents, removed contradictions/obsolete content, checkpoint and any remaining blocker. Review or appended notes alone do not pass. |
| Verification | Tests/docs checks, exact-head CI link/result, unverified local/live acceptance; FINISH versions/classification/exemption. Production configuration hygiene evidence: changed runtime/default/launcher/test/docs review, normal production independent of preview, enable/removal instructions, outstanding owner operations and any explicit exception. |
| Local handoff | Actual Mac commands appropriate to phase; clean-tree guard, fetch/checkout/ff-only pull, app-specific tests/build if runtime, separate launch authority; FINISH safe cleanup. |
| Promotion | Approval and observed merge, Issue, branch, deployment/tag/release status separately. |

Keep interim progress brief; do not present pending/failed verification as completed. Follow the final table with the appropriate complete copy-pasteable Mac command block.

Consumer adoption is separate scoped work; each repo links to the current merged policy and independently verifies CI and FINISH. No consumer policy copies or automated sync. Shared policy changes take effect only on merged Homepage main.
