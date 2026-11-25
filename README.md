# Momken Phone Agent

Android companion + remote MCP bridge. Native Kotlin/Compose, Android minSdk 26, arm64 release split.

## Service endpoints

- Public HTTPS base URL: `https://dev.phone.momken.com`
- MCP: `https://dev.phone.momken.com/mcp` (OAuth 2.1 protected)
- OAuth protected-resource metadata: `https://dev.phone.momken.com/.well-known/oauth-protected-resource`
- OAuth authorization-server metadata: `https://dev.phone.momken.com/.well-known/oauth-authorization-server`
- OAuth dynamic client registration: `POST https://dev.phone.momken.com/oauth/register`
- Health: `https://dev.phone.momken.com/healthz`
- Agent relay: `/agent/next`, `/agent/result`, `/agent/status`
- The Go backend binds only to `127.0.0.1:8765`; Nginx terminates TLS and reverse-proxies the domain to that loopback listener.
- The MCP bearer token and Android device bearer token are separate and must remain private.

## Android features

- HTTPS endpoint and device-key setup; default endpoint is the Momken development domain.
- Foreground service with long-poll connection to `/agent/next` and result callback to `/agent/result`.
- MCP JSON-RPC exposes 48 tools across device control, app inventory and APK export, screen inspection, notifications, selected-storage file operations, photos/videos/music and playlists, SMS, call history, and contacts.
- First-run linking uses a website email/password login, one-time device code, and S256 PKCE. The server issues a unique device credential once; the app encrypts it with AES-GCM using a non-exportable Android Keystore key. The app never displays or edits the token and never stores the account password. When upgrading from v0.1.5, the old shared manually-entered token is discarded and the owner must complete this one-time web link to obtain a unique per-device credential.
- The main screen has one Start/Stop control and two persistent permission modes: `read_only` and `full_control`. Full control is the owner's standing consent for supported MCP operations; there are no per-command approval prompts. Read-only mode rejects mutations. Android system consent dialogs (MediaProjection, Accessibility, notification access, folder selection, package installer) remain mandatory.
- Accessibility screen-tree inspection returns visible labels, resource IDs, bounds, clickable/editable/scrollable state. Semantic actions target elements by text, content description, or Android view ID instead of relying only on coordinates.
- User-selected Storage Access Framework folder access for browsing and file operations. The Android folder picker can expose internal storage, SD cards, and USB volumes supported by the device.
- Screen capture uses one Android MediaProjection grant in a foreground capture service. The same `ScreenCapturerAndroid` frames feed the WebRTC video track and a throttled JPEG buffer for MCP screenshot requests. Auto/HD/Smooth profiles bound the capture size and JPEG quality, with capture rate capped at 30 fps.
- The device owner chooses the persistent control scope in the app; the backend and Android agent enforce that scope on every command.

## Build and test

```bash
momken-build -- ./gradlew :app:testDebugUnitTest
momken-build -- ./gradlew :app:assembleRelease
cd server && momken-build -- go test ./...
```

Release APK output: `app/build/outputs/apk/release/app-arm64-v8a-release-unsigned.apk` (sign before distribution).

## Backend

