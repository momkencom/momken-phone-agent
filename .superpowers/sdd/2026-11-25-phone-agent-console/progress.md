# SDD ledger — plan: docs/superpowers/plans/2026-11-25-phone-agent-console.md

Setup: project has no `.git`; no worktree can be created without initializing Git, which user did not request. Execute in the existing project directory; preserve existing user files and avoid commits.
Pre-flight: Task 1 produces authenticated relay status freshness; Task 3 consumes `/agent/status`. Confirmed route exists; freshness needs Task 1 update before adapter implementation.
Ruling: No Git worktree/commit workflow — project is not a Git repository and user did not authorize Git initialization; work directly in the existing project directory, with plan/ledger backups as the audit trail. Cost if wrong: no isolated rollback/branch history; mitigate with targeted edits and backups.
Task 1: complete — RED reproduced stale `lastSeen` on an authenticated idle poll; GREEN after updating `lastSeen` immediately after poll authentication. `cd server && go test ./... -count=1` passed (cmd no tests; mcp and relay passed).
Task 2: complete — isolated Next.js 16.4.6 / React 19.3.1 / Tailwind 4.3.5 console scaffolded under `console/`; shadcn/ui v4 primitives installed; IBM Plex Sans Arabic and Latin fonts bundled locally; locale direction test RED→GREEN; lint, typecheck, tests, and production build passed.
Task 3: complete — Zod allow-list validates all nine tools, rejects non-HTTPS URLs, path traversal, invalid coordinates, oversized text, extra arguments, and unknown tools. Server-only adapter reads tokens from the systemd environment, fetches health/device state, and calls Go MCP. Adapter tests cover credential isolation, status, missing tokens, MCP payload, and 32-second MCP timeout RED→GREEN. API routes created; all adapter/validation tests passed.
Task 4: complete — Overview, Devices, Tools, Activity, and Settings pages implemented; responsive sidebar/mobile sheet, locale RTL/LTR cookie persistence, light/dark/system theme, session-only activity, real status polling, tool execution UI, and confirmation dialog. UI tests cover language direction, sensitive confirmation, non-sensitive execution, offline state, and mobile navigation. `list_files` was also changed to require confirmation after a RED→GREEN safety metadata test.
Task 5: complete — `momken-phone-console.service` enabled and active on 127.0.0.1:3000; Go service remains active on 127.0.0.1:8765. Nginx routes `/mcp`, `/agent/*`, `/healthz` to Go and protects all console routes with Basic Auth. Public checks: console unauthenticated 401; authenticated console 200; status API authenticated 200 with backend online/device connected; tool catalogue lists 9 tools; healthz 200; unauthenticated MCP and agent status 401. Nginx config test passed. Credential hash stored root:www-data mode 0640; plaintext is returned to user in final message.
Final verification: `cd console && npm test -- --reporter=dot` → 8 files / 19 tests passed; `npm run lint` passed; `npm run typecheck` passed; `npm run build` passed; `npm audit` → 0 vulnerabilities. `cd server && go test ./... -count=1` → MCP and relay packages passed.
Final review: self-review (no subagent tool). Reviewed server-only credential boundary, Zod allow-list, confirmation gating, request timeout alignment, loopback-only listeners, Nginx path isolation, Basic Auth, and service hardening. No Critical or Important findings remain.
Final: minor (deferred): Authenticated end-to-end MCP tool execution from the live dashboard was not invoked during deployment because the remote action safety gate blocked the POST action. Server adapter, validation, confirmation UI, live backend/device status, and tool catalogue were verified separately; the user can initiate a tool from the console when ready.


## Follow-up — Android app management (2026-11-25)

- Added four MCP/console tools: `list_apps`, `open_app`, `install_app`, `uninstall_app`; MCP catalog now exposes 13 tools.
- Android app inventory uses `QUERY_ALL_PACKAGES` for this private sideloaded test APK; listing returns app label, package name, system-app flag, and launchability. `open_app` validates package names and launches the selected app.
- APK installation is HTTPS-only and restricted to `/apks/` on `dev.phone.momken.com`, checks redirects stay on the same host, limits download to 100 MB, and opens the installer via a notification `PendingIntent`. The app requests Android 13+ notification permission on launch and requests unknown-source install permission through a notification.
- Uninstall validates package name, blocks self-removal and system packages, and opens Android's confirmation UI through a notification. Silent install/uninstall is intentionally not claimed; it requires Device Owner/DPC enrollment.
- Console schemas reject invalid package names, self-removal, non-HTTPS URLs, and APK URLs outside the test host/path. App install/remove actions require console confirmation; Android system confirmation remains mandatory on ordinary devices.
- RED→GREEN: new Kotlin command-policy tests and console validation tests failed before tool implementation; then `cd console && npm test -- --reporter=dot` passed 8 files / 21 tests, typecheck and lint passed, `npm run build` passed, `cd server && go test ./... -count=1` passed, and `./gradlew testDebugUnitTest assembleDebug --no-daemon` passed.
- Deployed updated Go backend and Next.js console; both services active. Local health endpoint returns `ok`; local console API returns 13 tools including the four app tools. Nginx `/apks/` is a public read-only download location; `nginx -t` passed and reload succeeded.
- Built arm64 test APK v0.1.3 / versionCode 3, verified APK v2 signature, package id `com.momken.phoneagent`, and public download returns HTTP 200 with matching SHA-256.
- Deferred: OAuth 2.1 + PKCE sign-in/return-token flow, fixed device identity/enrollment, and home-screen Start/Stop + Read Only/Full Control UX remain the next phase.


## Follow-up — disconnected device recovery (2026-11-25)

