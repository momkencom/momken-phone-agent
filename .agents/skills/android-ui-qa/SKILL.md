---
name: android-ui-qa
description: Use when an AI agent needs repeatable Android UI regression checks through Momken Phone Agent MCP with accessibility assertions and visual evidence.
---

# Android UI QA Skill

## Workflow
1. Confirm the target package and version.
2. Launch the app and wait for a stable landmark.
3. Inspect the current hierarchy before interacting.
4. Perform one logical action at a time (or a short sequence through `android_dev_workflow`).
5. Assert the expected label/state using `wait_for_element` or `get_screen_state`.
6. Capture a screenshot after the critical state and inspect the returned image block.
7. If the result differs, capture evidence and stop rather than making speculative changes. In ChatGPT, send the screenshot to the active conversation through the MCP screenshot viewer so the model can inspect the actual image.

## Regression case template
- Preconditions: app version, device/OS, permissions, initial screen.
- Steps: exact MCP tools and arguments.
- Expected: visible state or interaction result.
- Actual: observed state.
- Evidence: attached screenshot(s), accessibility snapshot, error details.
- Verdict: pass / fail / blocked.

## Reliability
- Prefer stable resource IDs to localized text selectors.
- Use bounded waits (250–20,000 ms).
- Keep workflows to 10 steps; split larger suites into independent scenarios.
- Do not poll screenshots continuously; use screen streaming only when live observation is needed.
- Do not include personal data in bug reports.
