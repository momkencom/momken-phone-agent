export type ToolTextResult = { content?: Array<{ type?: string; text?: string }> };

export function parsePhoneData<T>(value: unknown): T {
  if (!value || typeof value !== "object") throw new Error("Invalid phone response");
  const content = (value as ToolTextResult).content;
  const text = content?.find((item) => item.type === "text")?.text;
  if (!text) throw new Error("The phone returned no data");
  try {
    return JSON.parse(text) as T;
  } catch {
    throw new Error("The phone returned malformed data");
  }
}
