"use client";

import { Moon, Sun } from "lucide-react";
import { useTheme } from "next-themes";
import { Button } from "@/components/ui/button";
import type { Locale } from "@/lib/i18n";

export function ThemeToggle({ locale = "en" }: { locale?: Locale }) {
  const { theme, resolvedTheme, setTheme } = useTheme();
  const dark = theme === "dark" || (theme === "system" && resolvedTheme === "dark");
  return (
    <Button type="button" variant="outline" size="icon" aria-label={locale === "ar" ? "تغيير المظهر" : "Toggle theme"} title={locale === "ar" ? "تغيير المظهر" : "Toggle theme"} onClick={() => setTheme(dark ? "light" : "dark")}>
      {dark ? <Sun className="size-4" /> : <Moon className="size-4" />}
    </Button>
  );
}
