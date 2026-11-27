import { cookies } from "next/headers";
import { ThemeProvider } from "next-themes";
import { ConsoleShell } from "@/components/console/console-shell";
import { LocaleProvider } from "@/components/console/locale-provider";
import type { Locale } from "@/lib/i18n";

export default async function ConsoleLayout({ children }: Readonly<{ children: React.ReactNode }>) {
  const cookieStore = await cookies();
  const savedLocale = cookieStore.get("momken-console-locale")?.value;
  const initialLocale: Locale = savedLocale === "en" ? "en" : "ar";
  return (
    <ThemeProvider attribute="class" defaultTheme="system" enableSystem disableTransitionOnChange>
      <LocaleProvider initialLocale={initialLocale}><ConsoleShell>{children}</ConsoleShell></LocaleProvider>
    </ThemeProvider>
  );
}