```bash
cd server
go test ./...
go build -o momken-phone-agent ./cmd/phone-agent
LISTEN_ADDR='127.0.0.1:8765' ./momken-phone-agent
``

Configure `MOMKEN_DEVICE_TOKEN`, `MOMKEN_DEVICE_LINK_AUTH_EMAIL`, and `MOMKEN_DEVICE_LINK_AUTH_FILE` in the protected systemd environment file. `MOMKEN_MCP_TOKEN` remains an optional legacy owner token; new AI clients should use OAuth 2.1 and must not share the legacy token. `MOMKEN_OAUTH_ISSUER` and `MOMKEN_OAUTH_RESOURCE` default to the Momken development issuer and exact MCP resource URL. Never expose the plain HTTP listener directly to the internet.

## Permissions and privacy

- Accessibility permission is used to read visible screen elements and perform actions authorized by the selected device control mode.
- Notification access is only used by the notification tool after the user enables it.
- Files are limited to the folder the user explicitly selects through Android's document picker.
- Screen capture requires Android's system consent flow and a visible foreground-service notification. When the owner starts a screen-mirror session from the authenticated console, live video is streamed to that viewer; the MCP screenshot tool continues to return a JPEG only when requested.
- Use only on devices you own or administer with informed consent.

## Web Console

The SaaS-style web console is an isolated Next.js application in `console/`.
It includes `/phone-data`, a full-size Arabic/English workspace for searching contacts, viewing contact details, opening Android contact editors, reviewing SMS and call history, composing SMS drafts (owner confirms Send on the phone), browsing MediaStore photos/videos/music with open/play actions on the phone, and live notification mirroring over a 20-second long-poll loop. It uses Next.js App Router, TypeScript, Tailwind CSS v4, shadcn/ui v4 primitives,
Lucide icons, Zod validation, and IBM Plex Sans / IBM Plex Sans Arabic fonts.

### Local development

```bash
cd console
npm install
npm run dev
```

### Production services

- Go Agent/MCP backend: `127.0.0.1:8765` (`momken-phone-agent.service`)
- Next.js web console: `127.0.0.1:3000` (`momken-phone-console.service`)
- Public console: `https://dev.phone.momken.com/`
- Go endpoints preserved: `/mcp`, `/agent/*`, `/healthz`
- Console and `/api/console/*` are protected by Nginx Basic Auth.
- Basic Auth hash file: `/etc/nginx/.htpasswd-phone-agent-console`
- Service environment is loaded from `/etc/momken-phone-agent.env`; the console reads `MOMKEN_MCP_TOKEN` and `MOMKEN_DEVICE_TOKEN` server-side only. `MOMKEN_BACKEND_URL` is set by the systemd unit to `http://127.0.0.1:8765`.

Do not place MCP or device tokens in `NEXT_PUBLIC_*`, client-side state, browser storage,
or the repository. To rotate the console password, run `sudo htpasswd -B /etc/nginx/.htpasswd-phone-agent-console admin` and reload Nginx.

### Console checks

```bash
cd console
momken-build -- npm test
momken-build -- npm run lint
momken-build -- npm run typecheck
momken-build -- npm run build
npm audit
```


## Android app management tools

The MCP endpoint now exposes `list_apps`, `open_app`, `install_app`, and `uninstall_app`. App inventory requires `QUERY_ALL_PACKAGES` (this private sideloaded test build is not intended for Play Store distribution without a package-visibility policy review). APK installation is restricted to HTTPS files hosted under `https://dev.phone.momken.com/apks/`, downloaded with a 100 MB limit, then handed to Android Package Installer through a `FileProvider`. The owner must enable “Install unknown apps” for Momken Phone Agent and confirm the installation in Android. Uninstall is limited to non-system packages, cannot remove the Agent itself, and opens Android's system confirmation UI. A normal app cannot silently install or remove packages; silent package management requires a separately enrolled Device Owner / DPC deployment.

Previous test APK (arm64, version 0.2.1): https://dev.phone.momken.com/apks/momken-phone-agent-arm64-v0.2.1.apk

After installing the update, allow notifications when Android asks. App installation/removal requests are surfaced as Momken notifications; tapping the notification opens Android's own confirmation UI. `install_app` accepts only APK URLs under `https://dev.phone.momken.com/apks/`. `uninstall_app` refuses the Agent itself and Android system packages.


## Connection recovery update (v0.1.4)

The Android agent now restores its foreground polling service after `MY_PACKAGE_REPLACED` (app update) and `BOOT_COMPLETED` (device reboot), but only when a valid endpoint and previously saved device token exist. It records the last successful poll timestamp and non-secret connection errors in app preferences, and logs poll failures without logging the bearer token. This fixes the update lifecycle gap where Android terminates the old app process during APK replacement and the prior build had no package-replaced receiver to restart its service.


