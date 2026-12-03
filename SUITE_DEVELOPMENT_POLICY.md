# Suite development policy

**Policy version:** 2.0.0  
**Authority:** [Homepage main](https://github.com/richard-mauri/homepage/blob/main/SUITE_DEVELOPMENT_POLICY.md)

## 1. Authority and membership

Homepage main owns this single policy for six independent repositories under `richard-mauri`: Homepage (`homepage`), NewsGo (`newsgo`), MauriStocks (`mauristocks`), ScraperGo (`scrapergo`), SailingGo (`pittsburg-saildata`), all integrating into `main`; Sailing GPS Map (`sailing-gps-map`) integrates into `gh-pages`.

Before development, retrieve and read the **complete current merged policy**. Never rely on copies, cached text or proposed amendments. If unavailable after bounded retries, stop changes/promotion; read-only diagnostics may continue. The shared policy governs workflow; project documents govern implementation and operations. Report contradictions; explicit owner exceptions must be specific and recorded in the Issue/PR; durable exceptions require a merged policy amendment.

These are independent, personal, noncommercial applications for the owner, family and friends. Preserve architecture, data, access, licensing/attribution and deployment boundaries. Apply requirements proportionately to actual use; do not invent commercial requirements or infer access permission from public reachability. Document intentional public resources and browser-local functionality in the owning architecture. Do not expand scope or reopen accepted decisions without material evidence or owner approval.

## 2. Documentation and recovery

Read all five standard documents in full from the active branch:

| Document | Responsibility |
|---|---|
| AGENTS.md | Bootstrap and policy link |
| README.md | User behavior |
| ARCHITECTURE.md | Implemented contracts |
| DEVELOPMENT.md | Build, test, acceptance and operational procedures |
| CURRENT_WORK.md | Current factual checkpoint |

Read affected supporting documents and the linked Issue, PR, discussion and reviews. Reconcile them against source, GitHub, tests and explicit owner decisions. At NEXT and FINISH, replace obsolete or contradictory material **in place**, not by appending competing instructions. Edit only affected documents; preserve unresolved acceptance and constraints. Update Issue/PR metadata consistently. Incomplete review or unresolved documentation contradictions block completion unless specifically excepted by the owner. Git and Issue/PR history retain history; do not change runtime behavior merely to match documentation.

Every development Issue includes this bootstrap, with actual branch/PR links as soon as available:

> Read and follow the [current Homepage suite policy](https://github.com/richard-mauri/homepage/blob/main/SUITE_DEVELOPMENT_POLICY.md). Read this Issue, its linked active PR and discussion, and the five project documents from the active branch, especially CURRENT_WORK.md. Reconcile source, commits, CI, owner decisions and next actions. Resume unfinished authorized work; disclose blockers.
>
> Active PR: (link or not yet created). Development branch: (link or not yet created).

Maintain CURRENT_WORK.md as one snapshot: scope, Issue/PR/base/head, changes, decisions, failed approaches, tests, blockers, next action and approval boundary. Commit/push progress and interrupted work throughout an authorized phase. Link exact-head CI in PR metadata rather than repeatedly changing the checkpoint to record a new head. Never include secrets.

## 3. Shared execution and safety

**Engineering.** Prefer Go, standard libraries, Bash, existing tools, Docker where appropriate, and JavaScript/HTML/CSS for browser work. Standardize, abstract and reuse Go modules and CSS; diagnose root causes. No Python development/helpers or toolchain installation/reconfiguration without owner approval; justify new dependencies. Preserve tests and security controls.

**Execution environment.** Local agents may use filesystem, Git, GitHub CLI/API and approved development builds/tests; remote agents use available approved connectors. Identify target repository explicitly for every cross-repository operation. Inspection is allowed; modifications require separately approved scope. Inspect actual checkout, untracked/dirty files, staged/unstaged changes, unpushed commits and divergence before writing or checkout. If inaccessible, assign those checks to the owner; unavailable local access alone is not a blocker. Verify exact base/head, intended paths, diff and committed result; never overwrite owner work.

**Data and operations.** Preserve accounts, permissions, server-side authorization, personal/Guest isolation, settings, subscriptions, archives, browser-origin data, operational datasets, credentials, binaries, private counters, DNS/tunnel and live configuration. Do not expose private data/logs or commit secrets. No force push, destructive reset/checkout, silent migration, unapproved deletion or release-mode build during development. Separate approval is required for live data/auth/config changes, direct deployments, production launch/restart, tags/releases and repository protection/settings changes. Existing automated GitHub Actions/Cloudflare triggers remain intact; verify their effects before an authorized push/merge and report observed deployment separately. If a trigger would exceed approved scope, stop.

**GitHub workflow.** Use an open owning-repository Issue and one short-lived branch/draft PR targeting the verified integration branch. Canonical names: `feature/issue-N` (new feature/requirement) or `fix/issue-N` (correction); regex `^(feature|fix)/issue-[1-9][0-9]*$`. Verify Issue existence, base/head, owning repository and existing related work; reuse the authorized PR. Include standalone `Refs #N` or `Closes #N` in PR and reciprocal links in Issue. Bugs include reproduction, expected/actual, build, redacted evidence and regression risk. No active legacy-name exception. Historical/integration/archive/release branches are outside this rule; legitimate nondevelopment automation exceptions need narrow documented owner approval. Each repository independently validates naming/Issue association with positive/negative tests when authorized; distinguish CI detection, required merge checks and actual branch-creation enforcement.

**Exceptional branch migration.** Noncanonical active work blocks development/FINISH. With separate owner approval, verify Issue, head, base, reviews, CI, dependencies, local divergence and destination. Use verified-safe rename or create the canonical branch at identical old head and link a replacement draft PR; preserve discussion and review evidence without transferring approvals implicitly. Verify replacement then supersede old PR; retain old branch until safe cleanup is separately approved. Verify actual preview alias, isolation and browser-origin records; do not silently transfer data or credentials. No bulk changes or lost commits.

**Production hygiene.** No temporary branch/preview URLs, tokens, endpoints, credentials or environment-specific values in production defaults, launchers or committed operational configuration. Fixed production origins, historical records, marked examples and synthetic fixtures are legitimate. Development exceptions must be externally configured, narrow, revocable and documented, absent by default where appropriate. Canonical preview origins require separate approval and verified exact HTTPS project/branch-pattern trust, alias normalization, contributor/deployment access, lifecycle/revocation, authentication and isolation; no broad CORS wildcards. Test allowed/denied origins and verify ordinary production independently of preview, with temporary configuration absent. At NEXT/FINISH review source, defaults, launchers, tests and docs semantically; record enable/removal steps and owner operations. Unresolved temporary production dependencies block FINISH absent explicit documented exception.

**Verification.** Run applicable tests/builds, formatting, documentation/link/command and regression checks. Required CI must pass on the **exact latest PR head**; pending, missing, stale or inaccessible results are not passing. CI cannot establish Mac, Safari or live acceptance. Monitor and correct CI within authorized scope without another NEXT; retry transient failures at least three times where supported with bounded increasing delays, respecting rate limits. Verify remote state before retrying writes. On genuine blockers or capability limits, persist the checkpoint and report concrete next action. Never promise background work or claim unobserved checks.

## 4. BEGIN — establish or recover

`BEGIN <project>` or `Read and follow <Issue URL>`: perform bootstrap, inspect source, current integration SHA, active Issue/PR/branch/head/checks, local divergence and scope. Inventory noncanonical active work. Resume an interrupted authorized phase without a new NEXT; otherwise propose the next scoped phase and report readiness/blockers. BEGIN does not authorize unspecified implementation or promotion.

## 5. NEXT — implement and verify

NEXT authorizes the preceding identified phase. Implement, test, reconcile documentation (§2), apply production hygiene (§3), commit/push checkpoints and scoped changes to the draft PR. Monitor/fix CI to passing exact head or report a concrete blocker. Keep related accepted work together; no unrelated expansion or repeated permission requests for routine retries. Update PR scope, changed paths, risks, evidence, remaining acceptance and expected semantic increment. Provide the six-item handoff (§7) only as successful when documentation and CI gates pass. NEXT is not owner acceptance; no merge, Issue closure, branch deletion, semantic version bump or direct production operation. Normal development build lineage is allowed; do not remotely alter private counters.

## 6. FINISH — integrate and clean

Only explicit owner FINISH for the identified PR permits promotion:

1. Verify authorized scope, base/head, owner acceptance, reviews/protection, documentation reconciliation and production hygiene; resolve blockers without bypassing protections.
2. Reconcile documents to the intended integrated baseline before merge. For runtime changes increment semantic version from actual integration version: PATCH fix, MINOR compatible feature, MAJOR breaking change (highest applicable); align declarations/cache revisions without double bump. Docs-only/policy changes alter no app version, build or cache revision. Policy version is independent.
3. Commit/push final changes; recheck exact-head CI, acceptance and gates. Merge only the verified authorized head; verify integration, close only completed Issues, and record actual results.
4. Delete only the integrated, unchanged short-lived branch after verifying ancestry or exact-head squash/rebase equivalence, no unique work/dependencies, and local safety. Verify automatic deletion or provide exact safe owner commands if unavailable. Retain historical/unrelated branches. No force deletion.
5. Restore owner checkout safely: actual project path/branch, clean-tree and unpushed-work guard, fetch, `git checkout` integration, fast-forward-only pull, verified-safe local/remote branch cleanup. Stop on divergence, dirty state or failed safety check. Provide copy-paste commands; use DEVELOPMENT.md for applicable app builds/tests (invoke `devbuild.sh` once if it already tests/builds). Docs-only work needs no Mac build/restart. FINISH does not authorize direct production operations, unrelated PRs or data loss.

## 7. Six-item reporting checklist

| Item | Required evidence |
|---|---|
| Baseline and scope | Integration SHA, Issue, PR, branch, base/head, accepted scope |
| Data safety | Preserved work/data/config/security; inaccessible state |
| Documentation | Live policy and full required reads; reconciled/unchanged docs, removed contradictions, checkpoint, blockers |
| Verification | Tests, exact-head CI link/status, acceptance/limits, production hygiene and FINISH version/exemption |
| Local handoff | Actual guarded commands, outstanding owner checks/operations |
| Promotion | Explicit approval and observed merge, closure, cleanup, deployment/tag/release separately |

Report factual status, not inferred success. Provide applicable guarded Mac command block after the table. Keep interim updates brief. Policy amendments become authoritative only when merged into Homepage main; consumer changes require independent authorized scope.
