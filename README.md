<div align="center">

# Momken Phone Agent

**Connect AI agents to real Android devices through the Model Context Protocol (MCP).**

[Website](https://phone.momken.com/) · [Arabic README](README.ar.md) · [GitHub](https://github.com/momkencom/momken-phone-agent)

[![License: PolyForm Noncommercial 1.0.0](https://img.shields.io/badge/License-PolyForm_Noncommercial_1.0.0-blue.svg)](LICENSE)

</div>

Momken Phone Agent is an Android development and QA platform made up of a native Android companion, a Go MCP/OAuth backend, and a Next.js web console. It lets an authorized AI client inspect and interact with a paired physical Android device using a bounded set of development-lab tools.

## What it includes

- **Android companion** — Kotlin and Jetpack Compose app with device pairing, a foreground agent service, and owner-controlled permission modes.
- **Go MCP server** — JSON-RPC tools, OAuth 2.1 authorization, device pairing, command dispatch, and screen-frame relay.
- **Web console** — Next.js interface for device status, screen viewing, MCP integrations, activity, and tool execution.
- **Android UI automation** — Accessibility-based inspection and semantic actions, gestures, app launch, Chrome navigation, screenshots, and bounded workflows.
- **Deployment tooling** — guided Ubuntu/Debian installer, Docker Compose services, Nginx configuration examples, and Android build scripts.

## How it works

1. The device owner installs the Android companion and links the device through the web flow.
2. An AI client connects to the MCP endpoint and completes OAuth authorization.
3. The owner selects the device's persistent `read_only` or `full_control` mode.
4. The agent invokes supported MCP tools; the backend and Android companion enforce the granted scopes and device mode.

The Android app does not hand the account password to an AI client. Device credentials are unique per device and protected by Android Keystore.

## Capabilities

The current MCP development-lab catalogue contains 22 tools:

`android_dev_workflow`, `get_device_info`, `list_apps`, `get_app_info`, `open_app`, `open_chrome`, `install_app`, `read_page`, `get_screen_state`, `wait_for_element`, `click_element`, `focus_element`, `set_element_text`, `scroll`, `tap`, `type_text`, `swipe`, `long_press`, `press_back`, `press_home`, `take_screenshot`, and `wait_for_screen_change`.

Tools cover device and app inventory, launching apps, installing supported APKs, browser navigation, Accessibility inspection and interaction, gestures, screenshots, screen-change waits, and workflows containing up to 10 selected actions.

## Permission model and safety

- `read_only` permits supported device/app information and screen/UI inspection.
- `full_control` additionally permits supported app and UI actions.
- The selected mode is enforced by the backend and Android agent; OAuth scopes do not override it.
- Android system consent remains mandatory for features such as Accessibility and MediaProjection screen capture. Android's package installer also requires owner confirmation.
- A visible on-device indicator identifies AI-agent activity while commands are running.
- The development-lab API excludes personal-data access, notification-content reading, media-library access, arbitrary file browsing, app uninstall, and APK export.
- Use the software only on devices you own or are authorized to administer, with informed consent.

## Hosted service

The hosted service is available at:

- Website and console: [https://phone.momken.com/](https://phone.momken.com/)
- MCP endpoint: [https://phone.momken.com/mcp](https://phone.momken.com/mcp)
- Health endpoint: [https://phone.momken.com/healthz](https://phone.momken.com/healthz)

The MCP endpoint uses OAuth 2.1. See the service's OAuth discovery metadata at `/.well-known/oauth-protected-resource` and `/.well-known/oauth-authorization-server`.

## Self-hosting

The repository includes a guided installer for Ubuntu/Debian. Review the script and configuration before running it on a server.

```bash
git clone https://github.com/momkencom/momken-phone-agent.git
cd momken-phone-agent
sudo ./install.sh
```

The installer guides configuration of the public HTTPS URL, Momken Identity issuer, registered OAuth client credentials, and optional TURN settings. It provisions the required services and configuration while preserving the existing PostgreSQL database on upgrades. Register the callback URI below in Momken Identity, adjusting the hostname if needed:

```text
https://phone.momken.com/identity/callback
```

Useful installer options:

```bash
sudo ./install.sh --check
sudo ./install.sh --force
sudo ./install.sh --skip-nginx
sudo ./install.sh --with-android
```

Do not commit `.env`, `.secrets/`, OAuth credentials, device tokens, signing keys, or keystores.

## Build and development

### Backend

```bash
cd server
go test ./...
go build -o momken-phone-agent ./cmd/phone-agent
```

### Web console

```bash
cd console
npm install
npm run dev
npm test
npm run typecheck
npm run lint
npm run build
```

### Android

```bash
./scripts/build-android.sh prod
```

Use `./scripts/build-android.sh play` for the Play Store AAB when the required signing configuration is securely available. Never commit signing credentials.

On Momken development hosts, serialize heavy builds with `momken-build -- <command>` where applicable. The repository also includes `bash scripts/test-installer.sh` for installer smoke testing.

## Repository layout

| Path | Description |
| --- | --- |
| `app/` | Native Android companion (Kotlin/Compose) |
| `server/` | Go MCP server, OAuth, pairing, and agent relay |
| `console/` | Next.js web console |
| `scripts/` | Installer, Android build, and test scripts |
| `deploy/` | Deployment templates and reverse-proxy examples |
| `.agents/` | Agent and Android development guidance |

## Contributing

Issues and pull requests are welcome. Please avoid including secrets, personal data, device credentials, production logs, or screenshots containing private information in reports. For security-sensitive issues, contact the maintainers privately rather than publishing exploit details.

## License and commercial use

This project is licensed under the **PolyForm Noncommercial License 1.0.0**. You may use, study, modify, and redistribute the software for purposes permitted by that license, provided you preserve the required notices and license terms.

**Commercial use is not granted by this license.** For commercial licensing or other permissions beyond the PolyForm Noncommercial terms, obtain prior written permission from the copyright holder.

This is source-available software, not an OSI-approved open-source license. See [LICENSE](LICENSE) for the complete terms. Third-party dependencies and assets remain subject to their respective licenses.