- Diagnosis from Nginx access logs: the Android agent was successfully long-polling `/agent/next` every ~20 seconds from client `176.123.26.252`; requests stopped immediately after `00:53:55` local time (last request 499). Backend and console remained healthy, and authenticated relay status confirmed lastSeen was stale. This indicates the Android app process/service stopped, not a backend or reverse-proxy outage. The timing matches APK replacement; Android terminates the old process during package update.
- Added failing-first unit tests for auto-restore policy (five cases: restore on app update, restore on boot, require saved key, reject unrelated broadcasts, reject invalid endpoint). RED confirmed unresolved policy symbol; GREEN passed `./gradlew testDebugUnitTest`.
- Added `AgentAutoStartPolicy`, `AgentAutoStartReceiver` for `MY_PACKAGE_REPLACED` and `BOOT_COMPLETED`, gated on saved valid endpoint and device key. Added non-secret poll success/error diagnostics to SharedPreferences and Android logcat. `START_STICKY` remains enabled.
- Bumped Android app to v0.1.4 / versionCode 4. `./gradlew assembleDebug` succeeded. APK signature verified; SHA-256 signer matches the previous v0.1.3 APK, so this is an in-place update and retains the existing app data/pairing.
- Published `https://dev.phone.momken.com/apks/momken-phone-agent-arm64-v0.1.4.apk`; public HTTP 200, exact downloaded SHA-256 matches, size 11,851,072 bytes.
- Current phone remains disconnected until the user installs the updated APK; after installation the package-replaced receiver should automatically restart polling if the prior pairing is still saved. This device-side outcome cannot be observed until the updated APK is installed on the handset.

- Post-build verification: during final checks the handset resumed polling by itself; Nginx recorded repeated HTTP 204 long-poll responses every ~20 seconds from the same device connection. `/agent/status` and `/api/console/status` both now report `connected` with fresh lastSeen. The v0.1.4 package is published as an in-place update; the receiver ensures the service is restored after future package replacement and device reboot. The handset's installed version was not queried, so do not assume v0.1.4 is already installed.


## Follow-up — MCP tool expansion (2026-11-25)

- Reviewed the reference Android Remote Control MCP tool taxonomy and architecture. Selected five complementary features for this implementation pass: structured screen-state inspection, swipe, long-press, system Back, and system Home. The reference also includes larger feature areas (camera, location, intents, sharing, shell and expanded file APIs); these remain future work because they require separate permission and UX design.
- Added the five tools across Android AccessibilityService, AgentForegroundService dispatch, Go MCP `tools/list`, console allow-list/Zod schemas, and Arabic/English tool explorer catalog. MCP catalog now returns 18 tools.
- Structured screen state includes package, display dimensions, up to 300 visible/interactive nodes, depth capped at 24, labels/descriptions, class, bounds, and clickable/enabled/editable/scrollable flags. Gesture duration is bounded in the service and validated by the console.
- Security hardening discovered during review: previous Android command policy auto-approved sensitive reads/navigation and package operations despite console labels requiring confirmation. Changed policy to auto-approve only device info, app inventory, and launching an installed app. Screen reads, files, notifications, navigation, gestures, and install/uninstall now require an explicit phone-side notification approval; OS package confirmation remains in place.
- RED→GREEN: added failing-first MCP catalog, Kotlin command-policy, and console tool/validation tests. `cd server && go test ./...` passed; `./gradlew testDebugUnitTest` passed; `cd console && npm test` passed 8 files / 23 tests, `npm run typecheck` and `npm run lint` passed.
- Built arm64 debug APK v0.1.5 / versionCode 5 (12 MB). The APK is published at `https://dev.phone.momken.com/apks/momken-phone-agent-arm64-v0.1.5.apk`; public download returns HTTP 200 and SHA-256 is `4ce91ac3cbe4af832a768ee3709aefeab6b0c8b21b9194fae8075e3533fc412e`.
- Rebuilt and restarted `momken-phone-agent.service`; service is active. Authenticated live `tools/list` returns 18 tools. The console source catalog/validation has been updated; production console rebuild/restart and device-side invocation testing remain pending this entry.

- Production console bundle rebuilt successfully (`npm run build`) and `momken-phone-console.service` restarted; service active. Nginx console authentication gate still returns HTTP 401 to unauthenticated requests as expected.
- Post-deploy checks: both backend and console systemd services active; device relay status remained connected with fresh heartbeat after backend restart; authenticated public MCP `tools/list` returns all 18 tools; public APK URL returns HTTP 200.
- APK is an arm64 debug/test build (not a release-signed production APK). It was built on the same Gradle debug signing setup as the prior test APK. Device-side invocation of the five new operations is pending installation of v0.1.5; current connected device version has not been queried.

## Follow-up — one-time device linking, Compose control UI, and full-control MCP (2026-11-25)

- Replaced manual device-token entry with a one-time device authorization flow. Android creates a device code and S256 PKCE verifier/challenge, opens the HTTPS website authorization URL, and polls for the one-time credential after owner approval.
- Added a real bilingual website email/password sign-in page and device approval page. The configured owner email is `admin@momken.com`; password verification uses the existing console admin bcrypt hash copied to a service-only credential file. The plaintext password is never stored or returned to Android. Login sessions are in-memory, Secure/HttpOnly/SameSite=Strict cookies (20-minute expiry), CSRF protected, and rate limited to five failed attempts per source IP per five minutes.
- Added PostgreSQL database `momken_phone_agent` with pending device-pair requests and per-device credentials. Server stores only SHA-256 token hashes; the one-time raw token is returned only to the app after PKCE verification. Device revocation invalidates the token. Active token hashes are loaded into relay authentication at backend startup.
- Added Android `DeviceCredentialStore`: AES-GCM ciphertext in private SharedPreferences, non-exportable AES key in Android Keystore, no token display/edit UI, and key/ciphertext deletion on disconnect. On first v0.1.6 launch, the old v0.1.5 shared token is discarded (not migrated) so this phone must complete the new one-time web pairing and receive a unique credential.
- Replaced the old multi-field setup/approval experience with a single Jetpack Compose screen: one central Link/Start/Stop button, persistent `read_only` / `full_control` selection, Arabic/English resource localization and in-app language switch, and a secondary permissions menu. The default after linking is read-only. Stop blocks new commands; disconnect revokes and clears credentials.
- Removed per-command Android approval notifications. `ControlModePolicy` is authoritative: stopped mode denies all commands, read-only allows only inspection/read tools, full-control allows all currently supported tools. The console tool catalogue now marks all tools as not requiring a per-command confirmation. Android system consent remains mandatory for Accessibility, notifications, MediaProjection, SAF folder selection, and package installer/uninstaller.
- Expanded the MCP catalogue from 18 to 27 tools with semantic Accessibility actions (`click_element`, `focus_element`, `set_element_text`), scroll, and scoped file create/write/delete/rename/directory operations. Semantic selectors support text, content description, and Android view IDs. File operations stay inside the SAF folder chosen by the owner, reject path traversal, and cap text writes at 1 MB.
- Nginx now proxies `/device/*` to the Go backend; `/device/login` and `/device/authorize` are served by the bilingual sign-in/approval pages. The backend systemd environment points to local PostgreSQL and a service-only bcrypt hash file. Backend and console services are active.
- RED→GREEN: PostgreSQL-backed pairing lifecycle integration test covers pending authorization, login, owner approval, PKCE exchange, one-time token use, relay authentication, and revocation. Additional tests cover wrong-password rejection, unauthenticated authorization redirect, and PKCE validation. `go test ./...` passed (pairing integration run with `MOMKEN_TEST_DATABASE_URL`); Android `testDebugUnitTest` passed; console tests passed 8 files / 24 tests; TypeScript typecheck, ESLint, and Next.js production build passed.
- Live checks: website login page HTTP 200; unauthenticated authorize redirects to login; public MCP catalogue returns 27 tools; both systemd services active; the existing handset remains connected via the legacy token until the new APK is installed.
- Android v0.1.6 / versionCode 6 arm64 debug APK build completed; unit tests passed. Published `https://dev.phone.momken.com/apks/momken-phone-agent-arm64-v0.1.6.apk`, HTTP 200, downloaded SHA-256 matches source. APK signature SHA-256 matches v0.1.5 so the update can be installed in-place.

