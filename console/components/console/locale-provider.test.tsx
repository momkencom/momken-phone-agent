// @vitest-environment jsdom
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { LocaleProvider, LocaleSwitcher } from "./locale-provider";

describe("locale switching", () => {
  it("switches the document between Arabic RTL and English LTR", async () => {
    render(<LocaleProvider><LocaleSwitcher /></LocaleProvider>);
    await waitFor(() => expect(document.documentElement.dir).toBe("rtl"));
    fireEvent.click(screen.getByRole("button", { name: /english/i }));
    await waitFor(() => expect(document.documentElement.dir).toBe("ltr"));
    expect(document.documentElement.lang).toBe("en");
  });
});
