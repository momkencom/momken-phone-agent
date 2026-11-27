"use client";

import { useState } from "react";
import Image from "next/image";
import { AlertCircle, CheckCircle2, Clock3, Play, SkipForward, Smartphone, Terminal } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Textarea } from "@/components/ui/textarea";
import { useConsole } from "./locale-provider";

type WorkflowStep = { step: number; tool: string; status: "passed" | "failed" | "skipped"; durationMs?: number; result?: unknown; error?: string; reason?: string; evidence?: { type?: string; mimeType?: string; attached?: boolean } };
type WorkflowReport = { summary: { total: number; passed: number; failed: number; skipped: number; successRate: number; durationMs: number }; steps: WorkflowStep[] };
type ContentItem = { type?: string; text?: string; data?: string; mimeType?: string };
type WorkflowPayload = { report?: WorkflowReport; summary?: WorkflowReport["summary"]; steps?: WorkflowStep[]; completedSteps?: number };

function normalizeWorkflowReport(value: unknown): WorkflowReport | null {
  if (!value || typeof value !== "object") return null;
  const data = value as WorkflowPayload;
  if (data.report?.summary && Array.isArray(data.report.steps)) return data.report;
  if (data.summary && Array.isArray(data.steps)) return { summary: data.summary, steps: data.steps };
  if (!Array.isArray(data.steps)) return null;
  const steps = data.steps.filter((step): step is WorkflowStep => !!step && typeof step === "object" && typeof step.tool === "string" && ["passed", "failed", "skipped"].includes(step.status));
  if (steps.length !== data.steps.length) return null;
  const passed = steps.filter((step) => step.status === "passed").length;
  const failed = steps.filter((step) => step.status === "failed").length;
  const skipped = steps.filter((step) => step.status === "skipped").length;
  const total = steps.length;
  return { summary: { total, passed, failed, skipped, successRate: total ? passed / total * 100 : 0, durationMs: steps.reduce((sum, step) => sum + (step.durationMs ?? 0), 0) }, steps };
}

const starter = JSON.stringify({ steps: [
  { tool: "get_device_info", arguments: {} },
  { tool: "get_screen_state", arguments: {} },
  { tool: "take_screenshot", arguments: {} },
] }, null, 2);

