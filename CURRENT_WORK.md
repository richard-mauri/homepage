# Current work — Homepage

## Baseline

Homepage is the independent Go launchpad and shared development-policy authority for six private, noncommercial applications intended for the owner, friends and family. Read the [current merged suite policy](https://github.com/richard-mauri/homepage/blob/main/SUITE_DEVELOPMENT_POLICY.md) before development; verify the actual integration state in GitHub.

The policy 1.4.0 baseline prepared in [PR #75](https://github.com/richard-mauri/homepage/pull/75) for [Issue #74](https://github.com/richard-mauri/homepage/issues/74) requires proportionate assessment of actual use, preservation of established decisions and mandatory in-place Markdown reconciliation for NEXT and FINISH. Known contradictions block successful completion unless the owner explicitly authorizes a specific exception. The standard Homepage documents distinguish verified personal/guest access from public supporting resources, describe existing administrator-only advisory Session activity and require sign-out before switching identity. This is a documentation-only change: application version 0.1.0, build counters, cache revisions and runtime/access behavior unchanged. See PR #75 for exact-head verification and integration/closure evidence.

## Outstanding work

No further implementation is authorized by this policy revision. Consumer documentation reconciliation and historical branch cleanup are separate scoped tasks. Verify current consumer Issues and PRs rather than infer pending requirements from historical proposals. Actual running telemetry configuration, deployed builds and Safari behavior have not been verified by this documentation work.

## Operational constraints

Homepage runs on the owner's Mac with its own loopback listener, persistent per-user data and Cloudflare Tunnel. Preserve private credentials, local changes, browser/session state, data and Git-private build counters. The owner checks local divergence and reviews docs. No service restart, deployment, data/access changes or unrelated branch deletion without separate authorization. Follow DEVELOPMENT.md for app-specific procedures.
