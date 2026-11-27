"use client";

import { useEffect, useState } from "react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { useConsole } from "@/components/console/locale-provider";
import { Clock3, Fingerprint, LogOut, ShieldCheck, UserRound } from "lucide-react";

type Session = { authenticated: boolean; user: { subject: string; email: string }; expires_at: string };

export function AccountCenter() {
  const { locale } = useConsole();
  const ar = locale === "ar";
  const [session, setSession] = useState<Session | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(false);

  useEffect(() => {
    let active = true;
    fetch("/api/console/session", { cache: "no-store" })
      .then(async (response) => {
        if (!response.ok) throw new Error("Session unavailable");
        return await response.json() as Session;
      })
      .then((value) => { if (active) setSession(value); })
      .catch(() => { if (active) setError(true); })
      .finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
  }, []);

  async function signOut() {
    await fetch("/console/logout", { method: "POST" }).catch(() => undefined);
    // The Go auth endpoint is routed separately by Nginx; force a full navigation.
    // eslint-disable-next-line @next/next/no-location-assign-relative-destination
    window.location.assign("/console/login");
  }

  const expires = session?.expires_at ? new Date(session.expires_at).toLocaleString(ar ? "ar-YE" : "en-US", { dateStyle: "medium", timeStyle: "short" }) : "—";
  return (
    <div className="space-y-6">
      <header><Badge variant="outline" className="mb-2 rounded-full">{ar ? "الهوية والأمان" : "Identity & security"}</Badge><h1 className="text-2xl font-bold tracking-tight sm:text-3xl">{ar ? "الحساب والأمان" : "Account & security"}</h1><p className="mt-2 text-sm text-muted-foreground">{ar ? "إدارة جلسة الدخول وحالة الهوية المرتبطة بمساحة العمل." : "Manage your sign-in session and the identity linked to this workspace."}</p></header>
      <div className="grid gap-4 xl:grid-cols-[1.25fr_0.75fr]">
        <Card className="border-border/80 shadow-sm">
          <CardHeader><div className="flex items-center gap-3"><span className="flex size-10 items-center justify-center rounded-xl bg-muted"><UserRound className="size-5" /></span><div><CardTitle>{ar ? "حساب Momken Identity" : "Momken Identity account"}</CardTitle><CardDescription>{ar ? "حساب موحّد لتسجيل الدخول إلى لوحة التحكم" : "Your unified sign-in identity for the console"}</CardDescription></div></div></CardHeader>
          <CardContent className="space-y-4">
            {loading ? <div className="h-16 animate-pulse rounded-xl bg-muted" /> : error || !session ? <div className="rounded-xl border border-dashed p-4 text-sm text-muted-foreground">{ar ? "تعذر تحميل معلومات الجلسة. أعد تسجيل الدخول للتحقق من حسابك." : "Could not load session details. Sign in again to verify your account."}</div> : <>
              <div className="rounded-xl border border-border bg-muted/30 p-4"><p className="text-xs text-muted-foreground">{ar ? "البريد الإلكتروني" : "Email address"}</p><p className="mt-1 break-all text-sm font-semibold">{session.user.email || session.user.subject}</p></div>
              <div className="grid gap-3 sm:grid-cols-2"><div className="rounded-xl border border-border p-4"><div className="flex items-center gap-2 text-xs text-muted-foreground"><Fingerprint className="size-4" />{ar ? "معرّف الهوية" : "Identity subject"}</div><p className="mt-2 break-all font-mono text-xs">{session.user.subject}</p></div><div className="rounded-xl border border-border p-4"><div className="flex items-center gap-2 text-xs text-muted-foreground"><Clock3 className="size-4" />{ar ? "انتهاء الجلسة" : "Session expiry"}</div><p className="mt-2 text-sm font-medium">{expires}</p></div></div>
            </>}
          </CardContent>
        </Card>
        <Card className="border-border/80 shadow-sm">
          <CardHeader><div className="flex items-center gap-3"><ShieldCheck className="size-5 text-finance-emerald-strong" /><div><CardTitle>{ar ? "حماية الجلسة" : "Session protection"}</CardTitle><CardDescription>{ar ? "ضوابط حماية الوصول إلى لوحة التحكم" : "Controls protecting console access"}</CardDescription></div></div></CardHeader>
          <CardContent className="space-y-3">
            {[ar ? "ملفات تعريف ارتباط HttpOnly وSecure" : "HttpOnly and Secure cookies", ar ? "التحقق من الجلسة على الخادم" : "Server-side session validation", ar ? "إلغاء الجلسة عند تسجيل الخروج" : "Session revocation on sign out", ar ? "لا تُخزّن رموز الوصول في المتصفح" : "No access tokens stored in the browser"].map((item) => <div key={item} className="flex items-start gap-2 text-sm"><ShieldCheck className="mt-0.5 size-4 shrink-0 text-finance-emerald-strong" /><span>{item}</span></div>)}
            <div className="border-t border-border pt-4"><Button variant="outline" className="w-full" onClick={() => void signOut()}><LogOut className="me-2 size-4" />{ar ? "تسجيل الخروج من هذا الجهاز" : "Sign out of this browser"}</Button></div>
          </CardContent>
        </Card>
      </div>
    </div>
  );
}
