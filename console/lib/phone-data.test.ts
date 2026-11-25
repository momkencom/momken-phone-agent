import { describe, expect, it } from "vitest";
import { parsePhoneData } from "./phone-data";

describe("parsePhoneData", () => {
  it("parses the JSON payload returned in MCP text content", () => {
    expect(parsePhoneData<{ count: number }>({ content: [{ type: "text", text: '{"count":2}' }] })).toEqual({ count: 2 });
  });
  it("ignores non-text content and selects the first text result", () => {
    expect(parsePhoneData({ content: [{ type: "image" }, { type: "text", text: '{"contacts":[]}' }] })).toEqual({ contacts: [] });
  });
  it("rejects missing and malformed phone data", () => {
    expect(() => parsePhoneData({ content: [] })).toThrow("The phone returned no data");
    expect(() => parsePhoneData({ content: [{ type: "text", text: "not-json" }] })).toThrow("malformed");
  });
});
