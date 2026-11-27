"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import {
  ArrowDown,
  ArrowLeft,
  ArrowUpRight,
  Check,
  ChevronDown,
  Code2,
  Eye,
  Fingerprint,
  Gauge,
  Menu,
  MonitorSmartphone,
  Play,
  Radio,
  ShieldCheck,
  Smartphone,
  Sparkles,
  Workflow,
  X,
  Zap,
} from "lucide-react";

type Locale = "ar" | "en";

const copy = {
  ar: {
    navFeatures: "المميزات",
    navHow: "كيف يعمل",
    navSecurity: "الأمان",
    signIn: "لوحة التحكم",
    badge: "تحكّم أذكى. من أي مكان.",
    headlineA: "هاتفك،",
    headlineB: "بين يديك.",
    intro: "حوّل هاتف Android إلى مساحة عمل متصلة. راقب الشاشة، استكشف التطبيقات، ونفّذ المهام عن بُعد — بأدوات واضحة وصلاحيات تحترمك.",
    primary: "افتح لوحة التحكم",
    secondary: "اكتشف الإمكانات",
    trust: "اتصال آمن · تحكّم بإذنك · خصوصيتك أولاً",
    previewLabel: "مساحة العمل",
    previewOnline: "متصل الآن",
    previewDevice: "جهاز Android",
    previewModel: "هاتفك المتصل",
    previewHealth: "حالة الاتصال",
    previewGood: "كل شيء يعمل",
    previewTools: "الأدوات المتاحة",
    previewTool1: "معلومات الجهاز",
    previewTool2: "عرض الشاشة",
    previewTool3: "استكشاف التطبيقات",
    previewLive: "عرض مباشر",
    previewHint: "تجربة توضيحية للواجهة",
    sectionEyebrow: "إمكانات تتجاوز الاتصال",
    sectionTitle: "كل ما تحتاجه للعمل مع هاتفك، في مكان واحد.",
    sectionIntro: "من الفحص السريع إلى أتمتة المهام، اجمع أدوات هاتفك في مساحة واحدة سهلة وواضحة.",
    feature1Title: "تحكّم عن بُعد",
    feature1Text: "نفّذ إجراءات مدروسة على جهازك، من فتح التطبيقات إلى التفاعل مع عناصر الشاشة.",
    feature2Title: "عرض الشاشة مباشرة",
    feature2Text: "شاهد شاشة الهاتف عند بدء جلسة مشاركة بموافقة صاحب الجهاز.",
    feature3Title: "استكشاف التطبيقات",
    feature3Text: "اعرف التطبيقات المثبتة، تفاصيلها، وحالتها دون التنقل يدوياً بين القوائم.",
    feature4Title: "تشخيص الجهاز",
    feature4Text: "اطّلع على حالة الاتصال، موارد التطبيق، ومؤشرات الأداء الأساسية.",
    feature5Title: "أدوات للذكاء الاصطناعي",
    feature5Text: "اربط أدوات الهاتف بسير عمل الوكلاء عبر واجهة MCP موحّدة.",
    feature6Title: "صلاحيات واضحة",
    feature6Text: "تظل العمليات مرتبطة بوضع التحكّم وصلاحيات Android وموافقة المستخدم.",
    howEyebrow: "بداية بسيطة",
    howTitle: "من جهازك إلى مساحة عملك. بثلاث خطوات.",
    step1Title: "ثبّت التطبيق",
    step1Text: "جهّز تطبيق Momken Phone على جهاز Android الخاص بك.",
    step2Title: "اربط جهازك",
    step2Text: "أكمل عملية الربط الآمنة من لوحة التحكم.",
    step3Title: "ابدأ العمل",
    step3Text: "استخدم الأدوات المتاحة وتابع حالة جهازك من مكان واحد.",
    securityEyebrow: "الثقة أساس التجربة",
    securityTitle: "تحكّم واضح. وخصوصية لا نتنازل عنها.",
    securityText: "Momken Phone مصمم ليعمل ضمن حدود واضحة: لا مشاركة للشاشة دون موافقة Android، ولا إجراءات تتجاوز وضع التحكّم الذي يحدده صاحب الجهاز.",
    security1: "موافقة Android لمشاركة الشاشة",
    security2: "مؤشر ظاهر أثناء استخدام الوكيل",
    security3: "صلاحيات محددة لكل أداة",
    security4: "بيانات تشخيصية مختصرة دون محتوى خاص",
    ctaEyebrow: "جاهز للبدء؟",
    ctaTitle: "اجعل هاتفك جزءاً من سير عملك.",
    ctaText: "افتح مساحة العمل، اربط جهازك، واكتشف طريقة أكثر سلاسة للعمل مع Android.",
    ctaButton: "الانتقال إلى لوحة التحكم",
    footerLine: "أدوات أكثر وضوحاً. وتحكّم يبقى بيدك.",
    footerProduct: "منتج من Momken",
    faq: "أسئلة شائعة",
    faq1: "هل يعمل التطبيق دون موافقتي؟",
    faq1a: "لا. مشاركة الشاشة تتطلب موافقة Android، وتظهر علامة استخدام الوكيل أثناء تنفيذ الإجراءات.",
    faq2: "هل أحتاج إلى جهاز بصلاحيات root؟",
    faq2a: "لا، التطبيق مصمم للعمل على أجهزة Android العادية ضمن الصلاحيات التي يوفرها النظام.",
    faq3: "هل يمكن ربطه بوكلاء الذكاء الاصطناعي؟",
    faq3a: "نعم، يوفّر Momken Phone أدوات عبر MCP لدمج قدرات الجهاز في سير عمل الوكلاء.",
    faq4: "كيف أبدأ؟",
    faq4a: "افتح لوحة التحكم وسجّل الدخول، ثم اتبع خطوات ربط جهاز Android.",
  },
  en: {
    navFeatures: "Features",
    navHow: "How it works",
    navSecurity: "Security",
    signIn: "Open console",
    badge: "Smarter control. From anywhere.",
    headlineA: "Your phone,",
    headlineB: "within reach.",
    intro: "Turn your Android device into a connected workspace. View its screen, explore apps, and run remote tasks—with clear tools and permission-aware control.",
    primary: "Open the console",
    secondary: "Explore features",
    trust: "Secure connection · Owner-controlled · Privacy first",
    previewLabel: "Workspace",
    previewOnline: "Connected",
    previewDevice: "Android device",
    previewModel: "Your connected phone",
    previewHealth: "Connection health",
    previewGood: "All systems ready",
    previewTools: "Available tools",
    previewTool1: "Device information",
    previewTool2: "Live screen",
    previewTool3: "Explore apps",
    previewLive: "LIVE VIEW",
    previewHint: "Illustrative product preview",
    sectionEyebrow: "More than a connection",
    sectionTitle: "Everything you need to work with your phone. In one place.",
    sectionIntro: "From quick diagnostics to remote workflows, bring your phone tools together in one clear workspace.",
    feature1Title: "Remote interaction",
    feature1Text: "Run deliberate actions on your device, from opening apps to interacting with on-screen elements.",
    feature2Title: "Live screen viewing",
    feature2Text: "See your phone screen after the device owner approves an Android screen-sharing session.",
    feature3Title: "App discovery",
    feature3Text: "Explore installed apps, app details, and their state without navigating menus manually.",
    feature4Title: "Device diagnostics",
    feature4Text: "Review connection health, app resources, and essential performance signals.",
    feature5Title: "AI-ready tools",
    feature5Text: "Connect phone capabilities to agent workflows through a unified MCP interface.",
    feature6Title: "Permission-aware by design",
    feature6Text: "Actions stay within the selected control mode, Android permissions, and user consent.",
    howEyebrow: "A simple start",
    howTitle: "From your device to your workspace. In three steps.",
    step1Title: "Install the app",
    step1Text: "Set up Momken Phone on your Android device.",
    step2Title: "Connect your device",
    step2Text: "Complete the secure pairing flow from the console.",
    step3Title: "Get to work",
    step3Text: "Use available tools and follow your device status in one place.",
    securityEyebrow: "Trust is the foundation",
    securityTitle: "Clear control. Privacy without compromise.",
    securityText: "Momken Phone is built around clear boundaries: screen sharing requires Android approval, and actions respect the control mode chosen by the device owner.",
    security1: "Android approval for screen sharing",
    security2: "Visible indicator while the agent is active",
    security3: "Defined permissions for every tool",
    security4: "Minimal diagnostics, never private content",
    ctaEyebrow: "Ready when you are",
    ctaTitle: "Make your phone part of your workflow.",
    ctaText: "Open your workspace, connect your device, and discover a smoother way to work with Android.",
    ctaButton: "Go to the console",
    footerLine: "Clearer tools. Control stays in your hands.",
    footerProduct: "A Momken product",
    faq: "Frequently asked questions",
    faq1: "Can the app act without my consent?",
    faq1a: "No. Screen sharing requires Android approval, and an agent-use indicator appears while actions are running.",
    faq2: "Does my device need to be rooted?",
    faq2a: "No. The app is designed for standard Android devices within the permissions provided by the operating system.",
    faq3: "Can I connect it to AI agents?",
    faq3a: "Yes. Momken Phone exposes tools through MCP so device capabilities can be included in agent workflows.",
    faq4: "How do I get started?",
    faq4a: "Open the console and sign in, then follow the steps to connect your Android device.",
  },
} as const;

