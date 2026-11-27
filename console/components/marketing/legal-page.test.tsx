// @vitest-environment jsdom
import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { LegalPage } from "./legal-page";

describe("public legal pages", () => {
  it("renders policy sections and links to the public legal/support routes", () => {
    render(<LegalPage title="Privacy Policy" updated="Updated today" intro="Privacy overview" sections={[
      { title: "Accessibility data", paragraphs: ["Visible UI content can be sent to the connected MCP client."] },
    ]} />);
    expect(screen.getByRole("heading", { name: "Privacy Policy" })).toBeTruthy();
    expect(screen.getByText(/Visible UI content/)).toBeTruthy();
    expect(screen.getByRole("link", { name: /Privacy/ }).getAttribute("href")).toBe("/privacy");
    expect(screen.getByRole("link", { name: /Terms/ }).getAttribute("href")).toBe("/terms");
    expect(screen.getByRole("link", { name: /Support/ }).getAttribute("href")).toBe("/support");
  });
});
