import { describe, expect, it } from "vitest";
import { getAuthCookieHeader } from "../auth-cookies";

describe("auth cookie forwarding", () => {
  it("forwards only Momken authentication cookies to the backend", () => {
    expect(getAuthCookieHeader("theme=dark; momken_phone_session=opaque; analytics=x; momken_device_session=device"))
      .toBe("momken_phone_session=opaque; momken_device_session=device");
  });

  it("does not forward arbitrary cookies or malformed fragments", () => {
    expect(getAuthCookieHeader("theme=dark; malformed; session=not-momken" )).toBe("");
  });
});
