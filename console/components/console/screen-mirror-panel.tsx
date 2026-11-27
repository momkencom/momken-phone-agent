"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { Monitor, Play, Square, Wifi, WifiOff } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { useConsole } from "@/components/console/locale-provider";
import { LatestFrameBuffer } from "@/lib/latest-frame-buffer";

type SessionPayload = { sessionId: string; viewerTicket: string; expiresAt: string };
type Signal = { type: string; message?: string };
type StreamState = "idle" | "creating" | "waiting" | "live" | "error";

export function ScreenMirrorPanel() {
  const { locale } = useConsole();
  const ar = locale === "ar";
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const pendingFramesRef = useRef(new LatestFrameBuffer<Blob>());
  const decodingRef = useRef(false);
  const frameGenerationRef = useRef(0);
  const socketRef = useRef<WebSocket | null>(null);
  const sessionRef = useRef<string | null>(null);
  const viewerTimeoutRef = useRef<number | null>(null);
  const [state, setState] = useState<StreamState>("idle");
  const [error, setError] = useState("");

  const clearFrame = useCallback(() => {
    frameGenerationRef.current += 1;
    const canvas = canvasRef.current;
    if (canvas) canvas.getContext("2d")?.clearRect(0, 0, canvas.width, canvas.height);
    pendingFramesRef.current.take();
  }, []);

  const renderLatestFrame = useCallback(async () => {
    if (decodingRef.current) return;
    decodingRef.current = true;
    const generation = frameGenerationRef.current;
    try {
      while (pendingFramesRef.current.hasPending) {
        const frame = pendingFramesRef.current.take();
        if (!frame) continue;
        const bitmap = await createImageBitmap(frame);
        if (generation !== frameGenerationRef.current) {
          bitmap.close();
          continue;
        }
        // If decoding took longer than the frame interval, discard this stale
        // bitmap and render only the newest frame waiting in the one-slot buffer.
        if (pendingFramesRef.current.hasPending) {
          bitmap.close();
          continue;
        }
        const canvas = canvasRef.current;
        const context = canvas?.getContext("2d", { alpha: false });
        if (canvas && context) {
          if (canvas.width !== bitmap.width || canvas.height !== bitmap.height) {
            canvas.width = bitmap.width;
            canvas.height = bitmap.height;
          }
          context.drawImage(bitmap, 0, 0);
          setState("live");
        }
        bitmap.close();
      }
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Could not decode screen frame");
      setState("error");
    } finally {
      // The loop drains any frames queued while decoding. Once this flag is
      // cleared, a later socket message can start the next render pass.
      decodingRef.current = false;
    }
  }, []);

  const stop = useCallback(async () => {
    if (viewerTimeoutRef.current !== null) window.clearTimeout(viewerTimeoutRef.current);
    viewerTimeoutRef.current = null;
    socketRef.current?.close(1000, "viewer stopped");
    socketRef.current = null;
    clearFrame();
    const sessionId = sessionRef.current;
    sessionRef.current = null;
    if (sessionId) {
      await fetch(`/api/console/screenstream?sessionId=${encodeURIComponent(sessionId)}`, { method: "DELETE" }).catch(() => undefined);
    }
    setState("idle");
  }, [clearFrame]);

  const start = useCallback(async () => {
    if (state === "creating" || state === "waiting" || state === "live") return;
    setState("creating");
    setError("");
    clearFrame();
    try {
      const response = await fetch("/api/console/screenstream", { method: "POST", cache: "no-store" });
      const payload = await response.json() as SessionPayload & { error?: string };
      if (!response.ok || !payload.sessionId || !payload.viewerTicket) throw new Error(payload.error || "Could not start screen session");
      sessionRef.current = payload.sessionId;

      const scheme = window.location.protocol === "https:" ? "wss:" : "ws:";
      const socketUrl = new URL(`${scheme}//${window.location.host}/screenstream/signal`);
      socketUrl.searchParams.set("session", payload.sessionId);
      socketUrl.searchParams.set("role", "viewer");
      socketUrl.searchParams.set("ticket", payload.viewerTicket);
      const socket = new WebSocket(socketUrl);
      socket.binaryType = "blob";
      socketRef.current = socket;
      setState("waiting");

      socket.onopen = () => {
        setState("waiting");
        viewerTimeoutRef.current = window.setTimeout(() => {
          setState("error");
          setError(ar ? "لم تصل إطارات من الهاتف خلال 30 ثانية. تأكد من تفعيل مشاركة الشاشة." : "No frames arrived from the phone within 30 seconds. Make sure screen sharing is enabled.");
          socket.close(4000, "device frame timeout");
          const id = sessionRef.current;
          sessionRef.current = null;
          if (id) void fetch(`/api/console/screenstream?sessionId=${encodeURIComponent(id)}`, { method: "DELETE" });
        }, 30_000);
      };

      socket.onmessage = (event) => {
        if (typeof event.data === "string") {
          try {
            const message = JSON.parse(event.data) as Signal;
            if (message.type === "error") throw new Error(message.message || "Screen stream rejected a message");
          } catch (cause) {
            if (cause instanceof Error && cause.message !== "Unexpected end of JSON input") {
              setError(cause.message);
              setState("error");
            }
          }
          return;
        }
        const frame = event.data instanceof Blob ? event.data : new Blob([event.data], { type: "image/jpeg" });
        if (frame.size === 0) return;
        // Keep only the newest pending frame; never queue seconds of stale video.
        pendingFramesRef.current.push(frame);
        void renderLatestFrame();
        if (viewerTimeoutRef.current !== null) window.clearTimeout(viewerTimeoutRef.current);
        viewerTimeoutRef.current = null;
      };
      socket.onerror = () => {
        setState("error");
        setError(ar ? "تعذر إنشاء قناة بث الشاشة. تحقق من اتصال الهاتف." : "Could not establish the screen stream channel. Check the phone connection.");
      };
      socket.onclose = () => {
        if (sessionRef.current) setState((current) => current === "live" ? "error" : current);
      };
    } catch (cause) {
      setState("error");
      setError(cause instanceof Error ? cause.message : "Could not start screen mirroring");
      const id = sessionRef.current;
      sessionRef.current = null;
      if (id) await fetch(`/api/console/screenstream?sessionId=${encodeURIComponent(id)}`, { method: "DELETE" }).catch(() => undefined);
    }
  }, [ar, clearFrame, renderLatestFrame, state]);

  useEffect(() => () => {
    if (viewerTimeoutRef.current !== null) window.clearTimeout(viewerTimeoutRef.current);
    socketRef.current?.close();
    clearFrame();
    const id = sessionRef.current;
    if (id) void fetch(`/api/console/screenstream?sessionId=${encodeURIComponent(id)}`, { method: "DELETE" });
  }, [clearFrame]);

  const busy = state === "creating" || state === "waiting" || state === "live";
  const stateLabel = ({
    idle: ar ? "متوقف" : "Stopped",
    creating: ar ? "إنشاء الجلسة…" : "Creating session…",
    waiting: ar ? "بانتظار إطارات الهاتف…" : "Waiting for phone frames…",
    live: ar ? "البث مباشر" : "Live",
    error: ar ? "تعذر الاتصال" : "Connection failed",
  } satisfies Record<StreamState, string>)[state];

  return <div className="space-y-6">
    <div>
      <h1 className="text-2xl font-bold tracking-tight">{ar ? "عرض شاشة الهاتف" : "Screen mirroring"}</h1>
      <p className="mt-2 text-sm text-muted-foreground">{ar ? "بث صور الشاشة مباشرة عبر MediaProjection الأصلي في Android." : "Live screen frames using native Android MediaProjection."}</p>
    </div>
    <Card className="overflow-hidden border-border/80 shadow-sm">
      <CardHeader className="flex flex-row items-center justify-between gap-3">
        <div><CardTitle>{ar ? "معاينة الشاشة" : "Screen preview"}</CardTitle><CardDescription>{ar ? "يتطلب بقاء إذن مشاركة الشاشة نشطاً على الهاتف" : "Requires an active Android screen-capture permission"}</CardDescription></div>
        <span className={`inline-flex items-center gap-2 rounded-full px-3 py-1 text-xs font-semibold ${state === "live" ? "bg-emerald-500/10 text-emerald-600" : state === "error" ? "bg-destructive/10 text-destructive" : "bg-muted text-muted-foreground"}`}>
          {state === "live" ? <Wifi className="size-3.5" /> : <WifiOff className="size-3.5" />}{stateLabel}
        </span>
      </CardHeader>
      <CardContent className="space-y-4">
        <div className="relative flex aspect-video items-center justify-center overflow-hidden rounded-2xl bg-black">
          <canvas ref={canvasRef} role="img" aria-label={ar ? "بث شاشة الهاتف" : "Phone screen stream"} className="h-full w-full object-contain" />
          {state !== "live" && <div className="absolute inset-0 flex flex-col items-center justify-center gap-3 bg-zinc-950 text-zinc-300"><Monitor className="size-10 opacity-60" /><p className="text-sm">{state === "waiting" ? (ar ? "افتح تطبيق الهاتف وفعّل مشاركة الشاشة" : "Open the phone app and enable screen sharing") : (ar ? "ستظهر شاشة الهاتف هنا" : "Your phone screen will appear here")}</p></div>}
        </div>
        {error && <p role="alert" className="rounded-xl border border-destructive/20 bg-destructive/5 p-3 text-sm text-destructive">{error}</p>}
        <div className="flex flex-wrap gap-2">
          <Button onClick={() => void start()} disabled={busy}><Play className="me-2 size-4" />{ar ? "بدء المشاهدة" : "Start viewing"}</Button>
          <Button variant="outline" onClick={() => void stop()} disabled={!busy && state !== "error"}><Square className="me-2 size-4" />{ar ? "إيقاف" : "Stop"}</Button>
        </div>
        <p className="text-xs leading-5 text-muted-foreground">{ar ? "بث JPEG متكيف مع عرض أحدث إطار فقط لمنع تراكم الإطارات القديمة، دون WebRTC أو مكتبات JNI خارجية." : "Adaptive JPEG streaming with latest-frame rendering to prevent stale-frame backlog. This path does not initialize WebRTC or external JNI libraries."}</p>
      </CardContent>
    </Card>
  </div>;
}