## Device linking and control modes (v0.1.6)

- The app no longer asks the owner to paste a device token. It starts a five-minute device authorization request and opens `https://dev.phone.momken.com/device/authorize?user_code=...` in the browser.
- The website asks for the configured owner email/password (`MOMKEN_DEVICE_LINK_AUTH_EMAIL`). Credentials are checked against a bcrypt hash file readable only by the backend service account. No password is returned to or stored by Android.
- The owner approves the device in the website. The app polls the token endpoint with the PKCE verifier; the server returns a one-time device token. The database stores only its SHA-256 hash. Revoking the device invalidates the server token and deletes the Android Keystore key/ciphertext.
- PostgreSQL database `momken_phone_agent` stores pending device authorization requests and active/revoked device credentials. `MOMKEN_DATABASE_URL` uses the local PostgreSQL socket; the systemd service runs as `barakanid`.
- `read_only` allows device/app information, app inventory, screen/UI inspection, screenshots, notification reads/waits, browsing/downloading from the owner-selected folder, media discovery/playback, SMS/call-log/contact reads. `full_control` adds navigation, gestures, file upload/move/delete/rename, SMS composer launch, contact create/edit/delete intents, playlist creation, and APK export. Sensitive mutations are surfaced with console confirmation and/or Android's own system UI; SMS is never sent silently. Unknown commands and all commands while stopped are denied.
- The console no longer asks for a second confirmation on each tool. The phone's selected mode is authoritative. Android itself still controls system-level permissions and installation/uninstallation confirmation.

## MCP tool catalogue (48 tools)

`get_device_info`, `get_app_info`, `list_apps`, `open_app`, `install_app`, `uninstall_app`, `export_app_apk`, `read_page`, `get_screen_state`, `take_screenshot`, `wait_for_screen_change`, `wait_for_element`, `get_notifications`, `wait_for_notification`, `list_files`, `read_file`, `browse_storage`, `upload_file`, `download_file`, `move_file`, `open_url`, `tap`, `type_text`, `swipe`, `long_press`, `press_back`, `press_home`, `click_element`, `focus_element`, `set_element_text`, `scroll`, `create_file`, `write_file`, `delete_file`, `rename_file`, `create_directory`, `list_media`, `open_media`, `play_music`, `create_music_playlist`, `search_sms`, `send_sms`, `list_call_logs`, `search_contacts`, `get_contact`, `save_contact`, `edit_contact`, `delete_contact`.

Semantic Accessibility tools match visible UI nodes by `text`, `description`, or `view_id`. Storage access is limited to the owner-selected SAF tree; SD/USB access depends on the Android picker and device. MCP file upload/download is currently capped at 640 KB per operation. Media tools use MediaStore; photos/videos and individual tracks currently open in installed Android apps rather than streaming inside the console, and playlist creation depends on the device's media provider and installed player. SMS, call history, contacts, and media reads require the corresponding Android permissions; Android may restrict SMS/call-log access depending on OS policy and default-handler status. `send_sms`, contact changes, and contact deletion open native Android UI; the owner must confirm. APK export writes base and split APKs into a ZIP in the selected folder (100 MB total cap). Notification mirroring uses the console long-poll loop (20-second waits) and the `wait_for_notification` tool; it is near-real-time polling, not a persistent push channel.

Previous test APK (arm64, version 0.2.1): https://dev.phone.momken.com/apks/momken-phone-agent-arm64-v0.2.1.apk


## Screen capture activation (v0.1.7)

Selecting Full control immediately launches Android's MediaProjection consent prompt. After approval, the app starts the foreground screen-capture service and keeps the latest frame available to `take_screenshot`; the mode remains read-only if consent is denied. The control-mode selector remains available while the agent is running. Android requires explicit user consent for each new MediaProjection session; this cannot be silently bypassed.


## Permission center and Android device administration (v0.1.8)

