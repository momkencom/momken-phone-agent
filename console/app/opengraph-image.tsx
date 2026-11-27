import { ImageResponse } from "next/og";

export const alt = "Momken Phone — Connect AI agents to a real Android device";
export const size = { width: 1200, height: 630 };
export const contentType = "image/png";

export default function OpenGraphImage() {
  return new ImageResponse(
    (
      <div style={{
        display: "flex",
        flexDirection: "column",
        justifyContent: "space-between",
        position: "relative",
        width: "100%",
        height: "100%",
        padding: "72px 82px",
        color: "#f8faf9",
        background: "radial-gradient(ellipse at 78% 12%, rgba(16,185,129,.24), transparent 42%), linear-gradient(135deg,#080d0c 0%,#101d17 60%,#0a100d 100%)",
        fontFamily: "Arial, sans-serif",
      }}>
        <div style={{ display: "flex", alignItems: "center", gap: 18, fontSize: 30, fontWeight: 700, letterSpacing: "-1px" }}>
          <div style={{ display: "flex", width: 58, height: 58, borderRadius: 18, alignItems: "center", justifyContent: "center", border: "1px solid rgba(110,231,183,.35)", background: "rgba(110,231,183,.1)", color: "#6ee7b7", fontSize: 30 }}>M</div>
          <div style={{ display: "flex" }}>momken.phone</div>
        </div>
        <div style={{ display: "flex", flexDirection: "column", gap: 22, maxWidth: 880 }}>
          <div style={{ display: "flex", fontSize: 20, color: "#6ee7b7", letterSpacing: "4px", fontWeight: 700 }}>YOUR ANDROID. CONNECTED TO AI.</div>
          <div style={{ display: "flex", fontSize: 82, lineHeight: 1.04, fontWeight: 700, letterSpacing: "-4px" }}>Connect AI to your phone.</div>
          <div style={{ display: "flex", fontSize: 25, lineHeight: 1.5, color: "rgba(248,250,249,.7)", maxWidth: 760 }}>Connect ChatGPT, Claude and MCP-compatible agents to inspect apps, interact with Android and test real-device workflows.</div>
        </div>
        <div style={{ display: "flex", alignItems: "center", gap: 14, color: "rgba(248,250,249,.65)", fontSize: 18 }}>
          <div style={{ display: "flex", width: 9, height: 9, borderRadius: 9, background: "#6ee7b7" }} />
          <div style={{ display: "flex" }}>MCP tools · Android permissions · You stay in control</div>
        </div>
        <div style={{ display: "flex", position: "absolute", right: 88, top: 128, width: 180, height: 340, border: "8px solid #34443b", borderRadius: 34, background: "linear-gradient(160deg,#172a22,#080d0b)", alignItems: "center", justifyContent: "center", boxShadow: "0 28px 80px rgba(0,0,0,.4)" }}>
          <div style={{ display: "flex", width: 92, height: 92, borderRadius: 28, border: "1px solid rgba(110,231,183,.35)", background: "rgba(110,231,183,.12)", alignItems: "center", justifyContent: "center", color: "#6ee7b7", fontSize: 48 }}>M</div>
        </div>
      </div>
    ),
    { ...size },
  );
}