- Final UX hardening before v0.1.6 packaging: discard the legacy shared v0.1.5 token on upgrade to force per-device web pairing; stop MediaProjection screen capture whenever the owner stops or disconnects the agent; persist the Arabic/English app locale through AppCompat; extend device authorization polling to 280 seconds (within the five-minute server code lifetime).


## v0.1.6 final verification

- Final APK: `app/build/outputs/apk/debug/app-arm64-v8a-debug.apk`, package `com.momken.phoneagent`, versionName `0.1.6`, versionCode `6`, arm64-v8a split. Debug/test build, not a Play Store release.
- APK signature verified with apksigner; signer certificate SHA-256 matches v0.1.5. Public URL returns HTTP 200; downloaded file SHA-256 matches published source: `f942c1a5e93056908eb4d78af0cdda28873ea6a29802a59396e4303a083b5c54`. 
- Final Android build ran `testDebugUnitTest assembleDebug`; tests passed. Server PostgreSQL pairing integration tests and all Go packages passed. Console 8 files / 24 tests, typecheck, lint, and production build passed.
- Backend and console services active. Authenticated MCP `tools/list` returns 27 tools. Device login page returns HTTP 200; unauthenticated authorization redirects to login. Public pairing-start endpoint tested. Existing phone still reports connected using the old v0.1.5 shared token; v0.1.6 is not installed yet.
- v0.1.6 intentionally clears the legacy shared token at first launch if no per-device Keystore credential exists, so the owner completes one-time email/password web authorization and receives a unique device token. Device UI/real-world pairing cannot be verified until APK installation on the handset; `adb devices` currently shows no attached device.

## Origin validation fix (2026-11-25)

- Reproduced and fixed `/device/approve` returning `403 invalid origin` when an embedded browser supplies the same-site approval URL including `/device/approve` as its Origin value.
- Origin validation now parses and validates HTTPS + exact `dev.phone.momken.com` authority, allowing only default/443 port; endpoint path is ignored because it is not part of the web origin. Foreign hosts, insecure HTTP, deceptive suffix hosts, non-HTTPS schemes, userinfo, query and fragment are rejected. CSRF and session validation remain enforced.
- Added unit tests for same-site endpoint-path Origin and rejection of hostile/insecure origins. Updated the PostgreSQL pairing lifecycle test to send `Origin: https://dev.phone.momken.com/device/approve` on the actual approval POST.
- `go test ./... -count=1` passed; focused pairing lifecycle test with the endpoint-path Origin passed.
- Built and restarted `momken-phone-agent.service`; service active. Public HTTPS `/device/pair/start` smoke test returned HTTP 200.


## Screen capture activation fix (v0.1.7)

- Root cause: selecting `full_control` only changed a preference; MediaProjection was started only from the manual Permissions menu, so `take_screenshot` returned the generic connection/permission error without ever launching the system consent flow.
- Selecting Full control now immediately requests Android MediaProjection consent. On approval the app starts `ScreenCaptureService`, persists full-control mode, and reports readiness; on denial it safely stays in read-only mode. The mode selector can be used while the agent is running, so switching to Full control does not require stopping the agent first.
- Added Arabic and English status/error messages. Existing explicit Screen Capture permission-menu entry remains available. Android's mandatory per-session MediaProjection consent remains respected; no silent capture bypass was introduced.
- Added a policy unit test for the full-control screen-consent requirement. `momken-build -- ./gradlew testDebugUnitTest assembleDebug --no-daemon --console=plain` passed.
- Published arm64 debug/test APK v0.1.7 / versionCode 7 at `https://dev.phone.momken.com/apks/momken-phone-agent-arm64-v0.1.7.apk`; APK signature verified and matches v0.1.6 for in-place upgrade. Public download URL returns HTTP 200 and source/published SHA-256 matches.
- Real-device MediaProjection approval and live screenshot retrieval still require installation and approval on the handset; no handset is attached to the build server for automated UI verification.


## Permission UX, locale, and Device Administrator (v0.1.8)

