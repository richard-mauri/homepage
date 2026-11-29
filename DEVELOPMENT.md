# Homepage development and validation

The shared Issue/branch/draft-PR, verification, six-item handoff, owner `FINISH` and branch-cleanup rules live in [current merged suite policy](https://github.com/richard-mauri/homepage/blob/main/SUITE_DEVELOPMENT_POLICY.md); read the **actual policy text** before development. Homepage's merged GitHub [main](https://github.com/richard-mauri/homepage/tree/main) remains authoritative. Verify current Issues, branches, PRs, exact head and local work before editing. The merged Homepage policy is effective for shared workflow; a policy-amendment draft does not supersede `main` before owner-authorized merge. Homepage-specific architectural boundaries are in [ARCHITECTURE.md](ARCHITECTURE.md).

## Runtime-change Mac acceptance

`./devbuild.sh` already runs `go test -count=1 ./...` and builds both macOS architectures; no separate test or build command is needed unless diagnosing a specific failure.

First check `git status --short --branch` and stop rather than overwrite uncommitted changes. For a scoped runtime-change PR the owner runs the following with its real head branch substituted:

```bash
cd ~/projects/homepage
git status --short --branch
# Stop if uncommitted changes are shown.
git fetch origin
git checkout ACTUAL-PR-BRANCH
git pull --ff-only origin ACTUAL-PR-BRANCH
./devbuild.sh
./dist/homepage-darwin-arm64 -version
./homego.sh
curl -fsS http://127.0.0.1:8787/healthz
```

`homego.sh` restarts Homepage and its dedicated tunnel: do **not** run it without separate owner authorization. `devbuild.sh` tests and compiles both macOS architectures; do not add redundant manual builds. The Apple Silicon owner Mac runs `dist/homepage-darwin-arm64`, not the Intel compatibility binary. Inspect the stamped `-version` output, then check local and https://home.themauris.org/ in Safari for desktop/mobile layout, themes, clock, four links, sessions, account behavior and independent sister services. CI cannot establish Mac/Safari, Cloudflare or live integration acceptance.

Normal development uses `./devbuild.sh` **without** a release flag. Its six-digit build counter is Git-private, monotonically increasing and independent of semantic version; never reset or commit it. `homego.sh` loads a private tunnel token and `private/activity.env`, which must stay untracked. The listener is loopback-only by default. No automated GitHub release process is implemented.

Documentation-only and policy/CI-only PRs need content, Markdown link/path, command and policy provenance review and applicable exact-head CI; they require no restart, build or Safari re-acceptance. Maintain and push [CURRENT_WORK.md](CURRENT_WORK.md) throughout development and apply the shared documentation reconciliation gate at NEXT and FINISH. After an authorized `FINISH`, use the shared policy's clean-tree-guarded restoration sequence with the exact Homepage branch; never force checkout or delete unmerged work.

## Authentication and account acceptance

For runtime changes, follow the guarded Mac build procedure above. In a fresh Safari Private window, confirm unsigned launcher clicks do not open protected applications. The four fixed Homepage recovery routes (`/launch/newsgo`, `/launch/stocks`, `/launch/sailing`, `/launch/scrapergo`) must return rejected or expired sessions to the Homepage personal/guest sign-in choice, and verified personal or guest sessions must receive valid child handoffs. An outage must show an error/retry/return path, not anonymous access. Consumer direct-entry and protected API enforcement require their own verified acceptance; health/bootstrap resources and approved public read-only map/POI endpoints are distinct from protected application functions. Do not infer deployed behavior from Homepage CI.

Verify exactly one Sign in toolbar button when signed out. Its dialog offers personal-token sign-in or Guest; a verified personal or guest session instead shows Account with verified identity and Sign out only. Personal → Guest, Guest → personal and personal → another personal transitions require successful server-side sign-out first. Both login endpoints reject an existing verified session with 409; a failed sign-out leaves identity intact. Sign-out revokes child handoffs without moving or deleting personal settings. Verify keyboard focus, Escape/close, mobile layout, themes, token error handling, parent expiry/revocation, personal renewal and per-user isolation. Guests cannot save or restore personal settings. Never expose test tokens.

## Session activity acceptance (only when affected)

Suite Management's administrator-only Session activity panel and Users & Access observations are existing advisory functionality, not a separate monitoring application. When changing these features, test on a disposable loopback instance with an isolated test data directory and disposable administrator, not live credentials or data. The helper `scripts/prepare-activity-ui-test.sh` creates a digest-only test credential in an explicitly named temporary `homepage-activity.*/data` root and refuses to overwrite an existing registry; inspect its usage before running. Verify unauthenticated/non-admin denial of the admin API, freshness/unknown status, aggregate history, and current guest/launch observations without exposing credentials or persisting per-user history. Missing reporter data remains unknown; no restart action. Actual running configuration, service report coverage and Safari behavior require owner verification.

## Toolchain and deployment

Local builds use Go/Git only; GitHub CI supplies Node.js for JavaScript syntax and recovery tests and tests the nested shared UI module. The separate Issue branch validation workflow runs on PRs targeting main (including PR description edits) using the standard-library Go checker in `scripts/branchpolicy`. Its unit tests run with the existing root Go tests; run `go test ./scripts/branchpolicy` for focused diagnostics. CI detection is not proof of a required merge gate or branch-creation rejection; shared requirements and exception authority remain in the merged suite policy. A failed build may leave the prior executable in place; verify successful build output and `./dist/homepage-darwin-arm64 -version` before any separately authorized launch. Never run `homego.sh` without restart approval. Documentation-only and policy/CI-only changes require content, reconciliation, paths/links/commands and exact-head CI checks, not a local build, restart or new Safari acceptance.

