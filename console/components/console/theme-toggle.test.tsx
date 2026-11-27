// @vitest-environment jsdom
import { render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

vi.mock("next-themes", () => ({ useTheme: () => ({ theme: "light", resolvedTheme: "light", setTheme: vi.fn() }) }));
import { ThemeToggle } from "./theme-toggle";

describe("ThemeToggle localization", () => {
  it("exposes an Arabic accessible label and title", () => {
    render(<ThemeToggle locale="ar" />);
    expect(screen.getByRole("button", { name: "تغيير المظهر" })).toHaveAttribute("title", "تغيير المظهر");
  });

  it("exposes an English accessible label and title", () => {
    render(<ThemeToggle locale="en" />);
    expect(screen.getByRole("button", { name: "Toggle theme" })).toHaveAttribute("title", "Toggle theme");
  });
});
