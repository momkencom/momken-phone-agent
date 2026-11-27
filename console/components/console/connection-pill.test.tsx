// @vitest-environment jsdom
import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { ConnectionPill } from "./connection-pill";

describe("ConnectionPill", () => {
  it("clearly shows an offline state instead of implying a connection", () => {
    render(<ConnectionPill state="offline" />);
    expect(screen.getByText(/offline|غير متصل/i)).toBeTruthy();
  });

  it("renders Arabic status labels when Arabic is selected", () => {
    render(<ConnectionPill state="offline" locale="ar" />);
    expect(screen.getByText("غير متصل")).toBeTruthy();
  });
});
