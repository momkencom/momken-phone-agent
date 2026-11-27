// @vitest-environment jsdom
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { beforeEach, describe, expect, it } from "vitest";
import { AIAgentLandingPage } from "./ai-agent-landing-page";

describe("AI-connected Momken Phone landing page", () => {
  beforeEach(() => {
    document.cookie = "momken-console-locale=; Max-Age=0; Path=/";
  });

  it("explains the real-phone MCP value proposition in Arabic", async () => {
    render(<AIAgentLandingPage initialLocale="ar" />);
    expect(screen.getByRole("heading", { level: 1 }).textContent).toContain("اربط وكيل الذكاء الاصطناعي");
    expect(screen.getAllByText("MCP", { exact: true }).length).toBeGreaterThanOrEqual(1);
    expect(screen.getByText("جهاز Android فعلي")).toBeTruthy();
    await waitFor(() => {
      expect(document.documentElement.lang).toBe("ar");
      expect(document.documentElement.dir).toBe("rtl");
    });
  });

  it("names ChatGPT, Claude, and compatible MCP agents", () => {
    render(<AIAgentLandingPage initialLocale="en" />);
    expect(screen.getByText("ChatGPT")).toBeTruthy();
    expect(screen.getAllByText("Claude").length).toBeGreaterThanOrEqual(1);
    expect(screen.getByText("Other compatible agents")).toBeTruthy();
  });

  it("describes bounded access and Android consent", () => {
    render(<AIAgentLandingPage initialLocale="en" />);
    expect(screen.getByText(/does not automatically grant an AI agent blanket access/i)).toBeTruthy();
    expect(screen.getByText(/Screen sharing requires Android approval/i)).toBeTruthy();
    expect(screen.getByText(/screen content may become visible/i)).toBeTruthy();
  });

  it("keeps the primary calls to action on the existing protected console", () => {
    render(<AIAgentLandingPage initialLocale="en" />);
    const links = screen.getAllByRole("link", { name: /Connect your phone|Open workspace/i });
    expect(links.length).toBeGreaterThanOrEqual(2);
    expect(links.every((link) => link.getAttribute("href") === "/console")).toBe(true);
  });

  it("offers a direct APK download from the public website in both locales", () => {
    render(<AIAgentLandingPage initialLocale="en" />);
    const englishDownload = screen.getByRole("link", { name: /download android app \(apk\)/i });
    expect(englishDownload.getAttribute("href")).toBe("/apks/momken-phone-agent-latest.apk");
    fireEvent.click(screen.getAllByRole("button", { name: "التبديل إلى العربية" })[0]);
    expect(screen.getByRole("link", { name: /تحميل تطبيق Android \(APK\)/i }).getAttribute("href")).toBe("/apks/momken-phone-agent-latest.apk");
  });

  it("shows a non-clickable Google Play coming-soon label until a real store URL is configured", () => {
    render(<AIAgentLandingPage initialLocale="en" />);
    const storeLabel = screen.getByText("Coming soon on Google Play");
    expect(storeLabel.closest("a")).toBeNull();
    expect(storeLabel.getAttribute("aria-disabled")).toBe("true");
  });

  it("documents manual remote MCP setup and links to the source repository", () => {
    render(<AIAgentLandingPage initialLocale="en" />);
    expect(screen.getByRole("heading", { name: /connect MCP manually/i })).toBeTruthy();
    expect(screen.getByText("https://phone.momken.com/mcp")).toBeTruthy();
    const repositoryLinks = screen.getAllByRole("link", { name: /github repository/i });
    expect(repositoryLinks.some((link) => link.getAttribute("href") === "https://github.com/alradiex25/momken-mcp-device-control")).toBe(true);
    expect(screen.getByText(/On ChatGPT web, open Plugins/i)).toBeTruthy();
  });

  it("provides public privacy, terms, and support links", () => {
    render(<AIAgentLandingPage initialLocale="en" />);
    expect(screen.getByRole("link", { name: "Privacy" }).getAttribute("href")).toBe("/privacy");
    expect(screen.getByRole("link", { name: "Terms" }).getAttribute("href")).toBe("/terms");
    expect(screen.getByRole("link", { name: "Support" }).getAttribute("href")).toBe("/support");
  });

  it("links to the preserved original landing page", () => {
    render(<AIAgentLandingPage initialLocale="en" />);
    expect(screen.getByRole("link", { name: "View the original landing page" }).getAttribute("href")).toBe("/classic");
  });

  it("restores the previously selected locale from the first-party locale cookie", async () => {
    document.cookie = "momken-console-locale=en; Path=/";
    render(<AIAgentLandingPage initialLocale="ar" />);
    await waitFor(() => {
      expect(document.documentElement.lang).toBe("en");
      expect(screen.getByRole("heading", { level: 1 }).textContent).toContain("Connect your AI agent");
    });
  });

  it("switches to English and updates the document language", async () => {
    render(<AIAgentLandingPage initialLocale="ar" />);
    fireEvent.click(screen.getAllByRole("button", { name: "Switch to English" })[0]);
    await waitFor(() => {
      expect(document.documentElement.lang).toBe("en");
      expect(document.documentElement.dir).toBe("ltr");
    });
    expect(screen.getByRole("heading", { level: 1 }).textContent).toContain("Connect your AI agent");
  });
});
