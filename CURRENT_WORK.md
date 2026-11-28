# Current work — Homepage

## Baseline and active scope

Homepage is the independent Go launchpad and shared development-policy authority for six private, noncommercial applications intended for the owner, friends and family. Read the [current merged suite policy](https://github.com/richard-mauri/homepage/blob/main/SUITE_DEVELOPMENT_POLICY.md) first. Verified integration main `6be3c1396ad5c1ff997c7830bb1fcebb62bdbd55` contains policy 1.3.0; its [CI](https://github.com/richard-mauri/homepage/actions/runs/45841939549) passed. The policy 1.4.0 amendment is a draft until owner-authorized FINISH and verified merge.

[Issue #74](https://github.com/richard-mauri/homepage/issues/74), [development branch](https://github.com/richard-mauri/homepage/tree/feature/issue-74-reconcile-suite-policy): owner explicitly requested proportionate private-use scope and mandatory in-place Markdown reconciliation for NEXT and FINISH. Implemented in SUITE_DEVELOPMENT_POLICY.md and this checkpoint only. No runtime, authorization, app semantic version, build counter, cache revision, dataset, deployment or consumer repository changes. Preserve settled data-source choices and existing functions; no hypothetical commercial-readiness scope.

## Verification and next action

Current merged policy and all five Homepage standard documents reviewed in full. The policy amendment replaces affected rules in place and makes documentation reconciliation a completion/merge gate. Check actual committed diff, links, consistency and exact-head CI in the linked draft PR on Issue #74. No local build or restart for docs-only changes. Await owner review and explicit FINISH; no promotion yet.

Existing unrelated Homepage runtime documentation debt remains outside this scoped policy amendment: README and ARCHITECTURE contain historical Issue #60 candidate/merged auth and activity descriptions; DEVELOPMENT contains superseded identity-switch acceptance text alongside the later sign-out barrier. Do not use obsolete instructions as current requirements. A separately authorized runtime documentation reconciliation must verify source and replace these statements, not append to them. Consumer documentation adoption/reconciliation and historical branch cleanup are separate scoped work. No earlier consumer issue is presumed pending solely from an old checkpoint.

## Operational constraints

Homepage runs on the owner's Mac with its own loopback listener, persistent per-user data and Cloudflare Tunnel. Preserve private credentials, local changes, browser/session state, data and Git-private build counters. The owner checks local divergence and reviews docs. No service restart, deployment, data/access changes or unrelated branch deletion without separate authorization. Follow DEVELOPMENT.md for app-specific procedures.
