import { describe, expect, it } from "vitest";
import { PHONE_TOOLS } from "../tools";

describe("phone tool control metadata", () => {
  it("delegates authorization to the persistent phone permission mode, not per-tool prompts", () => {
    expect(PHONE_TOOLS.length).toBe(30);
    expect(PHONE_TOOLS.every((tool) => tool.requiresConfirmation === false)).toBe(true);
  });
  it("exposes app metadata, screen waiting, gestures, semantic actions and scoped file operations", () => {
    for (const name of ["get_screen_state", "get_app_info", "wait_for_element", "wait_for_screen_change", "swipe", "long_press", "press_back", "press_home", "click_element", "focus_element", "set_element_text", "scroll", "create_file", "write_file", "delete_file", "rename_file", "create_directory"] as const) {
      expect(PHONE_TOOLS.find((item) => item.name === name)).toBeDefined();
    }
  });
});
