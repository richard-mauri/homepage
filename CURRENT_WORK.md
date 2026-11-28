# Current work — Homepage

## Baseline and active scope

Homepage is the independent Go launchpad and shared development-policy authority for six private, noncommercial applications intended for the owner, friends and family. Read the [current merged suite policy](https://github.com/richard-mauri/homepage/blob/main/SUITE_DEVELOPMENT_POLICY.md) first. Verified integration main `6be3c1396ad5c1ff997c7830bb1fcebb62bdbd55` contains policy 1.3.0; its [CI](https://github.com/richard-mauri/homepage/actions/runs/45841939549) passed. Policy 1.4.0 remains a candidate until owner-authorized FINISH and verified merge.

[Issue #74](https://github.com/richard-mauri/homepage/issues/74), [draft PR #75](https://github.com/richard-mauri/homepage/pull/75), [branch](https://github.com/richard-mauri/homepage/tree/feature/issue-74-reconcile-suite-policy): owner authorized private-use policy and mandatory in-place documentation reconciliation, including identified Homepage contradictions. Policy explicitly blocks successful NEXT/FINISH for known documentation inconsistencies unless the owner authorizes a specific exception. README, ARCHITECTURE and DEVELOPMENT now describe verified personal/guest access, separate public supporting resources, existing administrator-only advisory Session activity, and the sign-out barrier rather than obsolete candidate instructions. AGENTS remains the policy entry point. No consumer edits, runtime/access changes, app version/build/cache changes, deployment or restart.

## Verification and next action

Review exact committed Markdown diff and CI in PR #75. Actual source routes/UI were inspected at the integration SHA; CI cannot establish live telemetry configuration, user access or Safari behavior. Owner review and explicit FINISH remain required. Docs-only handoff requires no build or restart. Consumer documentation reconciliation and historical branch cleanup remain separate scoped tasks; do not infer outstanding work from superseded historical proposals.

## Operational constraints

Homepage runs on the owner's Mac with its own loopback listener, persistent per-user data and Cloudflare Tunnel. Preserve private credentials, local changes, browser/session state, data and Git-private build counters. The owner checks local divergence and reviews docs. No service restart, deployment, data/access changes or unrelated branch deletion without separate authorization. Follow DEVELOPMENT.md for app-specific procedures.
