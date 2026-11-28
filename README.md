# The Mauris — Homepage

Personal Go-powered launchpad published at https://home.themauris.org/ through its dedicated Cloudflare Tunnel. The site links to four **independent** applications:

| Card | Destination |
| --- | --- |
| Sailing Outlook | https://weather.themauris.org/ |
| Stocks | https://stocks.themauris.org/ |
| NewsGo | https://newsgo.themauris.org/ |
| ScraperGo | https://scrapergo.themauris.org/ |

The cards navigate in the current tab. When suite storage is configured, the launcher requires a verified personal or temporary guest session to open an application. A successful handoff transfers only a session-bound bearer in the destination URL fragment. The four card destinations can be overridden with `SAILING_URL`, `STOCKS_URL`, `NEWSGO_URL`, and `SCRAPERGO_URL`. The Homepage shell, sign-in resources and health/configuration endpoints do not require an account; protected application functions and user data do.

## Accounts and direct-visit recovery

When signed out, the single **Sign in** button opens a choice of **Sign in as another user** (approved personal token) or **Sign in as Guest** (temporary one-hour authenticated identity). When signed in, **Account** displays the verified identity and **Sign out** only. Both personal and guest login reject replacement of an existing verified session; a successful server-side sign-out is required before changing identities. Sign-out revokes the session and its child handoffs without copying or deleting saved settings.

Personal sessions last 12 hours. **Manage Suite → Current Session** shows the remaining time, **Renew** (extends a valid personal session to twelve hours from renewal) and **Disconnect** (server-side sign-out from the management page). Manage Suite is available to signed-in named users; user/credential administration and Session activity require administrator authorization. Guests have temporary in-browser choices, not personal account storage.

Direct visits to compatible consumer apps may recover an existing Homepage login using the fixed `/launch/newsgo`, `/launch/stocks`, `/launch/sailing` and `/launch/scrapergo` routes. The bridge validates the existing session and mints a child bearer using `POST /api/handoff/token`. Missing, expired or rejected authentication returns to Homepage's personal/guest choice; network errors offer retry/return, not anonymous access. Consumers independently enforce protected routes. Sailing GPS Map's separate browser-local functionality and explicitly approved supporting public read endpoints (SailingGo map tiles and POIs) are not anonymous access to protected suite applications. See ARCHITECTURE.md for Homepage's contract; each consumer's actual access rules belong in its own architecture document.

## Running Homepage

Homepage is a locally hosted Go application published through its dedicated Cloudflare Tunnel at https://home.themauris.org/. The server listens on `127.0.0.1:8787` by default; its health endpoint is `/healthz`. Its private tunnel and persistent account data remain on the host, never in Git.

For source requirements, exact Mac checkout, test, build, version-check and authorized launch commands, see [DEVELOPMENT.md](DEVELOPMENT.md). Developer commands are deliberately maintained there rather than duplicated in this user-facing README. The owner decides when a service or tunnel may be restarted.

## Repository reference documents

The suite-wide UI component specification and Homepage-owned Go button module are documented in [SUITE_UI_DESIGN_SYSTEM.md](SUITE_UI_DESIGN_SYSTEM.md). This is separate from the development workflow policy.