- Replaced the AppCompat platform dialog (which could crash under the app's non-AppCompat theme) with an in-app Material 3 Compose permission center.
- Language selection now persists an `app_language` preference and applies the locale to the Activity base context before recreation, including Arabic RTL layout.
- Full-control selection launches the MediaProjection consent activity with explicit launch/result/error logging. The capture service logs startup failures and only publishes a screenshot session after the virtual display has been created successfully.
- Permission center includes Android Accessibility, notification-listener access, runtime notification permission, MediaProjection, user-selected SAF folder access, legacy Device Administrator activation, app settings, and an optional battery-optimization exemption for reliable background operation. Every special permission is granted by the owner through Android's own UI.
- Device Administrator requests only `force-lock`; it does not request wipe-data, password reset, or other destructive policies. This legacy Android feature is not equivalent to Device Owner / full MDM enrollment. Device Owner provisioning generally requires managed-device provisioning, commonly during initial setup/factory reset.
- Previous test APK (arm64, version 0.2.1): https://dev.phone.momken.com/apks/momken-phone-agent-arm64-v0.2.1.apk


## OAuth 2.1 for AI agents (v0.2.0)

The HTTP MCP endpoint now supports the MCP OAuth authorization discovery flow:
- RFC 9728 Protected Resource Metadata at `/.well-known/oauth-protected-resource`.
- RFC 8414 Authorization Server Metadata at `/.well-known/oauth-authorization-server`.
- Public-client Dynamic Client Registration at `POST /oauth/register`; exact HTTPS callback URLs and loopback HTTP callbacks only.
- Authorization Code flow with PKCE S256, exact registered redirect URI validation, 90-second single-use authorization codes, audience-bound opaque access tokens (10-minute expiry), rotating 30-day refresh-token families, and token revocation.
- The resource owner signs in on Momken's first-party authorization page and explicitly approves the scopes requested by the AI client. No account password is shared with the client.
- Access tokens are stored as SHA-256 hashes in PostgreSQL. The MCP resource validates token expiry, revocation, and exact audience on each request.
- The legacy `MOMKEN_MCP_TOKEN` remains available temporarily for existing owner integrations; it is not needed by new OAuth clients.

Supported scopes: `phone:read`, `apps:read`, `apps:control`, `apps:install`, `apps:manage`, `apps:export`, `screen:read`, `screen:capture`, `ui:inspect`, `ui:control`, `notifications:read`, `files:read`, `files:write`, `files:manage`, `media:read`, `media:play`, `media:manage`, `sms:read`, `sms:send`, `calls:read`, `contacts:read`, `contacts:write`, and `browser:control`. The server filters `tools/list` and enforces the required scope again for every `tools/call`.

New testing tools:
- `get_app_info`: app label, package, version, install/update timestamps and launchability.
- `wait_for_element`: wait for a visible Accessibility element and return its text, ID, flags and bounds.
- `wait_for_screen_change`: wait for a changed MediaProjection frame and return that JPEG image. Requires the device owner's Android screen-capture consent.

Device policy remains authoritative: OAuth permission cannot bypass the phone's read-only/full-control mode, runtime permissions, Android Accessibility, MediaProjection consent, or Android's native confirmation UI. Screen mirroring now streams video to the console using WebRTC; internal playback audio and TURN credentials remain outstanding. Media files still open in installed Android apps rather than streaming inside the console. The capture engine supports Auto/HD/Smooth size/quality profiles and a 30 fps ceiling. APK installation remains restricted to the Momken test APK host and Android still asks the device owner to confirm installation.


## Android testing-agent enhancements (v0.1.9)

- Added `get_app_info` for installed package version and install metadata.
- Added `wait_for_element` for bounded Accessibility element polling (up to 20 seconds), returning text, ID, flags and bounds.
- Added `wait_for_screen_change` for bounded visual frame-change detection (up to 20 seconds), returning the changed JPEG frame.
- The new read-only inspection commands remain available in read-only mode; visual screen-change waiting requires full control and an active MediaProjection session.
- Previous test APK (arm64, version 0.2.1): https://dev.phone.momken.com/apks/momken-phone-agent-arm64-v0.2.1.apk

## WebRTC screen mirroring (2026-11-25)

The Go backend exposes owner-authorized short-lived screen-stream sessions (`POST /screenstream/sessions`, requiring `screen:capture`) and owner-bound revocation (`DELETE /screenstream/sessions/{id}`). Each session issues independent, single-use, role-bound device and viewer tickets with a two-minute expiry. The browser receives only the viewer ticket. The paired Android device polls `GET /screenstream/device-ticket` using its encrypted per-device credential. The console server resolves its legacy relay credential to the sole active paired device for the current single-device deployment; this lookup fails closed if multiple active devices exist. The device ticket remains unavailable to the browser. The WebSocket endpoint `/screenstream/signal` relays SDP and ICE only, validates same-origin requests, limits messages to 256 KiB, sends a peer-ready notification when both roles connect, and sends keepalive pings. Owner revocation closes both connected WebSocket peers immediately.

The Android agent uses `io.github.webrtc-sdk:android:150.7871.08`, attaches a `ScreenCapturerAndroid` video source from the owner's existing MediaProjection grant, negotiates Unified Plan SDP/ICE, and retains throttled JPEG screenshots from the same I420 frames. The console route `/screen-mirror` creates and revokes sessions and renders the incoming WebRTC video. This is video-only: internal playback audio and TURN credentials are not yet configured. The public STUN server is a connectivity aid, not a substitute for TURN on restrictive NATs. No physical Android device was connected during this implementation, so live hardware capture/encoder/ICE behavior still needs validation on the paired phone.


Latest test APK (arm64, version 0.2.5): https://dev.phone.momken.com/apks/momken-phone-agent-arm64-v0.2.5.apk


## Screen capture startup reliability (2026-11-25)

The Android app now keeps Full Control disabled until the foreground screen-capture service confirms that MediaProjection and WebRTC capture initialized successfully. Service startup errors are logged and returned to the app instead of silently leaving Full Control enabled. The service publishes its foreground notification before initializing projection/WebRTC, and the app reverts to Read Only if capture startup fails or Android stops the projection.

Latest test APK (arm64, version 0.2.5): https://dev.phone.momken.com/apks/momken-phone-agent-arm64-v0.2.5.apk


## TURN relay for WebRTC (2026-11-25)

The screen-stream backend now issues short-lived coturn REST credentials (one-hour expiry, HMAC-SHA1) from the server-only `MOMKEN_TURN_SHARED_SECRET`. The secret is synchronized with coturn's `static-auth-secret` and is not returned to either client. The owner-authorized browser session response and paired-device ticket response each include their own signed ICE server credentials. Android and the console add UDP/TCP TURN on port 3478 and TLS/TCP TURN on port 5349 alongside STUN.

The coturn service is active at `turn.momken.com`; the VPS certificate is valid through 2027-02-17 and its relay range is configured as UDP 49160–49200. TURN credential generation and browser session API smoke tests passed. Device-side ICE negotiation over TURN still requires a physical phone/network test. Internal playback audio is not implemented yet.

Latest test APK (arm64, version 0.2.5): https://dev.phone.momken.com/apks/momken-phone-agent-arm64-v0.2.5.apk


## Persistent Android crash diagnostics (2026-11-25)

Version 0.2.5 installs a process-level uncaught-exception handler and persists screen-capture lifecycle events in the app's private files directory. On the next launch, the app surfaces a previous crash and offers a one-tap copy of the crash stack trace plus recent screen-capture events. This is intended to capture the actual device-side failure if MediaProjection consent still causes the app to exit; no logs or personal content are uploaded automatically.

Latest diagnostic APK (arm64, version 0.2.5): https://dev.phone.momken.com/apks/momken-phone-agent-arm64-v0.2.5.apk
