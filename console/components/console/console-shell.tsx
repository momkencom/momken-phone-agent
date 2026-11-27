"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useState } from "react";
import { Activity, Bot, Command, LayoutDashboard, Menu, Settings2, Smartphone, Wrench, MonitorPlay, LogOut, PlugZap, UserRound, ShieldCheck } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Sheet, SheetContent, SheetHeader, SheetTitle, SheetTrigger } from "@/components/ui/sheet";
import { ConnectionPill } from "./connection-pill";
import { LocaleSwitcher, useConsole } from "./locale-provider";
import { ThemeToggle } from "./theme-toggle";

const navSections = [
  {
    ar: "مساحة العمل", en: "Workspace",
    items: [{ href: "/", icon: LayoutDashboard, ar: "نظرة عامة", en: "Overview" }],
  },
  {
    ar: "إدارة الجهاز", en: "Device management",
    items: [
      { href: "/devices", icon: Smartphone, ar: "الأجهزة", en: "Devices" },
      { href: "/screen-mirror", icon: MonitorPlay, ar: "عرض الشاشة", en: "Screen mirroring" },
    ],
  },
  {
    ar: "الوكيل والتكامل", en: "Agent & integrations",
    items: [
      { href: "/tools", icon: Wrench, ar: "الأدوات", en: "Tools" },
      { href: "/integrations", icon: PlugZap, ar: "تكاملات MCP", en: "MCP integrations" },
      { href: "/activity", icon: Activity, ar: "النشاط والسجلات", en: "Activity & logs" },
    ],
  },
  {
    ar: "الحساب", en: "Account",
    items: [
      { href: "/account", icon: UserRound, ar: "الحساب والأمان", en: "Account & security" },
      { href: "/settings", icon: Settings2, ar: "الإعدادات", en: "Settings" },
    ],
  },
];
const navItems = navSections.flatMap((section) => section.items);

function Brand() {
  return (
    <Link href="/" className="flex items-center gap-3 px-5 py-6">
      <div className="flex size-10 items-center justify-center rounded-2xl bg-primary text-primary-foreground shadow-sm"><Bot className="size-5" /></div>
      <div className="min-w-0">
        <p className="text-sm font-bold tracking-tight">Momken <span className="text-primary">Phone</span></p>
        <p className="text-[11px] text-muted-foreground">Agent Console</p>
      </div>
    </Link>
  );
}

function Navigation({ onNavigate }: { onNavigate?: () => void }) {
  const pathname = usePathname();
  const { locale } = useConsole();
  return (
    <nav aria-label={locale === "ar" ? "التنقل الرئيسي" : "Main navigation"} className="flex flex-col gap-5 px-3 pb-3">
      {navSections.map((section) => (
        <div key={section.en}>
          <p className="px-3 pb-2 text-[10px] font-semibold uppercase tracking-[0.16em] text-muted-foreground/80">{locale === "ar" ? section.ar : section.en}</p>
          <div className="flex flex-col gap-1">
            {section.items.map((item) => {
              const active = pathname === item.href;
              const Icon = item.icon;
              return (
                <Link key={item.href} href={item.href} onClick={onNavigate} aria-current={active ? "page" : undefined} className={`group flex min-h-10 items-center gap-3 rounded-lg px-3 text-[13px] font-medium transition-colors ${active ? "bg-primary text-primary-foreground shadow-sm" : "text-muted-foreground hover:bg-sidebar-accent hover:text-sidebar-accent-foreground"}`}>
                  <Icon className="size-[17px] shrink-0" />
                  <span>{locale === "ar" ? item.ar : item.en}</span>
                  {active && <span className="ms-auto size-1.5 rounded-full bg-finance-emerald" />}
                </Link>
              );
            })}
          </div>
        </div>
      ))}
    </nav>
  );
}

