import { afterEach, describe, expect, it, vi } from "vitest";
import { validateToolCall } from "../validation";

describe("validateToolCall", () => {
  afterEach(() => vi.unstubAllEnvs());

  it("allows APK downloads only from the configured public service host", () => {
    vi.stubEnv("NEXT_PUBLIC_PHONE_BASE_URL", "https://phone.example.test");
    expect(validateToolCall({ name: "install_app", arguments: { apkUrl: "https://phone.example.test/apks/sample.apk" } }).success).toBe(true);
    expect(validateToolCall({ name: "install_app", arguments: { apkUrl: "https://dev.phone.momken.com/apks/sample.apk" } }).success).toBe(false);
    expect(validateToolCall({ name: "install_app", arguments: { apkUrl: "https://phone.example.test.evil.test/apks/sample.apk" } }).success).toBe(false);
  });
  it("rejects the redundant default-browser URL tool", () => {
    expect(validateToolCall({ name: "open_url", arguments: { url: "https://example.com" } }).success).toBe(false);
  });
  it("accepts a valid HTTPS URL for open_chrome", () => {
    expect(validateToolCall({ name: "open_chrome", arguments: { url: "https://example.com/path" } })).toEqual({
      success: true,
      data: { name: "open_chrome", arguments: { url: "https://example.com/path" } },
    });
    expect(validateToolCall({ name: "open_chrome", arguments: { url: "javascript:alert(1)" } }).success).toBe(false);
  });
  it("rejects non-HTTPS URLs", () => {
    expect(validateToolCall({ name: "open_url", arguments: { url: "javascript:alert(1)" } }).success).toBe(false);
  });
  it("accepts the new read-only diagnostics tools and rejects extra arguments", () => {
    for (const name of ["get_agent_process_info", "get_app_storage_info", "get_network_status", "get_agent_connection_status"]) {
      expect(validateToolCall({ name, arguments: {} }).success).toBe(true);
      expect(validateToolCall({ name, arguments: { path: "/" } }).success).toBe(false);
    }
  });
  it("accepts app inventory and opening a valid package", () => {
    expect(validateToolCall({ name: "list_apps", arguments: {} }).success).toBe(true);
    expect(validateToolCall({ name: "open_app", arguments: { packageName: "com.android.settings" } }).success).toBe(true);
  });
  it("validates APK installation and package removal arguments", () => {
    expect(validateToolCall({ name: "install_app", arguments: { apkUrl: "https://phone.momken.com/apks/sample.apk" } }).success).toBe(true);
    expect(validateToolCall({ name: "install_app", arguments: { apkUrl: "https://dev.phone.momken.com/apks/sample.apk" } }).success).toBe(false);
    expect(validateToolCall({ name: "install_app", arguments: { apkUrl: "http://evil.example/app.apk" } }).success).toBe(false);
    expect(validateToolCall({ name: "uninstall_app", arguments: { packageName: "com.momken.phoneagent" } }).success).toBe(false);
  });
  it("rejects unknown tool names", () => {
    expect(validateToolCall({ name: "shell_exec", arguments: { command: "id" } }).success).toBe(false);
  });
  it("accepts bounded swipe and long-press gestures", () => {
    expect(validateToolCall({ name: "swipe", arguments: { x1: 20, y1: 700, x2: 20, y2: 120 } }).success).toBe(true);
    expect(validateToolCall({ name: "swipe", arguments: { x1: -1, y1: 0, x2: 20, y2: 120 } }).success).toBe(false);
    expect(validateToolCall({ name: "long_press", arguments: { x: 30, y: 40, durationMs: 800 } }).success).toBe(true);
    expect(validateToolCall({ name: "long_press", arguments: { x: 30, y: 40, durationMs: 4000 } }).success).toBe(false);
    expect(validateToolCall({ name: "get_screen_state", arguments: {} }).success).toBe(true);
    expect(validateToolCall({ name: "press_back", arguments: {} }).success).toBe(true);
  });
  it("validates semantic accessibility actions and bounded file operations", () => {
    expect(validateToolCall({ name: "click_element", arguments: { selector: "text", value: "Continue" } }).success).toBe(true);
    expect(validateToolCall({ name: "focus_element", arguments: { selector: "view_id", value: "com.app:id/email" } }).success).toBe(true);
    expect(validateToolCall({ name: "set_element_text", arguments: { selector: "description", value: "Email", text: "user@example.com" } }).success).toBe(true);
    expect(validateToolCall({ name: "scroll", arguments: { direction: "down" } }).success).toBe(true);
    expect(validateToolCall({ name: "type_text", arguments: { text: "hello" } }).success).toBe(true);
    expect(validateToolCall({ name: "create_file", arguments: { name: "notes.txt" } }).success).toBe(false);
    expect(validateToolCall({ name: "write_file", arguments: { name: "notes.txt", content: "hello" } }).success).toBe(false);
  });
  it("rejects personal-data, storage, media and account tools outside the dev lab", () => {
    for (const name of ["browse_storage", "upload_file", "download_file", "move_file", "list_media", "open_media", "play_music", "search_sms", "send_sms", "list_call_logs", "search_contacts", "get_contact", "save_contact", "export_app_apk", "wait_for_notification", "create_music_playlist", "edit_contact", "delete_contact", "get_notifications", "uninstall_app", "open_url"]) {
      expect(validateToolCall({ name, arguments: {} }).success).toBe(false);
    }
  });
  it("rejects negative or unreasonable tap coordinates", () => {
    expect(validateToolCall({ name: "tap", arguments: { x: -1, y: 10001 } }).success).toBe(false);
  });
  it("rejects file paths instead of a selected-folder file name", () => {
    expect(validateToolCall({ name: "read_file", arguments: { name: "../../etc/passwd" } }).success).toBe(false);
  });
  it("rejects text longer than the bounded input", () => {
    expect(validateToolCall({ name: "type_text", arguments: { text: "x".repeat(4001) } }).success).toBe(false);
  });
  it("rejects unexpected arguments for argument-free tools", () => {
    expect(validateToolCall({ name: "get_device_info", arguments: { extra: true } }).success).toBe(false);
  });
  it("validates app metadata and bounded wait-for-element requests", () => {
    expect(validateToolCall({ name: "get_app_info", arguments: { packageName: "com.example.app" } }).success).toBe(true);
    expect(validateToolCall({ name: "get_app_info", arguments: { packageName: "../etc/passwd" } }).success).toBe(false);
    expect(validateToolCall({ name: "wait_for_element", arguments: { selector: "text", value: "Continue", timeoutMs: 10000 } }).success).toBe(true);
    expect(validateToolCall({ name: "wait_for_element", arguments: { selector: "script", value: "bad" } }).success).toBe(false);
    expect(validateToolCall({ name: "wait_for_element", arguments: { selector: "text", value: "x", timeoutMs: 30000 } }).success).toBe(false);
  });
  it("validates bounded visual screen-change waits", () => {
    expect(validateToolCall({ name: "wait_for_screen_change", arguments: { timeoutMs: 10000 } }).success).toBe(true);
    expect(validateToolCall({ name: "wait_for_screen_change", arguments: { timeoutMs: 30000 } }).success).toBe(false);
  });
});

