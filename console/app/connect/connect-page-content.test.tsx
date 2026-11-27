// @vitest-environment jsdom
import { render, screen } from "@testing-library/react";
import { beforeEach, describe, expect, it } from "vitest";
import { ConnectPageContent } from "./connect-page-content";

describe("manual MCP connection guide", () => {
  beforeEach(() => {
    document.cookie = "momken-console-locale=; Max-Age=0; Path=/";
  });

  it("documents the current ChatGPT Plugins custom MCP flow without requiring Developer Mode", () => {
    render(<ConnectPageContent />);
    expect(screen.getByText(/Add custom MCP server/i)).toBeTruthy();
    expect(screen.getByText(/لا تحتاج إلى تفعيل Developer Mode/i)).toBeTruthy();
    expect(screen.getByText(/Create as a plugin/i)).toBeTruthy();
  });

  it("explains plan availability, remote endpoint and refresh-token-safe OAuth", () => {
    render(<ConnectPageContent />);
    expect(screen.getByText("https://phone.momken.com/mcp")).toBeTruthy();
    expect(screen.getByText(/Free وGo/i)).toBeTruthy();
    expect(screen.getByRole("link", { name: /دليل OpenAI الرسمي/i }).getAttribute("href")).toBe("https://help.openai.com/en/articles/12584461-connecting-custom-mcp-servers-in-chatgpt");
  });

  it("links the private GitHub source repository", () => {
    render(<ConnectPageContent />);
    const repository = screen.getByRole("link", { name: /GitHub repository/i });
    expect(repository.getAttribute("href")).toBe("https://github.com/alradiex25/momken-mcp-device-control");
  });
});
