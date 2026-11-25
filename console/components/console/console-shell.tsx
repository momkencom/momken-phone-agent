"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useState } from "react";
import { Activity, Bot, Command, LayoutDashboard, Menu, Settings2, Smartphone, Wrench, ContactRound, MonitorPlay } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Sheet, SheetContent, SheetHeader, SheetTitle, SheetTrigger } from "@/components/ui/sheet";
import { ConnectionPill } from "./connection-pill";
import { LocaleSwitcher, useConsole } from "./locale-provider";
import { ThemeToggle } from "./theme-toggle";

const navItems = [
  { href: "/", icon: LayoutDashboard, ar: "نظرة عامة", en: "Overview" },
  { href: "/devices", icon: Smartphone, ar: "الأجهزة", en: "Devices" },
  { href: "/tools", icon: Wrench, ar: "الأدوات", en: "Tools" },
  { href: "/phone-data", icon: ContactRound, ar: "بيانات الهاتف", en: "Phone data" },
  { href: "/screen-mirror", icon: MonitorPlay, ar: "عرض الشاشة", en: "Screen mirroring" },
  { href: "/activity", icon: Activity, ar: "النشاط", en: "Activity" },
  { href: "/settings", icon: Settings2, ar: "الإعدادات", en: "Settings" },
];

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
    <nav aria-label={locale === "ar" ? "التنقل الرئيسي" : "Main navigation"} className="flex flex-col gap-1 px-3">
      <p className="px-3 pb-2 pt-4 text-[10px] font-semibold uppercase tracking-[0.18em] text-muted-foreground">{locale === "ar" ? "مساحة العمل" : "Workspace"}</p>
      {navItems.map((item) => {
        const active = pathname === item.href;
        const Icon = item.icon;
        return (
          <Link key={item.href} href={item.href} onClick={onNavigate} aria-current={active ? "page" : undefined} className={`flex h-11 items-center gap-3 rounded-xl px-3 text-sm font-medium transition ${active ? "bg-primary text-primary-foreground shadow-sm" : "text-muted-foreground hover:bg-muted hover:text-foreground"}`}>
            <Icon className="size-[18px]" />
            <span>{locale === "ar" ? item.ar : item.en}</span>
            {active && <span className="ms-auto size-1.5 rounded-full bg-current" />}
          </Link>
        );
      })}
    </nav>
  );
}

export function ConsoleShell({ children }: { children: React.ReactNode }) {
  const { locale, status } = useConsole();
  const pathname = usePathname();
  const [mobileOpen, setMobileOpen] = useState(false);
  const current = navItems.find((item) => item.href === pathname);
  const title = current ? (locale === "ar" ? current.ar : current.en) : "Momken Phone Agent";

  return (
    <div className="min-h-screen bg-muted/30 text-foreground">
      <aside className="fixed inset-y-0 start-0 z-30 hidden w-[252px] flex-col border-e border-border bg-card md:flex">
        <Brand />
        <Navigation />
        <div className="mt-auto p-4">
          <div className="rounded-2xl border border-border bg-muted/50 p-3">
            <div className="mb-2 flex items-center gap-2 text-xs font-semibold"><span className="size-2 rounded-full bg-emerald-500" />{locale === "ar" ? "بيئة خاصة" : "Private workspace"}</div>
            <p className="text-xs leading-5 text-muted-foreground">{locale === "ar" ? "لوحة تحكم جهازك المرتبط، دون حسابات أو مؤسسات إضافية." : "Your connected phone control center. No extra accounts or organizations."}</p>
          </div>
          <div className="mt-4 flex items-center gap-2 px-1 text-[11px] text-muted-foreground"><Command className="size-3.5" /> Momken Systems <span className="ms-auto">v0.1</span></div>
        </div>
      </aside>

      <div className="min-h-screen md:ps-[252px]">
        <header className="sticky top-0 z-20 flex h-[72px] items-center justify-between border-b border-border bg-background/90 px-4 backdrop-blur-xl sm:px-6 lg:px-8">
          <div className="flex min-w-0 items-center gap-3">
            <Sheet open={mobileOpen} onOpenChange={setMobileOpen}>
              <SheetTrigger render={<Button variant="outline" size="icon" className="md:hidden" aria-label="Open navigation"><Menu className="size-4" /></Button>} />
              <SheetContent side={locale === "ar" ? "right" : "left"} className="w-[280px] p-0">
                <SheetHeader className="border-b border-border"><SheetTitle><Brand /></SheetTitle></SheetHeader>
                <div className="py-3"><Navigation onNavigate={() => setMobileOpen(false)} /></div>
              </SheetContent>
            </Sheet>
            <div className="min-w-0">
              <p className="truncate text-sm font-semibold">{title}</p>
              <p className="hidden text-xs text-muted-foreground sm:block">{locale === "ar" ? "مركز التحكم الآمن بهاتف Android" : "Secure Android phone control center"}</p>
            </div>
          </div>
          <div className="flex shrink-0 items-center gap-2">
            <div className="hidden sm:block"><ConnectionPill state={status?.backend.state ?? "unknown"} /></div>
            <LocaleSwitcher />
            <ThemeToggle />
          </div>
        </header>
        <main className="mx-auto w-full max-w-[1440px] p-4 sm:p-6 lg:p-8">{children}</main>
        <footer className="border-t border-border px-6 py-5 text-center text-[11px] text-muted-foreground">Momken Phone Agent · {locale === "ar" ? "جلسة خاصة وآمنة" : "Private and secure session"}</footer>
      </div>
    </div>
  );
}
