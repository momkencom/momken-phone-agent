import { z } from "zod";
import { configuredServiceHostname } from "@/lib/site-config";

const emptyArgs = z.object({}).strict();
const packageName = z.string().regex(/^[A-Za-z0-9_]+(\.[A-Za-z0-9_]+)+$/).max(255);
const selector = z.enum(["text", "description", "view_id"]);
const elementArgs = z.object({ selector, value: z.string().trim().min(1).max(300) }).strict();
const androidWorkflowTool = z.enum([
  "get_device_info", "get_agent_process_info", "get_app_storage_info", "get_network_status", "get_agent_connection_status", "get_app_info", "open_app", "open_chrome", "install_app",
  "read_page", "get_screen_state", "wait_for_element", "click_element", "focus_element",
  "set_element_text", "scroll", "tap", "type_text", "swipe", "long_press", "press_back",
  "press_home", "take_screenshot", "wait_for_screen_change",
]);
const androidWorkflow = z.object({
  steps: z.array(z.object({ tool: androidWorkflowTool, arguments: z.record(z.string(), z.unknown()).optional() }).strict()).min(1).max(10),
  returnToChatGPT: z.boolean().optional(),
}).strict();

const schemas = {
  android_dev_workflow: androidWorkflow,
  get_device_info: emptyArgs,
  get_agent_process_info: emptyArgs,
  get_app_storage_info: emptyArgs,
  get_network_status: emptyArgs,
  get_agent_connection_status: emptyArgs,
  list_apps: emptyArgs,
  get_app_info: z.object({ packageName }).strict(),
  open_app: z.object({ packageName }).strict(),
  open_chrome: z.object({ url: z.string().url().refine((value) => new URL(value).protocol === "https:", "Only HTTPS URLs are allowed") }).strict(),
  install_app: z.object({ apkUrl: z.string().url().refine((value) => { const url = new URL(value); return url.protocol === "https:" && url.hostname.toLowerCase() === configuredServiceHostname() && url.pathname.startsWith("/apks/") && !url.username && !url.password; }, "APK must be hosted on the configured Momken Phone HTTPS host") }).strict(),
  read_page: emptyArgs,
  get_screen_state: emptyArgs,
  wait_for_element: z.object({ selector, value: z.string().trim().min(1).max(300), timeoutMs: z.number().int().min(250).max(20000).optional() }).strict(),
  click_element: elementArgs,
  focus_element: elementArgs,
  set_element_text: z.object({ selector, value: z.string().trim().min(1).max(300), text: z.string().max(4000) }).strict(),
  scroll: z.object({ direction: z.enum(["up", "down"]) }).strict(),
  tap: z.object({ x: z.number().int().min(0).max(10000), y: z.number().int().min(0).max(10000) }).strict(),
  type_text: z.object({ text: z.string().min(1).max(4000) }).strict(),
  swipe: z.object({ x1: z.number().int().min(0).max(10000), y1: z.number().int().min(0).max(10000), x2: z.number().int().min(0).max(10000), y2: z.number().int().min(0).max(10000), durationMs: z.number().int().min(100).max(2000).optional() }).strict(),
  long_press: z.object({ x: z.number().int().min(0).max(10000), y: z.number().int().min(0).max(10000), durationMs: z.number().int().min(500).max(3000).optional() }).strict(),
  press_back: emptyArgs,
  press_home: emptyArgs,
  take_screenshot: emptyArgs,
  wait_for_screen_change: z.object({ timeoutMs: z.number().int().min(500).max(20000).optional() }).strict(),
};

const toolCallSchema = z.discriminatedUnion("name", [
  z.object({ name: z.literal("android_dev_workflow"), arguments: schemas.android_dev_workflow }).strict(),
  z.object({ name: z.literal("get_device_info"), arguments: schemas.get_device_info }).strict(),
  z.object({ name: z.literal("get_agent_process_info"), arguments: schemas.get_agent_process_info }).strict(),
  z.object({ name: z.literal("get_app_storage_info"), arguments: schemas.get_app_storage_info }).strict(),
  z.object({ name: z.literal("get_network_status"), arguments: schemas.get_network_status }).strict(),
  z.object({ name: z.literal("get_agent_connection_status"), arguments: schemas.get_agent_connection_status }).strict(),
  z.object({ name: z.literal("list_apps"), arguments: schemas.list_apps }).strict(),
  z.object({ name: z.literal("get_app_info"), arguments: schemas.get_app_info }).strict(),
  z.object({ name: z.literal("open_app"), arguments: schemas.open_app }).strict(),
  z.object({ name: z.literal("open_chrome"), arguments: schemas.open_chrome }).strict(),
  z.object({ name: z.literal("install_app"), arguments: schemas.install_app }).strict(),
  z.object({ name: z.literal("read_page"), arguments: schemas.read_page }).strict(),
  z.object({ name: z.literal("get_screen_state"), arguments: schemas.get_screen_state }).strict(),
  z.object({ name: z.literal("wait_for_element"), arguments: schemas.wait_for_element }).strict(),
  z.object({ name: z.literal("click_element"), arguments: schemas.click_element }).strict(),
  z.object({ name: z.literal("focus_element"), arguments: schemas.focus_element }).strict(),
  z.object({ name: z.literal("set_element_text"), arguments: schemas.set_element_text }).strict(),
  z.object({ name: z.literal("scroll"), arguments: schemas.scroll }).strict(),
  z.object({ name: z.literal("tap"), arguments: schemas.tap }).strict(),
  z.object({ name: z.literal("type_text"), arguments: schemas.type_text }).strict(),
  z.object({ name: z.literal("swipe"), arguments: schemas.swipe }).strict(),
  z.object({ name: z.literal("long_press"), arguments: schemas.long_press }).strict(),
  z.object({ name: z.literal("press_back"), arguments: schemas.press_back }).strict(),
  z.object({ name: z.literal("press_home"), arguments: schemas.press_home }).strict(),
  z.object({ name: z.literal("take_screenshot"), arguments: schemas.take_screenshot }).strict(),
  z.object({ name: z.literal("wait_for_screen_change"), arguments: schemas.wait_for_screen_change }).strict(),
]);

export type AllowedToolName = keyof typeof schemas;
export type ValidatedToolCall = z.infer<typeof toolCallSchema>;

export function validateToolCall(value: unknown):
  | { success: true; data: ValidatedToolCall }
  | { success: false; error: string } {
  const result = toolCallSchema.safeParse(value);
  if (!result.success) return { success: false, error: "Invalid tool name or arguments." };
  return { success: true, data: result.data };
}