Before development, read [AGENTS.md](AGENTS.md), the [current merged suite development policy](https://github.com/richard-mauri/homepage/blob/main/SUITE_DEVELOPMENT_POLICY.md), and [CURRENT_WORK.md](CURRENT_WORK.md), and verify live GitHub state. [ARCHITECTURE.md](ARCHITECTURE.md) specifies Homepage ownership and security boundaries; [DEVELOPMENT.md](DEVELOPMENT.md) supplies Homepage-specific builds and Mac acceptance. Homepage `main` is the shared workflow authority; consumer adoption and any amendments require separate owner-reviewed PRs.

The homepage footer is rendered by the Go server with the running executable's semantic version and exact build number, matching `-version`. `/api/config` also returns those values. The version is visible even if the browser JavaScript fails or is cached.

Homepage uses the Homepage-owned shared banner package for the launchpad masthead while retaining the existing hero, application cards and session controls. Operational controls remain in a secondary toolbar; the new banner shows verified identity when the browser receives it from the established Homepage session API.

With `SUITE_DATA_DIR` configured, Homepage stores its 12-hour session state at `SUITE_DATA_DIR/auth/homepage-sessions.json`. It persists hashed session IDs and app handoff references, without writing approved personal credentials or raw session/bearer tokens. Keep that directory on persistent local storage with restrictive access. A Homepage process restart must not shorten an unexpired session, but sign-out and credential revocation still invalidate it. The service fails to start rather than silently discarding an unreadable state file; write errors are surfaced instead of reporting a successful login or logout. Existing sessions created by earlier in-memory-only versions cannot be recovered on first upgrade.\n\nThe browser assets live under `static/`. `main.go` owns HTTP setup, embedded assets, and the JSON card configuration at `/api/config`. The health check is `/healthz`. The homepage intentionally does not proxy or manage the four linked services.

## Opt-in authentication trace

For troubleshooting a premature **Sign in** display, start Homepage with `./homego.sh -trace` **only after authorizing the application restart**. The launcher passes the flag to the Homepage executable and redirects its output to `~/projects/homepage/homepage.log`. This is a temporary diagnostic option, not permanent debug logging. Normal `./homego.sh` starts without trace. The launcher **truncates** `homepage.log` on each restart: copy an important trace before restarting.

With `-trace`, Homepage logs `[AUTH-TRACE]` records for session validation requests, status codes, authentication transport (session header, app bearer or none), presence of the Homepage cookie, selected session rejection reason, and navigation/UI events reported by the Homepage browser. Events include page load, focus, page restoration, network reconnection, sign-in result, validated state, app launch and handoff result. Correlation uses an ephemeral random browser page ID, **not** a credential. Trace messages contain no raw bearer, session ID, approved token, cookie value, personal preferences or identity. The tracing endpoint `POST /api/trace` accepts only strict enumerated browser diagnostics from Homepage's origin and is unavailable without `-trace`.

After reproducing, inspect with `grep '\[AUTH-TRACE\]' ~/projects/homepage/homepage.log | tail -n 120`. Check whether the browser recorded `sessionStored=false`, whether the server returned `status=401`, and whether `reason=session_not_found`, `session_expired` or `credential_unapproved` appears. `status=200` paired with `ui_signed_out` would suggest browser UI state/race rather than server revocation. Copy only redacted trace lines when sharing diagnostics; do not share the complete private log without reviewing it first.

## Account preferences

With suite storage configured, Homepage provides separately authorized, revisioned per-user storage namespaces for NewsGo, MauriStocks and SailingGo. Each app controls its own Save/Load behavior. Personal credentials and Homepage cookies are never passed to other origins; consumers use verified parent-bound handoffs. Guests cannot save or restore personal account settings. See ARCHITECTURE.md.

## Session activity in Suite Management

The merged source includes an administrator-only **Session activity** panel at `/suite-admin`. This is an advisory section of Suite Management, not a separate monitoring application or a development objective. Its actual availability and reported service coverage depend on the running build, configured `SUITE_DATA_DIR` and each service's reporting configuration; no live acceptance is implied by the source.

Homepage sends visibility-aware browser presence and verified launch observations. The collector accepts optional server-to-server reports for Homepage, NewsGo, MauriStocks, SailingGo and ScraperGo; GPS Map is not a reporter in this five-service collector. The panel shows current/fresh/stale/unknown status, two-/fifteen-/sixty-minute observations, last report, and mean reported two-minute counts by UTC hour over seven or thirty days. The Users & Access panel can show per-user application activity and temporary guest presence/launch observations. Missing samples are unknown, not zero. Counts are advisory, not unique people or safe-restart guarantees.

The collector retains aggregate hourly history for about 30 days in `SUITE_DATA_DIR/activity/hourly.json`. In-memory session/launch observations are not stored in that history. Service-specific ingestion keys (if configured) remain server-only. No restart control, automatic restart, or new monitoring system is part of the policy update. See ARCHITECTURE.md for access and persistence boundaries and DEVELOPMENT.md for isolated acceptance.

