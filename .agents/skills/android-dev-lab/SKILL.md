---
name: android-dev-lab
description: Use when an AI agent needs to operate Momken Phone Agent MCP as a remote Android development, debugging, or QA lab, including device inspection, app launch, UI automation, screenshots, and bounded workflows.
---

# Android Dev Lab Skill

## Preconditions
- Connect to the user's authorized Momken Phone Agent MCP server using OAuth.
- Confirm the intended environment (development by default) and target device.
- Check device status, control mode, and the granted scopes. Never assume Full Control.
- The phone owner's Android permissions and confirmation dialogs are authoritative.

## Tool selection
Use `android_dev_workflow` for a compact, deterministic sequence of up to 10 actions. Each step has:
- `tool`: one of the explicitly supported Android MCP tools.
- `arguments`: that tool's normal argument object.

Supported step tools: `get_device_info`, `list_apps`, `get_app_info`, `open_app`, `open_chrome`, `install_app`, `read_page`, `get_screen_state`, `wait_for_element`, `click_element`, `focus_element`, `set_element_text`, `scroll`, `tap`, `type_text`, `swipe`, `long_press`, `press_back`, `press_home`, `take_screenshot`, `wait_for_screen_change`.

Example: launch an app, wait for its home screen, inspect it, and capture evidence in one MCP call:

```json
{
  "steps": [
    {"tool": "open_app", "arguments": {"packageName": "com.example.app"}},
    {"tool": "wait_for_element", "arguments": {"selector": "text", "value": "Home", "timeoutMs": 10000}},
    {"tool": "get_screen_state", "arguments": {}},
    {"tool": "take_screenshot", "arguments": {}}
  ],
  "returnToChatGPT": false
}
```

Set `returnToChatGPT: true` only when the user wants the device returned to ChatGPT after the workflow. The default is false. Every workflow step is independently checked against OAuth scopes and device control policy. A failed step stops the workflow and returns completed-step evidence.

## Scope boundary
- Use only the 22 advertised development-lab tools. The composite workflow accepts only its documented lab step tools.
- Do not attempt contacts, SMS, call logs, notification contents, media libraries, arbitrary file storage, uninstall, APK export, profile lookup, or generic browser-task APIs; these APIs have been removed and are rejected by the server.
- APK installation is restricted to the development APK host and always requires the phone owner to confirm in Android.

## UI automation rules
- Prefer Accessibility selectors and stable resource IDs over coordinates.
- Use `wait_for_element` for synchronization; don't guess timing.
- After navigation or a state-changing action, verify the result before continuing.
- If a selector is ambiguous or unavailable, inspect `get_screen_state` and choose a more specific selector.
- A wait timeout means the expected UI state was not observed; inspect the current screen before retrying. Do not assume a navigation succeeded because the launch intent was accepted.
- Never blindly repeat a tap after a timeout; inspect the current state first.
- Stop on system permission, biometric, sign-in, or confirmation dialogs and ask the owner to complete them.

## Agent activity indicator
- During MCP commands, the Android app displays a non-interactive, non-blocking AI Agent activity chip over other apps and updates its foreground-service notification.
- The chip stays visible for at least one second for very short commands, so activity is not reduced to an imperceptible flash.
- `get_device_info` includes `agentActivity` diagnostics: whether Accessibility is connected, whether the chip is visible, the current tool, and the last overlay error.
- Do not claim the overlay is working until the device diagnostic reports no display error or the owner confirms it is visible.

## Visual evidence
- Screenshot tools return an MCP `image` content block (`image/jpeg`). Clients with image support can inspect the screenshot directly in the same conversation.
- In ChatGPT MCP Apps hosts, the screenshot viewer can send the image into the active conversation using **Send screenshot to this chat**. It uses the standard `ui/message` bridge, with a ChatGPT file-upload + `imageIds` fallback.
- Multiple screenshot steps are returned as multiple image blocks and can be sent together.
- Do not convert image data to prose or claim visual verification without inspecting the image.
- Use text/Accessibility snapshots as fallback if the client cannot render image blocks or MCP Apps.

## Output
Report:
- device model / Android version
- package and installed version
- actions actually performed
- observed final state
- screenshot evidence attached/sent (yes/no)
- blockers and required owner action

Never say "passed" based only on a command dispatch acknowledgement.
