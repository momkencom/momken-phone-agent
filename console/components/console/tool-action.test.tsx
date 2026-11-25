// @vitest-environment jsdom
import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { ToolAction } from "./tool-action";

describe("ToolAction", () => {
  it("requires explicit confirmation before executing a sensitive action", async () => {
    const execute = vi.fn();
    render(<ToolAction title="Capture screenshot" requiresConfirmation onExecute={execute} />);
    fireEvent.click(screen.getByRole("button", { name: /run tool/i }));
    expect(execute).not.toHaveBeenCalled();
    fireEvent.click(screen.getByRole("button", { name: /confirm and run/i }));
    expect(execute).toHaveBeenCalledTimes(1);
  });

  it("executes a non-sensitive action without a confirmation dialog", () => {
    const execute = vi.fn();
    render(<ToolAction title="Device information" requiresConfirmation={false} onExecute={execute} />);
    fireEvent.click(screen.getByRole("button", { name: /run tool/i }));
    expect(execute).toHaveBeenCalledTimes(1);
  });
});
