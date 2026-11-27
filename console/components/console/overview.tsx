"use client";

import Link from "next/link";
import { Activity, ArrowUpLeft, ArrowUpRight, CheckCircle2, Clock3, Cpu, ExternalLink, MonitorSmartphone, ShieldCheck, Smartphone, Wrench, Zap } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { ConnectionPill } from "./connection-pill";
import { useConsole } from "./locale-provider";

function MetricCard({ icon: Icon, label, value, detail, tone = "default" }: { icon: typeof Cpu; label: string; value: string; detail: string; tone?: "default" | "green" | "amber" }) {
  return (
    <Card className="border-border/80 shadow-sm">
      <CardContent className="flex items-start justify-between gap-3 p-5">
        <div className="min-w-0"><p className="text-xs font-medium text-muted-foreground">{label}</p><p className="mt-2 text-2xl font-semibold tracking-tight">{value}</p><p className="mt-1 text-xs text-muted-foreground">{detail}</p></div>
        <div className={`flex size-10 shrink-0 items-center justify-center rounded-xl ${tone === "green" ? "bg-emerald-500/10 text-emerald-600" : tone === "amber" ? "bg-amber-500/10 text-amber-600" : "bg-primary/10 text-primary"}`}><Icon className="size-5" /></div>
      </CardContent>
    </Card>
  );
}

