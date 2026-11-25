"use client";

import { createContext, useCallback, useContext, useEffect, useMemo, useState } from "react";
import type { ReactNode } from "react";
import type { ActivityItem, ConsoleStatus } from "@/lib/types";
import { getLocaleDirection, type Locale } from "@/lib/i18n";

 type ConsoleContextValue = {
  locale: Locale;
  setLocale: (locale: Locale) => void;
  status: ConsoleStatus | null;
  refreshStatus: () => Promise<void>;
  activity: ActivityItem[];
  addActivity: (item: Omit<ActivityItem, "id" | "createdAt">) => void;
};

const ConsoleContext = createContext<ConsoleContextValue | null>(null);

export function LocaleProvider({ children, initialLocale = "ar" }: { children: ReactNode; initialLocale?: Locale }) {
  const [locale, setLocaleState] = useState<Locale>(initialLocale);
  const [status, setStatus] = useState<ConsoleStatus | null>(null);
  const [activity, setActivity] = useState<ActivityItem[]>([]);

  const setLocale = useCallback((next: Locale) => {
    setLocaleState(next);
    document.cookie = `momken-console-locale=${next}; Path=/; Max-Age=31536000; SameSite=Lax${window.location.protocol === "https:" ? "; Secure" : ""}`;
  }, []);

  const refreshStatus = useCallback(async () => {
    try {
      const response = await fetch("/api/console/status", { cache: "no-store" });
      if (!response.ok) throw new Error("Status request failed");
      setStatus(await response.json() as ConsoleStatus);
    } catch {
      setStatus({
        backend: { state: "offline", checkedAt: new Date().toISOString() },
        device: { state: "disconnected", lastSeen: null },
      });
    }
  }, []);

  const addActivity = useCallback((item: Omit<ActivityItem, "id" | "createdAt">) => {
    setActivity((current) => [{ ...item, id: crypto.randomUUID(), createdAt: new Date().toISOString() }, ...current].slice(0, 30));
  }, []);

  useEffect(() => {
    document.documentElement.lang = locale;
    document.documentElement.dir = getLocaleDirection(locale);
  }, [locale]);

  useEffect(() => {
    let active = true;
    const load = async () => {
      try {
        const response = await fetch("/api/console/status", { cache: "no-store" });
        if (!response.ok) throw new Error("Status request failed");
        const next = await response.json() as ConsoleStatus;
        if (active) setStatus(next);
      } catch {
        if (active) setStatus({ backend: { state: "offline", checkedAt: new Date().toISOString() }, device: { state: "disconnected", lastSeen: null } });
      }
    };
    void load();
    const interval = window.setInterval(() => void load(), 20_000);
    return () => { active = false; window.clearInterval(interval); };
  }, []);

  const value = useMemo(() => ({ locale, setLocale, status, refreshStatus, activity, addActivity }), [locale, setLocale, status, refreshStatus, activity, addActivity]);
  return <ConsoleContext.Provider value={value}>{children}</ConsoleContext.Provider>;
}

export function useConsole() {
  const value = useContext(ConsoleContext);
  if (!value) throw new Error("useConsole must be used inside LocaleProvider");
  return value;
}

export function LocaleSwitcher() {
  const { locale, setLocale } = useConsole();
  return (
    <button
      type="button"
      onClick={() => setLocale(locale === "ar" ? "en" : "ar")}
      aria-label={locale === "ar" ? "Switch to English" : "Switch to Arabic"}
      className="inline-flex h-9 items-center gap-2 rounded-xl border border-border bg-card px-3 text-sm font-medium text-foreground transition hover:bg-muted"
    >
      <span className="text-muted-foreground">文</span>
      {locale === "ar" ? "English" : "العربية"}
    </button>
  );
}