- Fixed the Permissions menu by replacing `androidx.appcompat.app.AlertDialog.Builder` with a Compose Material 3 `AlertDialog`, avoiding the theme mismatch that could terminate the Activity. Permission destinations are dispatched separately and errors are surfaced in the app.
- Fixed language switching: persist `app_language`, apply locale in `attachBaseContext`, and recreate the Activity. This no longer depends on AppCompatDelegate locale handling in a plain ComponentActivity.
- Full-control MediaProjection flow now logs launch and result outcomes. ScreenCaptureService catches and logs startup errors and marks capture available only after the virtual display is successfully created.
- Added a user-consented Android Device Administrator receiver requesting only `force-lock`. No wipe-data, password-reset or destructive device-admin policies. Added permission center entries for runtime notifications, notification-listener access, accessibility, MediaProjection, SAF folder access, battery-optimization exemption, Device Administrator and app settings.
- `momken-build -- ./gradlew testDebugUnitTest assembleDebug --no-daemon --console=plain` passed; Kotlin compilation and unit tests passed.
- Published arm64 debug/test APK v0.1.8 / versionCode 8 at `https://dev.phone.momken.com/apks/momken-phone-agent-arm64-v0.1.8.apk`. Signature verified; signing certificate matches v0.1.7 for in-place upgrade. Source and published SHA-256 match (`9f3833764981e9f8ac0ec1113fe52bfb208fdad69a870e0fc582ffad6edba0ff`); public URL returns HTTP 200.
- No Android handset is attached to the build server, so actual on-device consent UI, device-admin activation and screenshot capture still require verification on the user's phone after update.


## OAuth 2.1 MCP authorization and Android test tools (2026-11-25)

