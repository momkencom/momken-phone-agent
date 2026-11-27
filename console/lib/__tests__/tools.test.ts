import { describe, expect, it } from "vitest";
import { PHONE_TOOLS } from "../tools";

describe("Android development-lab tool catalog", () => {
  it("exposes only the focused app-testing toolset", () => {
    const names = PHONE_TOOLS.map((tool) => tool.name);
    expect(names).toHaveLength(25);
    for (const name of ["get_device_info", "get_agent_process_info", "get_app_storage_info", "get_network_status", "get_agent_connection_status", "list_apps", "get_app_info", "open_app", "open_chrome", "install_app", "read_page", "get_screen_state", "wait_for_element", "click_element", "focus_element", "set_element_text", "scroll", "tap", "type_text", "swipe", "long_press", "press_back", "press_home", "take_screenshot", "wait_for_screen_change"]) {
      expect(names).toContain(name);
    }
  });
  it("does not expose personal-data, media, file-manager or account tools", () => {
    const names = PHONE_TOOLS.map((tool) => tool.name);
    for (const name of ["send_sms", "search_sms", "search_contacts", "get_contact", "list_call_logs", "list_media", "play_music", "create_music_playlist", "browse_storage", "upload_file", "download_file", "move_file", "delete_file", "get_notifications", "wait_for_notification", "export_app_apk", "uninstall_app", "open_url"]) {
      expect(names).not.toContain(name);
    }
  });
});