const featureIcons = [Workflow, MonitorSmartphone, Smartphone, Gauge, Sparkles, ShieldCheck];
const stepIcons = [Smartphone, Radio, Zap];

export function LandingPage({ initialLocale }: { initialLocale: Locale }) {
  const [locale, setLocale] = useState<Locale>(initialLocale);
  const [menuOpen, setMenuOpen] = useState(false);
  const t = copy[locale];
  const isArabic = locale === "ar";

  useEffect(() => {
    document.documentElement.lang = locale;
    document.documentElement.dir = isArabic ? "rtl" : "ltr";
    document.cookie = `momken-console-locale=${locale}; Path=/; Max-Age=31536000; SameSite=Lax${window.location.protocol === "https:" ? "; Secure" : ""}`;
  }, [locale, isArabic]);

  const toggleLocale = () => setLocale((current) => current === "ar" ? "en" : "ar");

  return (
    <main className="min-h-screen overflow-hidden bg-[#080d0c] text-white selection:bg-emerald-300/30">
      <div className="pointer-events-none fixed inset-0 -z-0 opacity-[0.16]" aria-hidden="true">
        <div className="absolute inset-0 bg-[radial-gradient(circle_at_50%_0%,rgba(16,185,129,0.18),transparent_42%)]" />
        <div className="absolute inset-0 bg-[linear-gradient(rgba(255,255,255,0.025)_1px,transparent_1px),linear-gradient(90deg,rgba(255,255,255,0.025)_1px,transparent_1px)] bg-[size:64px_64px] [mask-image:linear-gradient(to_bottom,black,transparent_80%)]" />
      </div>

      <header className="relative z-20 mx-auto flex w-full max-w-7xl items-center justify-between px-5 py-5 sm:px-8 lg:px-10">
        <Link href="/" className="group inline-flex items-center gap-3 rounded-xl focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-emerald-300" aria-label="Momken Phone home">
          <span className="grid size-10 place-items-center rounded-[14px] border border-emerald-300/25 bg-emerald-300/10 text-emerald-200 shadow-[0_0_35px_rgba(16,185,129,0.12)]">
            <Smartphone size={21} strokeWidth={1.8} />
          </span>
          <span className="text-[19px] font-semibold tracking-tight">momken<span className="text-emerald-300">.</span><span className="font-normal text-white/70">phone</span></span>
        </Link>

        <nav className="hidden items-center gap-8 md:flex" aria-label={isArabic ? "التنقل الرئيسي" : "Main navigation"}>
          <a href="#features" className="rounded-sm text-sm text-white/65 transition hover:text-white focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-emerald-300">{t.navFeatures}</a>
          <a href="#how-it-works" className="rounded-sm text-sm text-white/65 transition hover:text-white focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-emerald-300">{t.navHow}</a>
          <a href="#security" className="rounded-sm text-sm text-white/65 transition hover:text-white focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-emerald-300">{t.navSecurity}</a>
        </nav>

        <div className="hidden items-center gap-3 md:flex">
          <button type="button" onClick={toggleLocale} className="min-h-11 rounded-xl border border-white/10 px-3 py-2 text-xs font-semibold text-white/70 transition hover:border-white/25 hover:text-white focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-emerald-300" aria-label={isArabic ? "Switch to English" : "التبديل إلى العربية"}>{isArabic ? "EN" : "عربي"}</button>
          <Link href="/console" className="inline-flex items-center gap-2 rounded-xl bg-white px-4 py-2.5 text-sm font-semibold text-[#0a100e] transition hover:bg-emerald-100 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-emerald-300">
            {t.signIn} {isArabic ? <ArrowLeft size={16} /> : <ArrowUpRight size={16} />}
          </Link>
        </div>

        <div className="flex items-center gap-2 md:hidden">
          <button type="button" onClick={toggleLocale} className="min-h-11 rounded-lg border border-white/10 px-3 py-2 text-xs font-semibold text-white/75 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-emerald-300" aria-label={isArabic ? "Switch to English" : "التبديل إلى العربية"}>{isArabic ? "EN" : "عربي"}</button>
          <button type="button" onClick={() => setMenuOpen((open) => !open)} className="grid size-11 place-items-center rounded-xl border border-white/10 text-white focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-emerald-300" aria-label={menuOpen ? (isArabic ? "إغلاق القائمة" : "Close menu") : (isArabic ? "فتح القائمة" : "Open menu")} aria-expanded={menuOpen}>
            {menuOpen ? <X size={19} /> : <Menu size={19} />}
          </button>
        </div>
      </header>

      {menuOpen && (
        <nav className="relative z-20 mx-5 grid gap-1 rounded-2xl border border-white/10 bg-[#111a17] p-3 md:hidden" aria-label={isArabic ? "التنقل الرئيسي" : "Main navigation"}>
          <a onClick={() => setMenuOpen(false)} href="#features" className="rounded-xl px-4 py-3 text-sm text-white/80 hover:bg-white/5">{t.navFeatures}</a>
          <a onClick={() => setMenuOpen(false)} href="#how-it-works" className="rounded-xl px-4 py-3 text-sm text-white/80 hover:bg-white/5">{t.navHow}</a>
          <a onClick={() => setMenuOpen(false)} href="#security" className="rounded-xl px-4 py-3 text-sm text-white/80 hover:bg-white/5">{t.navSecurity}</a>
          <Link onClick={() => setMenuOpen(false)} href="/console" className="mt-1 rounded-xl bg-emerald-300 px-4 py-3 text-center text-sm font-semibold text-[#07110d]">{t.signIn}</Link>
        </nav>
      )}

      <section className="relative z-10 mx-auto grid w-full max-w-7xl items-center gap-14 px-5 pb-24 pt-16 sm:px-8 sm:pt-20 lg:grid-cols-[0.95fr_1.05fr] lg:gap-8 lg:px-10 lg:pb-32 lg:pt-24">
        <div className={isArabic ? "text-right" : "text-left"}>
          <div className="mb-7 inline-flex items-center gap-2 rounded-full border border-emerald-300/20 bg-emerald-300/[0.07] px-3.5 py-2 text-xs font-medium text-emerald-200">
            <span className="relative flex size-2"><span className="absolute inline-flex size-full animate-ping rounded-full bg-emerald-300 opacity-50" /><span className="relative inline-flex size-2 rounded-full bg-emerald-300" /></span>
            {t.badge}
          </div>
          <h1 className="max-w-2xl text-[clamp(3.2rem,7vw,6.4rem)] font-semibold leading-[1.06] tracking-[-0.055em]">
            <span className="block text-white">{t.headlineA}</span>
            <span className="mt-1 block bg-gradient-to-r from-emerald-200 via-emerald-300 to-teal-400 bg-clip-text text-transparent">{t.headlineB}</span>
          </h1>
          <p className="mt-8 max-w-xl text-base leading-8 text-white/60 sm:text-lg sm:leading-9">{t.intro}</p>
          <div className={`mt-9 flex flex-wrap items-center gap-3 ${isArabic ? "justify-start" : "justify-start"}`}>
            <Link href="/console" className="group inline-flex min-h-13 items-center gap-3 rounded-2xl bg-emerald-300 px-5 py-3.5 text-sm font-bold text-[#07110d] shadow-[0_8px_40px_rgba(16,185,129,0.18)] transition hover:-translate-y-0.5 hover:bg-emerald-200 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-emerald-200">
              {t.primary}
              {isArabic ? <ArrowLeft className="transition group-hover:-translate-x-1" size={17} /> : <ArrowUpRight className="transition group-hover:translate-x-0.5 group-hover:-translate-y-0.5" size={17} />}
            </Link>
            <a href="#features" className="inline-flex min-h-13 items-center gap-2 rounded-2xl border border-white/12 px-5 py-3.5 text-sm font-semibold text-white/80 transition hover:border-white/25 hover:bg-white/[0.04]">
              <Play size={15} className="fill-current" /> {t.secondary}
            </a>
          </div>
          <div className="mt-8 flex items-center gap-2 text-xs text-white/50">
            <ShieldCheck size={15} className="text-emerald-300/80" /> {t.trust}
          </div>
        </div>

        <div className="relative mx-auto w-full max-w-[620px]" role="img" aria-label={isArabic ? "معاينة توضيحية لمساحة عمل Momken Phone" : "Illustrative preview of the Momken Phone workspace"}>
          <div className="absolute -inset-10 rounded-full bg-emerald-400/[0.09] blur-[90px]" />
          <div className="relative rounded-[30px] border border-white/10 bg-[#101815]/90 p-3 shadow-[0_35px_110px_rgba(0,0,0,0.55)] backdrop-blur-xl sm:rounded-[34px] sm:p-4">
            <div className="flex items-center justify-between border-b border-white/[0.07] px-3 pb-4 pt-1">
              <div className="flex items-center gap-2.5">
                <span className="grid size-8 place-items-center rounded-xl bg-emerald-300/10 text-emerald-200"><MonitorSmartphone size={16} /></span>
                <div><p className="text-xs font-semibold text-white">{t.previewLabel}</p><p className="mt-0.5 text-[10px] text-white/50">Momken Phone Agent</p></div>
              </div>
              <span className="inline-flex items-center gap-1.5 rounded-full border border-emerald-300/15 bg-emerald-300/[0.07] px-2.5 py-1.5 text-[10px] font-medium text-emerald-200"><span className="size-1.5 rounded-full bg-emerald-300" />{t.previewOnline}</span>
            </div>
            <div className="grid gap-3 p-2 sm:grid-cols-[1fr_0.88fr] sm:p-3">
              <div className="relative flex min-h-[340px] items-center justify-center overflow-hidden rounded-[24px] border border-white/[0.07] bg-[radial-gradient(ellipse_at_50%_35%,rgba(16,185,129,0.12),transparent_60%),#0a100e] p-5">
                <div className="absolute left-4 top-4 flex items-center gap-1.5 rounded-full bg-black/35 px-2.5 py-1.5 text-[9px] font-semibold tracking-[0.14em] text-emerald-200"><span className="size-1.5 animate-pulse rounded-full bg-emerald-300" />{t.previewLive}</div>
                <div className="relative w-[172px] rounded-[32px] border-[5px] border-[#39433e] bg-[#060a08] p-2 shadow-[0_22px_55px_rgba(0,0,0,0.65)]">
                  <div className="absolute left-1/2 top-1.5 z-10 h-3 w-14 -translate-x-1/2 rounded-full bg-[#39433e]" />
                  <div className="overflow-hidden rounded-[23px] bg-gradient-to-b from-[#172a22] via-[#0e1713] to-[#080d0b] px-3 pb-4 pt-8">
                    <div className="flex items-center justify-between text-[7px] text-white/55"><span>9:41</span><span className="flex gap-1"><Radio size={8} /><span>•••</span></span></div>
                    <div className="mt-7 text-center"><div className="mx-auto grid size-12 place-items-center rounded-2xl border border-emerald-200/15 bg-emerald-200/10 text-emerald-200"><Smartphone size={22} /></div><p className="mt-3 text-[10px] font-semibold text-white">{t.previewDevice}</p><p className="mt-1 text-[7px] text-white/50">{t.previewModel}</p></div>
                    <div className="mt-6 rounded-xl border border-white/10 bg-white/[0.04] p-2.5"><div className="flex items-center gap-1.5"><span className="size-1.5 rounded-full bg-emerald-300" /><span className="text-[7px] text-white/60">{t.previewHealth}</span></div><p className="mt-2 text-[9px] font-semibold text-emerald-200">{t.previewGood}</p></div>
                    <div className="mt-3 grid grid-cols-3 gap-1.5"><span className="h-8 rounded-lg bg-white/[0.06]" /><span className="h-8 rounded-lg bg-white/[0.06]" /><span className="h-8 rounded-lg bg-white/[0.06]" /></div>
                    <div className="mt-3 h-1 w-12 rounded-full bg-white/25 mx-auto" />
                  </div>
                </div>
                <div className="absolute bottom-4 left-4 right-4 flex items-center justify-between text-[9px] text-white/50"><span>{t.previewHint}</span><span className="flex items-center gap-1 text-emerald-200/70"><Eye size={11} /> {t.previewLive}</span></div>
              </div>
              <div className="flex flex-col gap-3">
                <div className="rounded-[22px] border border-white/[0.07] bg-white/[0.035] p-4">
                  <div className="flex items-center justify-between"><span className="text-[10px] text-white/50">{t.previewHealth}</span><span className="grid size-8 place-items-center rounded-xl bg-emerald-300/10 text-emerald-200"><ShieldCheck size={15} /></span></div>
                  <p className="mt-4 text-sm font-semibold text-white">{t.previewGood}</p>
                  <div className="mt-3 h-1.5 overflow-hidden rounded-full bg-white/10"><div className="h-full w-[92%] rounded-full bg-gradient-to-r from-emerald-400 to-teal-300" /></div>
                  <p className="mt-2 text-[9px] text-white/50">{t.previewOnline}</p>
                </div>
                <div className="flex-1 rounded-[22px] border border-white/[0.07] bg-white/[0.035] p-4">
                  <div className="mb-4 flex items-center justify-between"><span className="text-[10px] text-white/50">{t.previewTools}</span><Code2 size={15} className="text-emerald-200/70" /></div>
                  {[t.previewTool1, t.previewTool2, t.previewTool3].map((item, index) => {
                    const Icon = [Fingerprint, MonitorSmartphone, Smartphone][index];
                    return <div key={item} className="mb-2 flex items-center gap-2.5 rounded-xl border border-white/[0.06] bg-black/10 px-3 py-3 last:mb-0"><span className="grid size-7 place-items-center rounded-lg bg-emerald-300/[0.08] text-emerald-200"><Icon size={13} /></span><span className="text-[10px] font-medium text-white/75">{item}</span><Check size={12} className="ms-auto text-emerald-300/70" /></div>;
                  })}
                </div>
                <div className="flex items-center gap-2 rounded-xl border border-emerald-300/10 bg-emerald-300/[0.05] px-3 py-3 text-[9px] leading-5 text-emerald-100/65"><Sparkles size={13} className="shrink-0 text-emerald-200" /> أدوات MCP لسير عملك المتصل</div>
              </div>
            </div>
          </div>
          <div className="absolute -bottom-5 -right-2 hidden items-center gap-2 rounded-2xl border border-white/10 bg-[#17211c] px-4 py-3 shadow-xl sm:flex"><span className="grid size-8 place-items-center rounded-xl bg-emerald-300/10 text-emerald-200"><Zap size={16} /></span><div><p className="text-[10px] font-semibold text-white">MCP</p><p className="text-[9px] text-white/50">واجهة جاهزة للوكلاء</p></div></div>
        </div>
      </section>

      <section id="features" aria-label={t.navFeatures} className="relative z-10 border-y border-white/[0.06] bg-[#0c1310]/80 px-5 py-24 sm:px-8 lg:py-28">
        <div className="mx-auto max-w-7xl">
          <div className="mx-auto max-w-2xl text-center">
            <p className="text-xs font-semibold tracking-[0.2em] text-emerald-300">{t.sectionEyebrow}</p>
            <h2 className="mt-5 text-3xl font-semibold leading-tight tracking-tight text-white sm:text-4xl lg:text-5xl">{t.sectionTitle}</h2>
            <p className="mt-5 text-sm leading-7 text-white/50 sm:text-base">{t.sectionIntro}</p>
          </div>
          <div className="mt-14 grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
            {featureIcons.map((Icon, index) => {
              const title = t[`feature${index + 1}Title` as keyof typeof t];
              const description = t[`feature${index + 1}Text` as keyof typeof t];
              return <article key={String(title)} className="group rounded-[24px] border border-white/[0.07] bg-white/[0.025] p-6 transition duration-300 hover:-translate-y-1 hover:border-emerald-300/20 hover:bg-emerald-300/[0.035] sm:p-7">
                <span className="grid size-12 place-items-center rounded-2xl border border-emerald-300/15 bg-emerald-300/[0.07] text-emerald-200 transition group-hover:bg-emerald-300/15"><Icon size={21} strokeWidth={1.7} /></span>
                <h3 className="mt-6 text-lg font-semibold text-white">{title}</h3>
                <p className="mt-3 text-sm leading-7 text-white/50">{description}</p>
                <div className="mt-6 h-px w-10 bg-emerald-300/30 transition-all group-hover:w-16 group-hover:bg-emerald-300/70" />
              </article>;
            })}
          </div>
        </div>
      </section>

      <section id="how-it-works" className="relative z-10 px-5 py-24 sm:px-8 lg:py-28">
        <div className="mx-auto max-w-7xl">
          <div className="max-w-2xl">
            <p className="text-xs font-semibold tracking-[0.2em] text-emerald-300">{t.howEyebrow}</p>
            <h2 className="mt-5 text-3xl font-semibold leading-tight tracking-tight text-white sm:text-4xl lg:text-5xl">{t.howTitle}</h2>
          </div>
          <div className="mt-14 grid gap-4 md:grid-cols-3">
            {stepIcons.map((Icon, index) => {
              const title = t[`step${index + 1}Title` as keyof typeof t];
              const description = t[`step${index + 1}Text` as keyof typeof t];
              return <div key={String(title)} className="relative rounded-[24px] border border-white/[0.07] bg-gradient-to-br from-white/[0.045] to-transparent p-7 sm:p-8">
                <div className="flex items-center justify-between"><span className="text-xs font-semibold tracking-[0.2em] text-emerald-300/70">0{index + 1}</span><Icon size={20} className="text-emerald-200" /></div>
                <h3 className="mt-9 text-xl font-semibold text-white">{title}</h3>
                <p className="mt-3 text-sm leading-7 text-white/50">{description}</p>
                {index < 2 && <span className="absolute -bottom-3 end-8 z-10 hidden size-6 place-items-center rounded-full border border-white/10 bg-[#101713] text-white/50 md:grid"><ArrowDown size={12} className="md:-rotate-90" /></span>}
              </div>;
            })}
          </div>
        </div>
      </section>

      <section id="security" aria-label={t.navSecurity} className="relative z-10 border-y border-white/[0.06] bg-[#0c1310]/80 px-5 py-24 sm:px-8 lg:py-28">
        <div className="mx-auto grid max-w-7xl items-center gap-12 lg:grid-cols-[0.9fr_1.1fr]">
          <div>
            <p className="text-xs font-semibold tracking-[0.2em] text-emerald-300">{t.securityEyebrow}</p>
            <h2 className="mt-5 text-3xl font-semibold leading-tight tracking-tight text-white sm:text-4xl">{t.securityTitle}</h2>
            <p className="mt-6 text-sm leading-8 text-white/55 sm:text-base">{t.securityText}</p>
          </div>
          <div className="rounded-[28px] border border-emerald-300/15 bg-gradient-to-br from-emerald-300/[0.08] to-transparent p-6 sm:p-9">
            <div className="mb-7 flex items-center gap-3"><span className="grid size-12 place-items-center rounded-2xl bg-emerald-300/10 text-emerald-200"><ShieldCheck size={24} /></span><div><p className="text-sm font-semibold text-white">الخصوصية في صميم التصميم</p><p className="mt-1 text-xs text-white/50">جهازك. صلاحياتك.</p></div></div>
            <ul className="grid gap-5 sm:grid-cols-2">
              {[t.security1, t.security2, t.security3, t.security4].map((item) => <li key={item} className="flex items-start gap-3 text-sm leading-6 text-white/75"><span className="mt-0.5 grid size-5 shrink-0 place-items-center rounded-full bg-emerald-300/15 text-emerald-200"><Check size={12} /></span>{item}</li>)}
            </ul>
          </div>
        </div>
      </section>

      <section id="faq" aria-label={t.faq} className="relative z-10 px-5 py-20 sm:px-8 lg:py-24">
        <div className="mx-auto max-w-4xl">
          <div className="mb-10 text-center"><p className="text-xs font-semibold tracking-[0.2em] text-emerald-300">{t.faq}</p><h2 className="mt-4 text-3xl font-semibold tracking-tight text-white sm:text-4xl">{isArabic ? "إجابات واضحة قبل أن تبدأ" : "A few things worth knowing"}</h2></div>
          <div className="divide-y divide-white/[0.08] rounded-[24px] border border-white/[0.08] bg-white/[0.025] px-6 sm:px-8">
            {([1, 2, 3, 4] as const).map((number) => <details key={number} className="group py-5">
              <summary className="flex cursor-pointer list-none items-center justify-between gap-4 text-start text-sm font-semibold text-white marker:hidden focus-visible:outline focus-visible:outline-2 focus-visible:outline-emerald-300"><span>{t[`faq${number}` as keyof typeof t]}</span><ChevronDown size={17} className="shrink-0 text-emerald-200 transition group-open:rotate-180" /></summary>
              <p className="max-w-3xl pt-4 text-sm leading-7 text-white/55">{t[`faq${number}a` as keyof typeof t]}</p>
            </details>)}
          </div>
        </div>
      </section>

      <section className="relative z-10 px-5 py-24 sm:px-8 lg:py-28">
        <div className="relative mx-auto max-w-7xl overflow-hidden rounded-[30px] border border-emerald-200/15 bg-[radial-gradient(ellipse_at_90%_0%,rgba(16,185,129,0.2),transparent_45%),linear-gradient(120deg,#14251c,#0d1712_65%,#10221a)] px-7 py-12 sm:px-12 sm:py-16 lg:px-16">
          <div className="absolute -bottom-24 -end-12 size-72 rounded-full border border-emerald-200/10" /><div className="absolute -bottom-16 -end-4 size-52 rounded-full border border-emerald-200/10" />
          <div className="relative max-w-2xl">
            <p className="text-xs font-semibold tracking-[0.2em] text-emerald-200">{t.ctaEyebrow}</p>
            <h2 className="mt-5 text-3xl font-semibold leading-tight tracking-tight text-white sm:text-4xl lg:text-5xl">{t.ctaTitle}</h2>
            <p className="mt-5 max-w-xl text-sm leading-7 text-white/60 sm:text-base">{t.ctaText}</p>
            <Link href="/console" className="mt-8 inline-flex min-h-13 items-center gap-3 rounded-2xl bg-emerald-300 px-5 py-3.5 text-sm font-bold text-[#07110d] transition hover:-translate-y-0.5 hover:bg-emerald-200 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-emerald-200">{t.ctaButton}{isArabic ? <ArrowLeft size={17} /> : <ArrowUpRight size={17} />}</Link>
          </div>
        </div>
      </section>

      <footer className="relative z-10 border-t border-white/[0.07] px-5 py-8 sm:px-8">
        <div className="mx-auto flex max-w-7xl flex-col gap-5 sm:flex-row sm:items-center sm:justify-between">
          <Link href="/" className="inline-flex items-center gap-2.5"><span className="grid size-8 place-items-center rounded-xl bg-emerald-300/10 text-emerald-200"><Smartphone size={16} /></span><span className="text-sm font-semibold text-white">momken<span className="text-emerald-300">.</span>phone</span></Link>
          <p className="text-xs text-white/50">{t.footerLine}</p>
          <p className="text-xs text-white/50">{t.footerProduct} · © {new Date().getFullYear()} Momken</p>
        </div>
      </footer>
    </main>
  );
}
