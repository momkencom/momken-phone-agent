import { z } from "zod";

const emptyArgs = z.object({}).strict();
const schemas = {
  open_url: z.object({
    url: z.string().url().refine((value) => new URL(value).protocol === "https:", "Only HTTPS URLs are allowed"),
  }).strict(),
  read_page: emptyArgs,
  get_screen_state: emptyArgs,
  swipe: z.object({ x1: z.number().int().min(0).max(10000), y1: z.number().int().min(0).max(10000), x2: z.number().int().min(0).max(10000), y2: z.number().int().min(0).max(10000), durationMs: z.number().int().min(100).max(2000).optional() }).strict(),
  long_press: z.object({ x: z.number().int().min(0).max(10000), y: z.number().int().min(0).max(10000), durationMs: z.number().int().min(500).max(3000).optional() }).strict(),
  press_back: emptyArgs,
  press_home: emptyArgs,
  take_screenshot: emptyArgs,
  get_notifications: emptyArgs,
  get_device_info: emptyArgs,
  get_app_info: z.object({ packageName: z.string().regex(/^[A-Za-z0-9_]+(\.[A-Za-z0-9_]+)+$/).max(255) }).strict(),
  wait_for_element: z.object({ selector: z.enum(["text", "description", "view_id"]), value: z.string().trim().min(1).max(300), timeoutMs: z.number().int().min(250).max(20000).optional() }).strict(),
  wait_for_screen_change: z.object({ timeoutMs: z.number().int().min(500).max(20000).optional() }).strict(),
  list_files: emptyArgs,
  read_file: z.object({
    name: z.string().trim().min(1).max(255).refine((value) => !/[\\/]/.test(value) && value !== "." && value !== "..", "Use a file name, not a path"),
  }).strict(),
  tap: z.object({
    x: z.number().int().min(0).max(10000),
    y: z.number().int().min(0).max(10000),
  }).strict(),
  type_text: z.object({ text: z.string().min(1).max(4000) }).strict(),
  list_apps: emptyArgs,
  open_app: z.object({ packageName: z.string().regex(/^[A-Za-z0-9_]+(\.[A-Za-z0-9_]+)+$/).max(255) }).strict(),
  install_app: z.object({ apkUrl: z.string().url().refine((value) => { const url = new URL(value); return url.protocol === "https:" && url.hostname === "dev.phone.momken.com" && url.pathname.startsWith("/apks/") && !url.username && !url.password; }, "APK must be hosted on dev.phone.momken.com over HTTPS") }).strict(),
  uninstall_app: z.object({ packageName: z.string().regex(/^[A-Za-z0-9_]+(\.[A-Za-z0-9_]+)+$/).max(255).refine((value) => value !== "com.momken.phoneagent", "The Agent cannot uninstall itself") }).strict(),
  click_element: z.object({ selector: z.enum(["text", "description", "view_id"]), value: z.string().trim().min(1).max(300) }).strict(),
  focus_element: z.object({ selector: z.enum(["text", "description", "view_id"]), value: z.string().trim().min(1).max(300) }).strict(),
  set_element_text: z.object({ selector: z.enum(["text", "description", "view_id"]), value: z.string().trim().min(1).max(300), text: z.string().max(4000) }).strict(),
  scroll: z.object({ direction: z.enum(["up", "down"]) }).strict(),
  create_file: z.object({ name: z.string().trim().min(1).max(255).refine((v) => !/[\\/]/.test(v) && v !== "." && v !== ".."), mimeType: z.string().max(120).optional() }).strict(),
  write_file: z.object({ name: z.string().trim().min(1).max(255).refine((v) => !/[\\/]/.test(v) && v !== "." && v !== ".."), content: z.string().max(1_000_000) }).strict(),
  delete_file: z.object({ name: z.string().trim().min(1).max(255).refine((v) => !/[\\/]/.test(v) && v !== "." && v !== "..") }).strict(),
  rename_file: z.object({ name: z.string().trim().min(1).max(255).refine((v) => !/[\\/]/.test(v) && v !== "." && v !== ".."), newName: z.string().trim().min(1).max(255).refine((v) => !/[\\/]/.test(v) && v !== "." && v !== "..") }).strict(),
  create_directory: z.object({ name: z.string().trim().min(1).max(255).refine((v) => !/[\\/]/.test(v) && v !== "." && v !== "..") }).strict(),
};

const toolCallSchema = z.discriminatedUnion("name", [
  z.object({ name: z.literal("open_url"), arguments: schemas.open_url }).strict(),
  z.object({ name: z.literal("read_page"), arguments: schemas.read_page }).strict(),
  z.object({ name: z.literal("get_screen_state"), arguments: schemas.get_screen_state }).strict(),
  z.object({ name: z.literal("swipe"), arguments: schemas.swipe }).strict(),
  z.object({ name: z.literal("long_press"), arguments: schemas.long_press }).strict(),
  z.object({ name: z.literal("press_back"), arguments: schemas.press_back }).strict(),
  z.object({ name: z.literal("press_home"), arguments: schemas.press_home }).strict(),
  z.object({ name: z.literal("take_screenshot"), arguments: schemas.take_screenshot }).strict(),
  z.object({ name: z.literal("get_notifications"), arguments: schemas.get_notifications }).strict(),
  z.object({ name: z.literal("get_device_info"), arguments: schemas.get_device_info }).strict(),
  z.object({ name: z.literal("get_app_info"), arguments: schemas.get_app_info }).strict(),
  z.object({ name: z.literal("wait_for_element"), arguments: schemas.wait_for_element }).strict(),
  z.object({ name: z.literal("wait_for_screen_change"), arguments: schemas.wait_for_screen_change }).strict(),
  z.object({ name: z.literal("list_files"), arguments: schemas.list_files }).strict(),
  z.object({ name: z.literal("read_file"), arguments: schemas.read_file }).strict(),
  z.object({ name: z.literal("tap"), arguments: schemas.tap }).strict(),
  z.object({ name: z.literal("type_text"), arguments: schemas.type_text }).strict(),
  z.object({ name: z.literal("list_apps"), arguments: schemas.list_apps }).strict(),
  z.object({ name: z.literal("open_app"), arguments: schemas.open_app }).strict(),
  z.object({ name: z.literal("install_app"), arguments: schemas.install_app }).strict(),
  z.object({ name: z.literal("uninstall_app"), arguments: schemas.uninstall_app }).strict(),
  z.object({ name: z.literal("click_element"), arguments: schemas.click_element }).strict(),
  z.object({ name: z.literal("focus_element"), arguments: schemas.focus_element }).strict(),
  z.object({ name: z.literal("set_element_text"), arguments: schemas.set_element_text }).strict(),
  z.object({ name: z.literal("scroll"), arguments: schemas.scroll }).strict(),
  z.object({ name: z.literal("create_file"), arguments: schemas.create_file }).strict(),
  z.object({ name: z.literal("write_file"), arguments: schemas.write_file }).strict(),
  z.object({ name: z.literal("delete_file"), arguments: schemas.delete_file }).strict(),
  z.object({ name: z.literal("rename_file"), arguments: schemas.rename_file }).strict(),
  z.object({ name: z.literal("create_directory"), arguments: schemas.create_directory }).strict(),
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
