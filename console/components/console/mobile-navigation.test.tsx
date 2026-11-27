// @vitest-environment jsdom
import { fireEvent, render, screen, within } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

vi.mock("next/navigation", () => ({ usePathname: () => "/", useRouter: () => ({ replace: vi.fn(), refresh: vi.fn() }) }));
vi.mock("next/link", () => ({ default: ({ href, children, ...props }: React.AnchorHTMLAttributes<HTMLAnchorElement> & { href: string }) => <a href={href} {...props}>{children}</a> }));
vi.mock("./theme-toggle", () => ({ ThemeToggle: () => <button type="button">Theme</button> }));

import { ConsoleShell } from "./console-shell";
import { LocaleProvider } from "./locale-provider";

describe("mobile navigation", () => {
  it("opens the navigation sheet and exposes the device route", async () => {
    render(<LocaleProvider><ConsoleShell><main>Dashboard</main></ConsoleShell></LocaleProvider>);
    fireEvent.click(screen.getByRole("button", { name: "فتح التنقل" }));
    const dialog = await screen.findByRole("dialog");
    expect(within(dialog).getByRole("link", { name: "الأجهزة" })).toBeTruthy();
    expect(within(dialog).getByRole("link", { name: "عرض الشاشة" })).toHaveAttribute("href", "/screen-mirror");
    expect(within(dialog).getByRole("link", { name: "تكاملات MCP" })).toHaveAttribute("href", "/integrations");
    expect(within(dialog).getByRole("link", { name: "الحساب والأمان" })).toHaveAttribute("href", "/account");
  });
});
