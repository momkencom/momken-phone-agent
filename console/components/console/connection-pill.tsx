import { Badge } from "@/components/ui/badge";
import type { Locale } from "@/lib/i18n";

type ConnectionState = "online" | "offline" | "connected" | "disconnected" | "unknown";

export function ConnectionPill({ state, locale = "en" }: { state: ConnectionState; locale?: Locale }) {
  const labels: Record<ConnectionState, Record<Locale, string>> = {
    online: { ar: "متصل", en: "Online" },
    connected: { ar: "متصل", en: "Connected" },
    offline: { ar: "غير متصل", en: "Offline" },
    disconnected: { ar: "غير متصل", en: "Disconnected" },
    unknown: { ar: "غير معروف", en: "Unknown" },
  };
  const variant = state === "online" || state === "connected" ? "default" : "secondary";
  return <Badge variant={variant} className={state === "online" || state === "connected" ? "border-emerald-500/20 bg-emerald-500/10 text-emerald-700 dark:text-emerald-400" : "border-border bg-muted text-muted-foreground"}>{labels[state][locale]}</Badge>;
}
