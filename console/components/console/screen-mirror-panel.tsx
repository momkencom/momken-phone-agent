"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { Monitor, Play, Square, Wifi, WifiOff } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { useConsole } from "@/components/console/locale-provider";

type SessionPayload = { sessionId: string; viewerTicket: string; expiresAt: string; iceServers?: RTCIceServer[] };
type Signal = { type: string; data?: Record<string, unknown> };
type StreamState = "idle" | "creating" | "waiting" | "connecting" | "live" | "error";

export function ScreenMirrorPanel() {
  const { locale } = useConsole();
  const ar = locale === "ar";
  const videoRef = useRef<HTMLVideoElement>(null);
  const socketRef = useRef<WebSocket | null>(null);
  const peerRef = useRef<RTCPeerConnection | null>(null);
  const sessionRef = useRef<string | null>(null);
  const candidatesRef = useRef<RTCIceCandidateInit[]>([]);
  const viewerTimeoutRef = useRef<number | null>(null);
  const [state, setState] = useState<StreamState>("idle");
  const [error, setError] = useState("");

  const stop = useCallback(async () => {
    if (viewerTimeoutRef.current !== null) window.clearTimeout(viewerTimeoutRef.current);
    viewerTimeoutRef.current = null;
    socketRef.current?.close(1000, "viewer stopped");
    socketRef.current = null;
    peerRef.current?.close();
    peerRef.current = null;
    candidatesRef.current = [];
    if (videoRef.current) videoRef.current.srcObject = null;
    const sessionId = sessionRef.current;
    sessionRef.current = null;
    if (sessionId) {
      await fetch(`/api/console/screenstream?sessionId=${encodeURIComponent(sessionId)}`, { method: "DELETE" }).catch(() => undefined);
    }
    setState("idle");
  }, []);

  const start = useCallback(async () => {
    if (state === "creating" || state === "waiting" || state === "connecting" || state === "live") return;
    setState("creating");
    setError("");
    try {
      const response = await fetch("/api/console/screenstream", { method: "POST", cache: "no-store" });
      const payload = await response.json() as SessionPayload & { error?: string };
      if (!response.ok || !payload.sessionId || !payload.viewerTicket) throw new Error(payload.error || "Could not start screen session");
      sessionRef.current = payload.sessionId;

      const peer = new RTCPeerConnection({
        iceServers: [{ urls: "stun:stun.l.google.com:19302" }, ...(payload.iceServers ?? [])],
      });
      peerRef.current = peer;
      peer.addTransceiver("video", { direction: "recvonly" });
      peer.ontrack = (event) => {
        if (viewerTimeoutRef.current !== null) window.clearTimeout(viewerTimeoutRef.current);
        viewerTimeoutRef.current = null;
        const stream = event.streams[0];
        if (videoRef.current && stream) {
          videoRef.current.srcObject = stream;
          void videoRef.current.play().catch(() => undefined);
          setState("live");
        }
      };
      peer.onicecandidate = (event) => {
        const socket = socketRef.current;
        if (!event.candidate || !socket || socket.readyState !== WebSocket.OPEN) return;
        const candidate = event.candidate.toJSON();
        socket.send(JSON.stringify({ type: "ice-candidate", data: candidate }));
      };
      peer.onconnectionstatechange = () => {
        if (peer.connectionState === "connected") {
          if (viewerTimeoutRef.current !== null) window.clearTimeout(viewerTimeoutRef.current);
          viewerTimeoutRef.current = null;
          setState("live");
        }
        else if (peer.connectionState === "failed" || peer.connectionState === "disconnected") {
          setState("error");
          setError(ar ? "انقطع اتصال WebRTC. أوقف الجلسة وحاول مجدداً." : "WebRTC disconnected. Stop the session and try again.");
        }
      };

      const scheme = window.location.protocol === "https:" ? "wss:" : "ws:";
      const socketUrl = new URL(`${scheme}//${window.location.host}/screenstream/signal`);
      socketUrl.searchParams.set("session", payload.sessionId);
      socketUrl.searchParams.set("role", "viewer");
      socketUrl.searchParams.set("ticket", payload.viewerTicket);
      const socket = new WebSocket(socketUrl);
      socketRef.current = socket;
      setState("waiting");
      socket.onopen = () => {
        setState("waiting");
        viewerTimeoutRef.current = window.setTimeout(() => {
          if (peer.connectionState === "connected") return;
          setState("error");
          setError(ar ? "لم يتصل الهاتف خلال 30 ثانية. فعّل مشاركة الشاشة من التطبيق ثم أعد المحاولة." : "The phone did not connect within 30 seconds. Enable screen sharing in the app and try again.");
          socket.close(4000, "device connection timeout");
          const sessionId = sessionRef.current;
          sessionRef.current = null;
          if (sessionId) void fetch(`/api/console/screenstream?sessionId=${encodeURIComponent(sessionId)}`, { method: "DELETE" });
        }, 30_000);
      };
      socket.onmessage = async (event) => {
        try {
          const message = JSON.parse(String(event.data)) as Signal;
          if (message.type === "peer-ready") {
            if (peer.signalingState !== "stable") return;
            setState("connecting");
            const offer = await peer.createOffer();
            await peer.setLocalDescription(offer);
            socket.send(JSON.stringify({ type: "offer", data: { type: "offer", sdp: offer.sdp } }));
          } else if (message.type === "answer" && typeof message.data?.sdp === "string") {
            await peer.setRemoteDescription({ type: "answer", sdp: message.data.sdp });
            for (const candidate of candidatesRef.current) await peer.addIceCandidate(candidate);
            candidatesRef.current = [];
          } else if (message.type === "ice-candidate" && typeof message.data?.candidate === "string") {
            const candidate = message.data as RTCIceCandidateInit;
            if (peer.remoteDescription) await peer.addIceCandidate(candidate);
            else candidatesRef.current.push(candidate);
          } else if (message.type === "error") {
            throw new Error("Signaling server rejected a message");
          }
        } catch (cause) {
          setState("error");
          setError(cause instanceof Error ? cause.message : "Invalid signaling message");
        }
      };
      socket.onerror = () => {
        setState("error");
        setError(ar ? "تعذر إنشاء قناة الإشارة. تحقق من اتصال الهاتف." : "Could not establish the signaling channel. Check the phone connection.");
      };
      socket.onclose = () => {
        if (sessionRef.current) setState((current) => current === "live" ? "error" : current);
      };
    } catch (cause) {
      setState("error");
      setError(cause instanceof Error ? cause.message : "Could not start screen mirroring");
      const sessionId = sessionRef.current;
      sessionRef.current = null;
      if (sessionId) await fetch(`/api/console/screenstream?sessionId=${encodeURIComponent(sessionId)}`, { method: "DELETE" }).catch(() => undefined);
    }
  }, [ar, state]);

  useEffect(() => () => {
    if (viewerTimeoutRef.current !== null) window.clearTimeout(viewerTimeoutRef.current);
    socketRef.current?.close();
    peerRef.current?.close();
    const sessionId = sessionRef.current;
    if (sessionId) void fetch(`/api/console/screenstream?sessionId=${encodeURIComponent(sessionId)}`, { method: "DELETE" });
  }, []);

  const busy = state === "creating" || state === "waiting" || state === "connecting" || state === "live";
  const stateLabel = ({
    idle: ar ? "متوقف" : "Stopped",
    creating: ar ? "إنشاء الجلسة…" : "Creating session…",
    waiting: ar ? "بانتظار الهاتف…" : "Waiting for phone…",
    connecting: ar ? "إنشاء اتصال الفيديو…" : "Negotiating video…",
    live: ar ? "البث مباشر" : "Live",
    error: ar ? "تعذر الاتصال" : "Connection failed",
  } satisfies Record<StreamState, string>)[state];

  return <div className="space-y-6">
    <div>
      <h1 className="text-2xl font-bold tracking-tight">{ar ? "عرض شاشة الهاتف" : "Screen mirroring"}</h1>
      <p className="mt-2 text-sm text-muted-foreground">{ar ? "بث مباشر عبر WebRTC بعد تفعيل مشاركة الشاشة من تطبيق Android." : "Live WebRTC video after enabling screen sharing in the Android app."}</p>
    </div>
    <Card className="overflow-hidden border-border/80 shadow-sm">
      <CardHeader className="flex flex-row items-center justify-between gap-3">
        <div><CardTitle>{ar ? "معاينة الشاشة" : "Screen preview"}</CardTitle><CardDescription>{ar ? "يتطلب بقاء إذن MediaProjection نشطاً على الهاتف" : "Requires an active Android MediaProjection permission"}</CardDescription></div>
        <span className={`inline-flex items-center gap-2 rounded-full px-3 py-1 text-xs font-semibold ${state === "live" ? "bg-emerald-500/10 text-emerald-600" : state === "error" ? "bg-destructive/10 text-destructive" : "bg-muted text-muted-foreground"}`}>
          {state === "live" ? <Wifi className="size-3.5" /> : <WifiOff className="size-3.5" />}{stateLabel}
        </span>
      </CardHeader>
      <CardContent className="space-y-4">
        <div className="relative flex aspect-video items-center justify-center overflow-hidden rounded-2xl bg-black">
          <video ref={videoRef} autoPlay playsInline muted className="h-full w-full object-contain" aria-label={ar ? "بث شاشة الهاتف" : "Phone screen stream"} />
          {state !== "live" && <div className="absolute inset-0 flex flex-col items-center justify-center gap-3 bg-zinc-950 text-zinc-300"><Monitor className="size-10 opacity-60" /><p className="text-sm">{state === "waiting" || state === "connecting" ? (ar ? "افتح تطبيق الهاتف وفعّل مشاركة الشاشة" : "Open the phone app and enable screen sharing") : (ar ? "ستظهر شاشة الهاتف هنا" : "Your phone screen will appear here")}</p></div>}
        </div>
        {error && <p role="alert" className="rounded-xl border border-destructive/20 bg-destructive/5 p-3 text-sm text-destructive">{error}</p>}
        <div className="flex flex-wrap gap-2">
          <Button onClick={() => void start()} disabled={busy}><Play className="me-2 size-4" />{ar ? "بدء المشاهدة" : "Start viewing"}</Button>
          <Button variant="outline" onClick={() => void stop()} disabled={!busy && state !== "error"}><Square className="me-2 size-4" />{ar ? "إيقاف" : "Stop"}</Button>
        </div>
        <p className="text-xs leading-5 text-muted-foreground">{ar ? "ملاحظة: البث الحالي فيديو فقط. صوت تشغيل الهاتف لم يُفعّل بعد. تم إعداد TURN للشبكات التي تمنع الاتصال المباشر." : "Note: this phase streams video only. Device playback audio is not enabled yet. TURN relay is configured for restrictive NAT networks."}</p>
      </CardContent>
    </Card>
  </div>;
}
