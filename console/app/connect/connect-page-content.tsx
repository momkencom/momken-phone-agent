"use client";

import Link from "next/link";
import { useCallback, useSyncExternalStore } from "react";

export function ConnectPageContent() {
  const subscribeLocale = useCallback((callback: () => void) => {
    window.addEventListener("momken-locale-change", callback);
    return () => window.removeEventListener("momken-locale-change", callback);
  }, []);
  const getLocaleSnapshot = useCallback((): "ar" | "en" => {
    const saved = document.cookie.split(";").map((part) => part.trim()).find((part) => part.startsWith("momken-console-locale="))?.split("=")[1];
    return saved === "en" || saved === "ar" ? saved : "ar";
  }, []);
  const getServerLocaleSnapshot = useCallback(() => "ar" as const, []);
  const locale = useSyncExternalStore(subscribeLocale, getLocaleSnapshot, getServerLocaleSnapshot);
  const en = locale === "en";
  const repo = process.env.NEXT_PUBLIC_GITHUB_REPO_URL ?? "https://github.com/alradiex25/momken-mcp-device-control";
  const validRepo = repo && /^https:\/\/github\.com\/[A-Za-z0-9_.-]+\/[A-Za-z0-9_.-]+\/?$/.test(repo) ? repo : undefined;
  return <main dir={en ? "ltr" : "rtl"} lang={locale} className="min-h-screen bg-[#080d0c] px-5 py-12 text-white sm:px-8">
    <div className="mx-auto max-w-4xl">
      <Link href="/" className="text-sm text-emerald-300">← {en ? "Momken Phone home" : "العودة إلى ممكن فون"}</Link>
      <p className="mt-10 text-xs font-semibold tracking-widest text-emerald-300">REMOTE MCP · OAUTH 2.1</p>
      <h1 className="mt-4 text-4xl font-semibold">{en ? "Connect your AI client" : "اربط عميل الذكاء الاصطناعي"}</h1>
      <p className="mt-5 max-w-3xl leading-8 text-white/65">{en ? "Momken Phone exposes a remote Streamable HTTP MCP server. Use the production URL below. The client will open Momken Identity to authorize access; choose only the scopes and device permissions you need." : "يوفر ممكن فون خادم MCP بعيداً عبر Streamable HTTP. استخدم رابط الإنتاج أدناه. سيفتح العميل صفحة هوية ممكن لتفويض الاتصال؛ اختر النطاقات وصلاحيات الجهاز التي تحتاجها فقط."}</p>
      <section className="mt-8 rounded-2xl border border-emerald-300/20 bg-emerald-300/[0.06] p-5">
        <p className="text-xs text-emerald-200">MCP SERVER URL</p><code className="mt-2 block break-all text-lg">https://phone.momken.com/mcp</code>

        <p className="mt-3 text-xs leading-6 text-white/45">{en ? "Authentication: OAuth 2.1 + Authorization Code / PKCE. Do not paste your account password or access token into an MCP configuration." : "المصادقة: OAuth 2.1 مع Authorization Code وPKCE. لا تضع كلمة مرور حسابك أو رمز الوصول داخل إعدادات MCP."}</p>
      </section>
      <div className="mt-10 grid gap-5">
        <article className="rounded-2xl border border-white/10 p-5"><h2 className="text-xl font-semibold">ChatGPT</h2><ol className="mt-3 list-decimal space-y-2 ps-5 text-sm leading-7 text-white/65"><li>{en ? "On ChatGPT web, open Plugins, select +, then choose Add custom MCP server. You do not need to enable Developer Mode in the current Plugins flow." : "في ChatGPT عبر الويب افتح Plugins، واضغط + ثم اختر Add custom MCP server. لا تحتاج إلى تفعيل Developer Mode في تجربة Plugins الحالية."}</li><li>{en ? "Name it Momken Phone and paste the MCP URL above into Connection. Add a short description if desired." : "سمّه Momken Phone والصق رابط MCP أعلاه في Connection، ويمكنك إضافة وصف مختصر."}</li><li>{en ? "Choose OAuth 2.1, review the risk warning and acknowledge it, then select Create as a plugin and review the discovered tools." : "اختر OAuth 2.1، وراجع تحذير الأمان وأكّد فهمك له، ثم اختر Create as a plugin وراجع الأدوات المكتشفة."}</li><li>{en ? "Start a new chat, select the plugin from the tools menu or @mention it, and approve actions only after reviewing the requested permissions." : "ابدأ محادثة جديدة واختر الإضافة من قائمة الأدوات أو اذكرها بـ @، ووافق على الإجراءات بعد مراجعة الصلاحيات المطلوبة."}</li></ol><p className="mt-3 text-xs text-amber-200/70">{en ? "Custom MCP and full MCP are available on ChatGPT web for Business and Enterprise/Edu workspaces. Business admins/owners create connections; Enterprise/Edu admins can authorize members with RBAC. Pro supports read/fetch only; Free and Go do not support custom MCP plugins. Momken OAuth advertises offline_access and refresh tokens. Setup is web-only and this is not an official public directory listing." : "تتوفر اتصالات MCP المخصصة وMCP الكامل عبر ChatGPT Web لخطط Business وEnterprise/Edu. ينشئها مسؤولو ومالكو Business، ويمكن لمسؤولي Enterprise/Edu منح الأعضاء صلاحية الإنشاء عبر RBAC. يدعم Pro القراءة والجلب فقط، ولا تدعم Free وGo إضافات MCP المخصصة. يعلن OAuth في ممكن عن offline_access ورموز التحديث للحفاظ على الاتصال. الإعداد عبر الويب فقط، وهذا ليس إدراجاً رسمياً في الدليل العام."}</p><a className="mt-3 inline-flex text-xs text-emerald-200 underline underline-offset-4" href="https://help.openai.com/en/articles/12584461-connecting-custom-mcp-servers-in-chatgpt" target="_blank" rel="noopener noreferrer">{en ? "OpenAI's official custom MCP setup guide" : "دليل OpenAI الرسمي لربط خوادم MCP"}</a></article>
        <article className="rounded-2xl border border-white/10 p-5"><h2 className="text-xl font-semibold">Claude</h2><ol className="mt-3 list-decimal space-y-2 ps-5 text-sm leading-7 text-white/65"><li>{en ? "Open Claude Settings → Connectors, then add a custom connector if supported by your plan." : "افتح Claude ثم Settings → Connectors، وأضف موصلاً مخصصاً إذا كانت خطتك تدعم ذلك."}</li><li>{en ? "Name it Momken Phone and enter https://phone.momken.com/mcp as the remote MCP server URL." : "سمّه Momken Phone وأدخل https://phone.momken.com/mcp كرابط خادم MCP البعيد."}</li><li>{en ? "Complete the OAuth authorization flow in the browser and enable the connector for your conversation." : "أكمل تفويض OAuth في المتصفح ثم فعّل الموصل للمحادثة."}</li></ol></article>
        <article className="rounded-2xl border border-white/10 p-5"><h2 className="text-xl font-semibold">Claude Code</h2><p className="mt-3 text-sm text-white/65">{en ? "Add the remote HTTP server from your terminal:" : "أضف خادم HTTP البعيد من الطرفية:"}</p><pre dir="ltr" className="mt-3 overflow-x-auto rounded-xl bg-black/40 p-4 text-sm text-emerald-200">claude mcp add --transport http momken-phone https://phone.momken.com/mcp</pre><p className="mt-3 text-xs text-white/45">{en ? "Then run /mcp and complete browser-based OAuth if prompted." : "بعدها نفّذ /mcp وأكمل تفويض OAuth عبر المتصفح عند الطلب."}</p></article>
        <article className="rounded-2xl border border-white/10 p-5"><h2 className="text-xl font-semibold">Cursor and other MCP clients</h2><p className="mt-3 text-sm leading-7 text-white/65">{en ? "Add a remote HTTP MCP server using the client's own UI or configuration format. Use the URL above and OAuth 2.1 where supported. Do not configure a local stdio command for this hosted endpoint." : "أضف خادم MCP بعيداً من واجهة العميل أو ملف إعداداته. استخدم الرابط أعلاه ومصادقة OAuth 2.1 إن كانت مدعومة. لا تستخدم إعداد stdio محلياً لهذا الخادم المستضاف."}</p></article>
      </div>
      <section className="mt-8 rounded-2xl border border-white/10 p-5"><h2 className="text-xl font-semibold">{en ? "Before connecting" : "قبل الاتصال"}</h2><ul className="mt-3 list-disc space-y-2 ps-5 text-sm leading-7 text-white/60"><li>{en ? "Install and pair the Android app, then keep the device online." : "ثبّت تطبيق Android واربط الهاتف، ثم أبقه متصلاً."}</li><li>{en ? "Review requested OAuth scopes and grant only what your task requires." : "راجع نطاقات OAuth وامنح ما تتطلبه مهمتك فقط."}</li><li>{en ? "Screen sharing requires explicit Android approval. You can stop it from the phone." : "مشاركة الشاشة تتطلب موافقة Android صريحة ويمكنك إيقافها من الهاتف."}</li><li>{en ? "The official ChatGPT app directory / public listing is not published yet; use this manual setup in the meantime." : "لم يُنشر الإدراج الرسمي في دليل تطبيقات ChatGPT بعد؛ استخدم الإعداد اليدوي مؤقتاً."}</li></ul></section>
      {validRepo && <a className="mt-8 inline-flex items-center gap-2 rounded-xl border border-white/15 px-4 py-3 text-sm" href={validRepo} rel="noopener noreferrer" target="_blank">GitHub repository <span aria-hidden="true">↗</span></a>}
      <footer className="mt-12 border-t border-white/10 pt-6 text-sm text-white/45"><Link href="/">Momken Phone</Link> · <Link href="/support">{en ? "Support" : "الدعم"}</Link></footer>
    </div>
  </main>;
}
