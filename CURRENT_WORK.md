# Current work — Homepage

## Active policy refactoring

Homepage owns the [current merged suite development policy](https://github.com/richard-mauri/homepage/blob/main/SUITE_DEVELOPMENT_POLICY.md). Main baseline `559082b81840c972894f4a8ece07521b51890366`, policy 1.6.0; Homepage app 0.1.0 unchanged.

Owner requested substantial policy simplification to support local OpenCode and remote agents. [Issue #80](https://github.com/richard-mauri/homepage/issues/80), [draft PR #81](https://github.com/richard-mauri/homepage/pull/81), branch `feature/issue-80` targeting main. Proposed policy 2.0.0 reduces 3,645 to 1,555 words (57.3%); consolidates repeated requirements, preserves section numbering, Issue/branch/PR convention, documentation reconciliation, safety, exact-head CI, approval gates and six-item reporting. Explicitly distinguishes local/remote tools and existing automatic CI/CD from separately authorized direct production operations. No policy copies. See PR #81 requirement comparison and exact-head checks; only merged main is authoritative.

AGENTS, README, ARCHITECTURE and DEVELOPMENT reviewed; their policy references and responsibilities remain compatible. CURRENT_WORK and shared policy changed. No runtime, app version, build/cache, CI configuration, GitHub settings, auth, data, consumer or deployment changes. No Mac build/restart required. Owner-local state and live services unobserved. Next: verify latest PR checks, review candidate and await explicit owner FINISH; do not merge or clean up without authorization.

## Independent outstanding coordination

PR #79 merged (policy 1.6.0). Prior pending GPS Map migration has been completed: legacy [PR #65](https://github.com/richard-mauri/sailing-gps-map/pull/65) superseded by canonical [PR #66](https://github.com/richard-mauri/sailing-gps-map/pull/66), which merged GPS Map 2.4.0. SailingGo [PR #58](https://github.com/richard-mauri/pittsburg-saildata/pull/58) merged the POI/CORS correction, and [PR #61](https://github.com/richard-mauri/pittsburg-saildata/pull/61) merged 1.21.0/v459. These are observed GitHub merges, not independent live deployment acceptance. No open consumer PRs returned during this review.

[Issue #76](https://github.com/richard-mauri/homepage/issues/76) remains open for separate consumer adoption/CI coordination. Its older rollout descriptions predate the completed migrations and merged policy 1.6.0; they are not authority for resuming superseded work. Reconcile coordination metadata and verify each consumer's current enforcement/acceptance in its separately authorized scope. Preserve prior branch histories, local unpushed work and browser-origin records. No consumer changes or historical branch cleanup authorized by #80.

## Operational handoff

Before any local checkout, guard clean tree and unpushed commits; fetch and use fast-forward-only updates. No local build, release, live configuration change or restart for this documentation-only PR. FINISH only after explicit owner approval, reconciled documents and verified required exact-head CI. Follow merged policy for safe restoration and branch cleanup.
