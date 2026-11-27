// @vitest-environment jsdom
import { render } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { MarketingStructuredData } from "./structured-data";

describe("marketing structured data", () => {
  it("publishes Momken Phone as an Android software application and its publisher", () => {
    render(<MarketingStructuredData />);
    const script = document.querySelector('script[type="application/ld+json"]');
    expect(script).toBeTruthy();
    const data = JSON.parse(script?.textContent ?? "{}");
    expect(data["@graph"].some((entry: { "@type": string; name?: string }) => entry["@type"] === "SoftwareApplication" && entry.name === "Momken Phone")).toBe(true);
    expect(data["@graph"].some((entry: { "@type": string; name?: string }) => entry["@type"] === "Organization" && entry.name === "Momken")).toBe(true);
  });

  it("describes MCP and real Android device capabilities without claiming blanket access", () => {
    render(<MarketingStructuredData />);
    const data = JSON.parse(document.querySelector('script[type="application/ld+json"]')?.textContent ?? "{}");
    const app = data["@graph"].find((entry: { "@type": string }) => entry["@type"] === "SoftwareApplication");
    expect(app.applicationCategory).toBe("DeveloperApplication");
    expect(app.featureList).toContain("MCP tools for supported AI agents");
    expect(app.description).toMatch(/permissions/i);
  });
});
