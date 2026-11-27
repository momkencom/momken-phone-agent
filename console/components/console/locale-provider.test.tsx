// @vitest-environment jsdom
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { beforeEach, describe, expect, it } from "vitest";
import { LocaleProvider, LocaleSwitcher } from "./locale-provider";

describe("locale switching", () => {
  beforeEach(() => { document.cookie = "momken-console-locale=; Max-Age=0; Path=/"; });
  it("switches the document between Arabic RTL and English LTR", async () => {
    render(<LocaleProvider><LocaleSwitcher /></LocaleProvider>);
    await waitFor(() => expect(document.documentElement.dir).toBe("rtl"));
    fireEvent.click(screen.getByRole("button", { name: /english/i }));
    await waitFor(() => expect(document.documentElement.dir).toBe("ltr"));
    expect(document.documentElement.lang).toBe("en");
    expect(document.cookie).toContain("momken-console-locale=en");
  });

  it("starts in English with LTR direction when English is saved", async () => {
    render(<LocaleProvider initialLocale="en"><LocaleSwitcher /></LocaleProvider>);
    await waitFor(() => {
      expect(document.documentElement.lang).toBe("en");
      expect(document.documentElement.dir).toBe("ltr");
    });
  });
});