export function AndroidWorkflowRunner() {
  const { locale, status, addActivity } = useConsole();
  const ar = locale === "ar";
  const [definition, setDefinition] = useState(starter);
  const [returnToChatGPT, setReturnToChatGPT] = useState(false);
  const [running, setRunning] = useState(false);
  const [report, setReport] = useState<WorkflowReport | null>(null);
  const [images, setImages] = useState<ContentItem[]>([]);
  const [error, setError] = useState<string | null>(null);
  const connected = status?.device.state === "connected";

  const execute = async () => {
    setRunning(true); setError(null); setReport(null); setImages([]);
    try {
      const parsed = JSON.parse(definition) as { steps?: unknown[] };
      const response = await fetch("/api/console/tools", {
        method: "POST", headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ name: "android_dev_workflow", arguments: { ...parsed, returnToChatGPT } }),
      });
      const payload = await response.json() as { result?: { content?: ContentItem[]; structuredContent?: unknown; isError?: boolean }; error?: string };
      if (!response.ok || payload.error) throw new Error(payload.error || (ar ? "فشل تنفيذ سير العمل" : "Workflow execution failed"));
      const content = payload.result?.content ?? [];
      const text = content.find((item) => item.type === "text")?.text;
      if (!text) throw new Error(ar ? "لم يصل تقرير من الهاتف" : "No workflow report was returned");
      let decoded: unknown;
      try { decoded = JSON.parse(text); } catch { decoded = null; }
      const normalized = normalizeWorkflowReport(payload.result?.structuredContent) ?? normalizeWorkflowReport(decoded);
      if (!normalized) throw new Error(ar ? "صيغة التقرير غير معروفة: لم تصل بيانات الخطوات المتوقعة" : "Unrecognized workflow report: expected step data was not returned");
      setReport(normalized);
      setImages(content.filter((item) => item.type === "image" && item.data));
      addActivity({ tool: "android_dev_workflow", state: normalized.summary.failed ? "error" : "success" });
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : (ar ? "تعذّر تنفيذ سير العمل" : "Could not run workflow"));
      addActivity({ tool: "android_dev_workflow", state: "error" });
    } finally { setRunning(false); }
  };

  return <Card className="overflow-hidden border-primary/20 shadow-sm">
    <CardHeader className="border-b border-border/70 bg-primary/[0.035]">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex items-center gap-3"><span className="flex size-10 items-center justify-center rounded-xl bg-primary text-primary-foreground"><Terminal className="size-5" /></span><div><CardTitle>{ar ? "مختبر تطوير Android" : "Android Dev Lab"}</CardTitle><CardDescription className="mt-1">{ar ? "شغّل سلسلة اختبارات متتابعة، واعرض تقرير كل خطوة وأدلتها." : "Run sequential device tests and inspect a structured report with evidence."}</CardDescription></div></div>
        <Badge variant={connected ? "default" : "secondary"}>{connected ? (ar ? "الهاتف متصل" : "Device connected") : (ar ? "الهاتف غير متصل" : "Device offline")}</Badge>
      </div>
    </CardHeader>
    <CardContent className="space-y-4 p-4 sm:p-5">
      <div className="flex items-center justify-between gap-2"><label htmlFor="android-workflow-json" className="text-sm font-semibold">{ar ? "تعريف الاختبار بصيغة JSON" : "Workflow definition (JSON)"}</label><span className="text-xs text-muted-foreground">{ar ? "حتى 10 خطوات" : "Up to 10 steps"}</span></div>
      <Textarea id="android-workflow-json" value={definition} onChange={(event) => setDefinition(event.target.value)} rows={9} spellCheck={false} className="min-h-48 font-mono text-xs leading-5" />
      <label className="flex items-center gap-2 text-sm"><input type="checkbox" checked={returnToChatGPT} onChange={(event) => setReturnToChatGPT(event.target.checked)} className="size-4 accent-primary" />{ar ? "العودة إلى تطبيق ChatGPT بعد انتهاء الاختبار" : "Return to ChatGPT after the workflow"}</label>
      <div className="flex flex-wrap items-center justify-between gap-3 border-t border-border pt-4"><p className="text-xs text-muted-foreground">{ar ? "الأدوات المسموحة فقط؛ يتوقف التنفيذ عند أول فشل." : "Approved tools only; execution stops at the first failure."}</p><Button onClick={() => void execute()} disabled={!connected || running}><Play className="me-2 size-4" />{running ? (ar ? "جارٍ التنفيذ..." : "Running...") : (ar ? "تشغيل الاختبار" : "Run workflow")}</Button></div>
      {running && <div className="flex items-center gap-2 rounded-xl bg-muted p-3 text-sm text-muted-foreground"><Smartphone className="size-4 animate-pulse" />{ar ? "تنفيذ الخطوات على الهاتف وجمع الأدلة..." : "Running device steps and collecting evidence..."}</div>}
      {error && <div role="alert" className="flex items-start gap-2 rounded-xl border border-destructive/20 bg-destructive/5 p-3 text-sm text-destructive"><AlertCircle className="mt-0.5 size-4 shrink-0" />{error}</div>}
      {report && <section aria-label={ar ? "تقرير سير العمل" : "Workflow report"} className="space-y-4 border-t border-border pt-4">
        <div className="flex flex-wrap items-center justify-between gap-2"><h3 className="text-sm font-semibold">{ar ? "تقرير التنفيذ" : "Execution report"}</h3><Badge variant={report.summary.failed ? "destructive" : "default"}>{report.summary.failed ? (ar ? "اكتمل مع أخطاء" : "Completed with errors") : (ar ? "نجاح" : "Passed")}</Badge></div>
        <div className="grid grid-cols-2 gap-2 sm:grid-cols-5">
          {[[ar ? "الإجمالي" : "Total", report.summary.total], [ar ? "ناجحة" : "Passed", report.summary.passed], [ar ? "فاشلة" : "Failed", report.summary.failed], [ar ? "متجاوزة" : "Skipped", report.summary.skipped], [ar ? "نسبة النجاح" : "Success", `${report.summary.successRate.toFixed(1)}%`]].map(([label, value]) => <div key={String(label)} className="rounded-xl bg-muted/60 p-3"><p className="text-[11px] text-muted-foreground">{label}</p><p className="mt-1 text-lg font-semibold tabular-nums">{value}</p></div>)}
        </div>
        <p className="flex items-center gap-2 text-xs text-muted-foreground"><Clock3 className="size-3.5" />{ar ? "المدة الكلية:" : "Total duration:"} {report.summary.durationMs} ms</p>
        <ol className="space-y-2">{report.steps.map((step) => <li key={step.step} className="rounded-xl border border-border p-3">
          <div className="flex flex-wrap items-center gap-2"><span className="flex size-6 items-center justify-center rounded-full bg-muted text-xs font-semibold">{step.step}</span><span className="min-w-0 flex-1 text-sm font-semibold">{step.tool}</span><Badge variant={step.status === "failed" ? "destructive" : "secondary"}>{step.status === "passed" ? (ar ? "ناجحة" : "Passed") : step.status === "failed" ? (ar ? "فاشلة" : "Failed") : (ar ? "متجاوزة" : "Skipped")}</Badge><span className="text-xs text-muted-foreground">{step.durationMs ?? 0} ms</span></div>
          {step.error && <p className="mt-2 text-xs text-destructive">{step.error}</p>}{step.reason && <p className="mt-2 flex items-center gap-1 text-xs text-muted-foreground"><SkipForward className="size-3" />{step.reason}</p>}
          {step.evidence?.attached && <p className="mt-2 flex items-center gap-1 text-xs text-emerald-700 dark:text-emerald-400"><CheckCircle2 className="size-3.5" />{ar ? "تم إرفاق دليل لقطة الشاشة" : "Screenshot evidence attached"}</p>}
          {step.result !== undefined && step.tool !== "take_screenshot" && <pre className="mt-2 max-h-40 overflow-auto whitespace-pre-wrap break-words rounded-lg bg-muted/60 p-2 text-[11px] leading-5">{typeof step.result === "string" ? step.result : JSON.stringify(step.result, null, 2)}</pre>}
        </li>)}</ol>
        {images.map((item, index) => <div key={index} className="space-y-2"><p className="text-xs font-semibold">{ar ? "لقطة شاشة من الجهاز" : "Device screenshot"}</p><div className="overflow-hidden rounded-xl border bg-black"><Image src={`data:${item.mimeType || "image/jpeg"};base64,${item.data}`} alt={ar ? "لقطة شاشة Android" : "Android device screenshot"} width={480} height={800} unoptimized className="mx-auto max-h-[560px] max-w-full object-contain" /></div></div>)}
      </section>}
    </CardContent>
  </Card>;
}
