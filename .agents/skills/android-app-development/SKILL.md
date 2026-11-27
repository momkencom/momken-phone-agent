---
name: android-app-development
description: Use when an AI agent needs to implement, build, install, or validate an Android app using the Momken development environment and paired Phone Agent MCP device.
---

# Android App Development Skill

## Development loop
1. Read the repository AGENTS.md and existing project conventions before changing code.
2. Preserve all pre-existing and uncommitted work. Never reset, clean, or overwrite unrelated changes.
3. For behavior changes, write a failing regression test first, implement the smallest safe change, then run focused tests.
4. Build with the project's Gradle wrapper directly. Do not use momken-build or GitHub CI.
5. Build the development flavor, not production, unless the user explicitly requests a production release.
6. Keep ABI output aligned with the user's target device. For Momken Phone Agent, arm64-v8a is the required device ABI.
7. Verify the APK package, version, ABI, signature, size, and SHA-256 before publishing a test artifact.

## Device verification with MCP
- Connect to the authorized development MCP endpoint through OAuth.
- Check device model / Android version and target app package/version.
- Install only the user-approved development APK with install_app. Android's package installer confirmation must be completed by the owner.
- Use android_dev_workflow for launch → wait → inspect → interact → verify → screenshot sequences.
- Prefer Accessibility selectors and bounded waits over coordinates or fixed sleeps.
- Inspect the final state using get_screen_state and read_page; capture screenshots for visual evidence.
- In ChatGPT, send screenshots using the MCP Apps viewer's Send screenshot to this chat action so image blocks are added to the active conversation.

## Reporting
Report the exact dev build version and artifact URL, test commands and outcomes, target device/version, actions actually performed, screenshot evidence, and any owner confirmation still required. Do not claim installation or runtime validation until it has actually happened.

## Environment safety
- Development domain: dev.phone.momken.com.
- Keep production domain, services, database, APK directory, and signing configuration untouched during development work.
- Publish test APKs only under the development-only /apks/dev/ path.
- Do not commit or push unless explicitly asked.
