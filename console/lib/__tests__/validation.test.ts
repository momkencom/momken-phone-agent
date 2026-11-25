import { describe, expect, it } from "vitest";
import { validateToolCall } from "../validation";

describe("validateToolCall", () => {
  it("accepts an HTTPS URL for open_url", () => {
    expect(validateToolCall({ name: "open_url", arguments: { url: "https://example.com" } })).toEqual({
      success: true,
      data: { name: "open_url", arguments: { url: "https://example.com" } },
    });
  });
  it("rejects non-HTTPS URLs", () => {
    expect(validateToolCall({ name: "open_url", arguments: { url: "javascript:alert(1)" } }).success).toBe(false);
  });
  it("accepts app inventory and opening a valid package", () => {
    expect(validateToolCall({ name: "list_apps", arguments: {} }).success).toBe(true);
    expect(validateToolCall({ name: "open_app", arguments: { packageName: "com.android.settings" } }).success).toBe(true);
  });
  it("validates APK installation and package removal arguments", () => {
    expect(validateToolCall({ name: "install_app", arguments: { apkUrl: "https://dev.phone.momken.com/apks/sample.apk" } }).success).toBe(true);
    expect(validateToolCall({ name: "uninstall_app", arguments: { packageName: "com.example.app" } }).success).toBe(true);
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
    expect(validateToolCall({ name: "create_file", arguments: { name: "notes.txt" } }).success).toBe(true);
    expect(validateToolCall({ name: "write_file", arguments: { name: "notes.txt", content: "hello" } }).success).toBe(true);
    expect(validateToolCall({ name: "delete_file", arguments: { name: "../../secret" } }).success).toBe(false);
    expect(validateToolCall({ name: "rename_file", arguments: { name: "a.txt", newName: "b.txt" } }).success).toBe(true);
    expect(validateToolCall({ name: "create_directory", arguments: { name: "reports" } }).success).toBe(true);
    expect(validateToolCall({ name: "write_file", arguments: { name: "large.txt", content: "x".repeat(1_000_001) } }).success).toBe(false);
  });
  it("validates storage, media, SMS, call history, contacts and APK export tools", () => {
    expect(validateToolCall({ name: "browse_storage", arguments: { path: "DCIM" } }).success).toBe(true);
    expect(validateToolCall({ name: "upload_file", arguments: { name: "backup.bin", contentBase64: "AQID" } }).success).toBe(true);
    expect(validateToolCall({ name: "download_file", arguments: { name: "backup.bin" } }).success).toBe(true);
    expect(validateToolCall({ name: "move_file", arguments: { name: "backup.bin", destinationPath: "Documents" } }).success).toBe(true);
    expect(validateToolCall({ name: "list_media", arguments: { mediaType: "photos", query: "*", limit: 50 } }).success).toBe(true);
    expect(validateToolCall({ name: "list_media", arguments: { mediaType: "private", query: "*", limit: 50 } }).success).toBe(false);
    expect(validateToolCall({ name: "open_media", arguments: { mediaType: "videos", id: 7 } }).success).toBe(true);
    expect(validateToolCall({ name: "play_music", arguments: { id: 12 } }).success).toBe(true);
    expect(validateToolCall({ name: "search_sms", arguments: { query: "*", limit: 50 } }).success).toBe(true);
    expect(validateToolCall({ name: "send_sms", arguments: { phoneNumber: "+967700000000", message: "Hello" } }).success).toBe(true);
    expect(validateToolCall({ name: "list_call_logs", arguments: { query: "*", limit: 50 } }).success).toBe(true);
    expect(validateToolCall({ name: "search_contacts", arguments: { query: "Ali", limit: 50 } }).success).toBe(true);
    expect(validateToolCall({ name: "get_contact", arguments: { contactId: 42 } }).success).toBe(true);
    expect(validateToolCall({ name: "save_contact", arguments: { displayName: "Ali", phoneNumber: "", email: "" } }).success).toBe(true);
    expect(validateToolCall({ name: "export_app_apk", arguments: { packageName: "com.example.app" } }).success).toBe(true);
    expect(validateToolCall({ name: "wait_for_notification", arguments: { since: 0, timeoutMs: 15000 } }).success).toBe(true);
    expect(validateToolCall({ name: "create_music_playlist", arguments: { name: "Favorites", trackIds: [12, 15] } }).success).toBe(true);
    expect(validateToolCall({ name: "edit_contact", arguments: { contactId: 7 } }).success).toBe(true);
    expect(validateToolCall({ name: "delete_contact", arguments: { contactId: 7 } }).success).toBe(true);
    expect(validateToolCall({ name: "upload_file", arguments: { name: "../bad", contentBase64: "AQID" } }).success).toBe(false);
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
