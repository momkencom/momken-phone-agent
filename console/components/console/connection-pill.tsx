import { Badge } from "@/components/ui/badge";

export function ConnectionPill({ state }: { state: "online" | "offline" | "connected" | "disconnected" | "unknown" }) {
  const labels = {
    online: "Online · متصل",
    connected: "Connected · متصل",
    offline: "Offline · غير متصل",
    disconnected: "Disconnected · غير متصل",
    unknown: "Unknown · غير معروف",
  };
  const variant = state === "online" || state === "connected" ? "default" : "secondary";
  return <Badge variant={variant} className={state === "online" || state === "connected" ? "border-emerald-500/20 bg-emerald-500/10 text-emerald-700 dark:text-emerald-400" : "border-border bg-muted text-muted-foreground"}>{labels[state]}</Badge>;
}