export function Overview() {
  const { locale, status, activity, refreshStatus } = useConsole();
  const ar = locale === "ar";
  const backendOnline = status?.backend.state === "online";
  const deviceConnected = status?.device.state === "connected";
  const checked = status?.backend.checkedAt ? new Date(status.backend.checkedAt).toLocaleTimeString(ar ? "ar-YE" : "en-US", { hour: "2-digit", minute: "2-digit" }) : "—";
  const lastSeen = status?.device.lastSeen ? new Date(status.device.lastSeen).toLocaleString(ar ? "ar-YE" : "en-US", { dateStyle: "medium", timeStyle: "short" }) : (ar ? "لا توجد إشارة بعد" : "No heartbeat yet");

  return (
    <div className="space-y-7">
      <section className="flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
        <div><div className="mb-2 flex items-center gap-2"><Badge variant="outline" className="rounded-full">{ar ? "مساحة خاصة" : "Private workspace"}</Badge><span className="text-xs text-muted-foreground">{ar ? "لوحة تحكم الجهاز" : "Device control center"}</span></div><h1 className="text-2xl font-bold tracking-tight sm:text-3xl">{ar ? "مرحباً بك في مركز التحكم" : "Welcome to your control center"}</h1><p className="mt-2 max-w-2xl text-sm leading-6 text-muted-foreground">{ar ? "راقب اتصال هاتفك، واستكشف الأدوات، ونفّذ المهام المصرّح بها من مكان واحد." : "Monitor your phone connection, explore tools, and run approved tasks from one place."}</p></div>
        <Button variant="outline" onClick={() => void refreshStatus()}><Activity className="me-2 size-4" />{ar ? "تحديث الحالة" : "Refresh status"}</Button>
      </section>

      <section className="grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
        <MetricCard icon={Cpu} label={ar ? "خدمة Backend" : "Backend service"} value={status ? (backendOnline ? (ar ? "يعمل" : "Online") : (ar ? "متوقف" : "Offline")) : (ar ? "جارٍ الفحص" : "Checking")} detail={ar ? `آخر فحص ${checked}` : `Last checked ${checked}`} tone={backendOnline ? "green" : "amber"} />
        <MetricCard icon={Smartphone} label={ar ? "هاتف Android" : "Android phone"} value={status ? (deviceConnected ? (ar ? "متصل" : "Connected") : (ar ? "غير متصل" : "Offline")) : "—"} detail={lastSeen} tone={deviceConnected ? "green" : "amber"} />
        <MetricCard icon={Wrench} label={ar ? "أدوات MCP" : "MCP tools"} value="48" detail={ar ? "أداة متاحة في الخدمة" : "Tools exposed by the backend"} />
        <MetricCard icon={ShieldCheck} label={ar ? "حماية الأوامر" : "Action security"} value={ar ? "مفعّلة" : "Enabled"} detail={ar ? "تأكيد قبل الإجراءات الحساسة" : "Confirmation for sensitive actions"} tone="green" />
      </section>

      <section className="grid gap-4 xl:grid-cols-[1.4fr_0.9fr]">
        <Card className="overflow-hidden border-border/80 shadow-sm">
          <CardHeader className="flex flex-row items-start justify-between gap-3 border-b border-border/70 bg-card">
            <div><CardTitle>{ar ? "حالة الهاتف" : "Phone connection"}</CardTitle><CardDescription className="mt-1">{ar ? "حالة الاتصال الفعلية من خدمة Agent" : "Live state reported by the Agent relay"}</CardDescription></div>
            <ConnectionPill state={status?.device.state ?? "unknown"} locale={locale} />
          </CardHeader>
          <CardContent className="grid gap-5 p-5 sm:grid-cols-[1fr_auto] sm:items-center">
            <div className="flex items-center gap-4"><div className="flex size-14 shrink-0 items-center justify-center rounded-2xl bg-muted"><MonitorSmartphone className="size-7 text-muted-foreground" /></div><div><p className="font-semibold">{ar ? "جهاز Android المرتبط" : "Paired Android device"}</p><p className="mt-1 text-xs text-muted-foreground">{deviceConnected ? (ar ? "يستجيب لطلبات الاتصال" : "Responding to relay polls") : (ar ? "افتح تطبيق Momken Phone Agent على الهاتف" : "Open Momken Phone Agent on your phone")}</p><p className="mt-2 text-xs text-muted-foreground">{ar ? "آخر ظهور:" : "Last seen:"} {lastSeen}</p></div></div>
            <Link href="/devices" className="inline-flex h-9 items-center rounded-lg bg-primary px-3 text-sm font-medium text-primary-foreground shadow-sm transition hover:bg-primary/80">{ar ? "تفاصيل الجهاز" : "Device details"}<ArrowUpLeft className="ms-2 size-4 rtl:rotate-0 ltr:rotate-180" /></Link>
          </CardContent>
        </Card>

        <Card className="border-border/80 shadow-sm">
          <CardHeader><CardTitle>{ar ? "الوصول السريع" : "Quick access"}</CardTitle><CardDescription>{ar ? "ابدأ من أكثر المهام استخداماً" : "Jump into common workflows"}</CardDescription></CardHeader>
          <CardContent className="grid gap-2">
            <Link href="/tools" className="group flex items-center gap-3 rounded-xl border border-border/70 p-3 transition hover:border-primary/30 hover:bg-muted/50"><span className="flex size-9 items-center justify-center rounded-lg bg-primary/10 text-primary"><Wrench className="size-4" /></span><span className="min-w-0 flex-1"><span className="block text-sm font-semibold">{ar ? "استكشاف أدوات MCP" : "Explore MCP tools"}</span><span className="block text-xs text-muted-foreground">{ar ? "قراءة الشاشة والتحكم والملفات" : "Screen, control and file tools"}</span></span><ArrowUpRight className="size-4 text-muted-foreground transition group-hover:text-primary" /></Link>
            <Link href="/devices" className="group flex items-center gap-3 rounded-xl border border-border/70 p-3 transition hover:border-primary/30 hover:bg-muted/50"><span className="flex size-9 items-center justify-center rounded-lg bg-sky-500/10 text-sky-600"><Smartphone className="size-4" /></span><span className="min-w-0 flex-1"><span className="block text-sm font-semibold">{ar ? "إعداد الهاتف" : "Set up your phone"}</span><span className="block text-xs text-muted-foreground">{ar ? "الاتصال والصلاحيات المطلوبة" : "Connection and permissions"}</span></span><ArrowUpRight className="size-4 text-muted-foreground transition group-hover:text-primary" /></Link>
          </CardContent>
        </Card>
      </section>

      <section className="grid gap-4 xl:grid-cols-[1fr_1fr]">
        <Card className="border-border/80 shadow-sm">
          <CardHeader><CardTitle>{ar ? "إمكانات الوكيل" : "Agent capabilities"}</CardTitle><CardDescription>{ar ? "ما يمكن تنفيذه بعد منح الصلاحيات على الهاتف" : "What can be done after granting permissions on the phone"}</CardDescription></CardHeader>
          <CardContent className="grid gap-3 sm:grid-cols-2">
            {[{ icon: Smartphone, title: ar ? "معلومات الجهاز" : "Device info", desc: ar ? "الطراز وإصدار Android" : "Model and Android version" }, { icon: MonitorSmartphone, title: ar ? "الشاشة وإمكانية الوصول" : "Screen & accessibility", desc: ar ? "قراءة النص والتقاط الشاشة" : "Read text and capture screen" }, { icon: Zap, title: ar ? "التحكم التفاعلي" : "Interactive control", desc: ar ? "النقر وكتابة النص في وضع التحكم الكامل" : "Tap and type in full-control mode" }, { icon: ShieldCheck, title: ar ? "الملفات والإشعارات" : "Files & notifications", desc: ar ? "ضمن النطاق الذي يحدده المستخدم" : "Within owner-selected scope" }].map((item) => <div key={item.title} className="flex gap-3 rounded-xl bg-muted/40 p-3"><item.icon className="mt-0.5 size-4 shrink-0 text-muted-foreground" /><div><p className="text-sm font-medium">{item.title}</p><p className="mt-1 text-xs leading-5 text-muted-foreground">{item.desc}</p></div></div>)}
          </CardContent>
        </Card>
        <Card className="border-border/80 shadow-sm">
          <CardHeader className="flex flex-row items-center justify-between gap-3"><div><CardTitle>{ar ? "نشاط هذه الجلسة" : "Session activity"}</CardTitle><CardDescription className="mt-1">{ar ? "لا يتم حفظ السجل بعد إغلاق الجلسة" : "Activity is not persisted after this session"}</CardDescription></div><Badge variant="secondary">{activity.length}</Badge></CardHeader>
          <CardContent className="space-y-3">
            {activity.length === 0 ? <div className="rounded-xl border border-dashed border-border p-6 text-center"><Clock3 className="mx-auto mb-2 size-5 text-muted-foreground" /><p className="text-sm font-medium">{ar ? "لا يوجد نشاط بعد" : "No activity yet"}</p><p className="mt-1 text-xs text-muted-foreground">{ar ? "ستظهر هنا نتائج الأدوات التي تشغّلها" : "Tool runs from this session will appear here"}</p></div> : activity.slice(0, 4).map((item) => <div key={item.id} className="flex items-center gap-3"><span className={`flex size-8 items-center justify-center rounded-lg ${item.state === "success" ? "bg-emerald-500/10 text-emerald-600" : "bg-destructive/10 text-destructive"}`}><CheckCircle2 className="size-4" /></span><div className="min-w-0 flex-1"><p className="truncate text-sm font-medium">{item.tool}</p><p className="text-[11px] text-muted-foreground">{new Date(item.createdAt).toLocaleTimeString(ar ? "ar-YE" : "en-US", { hour: "2-digit", minute: "2-digit" })}</p></div><Badge variant="outline">{item.state === "success" ? (ar ? "نجاح" : "Success") : (ar ? "فشل" : "Failed")}</Badge></div>)}
            <Link href="/activity" className="flex w-full items-center justify-center rounded-lg px-3 py-2 text-sm text-muted-foreground transition hover:bg-muted">{ar ? "عرض كل النشاط" : "View all activity"}<ExternalLink className="ms-2 size-3.5" /></Link>
          </CardContent>
        </Card>
      </section>
    </div>
  );
}
