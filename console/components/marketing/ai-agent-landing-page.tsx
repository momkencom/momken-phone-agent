"use client";

import { useCallback, useEffect, useState, useSyncExternalStore } from "react";
import Link from "next/link";
import { mcpServerUrl } from "@/lib/site-config";
import { ArrowLeft, ArrowRight, ArrowUpRight, Bot, Bug, Check, ChevronDown, Code2, Download, Eye, LockKeyhole, Menu, MonitorSmartphone, Play, Rocket, ShieldCheck, Smartphone, Sparkles, Terminal, Workflow, X, Zap } from "lucide-react";

type Locale = "ar" | "en";
const copy = {
  ar: {
    nav: ["كيف يعمل", "الإمكانات", "الأمان", "الأسئلة الشائعة"], console: "افتح مساحة العمل", storeSoon: "قريباً على Google Play", downloadApk: "تحميل تطبيق Android (APK)",
    eyebrow: "MCP يربط الذكاء الاصطناعي بالعالم الحقيقي", title: "اربط وكيل الذكاء الاصطناعي", title2: "بهاتفك الحقيقي.",
    intro: "امنح ChatGPT وClaude AI ووكلاء الذكاء الاصطناعي المتوافقين مع MCP عيناً ويداً على هاتف Android حقيقي. من استكشاف التطبيقات إلى تطويرها واختبارها على جهاز فعلي — دع وكيلك ينجز المزيد، وأنت تتحكم.",
    cta: "اربط هاتفك الآن", secondary: "اكتشف ما يمكن لوكيلك فعله", trust: "هاتف فعلي · MCP مفتوح · صلاحيات بيدك",
    integrations: "يعمل مع وكلاء الذكاء الاصطناعي الذين يدعمون MCP", integrationNote: "اربطه مع ChatGPT أو Claude أو أي عميل MCP متوافق، وفق طريقة الاتصال التي يدعمها كل عميل.", setupLink: "دليل الإعداد اليدوي لـ ChatGPT والعملاء الآخرين",
    setupTitle: "اربط MCP يدوياً مع عميلك المفضل", setupIntro: "عنوان الخادم واحد. اختر عميل الذكاء الاصطناعي واتبع خطوات الاتصال؛ سيُطلب منك تسجيل الدخول والموافقة عبر Momken Identity.", chatgpt: "ChatGPT (الويب)", chatgptSteps: ["في ChatGPT عبر الويب افتح Plugins، واضغط + ثم اختر Add custom MCP server. لا تحتاج إلى Developer Mode في هذه التجربة.","سمّه Momken Phone والصق عنوان MCP أدناه في Connection.","اختر OAuth 2.1، وراجع تحذير الأمان ثم اختر Create as a plugin وراجع الأدوات المكتشفة.","ابدأ محادثة جديدة واختر الإضافة من الأدوات أو اذكرها بـ @."], claude: "Claude", claudeSteps: ["افتح Settings ثم Connectors، واختر إضافة موصل مخصص.","أدخل عنوان MCP أدناه، ثم أكمل تسجيل الدخول والموافقة عند الطلب.","فعّل Momken Phone في المحادثة واختبر الأدوات المتاحة."], otherClients: "Cursor وأدوات MCP الأخرى", otherSteps: ["افتح إعدادات MCP أو Integrations في عميلك.","أضف خادماً بعيداً من نوع HTTP/Streamable HTTP، واستخدم عنوان MCP أدناه.","اختر OAuth إذا كان العميل يدعمه، ثم أكمل تسجيل الدخول والموافقة.","إذا كان العميل لا يدعم OAuth البعيد، استخدم وسيط MCP موثوقاً يدعم OAuth؛ لا تضع رموز الوصول في إعدادات عامة."], endpointLabel: "عنوان MCP العام", availabilityNote: "تتوفر اتصالات MCP المخصصة وMCP الكامل عبر ChatGPT Web لخطط Business وEnterprise/Edu المؤهلة. يدعم Pro القراءة والجلب فقط، ولا تدعم Free وGo إضافات MCP المخصصة. الإعداد عبر الويب فقط، ولا يدعم تطبيق الهاتف إضافة خوادم MCP مخصصة.", officialNote: "هذا اتصال MCP مخصص للاختبار والاستخدام الخاص، وليس تطبيقاً منشوراً في دليل ChatGPT الرسمي بعد. سنحدّث هذه الصفحة عند قبول النشر الرسمي.", github: "مستودع GitHub", githubNote: "المصدر والمواصفات التقنية للمشروع.",

    visualTitle: "من طلبك إلى اختبار حقيقي", prompt: "افحص التطبيق، أصلح الواجهة، واختبر تدفق تسجيل الدخول", agent: "وكيل الذكاء الاصطناعي", connected: "متصل بالهاتف عبر MCP", device: "جهاز Android فعلي", inspect: "استكشاف الواجهة", install: "تثبيت الإصدار", test: "تشغيل الاختبارات", done: "نتائج الفحص جاهزة",
    eyebrow2: "ليس محاكياً. هاتفك نفسه.", title3: "حوّل هاتفك إلى بيئة عمل واختبار لوكيلك.", intro2: "بدلاً من التخمين أو الاكتفاء بالمحاكي، يستطيع الوكيل استخدام أدوات الجهاز المتاحة ليرى ما يحدث على Android فعلي ويتحقق من النتيجة.",
    features: [
      ["استكشف التطبيقات", "اعرض التطبيقات المثبتة ومعلوماتها وحالتها، وافتح التطبيق المطلوب وابدأ من حيث يعمل المستخدم الحقيقي."],
      ["تفاعل مع الهاتف", "تفاعل مع التطبيقات ومتصفح الهاتف: انقر واكتب ومرّر وتنقّل وافحص عناصر الواجهة، ضمن وضع التحكم المسموح."],
      ["طوّر تطبيقاتك", "دع وكيلك يساعد في بناء التطبيق، تثبيت نسخة الاختبار على الهاتف، ثم فتحها ومراجعة التجربة الفعلية."],
      ["اختبر تجربة المستخدم", "تحقق من الشاشات والتنقل والنماذج والتدفقات الأساسية على جهاز Android حقيقي، لا على صورة تصميم فقط."],
      ["افحص المنطق والخدمات", "شغّل سيناريوهات الاستخدام، راقب حالة التطبيق والاتصال، واجمع مؤشرات التشخيص المتاحة لاكتشاف المشكلات."],
      ["أتمت سير العمل", "اجمع الأدوات في تدفقات متتابعة: افتح، نفّذ، التقط الحالة، تحقق، ثم كرر حتى تصل إلى النتيجة المطلوبة."]
    ],
    workflow: "من الكود إلى جهازك. ثم تحقق — وكرّر.", workflowIntro: "اربط أدوات التطوير والوكيل بالهاتف الفعلي لتقريب دورة البناء والاختبار من تجربة المستخدم الحقيقية.",
    steps: [["اطلب التغيير","صف للوكيل ما تريد تطويره أو إصلاحه."],["ابنِ وثبّت","استخدم بيئة التطوير لبناء نسخة التطبيق وتثبيتها على الهاتف."],["افحص وتفاعل","افتح التطبيق، تنقّل في الواجهات، ونفّذ سيناريوهات الاستخدام."],["تحقق وحسّن","راجع النتائج والسجلات والمؤشرات المتاحة، ثم حسّن وكرر."]],
    buildNote: "تحتاج عمليات البناء إلى ربط أدوات التطوير المناسبة؛ Momken Phone يوفّر جسر MCP إلى الهاتف ولا يبني الشيفرة بنفسه.",
    security: "عين للوكيل — وليست باباً مفتوحاً لبياناتك.", securityIntro: "Momken Phone يوفّر أدوات محددة للتفاعل مع الجهاز. لا يمنح وكيل الذكاء الاصطناعي وصولاً شاملاً تلقائياً إلى محتوى اتصالاتك أو ملفاتك أو بيانات تطبيقاتك الخاصة.",
    safeguards: ["لا وصول شامل للرسائل أو المكالمات أو جهات الاتصال.","لا تصفح تلقائي لملفاتك أو محتوى التطبيقات الخاصة.","كل أداة تعمل ضمن نطاقها وصلاحيات Android ووضع التحكم.","مشاركة الشاشة تتطلب موافقة Android ويمكنك إيقافها.","يمكنك مراجعة الأذونات والأدوات المتاحة قبل منح الوكيل الوصول."],
    privacyNote: "ملاحظة مهمة: ما يظهر على الشاشة أثناء جلسة مشاركة وافقت عليها قد يكون مرئياً للوكيل. تجنّب عرض معلومات حساسة، وراجع الأدوات والصلاحيات قبل تفعيلها.",
    faq: "أسئلة مهمة", questions: [
      ["هل يعمل مع ChatGPT وClaude؟","نعم، يمكن ربطه مع ChatGPT وClaude وأي عميل أو وكيل يدعم MCP، بشرط توافق طريقة الاتصال وإعدادات العميل."],
      ["هل يستطيع الوكيل تطوير تطبيق Android وتثبيته؟","يستطيع الوكيل تنسيق هذه الدورة عند ربطه بأدوات التطوير والبناء المناسبة. Momken Phone يوفّر أدوات الهاتف لفتح التطبيق والتفاعل معه وفحصه بعد التثبيت."],
      ["هل يرى رسائلي وصوري وملفاتي؟","لا يوفّر Momken Phone وصولاً شاملاً لهذه البيانات. الوصول محصور في الأدوات والصلاحيات المفعّلة. تذكّر أن محتوى الشاشة قد يصبح مرئياً أثناء مشاركة الشاشة التي توافق عليها."],
      ["هل أحتاج إلى هاتف بصلاحيات root؟","لا، يعمل التطبيق على أجهزة Android المدعومة دون اشتراط root، مع الالتزام بقيود وإمكانيات نظام Android."],
      ["هل MCP يجعل أي وكيل قادراً على كل شيء؟","لا. MCP يعرّف طريقة اتصال موحدة بالأدوات، لكن قدرات الوكيل تعتمد على الأدوات التي توفرها الخدمة، والصلاحيات الممنوحة، وقدرات عميل MCP نفسه."]
    ],
    finalTitle: "لا تكتفِ بأن يكتب وكيلك التطبيق. دعه يراه ويختبره.", finalText: "اربط Momken Phone، امنح الأدوات المناسبة، واجعل دورة التطوير تشمل الجهاز الذي سيستخدمه الناس فعلاً.", finalCta: "ابدأ ربط هاتفك",
    footer: "جسر ذكي بين وكلاء الذكاء الاصطناعي وأجهزة Android الفعلية.", original: "عرض الصفحة التعريفية الأولى"
  },
  en: {
    nav: ["How it works", "Capabilities", "Security", "FAQ"], console: "Open workspace", storeSoon: "Coming soon on Google Play", downloadApk: "Download Android app (APK)",
    eyebrow: "MCP connects AI to the real world", title: "Connect your AI agent", title2: "to your real phone.",
    intro: "Give ChatGPT, Claude AI, and MCP-compatible agents eyes and hands on a real Android phone. From exploring apps to developing and testing them on physical hardware — let your agent do more, while you stay in control.",
    cta: "Connect your phone", secondary: "See what your agent can do", trust: "Physical device · Open MCP · Your permissions",
    integrations: "Works with AI agents that support MCP", integrationNote: "Connect ChatGPT, Claude, or another compatible MCP client using a connection method supported by that client.", setupLink: "Manual setup guide for ChatGPT and other clients",
    setupTitle: "Connect MCP manually to your AI client", setupIntro: "The server URL is the same across clients. Choose your AI client and follow its connection flow; Momken Identity will handle sign-in and consent.", chatgpt: "ChatGPT (web)", chatgptSteps: ["On ChatGPT web, open Plugins, select +, then choose Add custom MCP server. Developer Mode is not required in the current Plugins flow.","Name it Momken Phone and paste the MCP URL below under Connection.","Choose OAuth 2.1, acknowledge the risk warning, select Create as a plugin, and review discovered tools.","Start a new chat and select the plugin from tools or @mention it."], claude: "Claude", claudeSteps: ["Open Settings → Connectors and choose to add a custom connector.","Paste the MCP server URL below, then complete sign-in and consent when prompted.","Enable Momken Phone in a conversation and test the available tools."], otherClients: "Cursor and other MCP clients", otherSteps: ["Open MCP or Integrations settings in your client.","Add a remote HTTP/Streamable HTTP server and use the MCP URL below.","Choose OAuth if supported, then complete sign-in and consent.","If your client cannot handle remote OAuth, use a trusted MCP bridge that supports OAuth; never paste access tokens into shared settings."], endpointLabel: "Public MCP endpoint", availabilityNote: "Custom MCP connections and full MCP are available on ChatGPT web for eligible Business and Enterprise/Edu workspaces. Pro supports read/fetch only; Free and Go do not support custom MCP plugins. Setup is web-only; the ChatGPT mobile app cannot add custom MCP servers.", officialNote: "This is a custom MCP connection for private testing and use, not yet an app published in the official ChatGPT directory. We will update this page when official publication is approved.", github: "GitHub repository", githubNote: "Project source and technical specifications.",

    visualTitle: "From prompt to real-device test", prompt: "Inspect the app, fix the UI, and test the sign-in flow", agent: "AI agent", connected: "Connected to phone via MCP", device: "Physical Android device", inspect: "Inspect interface", install: "Install build", test: "Run checks", done: "Device checks ready",
    eyebrow2: "Not an emulator. Your phone.", title3: "Turn your phone into your agent's workspace and test device.", intro2: "Move beyond assumptions and emulator-only checks. Your agent can use available device tools to observe what happens on real Android hardware and verify the outcome.",
    features: [
      ["Explore installed apps", "Discover installed apps, inspect available app details and state, then open the app your workflow needs."],
      ["Interact with the phone", "Interact with apps and the phone browser: tap, type, scroll, navigate, and inspect UI elements within the enabled control mode."],
      ["Develop your apps", "Let your agent help build an app, install a test build on the phone, launch it, and review the actual experience."],
      ["Test user experience", "Check screens, navigation, forms, and key user journeys on physical Android hardware — not just a design mockup."],
      ["Validate logic and services", "Run usage scenarios, inspect app and connection state, and use available diagnostic signals to spot issues."],
      ["Automate workflows", "Chain tools into repeatable flows: open, act, inspect state, verify, and iterate toward the desired result."]
    ],
    workflow: "From code to your phone. Verify — then iterate.", workflowIntro: "Connect your agent and development tools to a physical device, bringing build and test cycles closer to the real user experience.",
    steps: [["Describe the change","Tell your agent what you want to build, improve, or fix."],["Build and install","Use your development environment to build the app and install its test version on the phone."],["Inspect and interact","Launch the app, navigate its screens, and exercise real user journeys."],["Verify and improve","Review results, logs, and available diagnostics, then improve and repeat."]],
    buildNote: "Builds require suitable development tools to be connected. Momken Phone provides the MCP bridge to the device; it does not compile source code by itself.",
    security: "Eyes for your agent — not an open door to your data.", securityIntro: "Momken Phone exposes specific device tools. It does not automatically grant an AI agent blanket access to your communications, files, or private app data.",
    safeguards: ["No blanket access to messages, calls, or contacts.","No automatic browsing of your files or private app contents.","Each tool stays within its scope, Android permissions, and enabled control mode.","Screen sharing requires Android approval and can be stopped by you.","Review available tools and permissions before granting an agent access."],
    privacyNote: "Important: content visible on screen during a screen-sharing session you approve may be visible to the agent. Avoid displaying sensitive information and review tools and permissions before enabling them.",
    faq: "Good questions", questions: [
      ["Does it work with ChatGPT and Claude?","Yes. It can connect to ChatGPT, Claude, and other agents or clients that support MCP, subject to each client's supported connection method and configuration."],
      ["Can an agent develop and install an Android app?","An agent can orchestrate that workflow when suitable development and build tools are connected. Momken Phone provides device tools to launch, interact with, and inspect the app after installation."],
      ["Can it see my messages, photos, and files?","Momken Phone does not provide blanket access to that data. Access is limited to enabled tools and permissions. Remember that screen content may become visible during a screen-sharing session you approve."],
      ["Do I need a rooted phone?","No. The app is designed for supported Android devices without requiring root, within Android's operating-system limits and capabilities."],
      ["Does MCP make every agent capable of everything?","No. MCP standardizes how tools are exposed and connected. An agent's capabilities still depend on the tools the service exposes, the permissions granted, and the MCP client itself."]
    ],
    finalTitle: "Don't just let your agent write the app. Let it see and test it.", finalText: "Connect Momken Phone, grant the right tools, and bring the real device into your development loop.", finalCta: "Connect your phone",
    footer: "A smart bridge between AI agents and physical Android devices.", original: "View the original landing page"
  }
} as const;

