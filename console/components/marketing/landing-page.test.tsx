// @vitest-environment jsdom
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { beforeEach, describe, expect, it } from "vitest";
import { LandingPage } from "./landing-page";

describe("Momken Phone landing page", () => {
  beforeEach(() => {
    document.cookie = "momken-console-locale=; Max-Age=0; Path=/";
  });

  it("renders the Arabic landing page with right-to-left document direction", async () => {
    render(<LandingPage initialLocale="ar" />);

    expect(screen.getByRole("heading", { level: 1 }).textContent).toContain("هاتفك،");
    expect(screen.getByRole("heading", { name: "كل ما تحتاجه للعمل مع هاتفك، في مكان واحد." })).toBeTruthy();
    await waitFor(() => {
      expect(document.documentElement.lang).toBe("ar");
      expect(document.documentElement.dir).toBe("rtl");
    });
  });

  it("switches the landing page to English and persists the locale", async () => {
    render(<LandingPage initialLocale="ar" />);

    fireEvent.click(screen.getAllByRole("button", { name: "Switch to English" })[0]);

    await waitFor(() => {
      expect(document.documentElement.lang).toBe("en");
      expect(document.documentElement.dir).toBe("ltr");
      expect(document.cookie).toContain("momken-console-locale=en");
    });
    expect(screen.getByRole("heading", { level: 1 }).textContent).toContain("Your phone,");
    expect(screen.getByRole("link", { name: /Open the console/ })).toBeTruthy();
  });

  it("links the primary calls to action to the protected console", () => {
    render(<LandingPage initialLocale="en" />);

    const consoleLinks = screen.getAllByRole("link", { name: /console/i });
    expect(consoleLinks.length).toBeGreaterThanOrEqual(2);
    expect(consoleLinks.every((link) => link.getAttribute("href") === "/console")).toBe(true);
  });

  it("opens the mobile navigation with an accessible expanded state", () => {
    render(<LandingPage initialLocale="en" />);

    fireEvent.click(screen.getByRole("button", { name: "Open menu" }));

    expect(screen.getByRole("button", { name: "Close menu" }).getAttribute("aria-expanded")).toBe("true");
    expect(screen.getAllByRole("link", { name: "Features" }).length).toBeGreaterThanOrEqual(2);
  });

  it("includes accessible feature, security, and FAQ sections", () => {
    render(<LandingPage initialLocale="en" />);

    expect(screen.getByRole("region", { name: "Features" })).toBeTruthy();
    expect(screen.getByRole("region", { name: "Security" })).toBeTruthy();
    expect(screen.getByText("Can the app act without my consent?")).toBeTruthy();
  });
});
