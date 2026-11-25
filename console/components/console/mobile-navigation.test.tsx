// @vitest-environment jsdom
import { fireEvent, render, screen, within } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

vi.mock("next/navigation", () => ({ usePathname: () => "/" }));
vi.mock("next/link", () => ({ default: ({ href, children, ...props }: React.AnchorHTMLAttributes<HTMLAnchorElement> & { href: string }) => <a href={href} {...props}>{children}</a> }));
vi.mock("./theme-toggle", () => ({ ThemeToggle: () => <button type="button">Theme</button> }));

import { ConsoleShell } from "./console-shell";
import { LocaleProvider } from "./locale-provider";

describe("mobile navigation", () => {
  it("opens the navigation sheet and exposes the device route", async () => {
    render(<LocaleProvider><ConsoleShell><main>Dashboard</main></ConsoleShell></LocaleProvider>);
    fireEvent.click(screen.getByRole("button", { name: /open navigation/i }));
    const dialog = await screen.findByRole("dialog");
    expect(within(dialog).getByRole("link", { name: "الأجهزة" })).toBeTruthy();
    expect(within(dialog).getByRole("link", { name: "بيانات الهاتف" })).toHaveAttribute("href", "/phone-data");
    expect(within(dialog).getByRole("link", { name: "عرض الشاشة" })).toHaveAttribute("href", "/screen-mirror");
  });
});