export function ConsoleShell({ children }: { children: React.ReactNode }) {
  const { locale, status } = useConsole();
  const pathname = usePathname();
  const [mobileOpen, setMobileOpen] = useState(false);
  const current = navItems.find((item) => item.href === pathname);
  const title = current ? (locale === "ar" ? current.ar : current.en) : "Momken Phone Agent";
  async function signOut() {
    await fetch("/console/logout", { method: "POST" }).catch(() => undefined);
    // The Go auth endpoint is routed separately by Nginx; force a full navigation.
    // eslint-disable-next-line @next/next/no-location-assign-relative-destination
    window.location.assign("/console/login");
  }

  return (
    <div className="min-h-screen bg-muted/30 text-foreground">
      <aside className="fixed inset-y-0 start-0 z-30 hidden w-[264px] flex-col border-e border-sidebar-border bg-sidebar text-sidebar-foreground md:flex">
        <Brand />
        <Navigation />
        <div className="mt-auto space-y-3 p-4">
          <div className="rounded-xl border border-sidebar-border bg-background/70 p-3">
            <div className="mb-2 flex items-center gap-2 text-xs font-semibold"><span className={`size-2 rounded-full ${status?.backend.state === "online" ? "bg-finance-emerald" : "bg-finance-amber"}`} />{locale === "ar" ? "مساحة عمل آمنة" : "Secure workspace"}</div>
            <p className="text-[11px] leading-5 text-muted-foreground">{locale === "ar" ? "تتم إدارة الوصول من خلال حساب Momken Identity. مفاتيح الأجهزة تبقى على الخادم." : "Access is managed through Momken Identity. Device credentials stay server-side."}</p>
          </div>
          <div className="flex items-center gap-2 px-1 text-[11px] text-muted-foreground"><Command className="size-3.5" /> Momken Systems <span className="ms-auto">v0.4.1</span></div>
        </div>
      </aside>

      <div className="min-h-screen md:ps-[264px]">
        <header className="sticky top-0 z-20 flex min-h-[68px] items-center justify-between border-b border-border/80 bg-background/90 px-3 backdrop-blur-xl sm:px-6 lg:px-8">
          <div className="flex min-w-0 items-center gap-3">
            <Sheet open={mobileOpen} onOpenChange={setMobileOpen}>
              <SheetTrigger render={<Button variant="outline" size="icon" className="md:hidden" aria-label={locale === "ar" ? "فتح التنقل" : "Open navigation"}><Menu className="size-4" /></Button>} />
              <SheetContent side={locale === "ar" ? "right" : "left"} className="w-[280px] p-0">
                <SheetHeader className="border-b border-border"><SheetTitle><Brand /></SheetTitle></SheetHeader>
                <div className="py-3"><Navigation onNavigate={() => setMobileOpen(false)} /></div>
              </SheetContent>
            </Sheet>
            <div className="min-w-0">
              <div className="flex items-center gap-2"><p className="truncate text-[13px] font-semibold">{title}</p><span className="hidden rounded-md border border-border px-1.5 py-0.5 text-[9px] font-semibold tracking-wide text-muted-foreground sm:inline-flex">DEV</span></div>
              <p className="hidden text-[11px] text-muted-foreground sm:block">{locale === "ar" ? "مركز التحكم الآمن بهاتف Android" : "Secure Android phone control center"}</p>
            </div>
          </div>
          <div className="flex shrink-0 items-center gap-2">
            <div className="hidden sm:block"><ConnectionPill state={status?.backend.state ?? "unknown"} locale={locale} /></div>
            <LocaleSwitcher />
            <ThemeToggle locale={locale} />
            <Link href="/account" aria-label={locale === "ar" ? "الحساب والأمان" : "Account and security"} className="inline-flex size-9 items-center justify-center rounded-lg border border-border bg-card text-muted-foreground transition hover:bg-muted hover:text-foreground"><ShieldCheck className="size-4" /></Link>
            <Button variant="outline" size="sm" onClick={signOut} className="gap-2">
              <LogOut className="size-4" />
              <span className="hidden sm:inline">{locale === "ar" ? "تسجيل الخروج" : "Sign out"}</span>
            </Button>
          </div>
        </header>
        <main className="mx-auto w-full max-w-[1480px] p-3 sm:p-5 lg:p-8">{children}</main>
        <footer className="border-t border-border px-6 py-5 text-center text-[11px] text-muted-foreground">Momken Phone Agent · {locale === "ar" ? "جلسة خاصة وآمنة" : "Private and secure session"}</footer>
      </div>
    </div>
  );
}
