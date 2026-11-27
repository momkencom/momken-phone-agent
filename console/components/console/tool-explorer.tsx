"use client";

import { useMemo, useState } from "react";
import Image from "next/image";
import { AlertCircle, CheckCircle2, FileText, LoaderCircle, Search, ShieldCheck, Smartphone, Terminal, WandSparkles } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { PHONE_TOOLS, type ToolDefinition } from "@/lib/tools";
import type { AllowedToolName } from "@/lib/validation";
import { useConsole } from "./locale-provider";
import { ToolAction } from "./tool-action";

const categoryLabels = {
  device: { ar: "الجهاز", en: "Device" },
  screen: { ar: "الشاشة", en: "Screen" },
  control: { ar: "التحكم", en: "Control" },
  apps: { ar: "التطبيقات", en: "Apps" },
};

type ToolContent = { type?: string; text?: string; data?: string; mimeType?: string };

export function ToolExplorer({ initialTool }: { initialTool?: AllowedToolName }) {
  const { locale, status, addActivity } = useConsole();
  const [query, setQuery] = useState("");
  const [selectedName, setSelectedName] = useState<AllowedToolName>(initialTool ?? "get_device_info");
  const [values, setValues] = useState<Record<string, string>>({});
  const [running, setRunning] = useState(false);
  const [result, setResult] = useState<ToolContent[] | null>(null);
  const [error, setError] = useState<string | null>(null);
  const selected = PHONE_TOOLS.find((tool) => tool.name === selectedName) ?? PHONE_TOOLS[0];
  const filtered = useMemo(() => PHONE_TOOLS.filter((tool) => {
    const search = `${tool.name} ${tool.title.ar} ${tool.title.en} ${tool.description.ar} ${tool.description.en}`.toLowerCase();
    return search.includes(query.toLowerCase());
  }), [query]);
  const connected = status?.device.state === "connected";

  const choose = (tool: ToolDefinition) => {
    setSelectedName(tool.name);
    setValues({});
    setResult(null);
    setError(null);
  };

  const execute = async () => {
    setRunning(true);
    setError(null);
    setResult(null);
    const args = Object.fromEntries(selected.fields.map((field) => [
      field.name,
      field.type === "number" ? Number(values[field.name] ?? 0) : (values[field.name] ?? ""),
    ]));
    try {
      const response = await fetch("/api/console/tools", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ name: selected.name, arguments: args }),
      });
      const payload = await response.json() as { result?: { content?: ToolContent[]; isError?: boolean }; error?: string };
      if (!response.ok || payload.error) throw new Error(payload.error || "Tool request failed");
      const content = payload.result?.content ?? [{ type: "text", text: JSON.stringify(payload.result ?? {}, null, 2) }];
      setResult(content);
      addActivity({ tool: selected.name, state: payload.result?.isError ? "error" : "success" });
    } catch (cause) {
      const message = cause instanceof Error ? cause.message : "تعذّر تنفيذ الأمر";
      setError(message);
      addActivity({ tool: selected.name, state: "error" });
    } finally {
      setRunning(false);
    }
  };

  return (
    <div className="grid gap-5 xl:grid-cols-[minmax(0,0.9fr)_minmax(420px,1.1fr)]">
      <Card className="min-w-0 border-border/80 shadow-sm">
        <CardHeader className="gap-3">
          <div className="flex items-center justify-between gap-2">
            <div><CardTitle>{locale === "ar" ? "أدوات الهاتف" : "Phone tools"}</CardTitle><CardDescription className="mt-1">{locale === "ar" ? `${PHONE_TOOLS.length} أداة متاحة عبر MCP` : `${PHONE_TOOLS.length} tools available through MCP`}</CardDescription></div>
            <Badge variant="secondary">{PHONE_TOOLS.length} MCP</Badge>
          </div>
          <div className="relative"><Search className="pointer-events-none absolute start-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" /><Input value={query} onChange={(event) => setQuery(event.target.value)} placeholder={locale === "ar" ? "ابحث عن أداة..." : "Search tools..."} className="ps-9" /></div>
        </CardHeader>
        <CardContent className="space-y-2">
          {filtered.map((tool) => {
            const active = selected.name === tool.name;
            return (
              <button key={tool.name} type="button" onClick={() => choose(tool)} className={`flex w-full items-start gap-3 rounded-xl border p-3 text-start transition ${active ? "border-primary/50 bg-primary/5 ring-1 ring-primary/10" : "border-transparent bg-muted/40 hover:border-border hover:bg-muted/70"}`}>
                <span className={`mt-0.5 flex size-9 shrink-0 items-center justify-center rounded-xl ${active ? "bg-primary text-primary-foreground" : "bg-background text-muted-foreground"}`}><Terminal className="size-4" /></span>
                <span className="min-w-0 flex-1"><span className="flex flex-wrap items-center gap-2 text-sm font-semibold">{locale === "ar" ? tool.title.ar : tool.title.en}{tool.requiresConfirmation && <ShieldCheck className="size-3.5 text-amber-600" />}</span><span className="mt-1 block text-xs leading-5 text-muted-foreground">{locale === "ar" ? tool.description.ar : tool.description.en}</span><span className="mt-2 block text-[10px] text-muted-foreground">{tool.name}</span></span>
                <Badge variant="outline" className="shrink-0 text-[10px]">{categoryLabels[tool.category][locale]}</Badge>
              </button>
            );
          })}
          {filtered.length === 0 && <div className="rounded-xl border border-dashed p-8 text-center text-sm text-muted-foreground">{locale === "ar" ? "لا توجد أدوات مطابقة" : "No matching tools"}</div>}
        </CardContent>
      </Card>

      <Card className="min-w-0 border-border/80 shadow-sm">
        <CardHeader>
          <div className="flex items-center gap-3"><div className="flex size-10 items-center justify-center rounded-xl bg-primary/10 text-primary"><WandSparkles className="size-5" /></div><div className="min-w-0"><CardTitle>{locale === "ar" ? selected.title.ar : selected.title.en}</CardTitle><CardDescription className="mt-1">{selected.name}</CardDescription></div></div>
          <p className="text-sm leading-6 text-muted-foreground">{locale === "ar" ? selected.description.ar : selected.description.en}</p>
        </CardHeader>
        <CardContent className="space-y-5">
          {selected.fields.length > 0 ? <div className="space-y-4">{selected.fields.map((field) => <label key={field.name} className="block space-y-2"><span className="text-sm font-medium">{field.label[locale]}</span>{field.name === "text" ? <Textarea value={values[field.name] ?? ""} onChange={(event) => setValues((current) => ({ ...current, [field.name]: event.target.value }))} maxLength={4000} placeholder={field.placeholder} rows={4} /> : <Input type={field.type} min={field.type === "number" ? 0 : undefined} max={field.type === "number" ? 10000 : undefined} value={values[field.name] ?? ""} onChange={(event) => setValues((current) => ({ ...current, [field.name]: event.target.value }))} placeholder={field.placeholder} />}</label>)}</div> : <div className="rounded-xl border border-dashed border-border bg-muted/30 px-4 py-6 text-center"><Smartphone className="mx-auto mb-2 size-5 text-muted-foreground" /><p className="text-sm font-medium">{locale === "ar" ? "لا تحتاج هذه الأداة إلى مدخلات" : "This tool needs no input"}</p><p className="mt-1 text-xs text-muted-foreground">{locale === "ar" ? "سيتم إرسال الطلب إلى الهاتف المرتبط" : "The request will be sent to the paired phone"}</p></div>}

          {!connected && <div className="flex items-start gap-2 rounded-xl border border-amber-500/20 bg-amber-500/5 p-3 text-xs leading-5 text-amber-800 dark:text-amber-300"><AlertCircle className="mt-0.5 size-4 shrink-0" /><span>{locale === "ar" ? "الهاتف غير متصل حالياً. شغّل تطبيق Agent على الهاتف وانتظر ظهور حالة الاتصال قبل تنفيذ الأوامر." : "The phone is not currently connected. Start the Agent app and wait for it to connect before running tools."}</span></div>}

          <div className="flex flex-wrap items-center justify-between gap-3 border-t border-border pt-4">
            <p className="text-xs text-muted-foreground">{selected.requiresConfirmation ? (locale === "ar" ? "يتطلب تأكيداً إضافياً" : "Requires extra confirmation") : (locale === "ar" ? "يخضع لوضع الصلاحيات المختار على الهاتف" : "Governed by the phone's selected control mode")}</p>
            <ToolAction locale={locale} title={locale === "ar" ? selected.title.ar : selected.title.en} requiresConfirmation={selected.requiresConfirmation} onExecute={() => void execute()} disabled={!connected || running || selected.fields.some((field) => !values[field.name]?.trim())} label={running ? (locale === "ar" ? "جارٍ التنفيذ..." : "Running...") : (locale === "ar" ? "تنفيذ الأداة" : "Run tool")} />
          </div>

          {running && <div className="flex items-center gap-2 rounded-xl bg-muted p-3 text-sm text-muted-foreground"><LoaderCircle className="size-4 animate-spin" />{locale === "ar" ? "بانتظار رد الهاتف..." : "Waiting for the phone..."}</div>}
          {error && <div role="alert" className="flex items-start gap-2 rounded-xl border border-destructive/20 bg-destructive/5 p-3 text-sm text-destructive"><AlertCircle className="mt-0.5 size-4 shrink-0" />{error}</div>}
          {result && <div className="space-y-3 rounded-xl border border-border bg-muted/30 p-4"><div className="flex items-center gap-2 text-sm font-semibold"><CheckCircle2 className="size-4 text-emerald-600" />{locale === "ar" ? "نتيجة التنفيذ" : "Execution result"}</div>{result.map((item, index) => item.type === "image" && item.data ? <div key={index} className="overflow-hidden rounded-lg border bg-black"><Image src={`data:${item.mimeType || "image/jpeg"};base64,${item.data}`} alt={locale === "ar" ? "لقطة شاشة Android" : "Android screenshot"} width={480} height={800} unoptimized className="mx-auto max-h-[520px] max-w-full object-contain" /></div> : <div key={index} className="flex gap-2 text-sm"><FileText className="mt-0.5 size-4 shrink-0 text-muted-foreground" /><pre className="max-w-full overflow-x-auto whitespace-pre-wrap break-words font-mono text-xs leading-6">{item.text ?? JSON.stringify(item)}</pre></div>)}</div>}
        </CardContent>
      </Card>
    </div>
  );
}