const featureIcons = [Workflow, Smartphone, Code2, Eye, Bug, Zap];
const stepIcons = [Terminal, Rocket, MonitorSmartphone, Check];
const securityIcons = [LockKeyhole, ShieldCheck, Workflow, Eye, Check];

export function AIAgentLandingPage({ initialLocale }: { initialLocale: Locale }) {
  const [menuOpen, setMenuOpen] = useState(false);
  const subscribeLocale = useCallback((callback: () => void) => {
    window.addEventListener("momken-locale-change", callback);
    return () => window.removeEventListener("momken-locale-change", callback);
  }, []);
  const getLocaleSnapshot = useCallback((): Locale => {
    const savedLocale = document.cookie.split(";").map((part) => part.trim()).find((part) => part.startsWith("momken-console-locale="))?.split("=")[1];
    return savedLocale === "en" || savedLocale === "ar" ? savedLocale : initialLocale;
  }, [initialLocale]);
  const getServerLocaleSnapshot = useCallback(() => initialLocale, [initialLocale]);
  const locale = useSyncExternalStore(subscribeLocale, getLocaleSnapshot, getServerLocaleSnapshot);
  const setLocale = useCallback((nextLocale: Locale) => {
    document.cookie = "momken-console-locale=" + nextLocale + "; Path=/; Max-Age=31536000; SameSite=Lax" + (window.location.protocol === "https:" ? "; Secure" : "");
    window.dispatchEvent(new Event("momken-locale-change"));
  }, []);
  const t = copy[locale];
  const ar = locale === "ar";
  const githubRepoUrl = process.env.NEXT_PUBLIC_GITHUB_REPO_URL ?? "https://github.com/momkencom/momken-phone-agent";
  const configuredStoreUrl = process.env.NEXT_PUBLIC_GOOGLE_PLAY_URL;
  const googlePlayUrl = configuredStoreUrl?.startsWith("https://play.google.com/store/apps/details?id=") ? configuredStoreUrl : undefined;
  const ids = ["how-it-works", "capabilities", "security", "faq"];

  useEffect(() => {
    document.documentElement.lang = locale;
    document.documentElement.dir = ar ? "rtl" : "ltr";
  }, [locale, ar]);

  return (
    <main className="min-h-screen overflow-hidden bg-[#070c0b] text-white selection:bg-emerald-300/30">
      <div aria-hidden="true" className="pointer-events-none fixed inset-0 opacity-30"><div className="absolute -top-64 start-1/4 size-[42rem] rounded-full bg-emerald-500/10 blur-[130px]" /><div className="absolute inset-0 bg-[linear-gradient(rgba(255,255,255,.025)_1px,transparent_1px),linear-gradient(90deg,rgba(255,255,255,.025)_1px,transparent_1px)] bg-[size:72px_72px] [mask-image:linear-gradient(to_bottom,black,transparent_75%)]" /></div>
      <header className="relative z-20 mx-auto flex max-w-7xl items-center justify-between px-5 py-5 sm:px-8 lg:px-10">
        <Link href="/" className="flex items-center gap-3"><span aria-hidden="true" className="grid size-10 place-items-center rounded-[12px] border border-emerald-300/20 bg-emerald-300/10 text-emerald-200"><Smartphone size={21}/></span><span className="text-[19px] font-semibold">momken<span className="text-emerald-300">.</span><span className="font-normal text-white/70">phone</span></span><span className="hidden rounded-full border border-emerald-300/20 px-2 py-1 text-[9px] font-semibold text-emerald-200 sm:inline">AI + MCP</span></Link>
        <nav className="hidden items-center gap-7 md:flex">{t.nav.map((label, i) => <a key={label} href={"#" + ids[i]} className="text-sm text-white/60 hover:text-white">{label}</a>)}<a href="#mcp-setup" className="text-sm text-emerald-200 hover:text-white">{ar ? "الربط اليدوي" : "Manual setup"}</a></nav>
        <div className="hidden items-center gap-3 md:flex"><button type="button" onClick={() => setLocale(ar ? "en" : "ar")} aria-label={ar ? "Switch to English" : "التبديل إلى العربية"} className="min-h-11 rounded-xl border border-white/10 px-3 text-xs">{ar ? "EN" : "عربي"}</button><Link href="/console" className="rounded-xl bg-emerald-300 px-4 py-3 text-sm font-bold text-[#07110d]">{t.console}</Link></div>
        <div className="flex items-center gap-2 md:hidden"><button type="button" onClick={() => setLocale(ar ? "en" : "ar")} aria-label={ar ? "Switch to English" : "التبديل إلى العربية"} className="min-h-11 rounded-xl border border-white/10 px-3 text-xs">{ar ? "EN" : "عربي"}</button><button type="button" onClick={() => setMenuOpen(!menuOpen)} aria-label={menuOpen ? (ar ? "إغلاق القائمة" : "Close menu") : (ar ? "فتح القائمة" : "Open menu")} aria-expanded={menuOpen} className="grid size-11 place-items-center rounded-xl border border-white/10">{menuOpen ? <X size={18} /> : <Menu size={18} />}</button></div>
      </header>
      {menuOpen && <nav className="relative z-20 mx-5 grid gap-1 rounded-2xl border border-white/10 bg-[#111a17] p-3 md:hidden">{t.nav.map((label, i) => <a key={label} onClick={() => setMenuOpen(false)} href={"#" + ids[i]} className="rounded-xl px-4 py-3 text-sm text-white/80">{label}</a>)}<a onClick={() => setMenuOpen(false)} href="#mcp-setup" className="rounded-xl px-4 py-3 text-sm text-emerald-200">{ar ? "الربط اليدوي" : "Manual setup"}</a><Link href="/console" className="rounded-xl bg-emerald-300 px-4 py-3 text-center text-sm font-bold text-[#07110d]">{t.console}</Link></nav>}

      <section className="relative z-10 mx-auto grid max-w-7xl items-center gap-16 px-5 pb-24 pt-16 sm:px-8 lg:grid-cols-[1.05fr_.95fr] lg:gap-10 lg:px-10 lg:pb-32 lg:pt-24">
        <div className={ar ? "text-right" : "text-left"}><div className="mb-7 inline-flex items-center gap-2 rounded-full border border-emerald-300/20 bg-emerald-300/[0.07] px-4 py-2 text-xs font-semibold text-emerald-200"><Sparkles size={14} />{t.eyebrow}</div><h1 className="max-w-3xl text-[clamp(2.7rem,6.4vw,5.8rem)] font-semibold leading-[1.12] tracking-[-0.055em]"><span className="block">{t.title}</span><span className="mt-2 block bg-gradient-to-r from-emerald-200 via-emerald-300 to-teal-400 bg-clip-text text-transparent">{t.title2}</span></h1><p className="mt-8 max-w-2xl text-base leading-8 text-white/65 sm:text-lg sm:leading-9">{t.intro}</p><div className="mt-9 flex flex-wrap gap-3"><Link href="/console" className="inline-flex min-h-13 items-center gap-3 rounded-2xl bg-emerald-300 px-5 py-3.5 text-sm font-bold text-[#07110d] shadow-[0_8px_40px_rgba(16,185,129,.18)]">{t.cta}{ar ? <ArrowLeft size={17} /> : <ArrowUpRight size={17} />}</Link><a href="#capabilities" className="inline-flex min-h-13 items-center gap-2 rounded-2xl border border-white/15 px-5 py-3.5 text-sm font-semibold text-white/85"><Play size={14} />{t.secondary}</a><a href="/apks/momken-phone-agent-latest.apk" download className="inline-flex min-h-13 items-center gap-2 rounded-2xl border border-emerald-300/25 bg-emerald-300/[0.07] px-5 py-3.5 text-sm font-semibold text-emerald-100"><Download size={15}/>{t.downloadApk}</a>{googlePlayUrl ? <a href={googlePlayUrl} target="_blank" rel="noopener noreferrer" className="inline-flex min-h-13 items-center gap-2 rounded-2xl border border-emerald-300/25 bg-emerald-300/[0.07] px-5 py-3.5 text-sm font-semibold text-emerald-100"><Download size={15}/>{ar ? "حمّل من Google Play" : "Get it on Google Play"}</a> : <span aria-disabled="true" className="inline-flex min-h-13 items-center gap-2 rounded-2xl border border-white/10 px-5 py-3.5 text-sm font-medium text-white/45"><Download size={15}/>{t.storeSoon}</span>}</div><p className="mt-7 flex items-center gap-2 text-xs text-white/50"><ShieldCheck size={15} className="text-emerald-300" />{t.trust}</p></div>
        <div className="relative mx-auto w-full max-w-[570px]" role="img" aria-label={ar ? "تصور توضيحي لوكيل ذكاء اصطناعي يفحص تطبيقاً على هاتف Android حقيقي" : "Illustration of an AI agent inspecting an app on a physical Android phone"}><div className="absolute -inset-10 rounded-full bg-emerald-400/10 blur-[100px]" /><div className="relative overflow-hidden rounded-[30px] border border-white/10 bg-[#101815]/95 p-5 shadow-[0_35px_110px_rgba(0,0,0,.55)] sm:p-7"><div className="flex items-center justify-between gap-3 border-b border-white/[0.08] pb-5"><div><p className="text-sm font-semibold">{t.visualTitle}</p><p className="mt-1 text-[10px] text-white/50">MCP · Momken Phone</p></div><span className="flex items-center gap-2 rounded-full border border-emerald-300/20 bg-emerald-300/10 px-3 py-1.5 text-[10px] text-emerald-200"><span className="size-1.5 rounded-full bg-emerald-300" />{t.connected}</span></div><div className="my-6 rounded-2xl border border-violet-300/15 bg-violet-300/[0.05] p-4"><div className="flex items-center gap-2 text-xs font-semibold text-violet-200"><Bot size={16} />{t.agent}</div><p className="mt-3 text-sm leading-6 text-white/80">“{t.prompt}”</p></div><div className="grid grid-cols-[1fr_auto_1fr] items-center gap-2"><div className="rounded-2xl border border-emerald-300/20 bg-emerald-300/[0.06] p-3 text-center"><div className="mx-auto grid size-11 place-items-center rounded-xl bg-emerald-300/10 text-emerald-200"><Smartphone size={22} /></div><p className="mt-3 text-[11px] font-semibold">{t.device}</p><p className="mt-1 text-[9px] text-white/45">Android · USB / Wi-Fi</p></div><div className="flex flex-col items-center gap-1 text-emerald-200"><ArrowLeft size={18} /><span className="text-[8px] font-bold tracking-widest">MCP</span><ArrowRight size={18} /></div><div className="grid gap-2">{[t.inspect,t.install,t.test].map((item,i)=><div key={item} className="flex items-center gap-2 rounded-xl border border-white/[0.08] bg-white/[0.035] p-2.5"><span className="grid size-7 place-items-center rounded-lg bg-emerald-300/10 text-emerald-200">{i===0?<Eye size={13}/>:i===1?<Rocket size={13}/>:<Bug size={13}/>}</span><span className="text-[10px] font-medium text-white/75">{item}</span><Check size={12} className="ms-auto text-emerald-300" /></div>)}</div></div><div className="mt-5 flex items-center justify-center gap-2 rounded-xl border border-emerald-300/15 bg-emerald-300/[0.06] px-3 py-3 text-xs font-semibold text-emerald-200"><Check size={15} />{t.done}</div><p className="mt-4 text-center text-[9px] leading-5 text-white/40">{ar ? "تصور توضيحي لسير العمل — تعتمد النتائج على الأدوات والصلاحيات المتاحة." : "Illustrative workflow — outcomes depend on available tools and permissions."}</p></div></div>
      </section>

      <section id="mcp-setup" className="relative z-10 border-y border-white/[0.07] bg-white/[0.02] px-5 py-16 sm:px-8">
        <div className="mx-auto max-w-6xl">
          <div className="mx-auto max-w-3xl text-center">
            <p className="text-xs font-semibold tracking-[.2em] text-emerald-300">MCP · OAUTH 2.1</p>
            <h2 className="mt-4 text-3xl font-semibold sm:text-4xl">{t.setupTitle}</h2>
            <p className="mt-4 text-sm leading-7 text-white/55">{t.setupIntro}</p>
          </div>
          <div className="mt-6 flex flex-wrap justify-center gap-3"><span className="rounded-xl border border-white/10 px-5 py-3 text-sm font-semibold">ChatGPT</span><span className="rounded-xl border border-white/10 px-5 py-3 text-sm font-semibold">{ar ? "وكلاء متوافقون آخرون" : "Other compatible agents"}</span></div>
          <div className="mt-8 rounded-2xl border border-emerald-300/20 bg-emerald-300/[0.06] p-5 text-center">
            <p className="text-xs text-emerald-200">{t.endpointLabel}</p>
            <code className="mt-2 block break-all text-lg text-white">{mcpServerUrl}</code>
          </div>
          <div className="mt-6 grid gap-4 lg:grid-cols-3">
            {([[t.chatgpt,t.chatgptSteps],[t.claude,t.claudeSteps],[t.otherClients,t.otherSteps]] as const).map(([heading,steps]) => <article key={heading} className="rounded-2xl border border-white/10 bg-white/[0.025] p-5">
              <h3 className="text-lg font-semibold">{heading}</h3>
              <ol className="mt-4 list-decimal space-y-3 ps-5 text-sm leading-6 text-white/65">{steps.map((step,i)=><li key={i}>{step}</li>)}</ol>
            </article>)}
          </div>
          <p className="mt-5 rounded-xl border border-amber-200/15 bg-amber-200/[0.04] p-4 text-xs leading-6 text-amber-100/75">{t.availabilityNote}</p>
          <p className="mt-3 text-xs leading-6 text-white/45">{t.officialNote}</p>
          <div className="mt-6 flex flex-wrap items-center justify-center gap-3">
            <a href={githubRepoUrl} target="_blank" rel="noopener noreferrer" aria-label={t.github} className="inline-flex items-center gap-2 rounded-xl border border-white/15 px-4 py-3 text-sm font-semibold text-white/80"><Code2 size={16}/>{t.github}<span className="rounded bg-white/10 px-2 py-0.5 text-[10px] text-white/50">PRIVATE</span></a>
            <Link href="/connect" className="inline-flex items-center gap-2 rounded-xl border border-emerald-300/20 px-4 py-3 text-sm font-semibold text-emerald-200">{t.setupLink}<ArrowUpRight size={15}/></Link>
          </div>
          <p className="mt-2 text-center text-xs text-white/40">{t.githubNote}</p>
        </div>
      </section>
      <section id="capabilities" aria-label={ar ? "إمكانات الهاتف" : "Phone capabilities"} className="relative z-10 px-5 py-24 sm:px-8 lg:py-28"><div className="mx-auto max-w-7xl"><div className="mx-auto max-w-3xl text-center"><p className="text-xs font-semibold tracking-[.2em] text-emerald-300">{t.eyebrow2}</p><h2 className="mt-5 text-3xl font-semibold leading-tight sm:text-4xl lg:text-5xl">{t.title3}</h2><p className="mt-5 text-sm leading-7 text-white/55 sm:text-base">{t.intro2}</p></div><div className="mt-14 grid gap-3 sm:grid-cols-2 lg:grid-cols-3">{t.features.map(([title,desc],i)=>{const Icon=featureIcons[i];return <article key={title} className="group rounded-[24px] border border-white/[0.08] bg-white/[0.025] p-6 transition hover:-translate-y-1 hover:border-emerald-300/20 sm:p-7"><span className="grid size-12 place-items-center rounded-2xl border border-emerald-300/15 bg-emerald-300/[0.07] text-emerald-200"><Icon size={21}/></span><h3 className="mt-6 text-lg font-semibold">{title}</h3><p className="mt-3 text-sm leading-7 text-white/55">{desc}</p></article>})}</div></div></section>

      <section id="how-it-works" className="relative z-10 border-y border-white/[0.07] bg-[#0c1411] px-5 py-24 sm:px-8 lg:py-28"><div className="mx-auto max-w-7xl"><div className="max-w-3xl"><p className="text-xs font-semibold tracking-[.2em] text-emerald-300">MCP + ANDROID</p><h2 className="mt-5 text-3xl font-semibold leading-tight sm:text-4xl lg:text-5xl">{t.workflow}</h2><p className="mt-5 text-sm leading-7 text-white/55">{t.workflowIntro}</p></div><div className="mt-14 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">{t.steps.map(([title,desc],i)=>{const Icon=stepIcons[i];return <article key={title} className="relative rounded-[24px] border border-white/[0.08] bg-white/[0.025] p-6"><div className="flex items-center justify-between"><span className="text-xs font-bold tracking-widest text-emerald-300">0{i+1}</span><Icon size={20} className="text-emerald-200"/></div><h3 className="mt-8 text-lg font-semibold">{title}</h3><p className="mt-3 text-sm leading-7 text-white/55">{desc}</p></article>})}</div><p className="mt-6 rounded-2xl border border-amber-200/15 bg-amber-200/[0.04] p-4 text-xs leading-6 text-amber-100/75">{t.buildNote}</p></div></section>

      <section id="security" aria-label={ar ? "الأمان والخصوصية" : "Security and privacy"} className="relative z-10 px-5 py-24 sm:px-8 lg:py-28"><div className="mx-auto grid max-w-7xl items-start gap-12 lg:grid-cols-[.85fr_1.15fr]"><div><p className="text-xs font-semibold tracking-[.2em] text-emerald-300">{ar?"الأمان ليس تفصيلاً إضافياً":"SECURITY IS NOT AN AFTERTHOUGHT"}</p><h2 className="mt-5 text-3xl font-semibold leading-tight sm:text-4xl">{t.security}</h2><p className="mt-6 text-sm leading-8 text-white/60 sm:text-base">{t.securityIntro}</p></div><div className="rounded-[28px] border border-white/10 bg-white/[0.025] p-6 sm:p-8"><ul className="grid gap-5">{t.safeguards.map((item,i)=>{const Icon=securityIcons[i];return <li key={item} className="flex items-start gap-3"><span className="grid size-9 shrink-0 place-items-center rounded-xl bg-emerald-300/10 text-emerald-200"><Icon size={17}/></span><span className="pt-1 text-sm leading-7 text-white/80">{item}</span></li>})}</ul><p className="mt-7 border-t border-white/10 pt-5 text-xs leading-7 text-white/50">{t.privacyNote}</p></div></div></section>

      <section id="faq" aria-label={t.faq} className="relative z-10 border-y border-white/[0.07] bg-[#0c1411] px-5 py-20 sm:px-8 lg:py-24"><div className="mx-auto max-w-4xl"><h2 className="mb-10 text-center text-3xl font-semibold sm:text-4xl">{t.faq}</h2><div className="divide-y divide-white/[0.08] rounded-[24px] border border-white/[0.08] bg-white/[0.02] px-6 sm:px-8">{t.questions.map(([q,a])=><details key={q} className="group py-5"><summary className="flex cursor-pointer list-none items-center justify-between gap-4 text-start text-sm font-semibold"><span>{q}</span><ChevronDown size={17} className="shrink-0 text-emerald-200 transition group-open:rotate-180"/></summary><p className="max-w-3xl pt-4 text-sm leading-7 text-white/55">{a}</p></details>)}</div></div></section>

      <section className="relative z-10 px-5 py-24 sm:px-8 lg:py-28"><div className="mx-auto max-w-7xl rounded-[30px] border border-emerald-200/15 bg-[radial-gradient(ellipse_at_90%_0%,rgba(16,185,129,.2),transparent_45%),linear-gradient(120deg,#14251c,#0d1712_65%,#10221a)] px-7 py-12 sm:px-12 sm:py-16 lg:px-16"><div className="max-w-3xl"><p className="text-xs font-semibold tracking-[.2em] text-emerald-200">{ar?"هاتفك الحقيقي. وكيلك المفضل. إمكانات أوسع.":"YOUR REAL PHONE. YOUR PREFERRED AGENT. MORE POSSIBILITIES."}</p><h2 className="mt-5 text-3xl font-semibold leading-tight sm:text-4xl lg:text-5xl">{t.finalTitle}</h2><p className="mt-5 max-w-2xl text-sm leading-7 text-white/60 sm:text-base">{t.finalText}</p><Link href="/console" className="mt-8 inline-flex min-h-13 items-center gap-3 rounded-2xl bg-emerald-300 px-5 py-3.5 text-sm font-bold text-[#07110d]">{t.finalCta}{ar?<ArrowLeft size={17}/>:<ArrowUpRight size={17}/>}</Link></div></div></section>

      <footer className="relative z-10 border-t border-white/[0.07] px-5 py-8 sm:px-8"><div className="mx-auto flex max-w-7xl flex-col gap-4 sm:flex-row sm:items-center sm:justify-between"><Link href="/" className="text-sm font-semibold">momken<span className="text-emerald-300">.</span>phone</Link><p className="text-xs text-white/50">{t.footer}</p><nav aria-label={ar ? "روابط قانونية" : "Legal links"} className="flex flex-wrap gap-4 text-xs text-white/55"><Link href="/privacy" className="hover:text-white">{ar ? "الخصوصية" : "Privacy"}</Link><Link href="/terms" className="hover:text-white">{ar ? "الشروط" : "Terms"}</Link><Link href="/support" className="hover:text-white">{ar ? "الدعم" : "Support"}</Link><Link href="/classic" className="text-emerald-200 hover:text-emerald-100">{t.original}</Link><a href={githubRepoUrl} target="_blank" rel="noopener noreferrer" aria-label={t.github} className="inline-flex items-center gap-2 rounded-lg border border-white/15 px-3 py-2 font-semibold text-white/80 hover:border-emerald-300/40 hover:text-white"><Code2 size={14} aria-hidden="true" />{t.github}</a></nav></div></footer>
    </main>
  );
}