describe("android_dev_workflow validation", () => {
  it("accepts the new read-only diagnostics tools in a workflow", () => {
    expect(validateToolCall({ name: "android_dev_workflow", arguments: { steps: [
      { tool: "get_agent_process_info", arguments: {} },
      { tool: "get_app_storage_info", arguments: {} },
      { tool: "get_network_status", arguments: {} },
      { tool: "get_agent_connection_status", arguments: {} },
    ] } }).success).toBe(true);
  });
  it("accepts bounded approved Android workflow steps", () => {
    expect(validateToolCall({ name: "android_dev_workflow", arguments: { steps: [{ tool: "get_device_info", arguments: {} }, { tool: "type_text", arguments: { text: "hello" } }, { tool: "take_screenshot", arguments: {} }], returnToChatGPT: true } }).success).toBe(true);
  });
  it("rejects destructive or excessive Android workflow steps", () => {
    expect(validateToolCall({ name: "android_dev_workflow", arguments: { steps: [{ tool: "delete_file", arguments: { name: "a" } }] } }).success).toBe(false);
    expect(validateToolCall({ name: "android_dev_workflow", arguments: { steps: [{ tool: "export_app_apk", arguments: { packageName: "com.example.app" } }] } }).success).toBe(false);
    expect(validateToolCall({ name: "android_dev_workflow", arguments: { steps: Array.from({ length: 11 }, () => ({ tool: "get_device_info", arguments: {} })) } }).success).toBe(false);
  });
});
