"use client";

import { useState } from "react";
import { mcpServerUrl, siteBaseUrl } from "@/lib/site-config";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { useConsole } from "@/components/console/locale-provider";
import { Check, Clipboard, ExternalLink, KeyRound, Link2, RefreshCw, ShieldCheck, Waypoints } from "lucide-react";

const issuer = siteBaseUrl;
const endpoint = mcpServerUrl;
const discovery = `${issuer}/.well-known/oauth-authorization-server`;

function CopyButton({ value, label, copiedLabel }: { value: string; label: string; copiedLabel: string }) {
  const [copied, setCopied] = useState(false);
  async function copy() {
    try {
      await navigator.clipboard.writeText(value);
      setCopied(true);
      window.setTimeout(() => setCopied(false), 1800);
    } catch {
      setCopied(false);
    }
  }
  return <Button variant="outline" size="sm" onClick={() => void copy()} aria-label={label}><>{copied ? <Check className="me-2 size-4 text-finance-emerald-strong" /> : <Clipboard className="me-2 size-4" />}{copied ? copiedLabel : label}</></Button>;
}

export function IntegrationCenter() {
  const { locale, status, refreshStatus } = useConsole();
  const ar = locale === "ar";
  const online = status?.backend.state === "online";
  const rows = [
    { icon: KeyRound, title: "OAuth 2.1 + PKCE", detail: ar ? "تدفق Authorization Code مع S256 والتحقق من redirect URI." : "Authorization Code flow with S256 and strict redirect URI validation." },
    { icon: Waypoints, title: "Dynamic Client Registration", detail: ar ? "تسجيل عميل MCP تلقائياً دون سر ثابت مضمن في ChatGPT." : "MCP clients register dynamically; no embedded static client secret." },
    { icon: RefreshCw, title: "Refresh token rotation", detail: ar ? "رموز وصول قصيرة العمر مع تدوير refresh token ودعم offline_access." : "Short-lived access tokens, rotating refresh tokens and offline_access." },
    { icon: ShieldCheck, title: "Scoped permissions", detail: ar ? "صلاحيات منفصلة لقراءة الجهاز والتطبيقات والتحكم والتثبيت ومشاركة الشاشة وفحص الواجهة والمتصفح." : "Separate scopes for device/app read, app control/install, screen capture, UI inspection and browser control." },
  ];
  return (
    <div className="space-y-6">
      <header className="flex flex-col justify-between gap-4 sm:flex-row sm:items-end"><div><Badge variant="outline" className="mb-2 rounded-full">MCP · OAuth 2.1</Badge><h1 className="text-2xl font-bold tracking-tight sm:text-3xl">{ar ? "تكاملات MCP" : "MCP integrations"}</h1><p className="mt-2 max-w-2xl text-sm leading-6 text-muted-foreground">{ar ? "اربط Momken Phone Agent بعميل MCP خارجي مثل ChatGPT مع تفويض آمن وصلاحيات محددة." : "Connect Momken Phone Agent to an external MCP client such as ChatGPT using secure authorization and scoped permissions."}</p></div><div className="flex items-center gap-2"><Badge variant={online ? "default" : "secondary"} className={online ? "bg-finance-emerald text-[#171717] hover:bg-finance-emerald" : ""}>{online ? (ar ? "الخادم متصل" : "Server online") : (ar ? "حالة الخادم غير متاحة" : "Server status unavailable")}</Badge><Button variant="outline" size="icon" onClick={() => void refreshStatus()} aria-label={ar ? "تحديث الحالة" : "Refresh status"}><RefreshCw className="size-4" /></Button></div></header>

      <Card className="overflow-hidden border-border/80 shadow-sm">
        <CardHeader className="border-b border-border/70 bg-muted/25"><div className="flex items-center gap-3"><span className="flex size-10 items-center justify-center rounded-xl bg-primary text-primary-foreground"><Link2 className="size-5" /></span><div><CardTitle>{ar ? "نقطة اتصال MCP" : "MCP endpoint"}</CardTitle><CardDescription>{ar ? "استخدم هذا العنوان عند إضافة خادم مخصص في عميل MCP." : "Use this URL when adding the custom server to your MCP client."}</CardDescription></div></div></CardHeader>
        <CardContent className="space-y-4 p-4 sm:p-6">
          <div className="space-y-2"><p className="text-xs font-medium text-muted-foreground">MCP Streamable HTTP</p><div className="flex flex-col gap-2 rounded-xl border border-border bg-background p-3 sm:flex-row sm:items-center"><code className="min-w-0 flex-1 break-all text-xs sm:text-sm">{endpoint}</code><CopyButton value={endpoint} label={ar ? "نسخ العنوان" : "Copy URL"} copiedLabel={ar ? "تم النسخ" : "Copied"} /></div></div>
          <div className="space-y-2"><p className="text-xs font-medium text-muted-foreground">OAuth authorization server discovery</p><div className="flex flex-col gap-2 rounded-xl border border-border bg-background p-3 sm:flex-row sm:items-center"><code className="min-w-0 flex-1 break-all text-xs sm:text-sm">{discovery}</code><CopyButton value={discovery} label={ar ? "نسخ رابط الاكتشاف" : "Copy discovery URL"} copiedLabel={ar ? "تم النسخ" : "Copied"} /></div></div>
          <div className="flex flex-wrap gap-2"><Button variant="outline" size="sm" onClick={() => window.open(discovery, "_blank", "noopener,noreferrer")}><ExternalLink className="me-2 size-4" />{ar ? "عرض بيانات OAuth" : "View OAuth metadata"}</Button><Badge variant="secondary">HTTPS</Badge><Badge variant="secondary">Streamable HTTP</Badge><Badge variant="secondary">PKCE S256</Badge></div>
        </CardContent>
      </Card>

      <div className="grid gap-3 sm:grid-cols-2">{rows.map((row) => <Card key={row.title} className="border-border/80 shadow-sm"><CardContent className="flex gap-3 p-4"><span className="flex size-9 shrink-0 items-center justify-center rounded-lg bg-finance-emerald/10 text-finance-emerald-strong"><row.icon className="size-4" /></span><div><p className="text-sm font-semibold">{row.title}</p><p className="mt-1 text-xs leading-5 text-muted-foreground">{row.detail}</p></div></CardContent></Card>)}</div>

      <Card className="border-border/80 shadow-sm"><CardHeader><CardTitle>{ar ? "الربط مع ChatGPT" : "Connect with ChatGPT"}</CardTitle><CardDescription>{ar ? "خطوات الربط من واجهة ChatGPT على الويب، إذا كانت الميزة متاحة في خطتك." : "Connect from ChatGPT on the web, if custom MCP connections are enabled for your plan."}</CardDescription></CardHeader><CardContent className="space-y-4"><ol className="list-inside list-decimal space-y-2 text-sm leading-6 text-muted-foreground"><li>{ar ? "افتح إعدادات ChatGPT ثم Apps أو Plugins، واختر إضافة خادم MCP مخصص." : "Open ChatGPT Settings, then Apps or Plugins, and choose to add a custom MCP server."}</li><li>{ar ? "أدخل عنوان MCP أعلاه، واختر OAuth عند إعداد المصادقة." : "Enter the MCP URL above and select OAuth as the authentication method."}</li><li>{ar ? "أكمل تسجيل الدخول عبر Momken Identity وراجع الصلاحيات المطلوبة قبل الموافقة." : "Complete sign-in through Momken Identity and review requested scopes before approving."}</li><li>{ar ? "بعد فحص الأدوات، اختبر أداة قراءة أولاً ثم اختبر إجراءات التحكم بعد مراجعة أذوناتها." : "After tool discovery, test a read-only tool first; test control actions only after reviewing their permissions."}</li></ol><div className="rounded-xl border border-finance-amber/40 bg-finance-amber/10 p-3 text-xs leading-5 text-muted-foreground">{ar ? "تنبيه التوفر: الاتصالات المخصصة وMCP الكامل متاحة على ChatGPT Business وEnterprise وEdu. خطة Pro تتيح read/fetch فقط، والاتصال المخصص غير متاح على Free. إعداد التطبيقات المخصصة يتم من الويب وليس تطبيق الهاتف. كما أن حالة الخادم Online لا تعني اكتمال تفويض ChatGPT." : "Availability: custom MCP connections and full MCP are available on ChatGPT Business, Enterprise and Edu. Pro supports read/fetch only; custom MCP is not available on Free. Setup is web-only, not in the mobile app. An Online server status does not mean ChatGPT authorization has completed."}</div><a className="inline-flex items-center gap-2 text-xs font-medium text-muted-foreground underline underline-offset-4 hover:text-foreground" href="https://help.openai.com/en/articles/12584461-connecting-custom-mcp-servers-in-chatgpt" target="_blank" rel="noreferrer"><ExternalLink className="size-3.5" />{ar ? "دليل OpenAI الرسمي لربط خوادم MCP" : "OpenAI guide: connect custom MCP servers"}</a></CardContent></Card>
    </div>
  );
}