- Implemented a first-party OAuth 2.1 authorization server in Go: RFC 9728 protected-resource metadata, RFC 8414 authorization-server metadata, dynamic client registration, Authorization Code + PKCE S256, exact redirect URI allow-listing (HTTPS or loopback HTTP), audience-bound opaque access tokens, SHA-256 token hashes in PostgreSQL, 90-second single-use authorization codes, one-hour access-token expiry, and token revocation.
- OAuth authorization is performed on Momken's first-party consent page using the configured owner email/password hash; client applications never receive the password. Sign-in attempts are rate-limited; CSRF is protected by a secure, HttpOnly, SameSite cookie. Access tokens are validated for expiry, revocation, and exact resource audience on every MCP request.
- Integrated OAuth with MCP transport. Unauthenticated requests return a protected-resource discovery challenge; tools/list filters by granted scopes and tools/call enforces each tool's required scope. Legacy MOMKEN_MCP_TOKEN remains a temporary full-scope compatibility path, but new clients should use OAuth.
- Added granular scopes: phone:read, apps:read/control/install/manage, screen:read/capture, ui:inspect/control, notifications:read, files:read/write, browser:control.
- Added three Android testing tools across MCP and the agent: get_app_info; wait_for_element (Accessibility poll up to 20 seconds, returns node metadata and bounds); wait_for_screen_change (waits for a changed MediaProjection frame up to 20 seconds and returns JPEG). Updated Android command-mode policy and OAuth scope mapping.
- Added tests first: OAuth redirect URI and scope validation, OAuth discovery metadata, MCP unauthenticated discovery challenge, scoped tool filtering and denied calls, and Android policy tests. RED confirmed the new Android commands were unavailable; GREEN: Android unit suite passed (24 tests), Go go test ./... -count=1 passed.
- Nginx now exposes only /.well-known/* and /oauth/* to the Go backend without the console Basic Auth gate; Nginx config test and reload succeeded. Backup stored under /etc/nginx/backups/.
- Backend binary v0.2.0 deployed; momken-phone-agent.service active. Public protected-resource and authorization-server metadata endpoints return HTTP 200. Dynamic client registration and the first-party authorization page were smoke-tested; PKCE token exchange, scope filtering, one-time code use, token validation, and revocation passed the PostgreSQL-backed integration test.
- Console tool catalogue and strict Zod allow-list now include all 30 tools. RED→GREEN: console tests passed 8 files / 26 tests; ESLint, TypeScript typecheck, and Next.js production build passed. momken-phone-console.service restarted and active.
- Android arm64 debug/test APK v0.1.9 / versionCode 9 built successfully; APK signer matches v0.1.8 for in-place update. Published URL returns HTTP 200 and downloaded SHA-256 matches the source APK. No physical handset is attached to the build server; visual interactions and Android system-consent flows still require on-device verification.

## OAuth approval CSRF compatibility fix (2026-11-25)

- Reproduced the browser-compatibility risk: the OAuth approval CSRF cookie used SameSite=Lax and a narrowly scoped `/oauth/authorize` path, which can be omitted by embedded/cross-site OAuth approval contexts.
- Added a dedicated CSRF-cookie constructor with Path `/oauth/`, Secure, HttpOnly, SameSite=None and consistent deletion attributes. The random double-submit token comparison remains mandatory; CSRF was not disabled.
- Added regression coverage for cookie attributes and deletion path, plus assertions in the PostgreSQL-backed authorization-code lifecycle test. RED confirmed the new helper was absent; GREEN: focused CSRF cookie test and OAuth lifecycle integration test passed.
- Full Go suite passed (`go test ./... -count=1`) including MCP, OAuth, pairing and relay packages. Rebuilt and deployed backend; `momken-phone-agent.service` active.
- Public authorization page was checked through Nginx: it returns the CSRF cookie with `Path=/oauth/; HttpOnly; Secure; SameSite=None`; browser cookie jar retained it. Actual ChatGPT approval UI still needs user confirmation after retry.

## OAuth CSRF browser compatibility fix (2026-11-25, follow-up)
- Root cause: embedded/cross-site OAuth approval clients may omit third-party cookies even when the CSRF cookie is configured with `SameSite=None; Secure`; the previous cookie-based double-submit check therefore still returned `invalid csrf token`.
- Replaced cookie-dependent double-submit CSRF with a cryptographically random, single-use nonce stored as a hash in PostgreSQL (`phone_oauth_csrf_tokens`), bound to the complete OAuth authorization request (client, redirect URI, PKCE challenge, resource, scopes and state), and expiring after 10 minutes.
- POST atomically consumes the nonce before proceeding; missing, expired, replayed, or request-mismatched nonces are rejected. No third-party cookie is required.
- Added integration coverage for approval without a Cookie header and for nonce replay rejection, plus request-binding unit coverage.
- Verification: full Go suite `go test ./... -count=1` passed; public HTTPS flow tested with a deliberately missing Cookie header passed through CSRF and reached normal credential rejection; replay returned HTTP 403.
- Deployed rebuilt backend and restarted `momken-phone-agent.service`; health endpoint returned `ok` and service remained active.

## 2026-11-25 OAuth CSRF root-cause fix (scope canonicalization)
- Investigated real nginx access logs for ChatGPT OAuth attempts. The authorize GET carries the full 13-scope list in ChatGPT's requested order. `renderAuthorize` normalizes/sorts scopes before writing hidden form inputs, but the CSRF request hash previously hashed the unnormalized GET scope string. The browser then POSTed the normalized hidden scope value, causing a deterministic hash mismatch and `invalid csrf token`.
- Added regression unit test proving identical scopes in ChatGPT order vs canonical form produce identical request hashes. RED confirmed the bug before the fix.
- Fixed `authorizationRequestHash` to canonicalize valid scopes with `normalizeScopes` before hashing; CSRF remains one-time, server-side, and bound to all OAuth request parameters.
- Updated integration lifecycle test to simulate ChatGPT's 13 requested scopes and the sorted hidden form scope; integration test passed against PostgreSQL.
- Full Go suite passed with PostgreSQL enabled: mcp, oauth, pairing, relay.
- Rebuilt and deployed backend; `momken-phone-agent.service` active and `/healthz` returned `ok`.
- Public HTTPS MCP-client diagnostic passed: DCR registration, authorize GET, POST passed CSRF and reached ordinary invalid-credentials response, replay was rejected with 403, `/mcp` returned the expected OAuth 401 challenge. Temporary OAuth client removed.

## OAuth local login, consent sessions, refresh rotation and discovery (2026-11-25)
- Replaced password collection on the OAuth consent POST with a separate first-party `/oauth/login` flow. Unauthenticated `/oauth/authorize` requests redirect to login with a strictly validated relative return target; login CSRF nonce is stored hashed, bound to that return target, expires after 10 minutes and is atomically consumed.
- Successful login creates an opaque, SHA-256-hashed PostgreSQL session with an 8-hour lifetime and sets `momken_phone_session` as Secure, HttpOnly, SameSite=Lax, Path=/ cookie. The browser resumes the original OAuth request; consent now uses that session and shows explicit Approve/Deny actions. The authorization code records the authenticated subject, not a fixed global identity.
- Added refresh-token families and hashed refresh tokens. Access tokens now expire after 10 minutes; refresh tokens expire after 30 days and rotate on every use. Reuse of an already-used refresh token revokes the entire family, invalidating all its access tokens. Revocation handles either access or refresh tokens.
- Advertised `refresh_token` grant and added path-specific protected-resource metadata discovery for `/mcp`; MCP's 401 `WWW-Authenticate` challenge now points to `/.well-known/oauth-protected-resource/mcp` derived from the configured resource audience.
- Added PostgreSQL-backed integration coverage for login resume, secure session cookie, session-based consent (no password field), refresh rotation, replay detection and family invalidation; added metadata path and MCP challenge tests. RED confirmed login-resume and path-discovery failures before implementation. Full Go suite passed: `go test ./... -count=1`.
- Deployed rebuilt backend. The first restart exposed PostgreSQL ownership of newly created OAuth tables from the integration-test role; corrected ownership of the new session/refresh tables to the service role `barakanid`, then restarted successfully. `momken-phone-agent.service` is active and `/healthz` returns `ok`.
- Public smoke tests verified authorization-server metadata advertises `authorization_code` and `refresh_token`, `/mcp` returns HTTP 401 with the path-specific resource metadata URL, the resource metadata endpoint returns the correct audience, DCR succeeds, and unauthenticated authorization resumes at the login page with CSRF and a bound return target. Temporary smoke-test OAuth clients were deleted.
- Remaining user-level verification: complete a fresh ChatGPT OAuth approval in the browser using the user's credentials; credentials were not accessed or entered by the agent.
- Final DCR compatibility adjustment: dynamically registered clients now also receive `refresh_token` in their `grant_types` declaration. Added an integration assertion; reran the complete Go suite successfully, rebuilt and redeployed. Final public DCR capability check returned `authorization_code,refresh_token`; its temporary client was deleted.

## OAuth session lifecycle hardening (2026-11-25)
- Added `/oauth/logout` POST endpoint. It revokes the current server-side session and clears the Secure, HttpOnly, SameSite=Lax browser cookie; the consent screen now includes a sign-out action.
- Successful re-authentication rotates the browser session and revokes any prior session cookie presented with the login request.
- Added bounded startup cleanup for expired login/consent CSRF nonces, expired or consumed authorization codes, expired/revoked sessions and access tokens, and expired/revoked refresh families (refresh token rows cascade with family deletion).
- Added PostgreSQL integration coverage for logout revocation/cookie clearing and previous-session invalidation on login. RED confirmed logout endpoint returned 404 before implementation; GREEN: full `go test ./... -count=1` passed across mcp/oauth/pairing/relay.
- Rebuilt and deployed backend; `momken-phone-agent.service` active and `/healthz` returns `ok`. Public smoke test confirmed logout responds 303, clears the session cookie, OAuth metadata still advertises both grant types, and MCP challenge advertises the `/mcp` protected-resource metadata URL.

## 2026-11-25 — Phone data and media tool expansion (v0.2.0)

- Created a Git baseline commit before feature work (`f404433`); the project previously had no `.git` directory. Added a `.gitignore` for local env files, keystores, build outputs, APKs and local rollback snapshots.
- Expanded the MCP catalogue from 30 to 48 tools. New tools cover selected SAF storage browsing, bounded binary upload/download, file move, MediaStore photo/video/music discovery and open/play, playlist creation, SMS search and compose, call-log search, contacts search/details/create/edit/delete, app APK export (base + split APKs ZIP), and notification long-polling.
- Added dedicated OAuth scopes for app export, file management, media read/play, SMS read/send, call-log read, and contacts read/write. `tools/list` and `tools/call` enforce these scopes; a regression test asserts the legacy owner token sees exactly 48 tools and scoped clients see only authorized tools.
- Added runtime permission declarations and a permission-center action for contacts, SMS, call history, and media. Reads fail closed when Android permissions are missing. MediaStore partial photo/video access is supported on Android 14+.
- Sensitive operations are guarded: SMS opens the native composer and never sends silently; contact creation/edit/deletion uses Android's own UI; console confirmation is required for file mutations, playlist creation, and APK export. Read-only mode remains read-only.
- File upload/download is deliberately capped at 640 KB per MCP operation to stay below relay request/response limits. APK export writes to the owner-selected SAF folder and supports split APK bundles up to 100 MB.
- Tests: Go suite passed (`mcp`, `oauth`, `pairing`, `relay`); console Vitest passed 8 files / 27 tests with 15-second test timeout, and `tsc --noEmit` passed; Android unit tests passed 6 suites / 21 tests (including control-mode policy).
- Version bumped to Android `versionCode=10`, `versionName=0.2.0`; arm64 release build started through `momken-build`.
- Not yet implemented in this tranche: WebRTC screen mirroring with audio/30fps and Auto/HD/Smooth; in-console photo/video streaming; full-size contacts/media browser screens; persistent server-push notification channel; chunked large-file transfer. Existing screenshot capture remains request/response, notifications use up to 20-second long polling, and media opens in Android apps. No live device-side permission or media test was possible because no physical phone session was connected during server-side validation.

## 2026-11-25 — v0.2.0 build and deployment

- Android arm64 release build completed successfully with `momken-build -- ./gradlew assembleRelease --no-daemon` (13m 7s). Release lint passed; compiler reported deprecation warnings only.
- Verified output metadata: `com.momken.phoneagent`, versionCode 10, versionName 0.2.0, ABI filter `arm64-v8a` only.
- Zipaligned and signed the APK using the same Android debug signing certificate as the previous v0.1.9 test APK (SHA-256 `c1022deead13e36a7dd25cd9f4555b96a0599df61ccb7dc64140b5b7b860e2ff`). `apksigner verify` passed.
- Published `https://dev.phone.momken.com/apks/momken-phone-agent-arm64-v0.2.0.apk`; public download returned HTTP 200 and downloaded SHA-256 matched the server artifact (`81472fca310c940cd27b822bb7f20e0e4a16b8b6b6cdb8647ab4f9713c22d050`).
- Built the Go backend with `momken-build -- go build -buildvcs=false -o momken-phone-agent ./cmd/phone-agent` (VCS stamping disabled because the build ran as root against a user-owned Git repository). Built the Next.js console with `momken-build -- npm run build`; production build and TypeScript checks passed.
- Restarted `momken-phone-agent.service` and `momken-phone-console.service`. Both are active; backend healthz returns `ok`; console returns HTTP 200 locally.
- Public OAuth metadata advertises authorization_code + refresh_token and all new scopes, including `media:manage`. Unauthenticated POST to `/mcp` returns HTTP 401 with the protected-resource metadata URL and the expanded scope list. Authenticated owner `tools/list` returns exactly 48 tools; new tool names are present.
- OAuth feature scopes include a separate `media:manage` grant for playlist creation, distinct from `media:play`.
- Remaining feature work: actual WebRTC screen mirroring with audio and quality presets, in-console media streaming and full-size contacts/media screens, persistent notification push, and chunked transfers for files larger than 640 KB. No real phone was connected for on-device validation; APK is published for the owner to install and grant permissions.

## 2026-11-25 — Phone Data workspace and screen capture profiles (v0.2.1)

- Added a dedicated `/phone-data` Console workspace with Arabic/English navigation and full-size views for contacts, SMS, call history, photos, videos, music, and notifications.
- Contacts view supports search, details, create/edit/delete through Android's native contact UI; sensitive changes use an explicit console confirmation and Android owner confirmation.
- SMS view supports search/read and opens a prefilled native SMS composer; it never sends silently. Call history is searchable and shows type/date/duration.
- Media view searches MediaStore and sends open/play commands to the phone. Browser-side video/audio streaming is not implemented yet.
- Added notification mirroring in the Console using repeated 20-second `wait_for_notification` long-poll requests. This is near-real-time polling, not WebSocket push.
- Added `ScreenCaptureProfile` with Auto (1280x720, JPEG 76), HD (1920x1080, JPEG 88), and Smooth (960x540, JPEG 68); dimensions preserve orientation/aspect ratio and do not upscale. Capture callback is capped at 30 fps. The permission center exposes the three quality choices; changes apply on the next MediaProjection session.
- Android version bumped to 0.2.1 / versionCode 11. The arm64 v0.2.1 APK is published at `https://dev.phone.momken.com/apks/momken-phone-agent-arm64-v0.2.1.apk`; it is signed with the same certificate as v0.1.9.
- Console: 30 tests pass, lint passes, TypeScript passes, and `next build` completed successfully with `/phone-data` included. Android unit tests passed: 24 tests across the existing and new profile suites. Console tests passed: 30 tests; lint and TypeScript passed. The v0.2.1 arm64 release build completed; APK signature matches v0.1.9, APK size is 2.0 MB, public download returned HTTP 200, and downloaded SHA-256 matches the published file. The final Next.js production build completed successfully after the last UI fixes; console service was restarted and `/phone-data` returns HTTP 200 locally. Public console access remains behind the existing Nginx auth gate.
- Still outstanding: actual WebRTC transport, browser live screen/video stream, phone playback audio capture/transport, true browser media playback, chunked large-file transfer, and live physical-device validation. Console `/phone-data` is deployed; local route returns HTTP 200 and public route is protected by the existing Nginx authentication gate (HTTP 401 without credentials). Backend and console services remain active. No connected physical phone was available for permission or device behavior testing.

## 2026-11-25 — WebRTC screen-streaming groundwork

- Started the WebRTC tranche with a dedicated `server/internal/screenstream` session-ticket registry. Each session gets independent cryptographically random device and viewer tickets; only SHA-256 digests are retained server-side.
- Tickets are role-bound (device vs viewer), single-use, expire after two minutes, and can only be revoked by the session owner. Expired sessions are opportunistically cleaned during session creation.
- Added regression tests for role separation, single-use semantics, expiry, unknown session/ticket rejection, and owner-only revocation. RED confirmed the package/API was absent; GREEN: focused tests and the complete Go suite passed.
- Ran `git diff --check`; no whitespace errors.
- Added authenticated session management endpoints: `POST /screenstream/sessions` requires a valid OAuth access token with `screen:capture` (or the legacy owner MCP token); `DELETE /screenstream/sessions/{id}` is owner-bound. The response contains separate one-time device/viewer tickets; clients must keep tickets secret.
- Added WebSocket signaling at `/screenstream/signal`. Each connection consumes a role-specific ticket exactly once. Same-origin checks are enforced, message types are allow-listed to SDP offer, SDP answer and ICE candidate, and payloads are capped at 256 KiB. A connected peer receives only the other peer's signaling messages.
- Integrated the handler into the Go service and added an Nginx WebSocket-upgrade proxy location at `/screenstream/`. Nginx syntax check and reload passed.
- Tests cover ticket role binding/replay/expiry/owner revocation, OAuth scope gating, session create/delete, valid WebSocket peer relay, replay rejection and foreign-origin rejection. Full Go suite passed (`go test ./...`).
- Deployed the rebuilt Go backend and restarted `momken-phone-agent.service`; service is active and `/healthz` returns HTTP 200. Public HTTPS checks confirmed session creation without credentials returns 401, and signaling with invalid tickets returns 401. The public route is now correctly proxied to the Go backend.
- Build environment caveat: the `momken-build` lock file was root-owned/read-only for the `barakanid` account and the shared Go cache under `/root/.cache` is not writable by that account. The lock file permissions were corrected; tests were run with an isolated temporary Go cache during this tranche. The wrapper/cache ownership should be normalized before the next Android/Go release build.
- This is signaling/session infrastructure only. **Actual mirroring is not yet functional**: Android does not yet receive the device ticket or establish a WebRTC PeerConnection; no Android MediaProjection-to-WebRTC video track, browser viewer, STUN/TURN configuration, playback-audio capture, or audio transport exists. Continue with device ticket delivery and Android/browser PeerConnection integration before claiming live mirroring.


## 2026-11-25 — Secure WebRTC device-ticket handoff

- Added device-bound session creation in the screen-stream registry. A session can be associated with the exact `device_id` of a previously paired Android agent.
- Added one-time pending ticket delivery: `GET /screenstream/device-ticket` authenticates the bearer token against active `phone_device_credentials` rows, resolves the registered device ID, and returns only that device's pending session ticket. Delivery is single-use and does not consume the WebSocket ticket; the WebSocket role claim remains a separate one-time operation. Expired sessions are discarded.
- Changed browser session creation responses to return only `sessionId`, `viewerTicket`, and `expiresAt`; the device ticket is never exposed in the browser response. Session creation accepts `device_id` in its JSON body.
- Added tests for device binding, one-time delivery, expiry, malformed request rejection, and browser/device ticket separation. The registry discards the plaintext device ticket immediately after delivery and retains only its hash for WebSocket claim. RED was confirmed when the new registry API did not compile; GREEN: focused screenstream tests, full Go suite, and race tests for screenstream/pairing passed.
- Repaired the `momken-build` lock path after confirming no process held the old lock file. Recreated the lock file with mode 0666; `momken-build -- true` now acquires it successfully.
- A full Go suite initially showed one intermittent WebSocket relay timeout; the isolated relay test passed, and subsequent full suite plus race tests passed.
- Android ticket polling and actual WebRTC peer connections are not yet implemented. No APK was rebuilt in this tranche.


## 2026-11-25 — Android WebRTC capture and signaling client

- Added `io.github.webrtc-sdk:android:150.7871.08` and an Android-side screen-stream client. The agent polls `GET /screenstream/device-ticket` with its encrypted paired-device bearer token only while an owner-approved screen-capture session is active.
- Added strict ticket/session token shape validation and secure `wss` URL construction, plus a same-origin `Origin` header. The OkHttp WebSocket sends 25-second pings to keep the backend's 90-second read deadline alive.
- Replaced the previous standalone ImageReader projection capture with `ScreenCapturerAndroid` so the single MediaProjection grant supplies the WebRTC VideoSource. The same frames are converted to throttled JPEG screenshots, preserving MCP screenshot behavior without creating a second MediaProjection.
- Added a native PeerConnection with a video track, SDP offer/answer handling, ICE candidate relay, and a queue for remote ICE candidates arriving before the remote description is set. Uses a public STUN server for initial connectivity; TURN is not configured yet.
- Added tests for secure WebSocket URL generation, loopback SSH-tunnel URL conversion, and malformed/short session ticket rejection. RED: new client/model references failed compilation before implementation; GREEN: focused tests passed.
- Full Android unit suite passed via `momken-build -- ./gradlew :app:testDebugUnitTest`. `lintDebug` ran but remains red due to 55 existing project lint errors (first reported issue is MissingTranslation for `app_name`); no lint findings were attributed to the new WebRTC files.
- No physical Android device was connected for MediaProjection, hardware encoder, ICE, or live-stream validation. Browser viewer and session-creation UI remain the next required phase; therefore no new APK has been published.


## 2026-11-25 — Browser viewer and device-scoped session creation

- Added `GET /screenstream/device` to resolve the active paired device ID from its per-device credential. For the current single-device dev deployment, the legacy relay credential may resolve the only active paired device; lookup fails closed unless exactly one active paired device exists. This avoids hardcoding or exposing the device ID to the browser.
- Added a viewer-ready handshake: the server notifies the viewer only after both device and viewer WebSockets are registered, preventing the browser's SDP offer from being dropped when the Android poll arrives later. Added server-side WebSocket ping keepalives so browser viewer sockets do not expire after the 90-second read deadline. Owner revocation now closes both active WebSocket peers immediately rather than only deleting the registry entry.
- Added `/api/console/screenstream` server routes. The server resolves the paired device using protected environment credentials, creates the owner-authorized session, returns only the viewer ticket, and supports owner-bound session revocation. No backend credentials are exposed to client JavaScript.
- Added the bilingual `/screen-mirror` console page and navigation entry. It opens the viewer WebSocket, waits for `peer-ready`, creates a receive-only Unified Plan PeerConnection, handles SDP answer and ICE, renders the remote video, and revokes the session on stop/unmount.
- Fixed Android WebRTC socket attachment ordering so the signaling socket remains available when the PeerConnection sends SDP answers and ICE candidates.
- Tests: Go full suite passed; `go test -race` passed for screenstream and pairing; tests cover peer-ready ordering, active-peer closure on revoke, role-bound tickets, malformed requests, and fail-closed legacy device resolution. Console 30 tests passed; TypeScript and ESLint passed; Next.js production build passed. Backend deployed and active; `/healthz` returned `ok`; legacy relay credential resolved the active device with HTTP 200.
- Android `:app:testDebugUnitTest` and `:app:assembleRelease` passed for version 0.2.2 (27 unit tests, zero failures). The arm64-only APK was signed with the same debug certificate as v0.2.1, published at `https://dev.phone.momken.com/apks/momken-phone-agent-arm64-v0.2.2.apk`, and the public download SHA-256 matched the published artifact (`3e9305a8f9ed8d30261f0da84097319dada63bc73e7ae681ac05e14b56c15652`). APK metadata confirms versionCode 12/versionName 0.2.2 and only `arm64-v8a` native libraries.
- Console production build passed and `momken-phone-console.service` restarted. Local `/screen-mirror` returned HTTP 200; the console API created a session (HTTP 201), returned a viewer ticket without exposing the device ticket, and revoked the session (HTTP 204). Backend health and legacy single-device resolver smoke tests passed.
- No physical phone was connected, so actual MediaProjection, hardware encoder, browser video and ICE connectivity are not yet proven. Audio and TURN remain outstanding.


## 2026-11-25 — Screen capture startup reliability and Full Control gating

- Investigated the reported app exit when granting Full Control / screen-capture permission. The build server has no connected Android device (`adb devices` is empty), so a device-side crash trace could not be collected.
- Hardened `ScreenCaptureService`: it now promotes itself to a mediaProjection foreground service before projection/WebRTC initialization, catches and logs startup failures, and broadcasts explicit started/failed/stopped status to the app.
- Changed Full Control activation so it is persisted only after the service confirms successful capture initialization. If startup fails or Android stops MediaProjection, the app falls back to Read Only and displays the returned failure detail. Added policy unit tests for failed/successful startup and manual capture behavior.
- Android unit tests passed (`:app:testDebugUnitTest`). Release ARM64 build completed for version 0.2.3 / versionCode 13. APK signed with the same Android debug keystore used by the prior test APKs; signature verified. Published at `https://dev.phone.momken.com/apks/momken-phone-agent-arm64-v0.2.3.apk`, HTTP 200, SHA-256 `e4decee34eaaf3d6639c3123e26a1c88216bd58961d54b4eb39cea5260e9eba5`.
- coturn is already installed and active on the VPS, listening on UDP/TCP 3478 and TCP/TLS 5349 at `turn.momken.com`; relay range is configured as UDP ports 49160–49200. Dynamic TURN credentials and app/browser ICE integration are still to be completed.
- No physical Android device was available for validating that the app remains open after tapping Allow; the new APK must be exercised on the paired phone and its in-app startup error/log feedback captured if it still exits.


## 2026-11-25 — TURN relay credentials and ICE integration

- Confirmed coturn was already installed and active on this VPS at `turn.momken.com`, with UDP/TCP 3478, TLS/TCP 5349, relay ports 49160–49200, and a valid TLS certificate through 2027-02-17.
- Synchronized the existing coturn `static-auth-secret` into `/etc/momken-phone-agent.env` as `MOMKEN_TURN_SHARED_SECRET` without printing or exposing the secret; env file mode is 0600.
- Added coturn REST credential generation using HMAC-SHA1, an expiry timestamp one hour ahead, and session-scoped usernames. The shared secret stays server-side. Owner-authorized browser session creation and authenticated paired-device ticket delivery each receive independent short-lived ICE credentials and TURN URLs (UDP/TCP 3478, TLS/TCP 5349).
- Updated Android WebRTC PeerConnection construction and console RTCPeerConnection construction to consume server-issued ICE servers, retaining public STUN as fallback.
- Added Go tests for coturn-compatible HMAC credentials, expiry, missing-secret behavior, browser response, and paired-device response. Go full suite passed. Android unit suite passed (32 tests); TypeScript, ESLint, console 30 tests, and Next.js production build passed.
- Backend and console services restarted successfully. Backend session smoke test returned signed TURN credentials and kept the device ticket private; revoke returned 204. Console session API returned the same shape with three TURN URLs and no device ticket; revoke returned 204. coturn DNS, TLS certificate, and listener checks passed.
- Built Android ARM64 release APK v0.2.4 / versionCode 14, signed with the same certificate as v0.2.3, published at `https://dev.phone.momken.com/apks/momken-phone-agent-arm64-v0.2.4.apk`, HTTP 200, SHA-256 `d9cad002c1c7ed7228c29c463c6c45c53c19f5c9e5252db2697b9549a8582636`.
- Internal playback audio is still outstanding. Android playback capture needs a carefully managed MediaProjection/AudioRecord architecture and runtime RECORD_AUDIO consent; it was not approximated with microphone capture. Real-device TURN/ICE behavior also remains unverified until the phone connects.


## 2026-11-25 — Persistent crash diagnostics after user reports issue persists

- User confirmed the app still exits after granting screen-capture permission in v0.2.4. Do not claim the underlying crash is fixed.
- Inspected the Activity Result, Full Control gating, foreground service, MediaProjection and WebRTC startup paths. The VPS has no connected Android device and therefore no device-side logcat/tombstone; root cause cannot yet be isolated from the server.
- Added `PhoneAgentApplication` with a default uncaught-exception handler that writes the thread and full stack trace to private app storage. Added persistent screen-capture lifecycle/event logging, including consent result, service start, service startup exception, activity resume/destroy and service stop.
- Added a visible “نسخ سجل التشخيص” action in the app to copy the last crash report and recent lifecycle events. No logs are uploaded automatically.
- Built ARM64 APK v0.2.5 / versionCode 15, verified signature, published at `https://dev.phone.momken.com/apks/momken-phone-agent-arm64-v0.2.5.apk`, HTTP 200, SHA-256 `72a58174cdbe5ab5c7e87ed2570f379a01dedbb70ebe632f7564f40fc1c2b66a`.
- Android unit tests passed after adding diagnostics (see `testDebugUnitTest`). This is a diagnostic build, not a claimed fix for the user's exit issue. Next step: user installs 0.2.5, reproduces once, reopens app, taps “نسخ سجل التشخيص”, and sends the copied report so the exact exception/native exit can be fixed.
