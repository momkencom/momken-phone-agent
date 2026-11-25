import { describe, expect, it } from "vitest";
import { getLocaleDirection } from "../i18n";

describe("getLocaleDirection", () => {
  it("uses RTL for Arabic and LTR for English", () => {
    expect(getLocaleDirection("ar")).toBe("rtl");
    expect(getLocaleDirection("en")).toBe("ltr");
  });
});
