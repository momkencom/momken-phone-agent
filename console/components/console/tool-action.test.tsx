// @vitest-environment jsdom
import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { ToolAction } from "./tool-action";

describe("ToolAction", () => {
  it("requires explicit confirmation before executing a sensitive action", async () => {
    const execute = vi.fn();
    render(<ToolAction title="Capture screenshot" requiresConfirmation onExecute={execute} locale="en" />);
    fireEvent.click(screen.getByRole("button", { name: /run tool/i }));
    expect(execute).not.toHaveBeenCalled();
    fireEvent.click(screen.getByRole("button", { name: /confirm and run/i }));
    expect(execute).toHaveBeenCalledTimes(1);
  });

  it("shows the sensitive-action confirmation in Arabic", () => {
    const execute = vi.fn();
    render(<ToolAction title="لقطة الشاشة" requiresConfirmation onExecute={execute} locale="ar" label="تشغيل الأداة" />);
    fireEvent.click(screen.getByRole("button", { name: /تشغيل الأداة/i }));
    expect(screen.getByText("تأكيد الإجراء الحساس")).toBeTruthy();
    expect(screen.getByRole("button", { name: "إلغاء" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "تأكيد وتشغيل" })).toBeTruthy();
  });

  it("executes a non-sensitive action without a confirmation dialog", () => {
    const execute = vi.fn();
    render(<ToolAction title="Device information" requiresConfirmation={false} onExecute={execute} locale="en" />);
    fireEvent.click(screen.getByRole("button", { name: /run tool/i }));
    expect(execute).toHaveBeenCalledTimes(1);
  });
});
