import { describe, expect, it } from "vitest";
import { isProtectedPath } from "./route-access";

describe("isProtectedPath", () => {
  it("keeps the public landing page and public assets accessible", () => {
    expect(isProtectedPath("/")).toBe(false);
    expect(isProtectedPath("/robots.txt")).toBe(false);
    expect(isProtectedPath("/sitemap.xml")).toBe(false);
    expect(isProtectedPath("/favicon.ico")).toBe(false);
  });

  it("protects every console route, including nested pages", () => {
    expect(isProtectedPath("/console")).toBe(true);
    expect(isProtectedPath("/console/devices")).toBe(true);
    expect(isProtectedPath("/console/tools/run")).toBe(true);
  });

  it("protects console APIs without protecting unrelated public paths", () => {
    expect(isProtectedPath("/api/console/status")).toBe(true);
    expect(isProtectedPath("/api/console/tools")).toBe(true);
    expect(isProtectedPath("/features")).toBe(false);
    expect(isProtectedPath("/security")).toBe(false);
  });
});
