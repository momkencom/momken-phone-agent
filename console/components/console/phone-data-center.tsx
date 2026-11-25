"use client";

import { useEffect, useState } from "react";
import { ContactRound, Image as ImageIcon, MessageSquare, Phone, Search, RefreshCw, Play, Music2, Film, Clock3, ShieldAlert, Bell } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { ToolAction } from "./tool-action";
import { useConsole } from "./locale-provider";
import { parsePhoneData } from "@/lib/phone-data";

type Tab = "contacts" | "sms" | "calls" | "media" | "notifications";
type Contact = { contactId: number; displayName: string; phoneNumber: string; phoneType?: number };
type Message = { id: number; address: string; body: string; date: number; type: number };
type Call = { id: number; number: string; name: string; type: number; date: number; durationSeconds: number };
type Media = { id: number; name: string; mimeType: string; size: number; dateAdded: number };
type PhoneNotification = { package: string; title: string; text: string; postedAt: number };
type DataResult = { contacts?: Contact[]; messages?: Message[]; calls?: Call[]; items?: Media[]; count?: number };
type Content = { content?: Array<{ type?: string; text?: string }> };

export function PhoneDataCenter() {
  const { locale, status, addActivity } = useConsole();
  const ar = locale === "ar";
  const [tab, setTab] = useState<Tab>("contacts");
  const [query, setQuery] = useState("");
  const [mediaType, setMediaType] = useState<"photos" | "videos" | "music">("photos");
  const [data, setData] = useState<DataResult>({});
  const [selected, setSelected] = useState<Contact | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const [newName, setNewName] = useState("");
  const [newPhone, setNewPhone] = useState("");
  const [smsRecipient, setSmsRecipient] = useState("");
  const [smsBody, setSmsBody] = useState("");
  const [contactDetails, setContactDetails] = useState<string>("");
  const [watchNotifications, setWatchNotifications] = useState(false);
  const [notifications, setNotifications] = useState<PhoneNotification[]>([]);
  const [playlistName, setPlaylistName] = useState("");
  const [playlistTrackIds, setPlaylistTrackIds] = useState("");
  const connected = status?.device.state === "connected";

  async function callTool(name: string, args: Record<string, unknown>) {
    const response = await fetch("/api/console/tools", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ name, arguments: args }) });
    const payload = await response.json() as { result?: Content; error?: string };
    if (!response.ok || payload.error) throw new Error(payload.error || "تعذر تنفيذ العملية");
    addActivity({ tool: name, state: "success" });
    return payload.result;
  }

  async function load(nextTab = tab, term = query, kind = mediaType) {
    setBusy(true); setError(""); setNotice("");
    try {
      const result = nextTab === "contacts"
        ? await callTool("search_contacts", { query: term.trim() || "*", limit: 100 })
        : nextTab === "sms"
          ? await callTool("search_sms", { query: term.trim() || "*", limit: 100 })
          : nextTab === "calls"
            ? await callTool("list_call_logs", { query: term.trim() || "*", limit: 100 })
            : await callTool("list_media", { mediaType: kind, query: term.trim(), limit: 100 });
      setData(parsePhoneData<DataResult>(result));
      setSelected(null); setContactDetails("");
    } catch (cause) {
      const message = cause instanceof Error ? cause.message : "تعذر الاتصال بالهاتف";
      setError(message); addActivity({ tool: `phone_data_${nextTab}`, state: "error" });
    } finally { setBusy(false); }
  }

  async function action(name: string, args: Record<string, unknown>, message: string) {
    setBusy(true); setError(""); setNotice("");
    try { const result = await callTool(name, args); setNotice(message); if (name === "get_contact") { const parsed = parsePhoneData<{ displayName: string; phoneNumbers: string[]; emails: string[] }>(result); setContactDetails(`${parsed.displayName}\n${parsed.phoneNumbers.join("\n")}\n${parsed.emails.join("\n")}`); } if (name === "delete_contact" || name === "edit_contact") await load("contacts", query); }
    catch (cause) { setError(cause instanceof Error ? cause.message : "تعذر تنفيذ العملية"); }
    finally { setBusy(false); }
  }

  useEffect(() => {
    if (tab !== "notifications" || !watchNotifications || !connected) return;
    let active = true;
    let since = Date.now();
    const wait = (ms: number) => new Promise((resolve) => window.setTimeout(resolve, ms));
    const poll = async () => {
      while (active) {
        try {
          const response = await fetch("/api/console/tools", {
            method: "POST", headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ name: "wait_for_notification", arguments: { since, timeoutMs: 20000 } }),
          });
          if (response.status === 502) { await wait(350); continue; }
          if (!response.ok) throw new Error("Notification mirror request failed");
          const payload = await response.json() as { result?: Content; error?: string };
          if (payload.error) throw new Error(payload.error);
          const item = parsePhoneData<PhoneNotification>(payload.result);
          if (item.postedAt > since) {
            since = item.postedAt;
            setNotifications((current) => [item, ...current].slice(0, 100));
          }
        } catch (cause) {
          if (active) setError(cause instanceof Error ? cause.message : "Notification mirror disconnected");
          await wait(1500);
        }
      }
    };
    void poll();
    return () => { active = false; };
  }, [tab, watchNotifications, connected]);

  const tabs: Array<{ id: Tab; label: string; icon: typeof ContactRound }> = [
    { id: "contacts", label: ar ? "جهات الاتصال" : "Contacts", icon: ContactRound },
    { id: "sms", label: ar ? "الرسائل" : "SMS", icon: MessageSquare },
    { id: "calls", label: ar ? "المكالمات" : "Call logs", icon: Phone },
    { id: "media", label: ar ? "الوسائط" : "Media", icon: ImageIcon },
    { id: "notifications", label: ar ? "الإشعارات" : "Notifications", icon: Bell },
  ];

  return <div className="space-y-5">
    <div className="flex flex-col justify-between gap-3 sm:flex-row sm:items-end"><div><h1 className="text-2xl font-bold tracking-tight">{ar ? "بيانات الهاتف" : "Phone data"}</h1><p className="mt-2 text-sm text-muted-foreground">{ar ? "مساحة كاملة لجهات الاتصال والرسائل وسجل المكالمات والوسائط على الهاتف المرتبط." : "A full-size workspace for contacts, messages, call history and media on your paired phone."}</p></div><Badge variant={connected ? "secondary" : "outline"}>{connected ? (ar ? "الهاتف متصل" : "Phone connected") : (ar ? "الهاتف غير متصل" : "Phone offline")}</Badge></div>
    <Card className="border-border/80 shadow-sm"><CardContent className="p-3 sm:p-4"><div className="grid grid-cols-2 gap-2 sm:grid-cols-5">{tabs.map(({ id, label, icon: Icon }) => <button key={id} type="button" onClick={() => { setTab(id); if (id !== "notifications") setWatchNotifications(false); setData({}); setSelected(null); setContactDetails(""); setError(""); setNotice(""); }} className={`flex min-h-12 items-center justify-center gap-2 rounded-xl px-3 text-sm font-medium transition ${tab === id ? "bg-primary text-primary-foreground" : "bg-muted/50 text-muted-foreground hover:bg-muted hover:text-foreground"}`}><Icon className="size-4" />{label}</button>)}</div></CardContent></Card>
    <Card className="min-h-[560px] border-border/80 shadow-sm"><CardHeader className="gap-4 border-b border-border/70">{tab !== "notifications" && <div className="flex flex-col justify-between gap-3 sm:flex-row sm:items-center"><div><CardTitle>{tabs.find((item) => item.id === tab)?.label}</CardTitle><CardDescription className="mt-1">{ar ? "تُقرأ البيانات مباشرة من الهاتف ولا تُخزّن في الخادم." : "Data is read directly from the phone and is not stored on the server."}</CardDescription></div><div className="flex gap-2"><div className="relative min-w-0 flex-1 sm:w-72"><Search className="pointer-events-none absolute start-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"/><Input value={query} onChange={(event) => setQuery(event.target.value)} onKeyDown={(event) => { if (event.key === "Enter") void load(); }} placeholder={tab === "media" ? (ar ? "ابحث باسم الملف" : "Search media name") : (ar ? "ابحث بالاسم أو الرقم أو النص" : "Search name, number or text")} className="ps-9" /></div><Button variant="outline" onClick={() => void load()} disabled={!connected || busy}><RefreshCw className={`me-1 size-4 ${busy ? "animate-spin" : ""}`}/>{ar ? "تحديث" : "Refresh"}</Button></div></div>}
      {tab === "notifications" && <div><CardTitle>{ar ? "الإشعارات" : "Notifications"}</CardTitle><CardDescription className="mt-1">{ar ? "عرض الإشعارات الجديدة مباشرة من الهاتف المرتبط." : "View new notifications from your paired phone."}</CardDescription></div>}
      {tab === "media" && <div className="flex flex-wrap gap-2">{(["photos", "videos", "music"] as const).map((kind) => <Button key={kind} size="sm" variant={mediaType === kind ? "default" : "outline"} onClick={() => { setMediaType(kind); void load("media", query, kind); }}><span className="me-1">{kind === "photos" ? <ImageIcon className="size-4"/> : kind === "videos" ? <Film className="size-4"/> : <Music2 className="size-4"/>}</span>{kind === "photos" ? (ar ? "الصور" : "Photos") : kind === "videos" ? (ar ? "الفيديو" : "Videos") : (ar ? "الموسيقى" : "Music")}</Button>)}</div>}
    </CardHeader><CardContent className="p-4 sm:p-6">
      {!connected && <div className="mb-4 flex items-start gap-2 rounded-xl border border-amber-500/20 bg-amber-500/5 p-3 text-sm text-amber-800 dark:text-amber-300"><ShieldAlert className="mt-0.5 size-4 shrink-0"/>{ar ? "شغّل تطبيق Momken Phone Agent على الهاتف لقراءة البيانات." : "Start Momken Phone Agent on your phone to read data."}</div>}
      {error && <div role="alert" className="mb-4 rounded-xl border border-destructive/20 bg-destructive/5 p-3 text-sm text-destructive">{error}</div>}
      {notice && <div role="status" className="mb-4 rounded-xl border border-emerald-500/20 bg-emerald-500/5 p-3 text-sm text-emerald-700 dark:text-emerald-300">{notice}</div>}
      {tab === "contacts" && <div className="space-y-4"><div className="flex flex-wrap items-center justify-between gap-3"><p className="text-sm text-muted-foreground">{ar ? `${data.count ?? data.contacts?.length ?? 0} جهة اتصال` : `${data.count ?? data.contacts?.length ?? 0} contacts`}</p><div className="flex flex-wrap gap-2"><Input aria-label={ar ? "اسم جهة الاتصال الجديدة" : "New contact name"} value={newName} onChange={(e) => setNewName(e.target.value)} placeholder={ar ? "الاسم" : "Name"} className="w-36"/><Input aria-label={ar ? "رقم الهاتف الجديد" : "New contact phone"} value={newPhone} onChange={(e) => setNewPhone(e.target.value)} placeholder={ar ? "رقم الهاتف" : "Phone"} className="w-36"/><ToolAction title={ar ? "إضافة جهة اتصال" : "Add contact"} requiresConfirmation onExecute={() => void action("save_contact", { displayName: newName, phoneNumber: newPhone }, ar ? "تم فتح محرر جهات الاتصال على الهاتف لإكمال الحفظ." : "The phone contact editor opened to complete saving.")} disabled={!connected || busy || !newName.trim()} label={ar ? "إضافة" : "Add"}/></div></div>
        <div className="overflow-hidden rounded-xl border border-border"><div className="grid grid-cols-[minmax(0,1fr)_minmax(120px,0.8fr)_auto] gap-3 bg-muted/50 px-4 py-3 text-xs font-semibold text-muted-foreground"><span>{ar ? "الاسم" : "Name"}</span><span>{ar ? "رقم الهاتف" : "Phone"}</span><span>{ar ? "التفاصيل" : "Details"}</span></div>{(data.contacts ?? []).map((contact) => <div key={`${contact.contactId}-${contact.phoneNumber}`} className="grid grid-cols-[minmax(0,1fr)_minmax(120px,0.8fr)_auto] items-center gap-3 border-t border-border px-4 py-3"><div className="flex min-w-0 items-center gap-3"><span className="flex size-9 shrink-0 items-center justify-center rounded-full bg-primary/10 text-sm font-semibold text-primary">{contact.displayName.trim().charAt(0) || "?"}</span><span className="truncate text-sm font-medium">{contact.displayName}</span></div><span className="truncate text-sm text-muted-foreground" dir="ltr">{contact.phoneNumber}</span><Button size="sm" variant="outline" onClick={() => setSelected(contact)}>{ar ? "عرض" : "View"}</Button></div>)}{!data.contacts?.length && <div className="p-10 text-center text-sm text-muted-foreground">{ar ? "لا توجد نتائج. ابحث أو حدّث القائمة." : "No results. Search or refresh the list."}</div>}</div>
        {selected && <div className="rounded-xl border border-primary/20 bg-primary/5 p-4"><div className="flex flex-wrap items-center justify-between gap-3"><div><p className="font-semibold">{selected.displayName}</p><p className="mt-1 text-sm text-muted-foreground" dir="ltr">{selected.phoneNumber}</p><p className="mt-1 text-xs text-muted-foreground">ID: {selected.contactId}</p></div><div className="flex flex-wrap gap-2"><Button size="sm" variant="outline" onClick={() => void action("get_contact", { contactId: selected.contactId }, ar ? "تم تحميل التفاصيل." : "Contact details loaded.")}>{ar ? "تفاصيل كاملة" : "Full details"}</Button><ToolAction title={ar ? "تعديل جهة الاتصال" : "Edit contact"} requiresConfirmation onExecute={() => void action("edit_contact", { contactId: selected.contactId }, ar ? "تم فتح محرر Android." : "Android contact editor opened.")} label={ar ? "تعديل" : "Edit"}/><ToolAction title={ar ? "حذف جهة الاتصال" : "Delete contact"} requiresConfirmation onExecute={() => void action("delete_contact", { contactId: selected.contactId }, ar ? "تم فتح تأكيد الحذف في Android." : "Android deletion confirmation opened.")} label={ar ? "حذف" : "Delete"}/></div></div>{contactDetails && <pre className="mt-3 whitespace-pre-wrap text-xs leading-6 text-muted-foreground">{contactDetails}</pre>}</div>}
      </div>}
      {tab === "sms" && <div className="space-y-4"><div className="rounded-xl border border-border bg-muted/20 p-4"><p className="mb-3 text-sm font-semibold">{ar ? "كتابة رسالة جديدة" : "Compose a new message"}</p><div className="grid gap-3 sm:grid-cols-[minmax(150px,0.4fr)_minmax(0,1fr)_auto]"><Input value={smsRecipient} onChange={(e) => setSmsRecipient(e.target.value)} placeholder={ar ? "رقم المستلم" : "Recipient number"}/><Textarea value={smsBody} onChange={(e) => setSmsBody(e.target.value)} rows={2} placeholder={ar ? "نص الرسالة" : "Message body"}/><div className="flex items-end"><ToolAction title={ar ? "فتح رسالة SMS" : "Open SMS composer"} requiresConfirmation onExecute={() => void action("send_sms", { phoneNumber: smsRecipient, message: smsBody }, ar ? "تم فتح تطبيق الرسائل بمسودة. راجعها واضغط إرسال من الهاتف." : "SMS composer opened with a draft. Review and send it on the phone.")} disabled={!connected || busy || smsRecipient.trim().length < 3 || !smsBody.trim()} label={ar ? "متابعة" : "Continue"}/></div></div><p className="mt-2 text-xs text-muted-foreground">{ar ? "لن تُرسل الرسالة تلقائياً؛ ستفتح مسودة في تطبيق الرسائل لمراجعتها وإرسالها." : "The message is not sent automatically; a draft opens in the SMS app for review and sending."}</p></div><p className="text-sm text-muted-foreground">{ar ? `${data.count ?? data.messages?.length ?? 0} رسالة` : `${data.count ?? data.messages?.length ?? 0} messages`}</p>{(data.messages ?? []).map((message) => <div key={message.id} className="rounded-xl border border-border p-4"><div className="flex flex-wrap justify-between gap-2"><span className="text-sm font-semibold" dir="ltr">{message.address}</span><span className="text-xs text-muted-foreground">{new Date(message.date).toLocaleString(ar ? "ar-YE" : "en-US")}</span></div><p className="mt-2 whitespace-pre-wrap text-sm leading-6">{message.body}</p><Badge variant="outline" className="mt-3">{message.type === 1 ? (ar ? "واردة" : "Received") : (ar ? "صادرة" : "Sent")}</Badge></div>)}{!data.messages?.length && <Empty ar={ar} text="لا توجد رسائل مطابقة" en="No matching messages"/>}</div>}
      {tab === "calls" && <div className="overflow-hidden rounded-xl border border-border"><div className="grid grid-cols-[minmax(0,1fr)_auto_auto] gap-3 bg-muted/50 px-4 py-3 text-xs font-semibold text-muted-foreground"><span>{ar ? "جهة الاتصال / الرقم" : "Contact / number"}</span><span>{ar ? "المدة" : "Duration"}</span><span>{ar ? "التاريخ" : "Date"}</span></div>{(data.calls ?? []).map((call) => <div key={call.id} className="grid grid-cols-[minmax(0,1fr)_auto_auto] items-center gap-3 border-t border-border px-4 py-3"><div className="flex min-w-0 items-center gap-3"><span className="flex size-9 items-center justify-center rounded-full bg-muted"><Phone className="size-4"/></span><div className="min-w-0"><p className="truncate text-sm font-medium">{call.name || call.number}</p><p className="text-xs text-muted-foreground" dir="ltr">{call.number}</p></div></div><span className="text-xs text-muted-foreground">{Math.floor(call.durationSeconds / 60)}:{String(call.durationSeconds % 60).padStart(2, "0")}</span><span className="text-xs text-muted-foreground">{new Date(call.date).toLocaleDateString(ar ? "ar-YE" : "en-US")}</span></div>)}{!data.calls?.length && <div className="p-10 text-center text-sm text-muted-foreground">{ar ? "لا توجد مكالمات مطابقة" : "No matching calls"}</div>}</div>}
      {tab === "notifications" && <div className="space-y-4"><div className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-border bg-muted/20 p-4"><div><p className="text-sm font-semibold">{ar ? "نسخ الإشعارات من الهاتف" : "Mirror phone notifications"}</p><p className="mt-1 text-xs text-muted-foreground">{ar ? "اتصال انتظار طويل؛ يتطلب تفعيل صلاحية الوصول إلى الإشعارات على الهاتف." : "Long-poll notification stream; notification access must be enabled on the phone."}</p></div><Button disabled={!connected} variant={watchNotifications ? "destructive" : "default"} onClick={() => { setError(""); setWatchNotifications((current) => !current); }}>{watchNotifications ? (ar ? "إيقاف النسخ" : "Stop mirroring") : (ar ? "بدء النسخ" : "Start mirroring")}</Button></div><div className="space-y-3">{notifications.map((item, index) => <div key={`${item.package}-${item.postedAt}-${index}`} className="rounded-xl border border-border p-4"><div className="flex flex-wrap items-center justify-between gap-2"><p className="text-sm font-semibold">{item.title || item.package}</p><span className="text-xs text-muted-foreground">{new Date(item.postedAt).toLocaleString(ar ? "ar-YE" : "en-US")}</span></div><p className="mt-2 whitespace-pre-wrap text-sm leading-6">{item.text}</p><p className="mt-2 text-[11px] text-muted-foreground">{item.package}</p></div>)}{notifications.length === 0 && <Empty ar={ar} text={watchNotifications ? "بانتظار إشعار جديد من الهاتف…" : "ابدأ النسخ لعرض الإشعارات هنا"} en={watchNotifications ? "Waiting for a new phone notification…" : "Start mirroring to see notifications here"}/>}</div></div>}
      {tab === "media" && <div className="space-y-4">{mediaType === "music" && <div className="grid gap-2 rounded-xl border border-border bg-muted/20 p-4 sm:grid-cols-[minmax(140px,0.5fr)_minmax(0,1fr)_auto]"><Input value={playlistName} onChange={(e) => setPlaylistName(e.target.value)} placeholder={ar ? "اسم قائمة التشغيل" : "Playlist name"}/><Input value={playlistTrackIds} onChange={(e) => setPlaylistTrackIds(e.target.value)} placeholder={ar ? "معرفات المقاطع: [12,15]" : "Track IDs: [12,15]"}/><ToolAction title={ar ? "إنشاء قائمة موسيقى" : "Create music playlist"} requiresConfirmation onExecute={() => void action("create_music_playlist", { name: playlistName, trackIds: playlistTrackIds }, ar ? "تم إنشاء القائمة أو إرسالها إلى مشغل الموسيقى." : "Playlist created or handed to the music player.")} disabled={!connected || busy || !playlistName.trim() || !playlistTrackIds.trim()} label={ar ? "إنشاء القائمة" : "Create playlist"}/></div>}<p className="text-sm text-muted-foreground">{ar ? `${data.count ?? data.items?.length ?? 0} عنصر` : `${data.count ?? data.items?.length ?? 0} items`}</p><div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-3">{(data.items ?? []).map((item) => <div key={item.id} className="flex min-w-0 items-center gap-3 rounded-xl border border-border p-3"><span className="flex size-11 shrink-0 items-center justify-center rounded-xl bg-muted">{mediaType === "photos" ? <ImageIcon className="size-5"/> : mediaType === "videos" ? <Film className="size-5"/> : <Music2 className="size-5"/>}</span><div className="min-w-0 flex-1"><p className="truncate text-sm font-medium">{item.name}</p><p className="mt-1 text-xs text-muted-foreground">{(item.size / 1_048_576).toFixed(1)} MB · {new Date(item.dateAdded * 1000).toLocaleDateString(ar ? "ar-YE" : "en-US")}</p></div><Button size="icon" variant="outline" aria-label={ar ? "فتح على الهاتف" : "Open on phone"} onClick={() => void action(mediaType === "music" ? "play_music" : "open_media", mediaType === "music" ? { id: item.id } : { mediaType, id: item.id }, ar ? "تم إرسال طلب الفتح إلى الهاتف." : "Open request sent to phone.")}><Play className="size-4"/></Button></div>)}{!data.items?.length && <div className="col-span-full rounded-xl border border-dashed p-10 text-center text-sm text-muted-foreground">{ar ? "لا توجد وسائط مطابقة. تأكد من منح صلاحية الصور أو الفيديو أو الموسيقى." : "No matching media. Check photo, video or music permissions."}</div>}</div><p className="text-xs text-muted-foreground">{ar ? "تُفتح الوسائط في التطبيق المناسب على الهاتف. البث المباشر داخل المتصفح قيد التطوير." : "Media opens in the appropriate app on the phone. In-browser streaming is still in development."}</p></div>}
      {busy && <p className="mt-4 flex items-center gap-2 text-xs text-muted-foreground"><RefreshCw className="size-3 animate-spin"/>{ar ? "جارٍ الاتصال بالهاتف..." : "Connecting to phone..."}</p>}
      {tab !== "notifications" && !data.count && !data.contacts && !data.messages && !data.calls && !data.items && !busy && !error && <div className="mt-8 rounded-xl border border-dashed p-8 text-center"><Clock3 className="mx-auto mb-2 size-5 text-muted-foreground"/><p className="text-sm font-medium">{ar ? "اختر تحديث لعرض البيانات" : "Select refresh to load phone data"}</p><p className="mt-1 text-xs text-muted-foreground">{ar ? "قد تحتاج إلى تفعيل صلاحية البيانات من مركز الصلاحيات في تطبيق الهاتف." : "You may need to enable data permissions in the phone app's permission center."}</p></div>}
    </CardContent></Card>
  </div>;
}

function Empty({ ar, text, en }: { ar: boolean; text: string; en: string }) { return <div className="rounded-xl border border-dashed p-10 text-center text-sm text-muted-foreground">{ar ? text : en}</div>; }
