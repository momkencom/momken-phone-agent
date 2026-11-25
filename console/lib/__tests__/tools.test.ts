import { describe, expect, it } from "vitest";
import { PHONE_TOOLS } from "../tools";

describe("phone tool control metadata", () => {
  it("delegates authorization to the persistent phone permission mode, not per-tool prompts", () => {
    expect(PHONE_TOOLS.length).toBe(48);
    expect(PHONE_TOOLS.find((tool) => tool.name === "send_sms")?.requiresConfirmation).toBe(true);
    expect(PHONE_TOOLS.find((tool) => tool.name === "save_contact")?.requiresConfirmation).toBe(true);
    expect(PHONE_TOOLS.find((tool) => tool.name === "delete_file")?.requiresConfirmation).toBe(true);
  });
  it("exposes app metadata, screen waiting, gestures, semantic actions and scoped file operations", () => {
    for (const name of ["get_screen_state", "get_app_info", "wait_for_element", "wait_for_screen_change", "swipe", "long_press", "press_back", "press_home", "click_element", "focus_element", "set_element_text", "scroll", "create_file", "write_file", "delete_file", "rename_file", "create_directory", "browse_storage", "upload_file", "download_file", "move_file", "list_media", "open_media", "play_music", "search_sms", "send_sms", "list_call_logs", "search_contacts", "get_contact", "save_contact", "export_app_apk", "wait_for_notification", "create_music_playlist", "edit_contact", "delete_contact"] as const) {
      expect(PHONE_TOOLS.find((item) => item.name === name)).toBeDefined();
    }
  });
});
