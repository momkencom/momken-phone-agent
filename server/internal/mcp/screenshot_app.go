package mcp

const screenshotAppResourceURI = "ui://momken-phone-agent/android-screen-viewer"

const screenshotAppHTML = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Momken Android Screenshot</title>
<style>
:root{color-scheme:light dark;font-family:ui-sans-serif,system-ui,-apple-system,BlinkMacSystemFont,"Segoe UI",sans-serif}
body{margin:0;padding:14px;background:var(--color-background-primary,#fff);color:var(--color-text-primary,#171717)}
main{display:grid;gap:12px}.heading{display:flex;align-items:center;gap:8px;font-weight:650;font-size:14px}
.dot{width:8px;height:8px;border-radius:50%;background:#16a36a;box-shadow:0 0 0 3px #16a36a22}
#frames{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,220px),1fr));gap:10px}
.frame{min-width:0;border:1px solid var(--color-border,#ddd);border-radius:12px;overflow:hidden;background:var(--color-background-secondary,#f6f6f6)}
.frame img{display:block;width:100%;height:auto;max-height:520px;object-fit:contain}
.caption{padding:7px 10px;font-size:11px;color:var(--color-text-secondary,#666)}
button{border:0;border-radius:10px;background:var(--color-accent,#2563eb);color:white;padding:11px 14px;font-weight:600;font-size:13px;cursor:pointer}
button:disabled{opacity:.55;cursor:default}
#status{font-size:12px;color:var(--color-text-secondary,#666);line-height:1.45}
</style>
</head>
<body>
<main>
  <div class="heading"><span class="dot"></span><span id="heading">Android screen captured</span></div>
  <div id="frames"></div>
  <button id="attach" type="button" disabled>Send screenshot to this chat</button>
  <div id="status">Loading screenshot evidence…</div>
</main>
<script>(function(){
  const host = window.openai;
  const frames = document.getElementById("frames");
  const button = document.getElementById("attach");
  const status = document.getElementById("status");
  const heading = document.getElementById("heading");
  let images = [];
  let isArabic = String(host?.locale || navigator.language || "").toLowerCase().startsWith("ar");
  let nextRpcId = 1;

  function hostRequest(method, params) {
    return new Promise((resolve, reject) => {
      const id = nextRpcId++;
      let settled = false;
      const timer = setTimeout(() => {
        if (settled) return;
        settled = true;
        window.removeEventListener("message", listener);
        reject(new Error("MCP App host request timed out"));
      }, 8000);
      const listener = event => {
        if (event.source !== window.parent || event.data?.id !== id) return;
        if (settled) return;
        settled = true;
        clearTimeout(timer);
        window.removeEventListener("message", listener);
        if (event.data?.error) reject(new Error(event.data.error.message || "Host request failed"));
        else if (event.data?.result?.isError) reject(new Error("Host rejected the message"));
        else resolve(event.data?.result || {});
      };
      window.addEventListener("message", listener);
      window.parent.postMessage({jsonrpc:"2.0",id,method,params}, "*");
    });
  }
  function hostNotification(method, params) {
    window.parent.postMessage({jsonrpc:"2.0",method,params}, "*");
  }
  function findImages(value, depth) {
    if (!value || depth > 8) return [];
    if (Array.isArray(value)) return value.flatMap(v => findImages(v, depth + 1));
    if (typeof value !== "object") return [];
    const direct = value["momken/screenshotImages"];
    if (Array.isArray(direct)) return direct.filter(x => typeof x === "string" && x.length > 0);
    if (value.type === "image" && typeof value.data === "string") return [value.data];
    for (const child of Object.values(value)) {
      const found = findImages(child, depth + 1);
      if (found.length) return found;
    }
    return [];
  }
  function renderImages(source) {
    const found = findImages(source, 0);
    if (!found.length) return;
    images = found;
    frames.replaceChildren();
    images.forEach((data, index) => {
      const card = document.createElement("div");
      card.className = "frame";
      const image = document.createElement("img");
      image.alt = "Android screenshot " + (index + 1);
      image.src = "data:image/jpeg;base64," + data;
      const caption = document.createElement("div");
      caption.className = "caption";
      caption.textContent = (isArabic ? "لقطة الشاشة " : "Screenshot ") + (index + 1);
      card.append(image, caption);
      frames.append(card);
    });
    button.disabled = false;
    status.textContent = isArabic
      ? "يمكنك إرسال " + images.length + " صورة شاشة إلى المحادثة ليحللها الوكيل."
      : "Send " + images.length + " screenshot(s) into this conversation for the agent to inspect.";
    host?.notifyIntrinsicHeight?.(document.documentElement.scrollHeight);
  }

  if (isArabic) {
    heading.textContent = "تم التقاط شاشة جهاز Android";
    button.textContent = "إرسال صورة الشاشة إلى المحادثة";
  }
  button.disabled = true;
  window.addEventListener("message", event => {
    if (event.source !== window.parent) return;
    if (event.data?.method === "ui/notifications/tool-result") renderImages(event.data.params);
    if (event.data?.method === "ui/notifications/host-context-changed") {
      const locale = event.data.params?.locale;
      if (locale) isArabic = String(locale).toLowerCase().startsWith("ar");
    }
  });

  hostRequest("ui/initialize", {
    appCapabilities: {availableDisplayModes:["inline","fullscreen"]},
    clientInfo: {name:"momken-android-screenshot-viewer",version:"0.4.2"},
    protocolVersion:"2026-01-26"
  }).then(() => {
    hostNotification("ui/notifications/initialized", {});
    renderImages(host?.toolResponseMetadata);
  }).catch(() => renderImages(host?.toolResponseMetadata));

  button.addEventListener("click", async () => {
    if (!images.length) return;
    button.disabled = true;
    status.textContent = isArabic ? "جارٍ إرسال صور الشاشة إلى المحادثة…" : "Sending screenshots to the conversation…";
    const prompt = isArabic
      ? "حلّل صور شاشة جهاز Android المرفقة في سياق مهمة التطوير الحالية، وحدد حالة الواجهة وأي أخطاء ظاهرة."
      : "Analyze the attached Android device screenshot(s) in the context of the current development task. Identify the visible UI state and any errors.";
    const content = [{type:"text",text:prompt}, ...images.map(data => ({type:"image",data,mimeType:"image/jpeg"}))];
    try {
      await hostRequest("ui/message", {role:"user",content});
      status.textContent = isArabic ? "تم إرسال الصور إلى المحادثة." : "Screenshots sent to the conversation.";
    } catch (standardError) {
      try {
        if (!host?.uploadFile || !host?.setWidgetState || !host?.sendFollowUpMessage) throw standardError;
        const fileIds = [];
        for (let index = 0; index < images.length; index++) {
          const binary = atob(images[index]);
          const bytes = new Uint8Array(binary.length);
          for (let i = 0; i < binary.length; i++) bytes[i] = binary.charCodeAt(i);
          const file = new File([bytes], "momken-android-screen-" + (index + 1) + "-" + Date.now() + ".jpg", {type:"image/jpeg"});
          const uploaded = await host.uploadFile(file);
          if (!uploaded?.fileId) throw new Error("ChatGPT did not return a file ID");
          fileIds.push(uploaded.fileId);
        }
        const existing = host.widgetState || {};
        host.setWidgetState({
          modelContent: images.length + " screenshot(s) captured from the user's Momken Android development lab are attached.",
          privateContent: {source:"Momken Phone Agent",capturedAt:new Date().toISOString()},
          imageIds: [...(Array.isArray(existing.imageIds) ? existing.imageIds : []), ...fileIds]
        });
        await host.sendFollowUpMessage({prompt});
        status.textContent = isArabic ? "تم إرفاق الصور وإرسالها إلى المحادثة." : "Screenshots attached and sent to the conversation.";
      } catch (error) {
        status.textContent = (isArabic ? "تعذر إرسال الصور: " : "Could not send screenshots: ") + String(error?.message || error);
        button.disabled = false;
      }
    }
  });
})();</script>
</body>
</html>`
