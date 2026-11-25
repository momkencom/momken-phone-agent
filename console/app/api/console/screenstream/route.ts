import { NextRequest } from "next/server";

const backendUrl = (process.env.MOMKEN_BACKEND_URL || "http://127.0.0.1:8765").replace(/\/$/, "");
const timeout = () => AbortSignal.timeout(8_000);

export async function POST() {
  const deviceToken = process.env.MOMKEN_DEVICE_TOKEN;
  const ownerToken = process.env.MOMKEN_MCP_TOKEN;
  if (!deviceToken || !ownerToken) {
    return Response.json({ error: "Screen streaming is not configured on the console server" }, { status: 503 });
  }

  try {
    const deviceResponse = await fetch(`${backendUrl}/screenstream/device`, {
      headers: { Authorization: `Bearer ${deviceToken}` },
      cache: "no-store",
      signal: timeout(),
    });
    if (!deviceResponse.ok) {
      return Response.json({ error: "The paired device could not be verified" }, { status: deviceResponse.status === 401 ? 401 : 502 });
    }
    const device = await deviceResponse.json() as { deviceId?: unknown };
    if (typeof device.deviceId !== "string" || !device.deviceId) {
      return Response.json({ error: "The paired device ID is unavailable" }, { status: 502 });
    }

    const createResponse = await fetch(`${backendUrl}/screenstream/sessions`, {
      method: "POST",
      headers: { Authorization: `Bearer ${ownerToken}`, "Content-Type": "application/json" },
      body: JSON.stringify({ device_id: device.deviceId }),
      cache: "no-store",
      signal: timeout(),
    });
    const payload = await createResponse.json().catch(() => ({})) as Record<string, unknown>;
    if (!createResponse.ok) {
      return Response.json({ error: "Could not create a screen session. Check screen:capture authorization." }, { status: createResponse.status });
    }
    return Response.json(payload, { status: 201, headers: { "Cache-Control": "no-store" } });
  } catch {
    return Response.json({ error: "The phone agent backend is not reachable" }, { status: 502 });
  }
}

export async function DELETE(request: NextRequest) {
  const ownerToken = process.env.MOMKEN_MCP_TOKEN;
  if (!ownerToken) return Response.json({ error: "Screen streaming is not configured" }, { status: 503 });
  const sessionId = request.nextUrl.searchParams.get("sessionId");
  if (!sessionId || !/^[A-Za-z0-9_-]{24,128}$/.test(sessionId)) {
    return Response.json({ error: "Invalid screen session" }, { status: 400 });
  }
  try {
    const response = await fetch(`${backendUrl}/screenstream/sessions/${encodeURIComponent(sessionId)}`, {
      method: "DELETE",
      headers: { Authorization: `Bearer ${ownerToken}` },
      cache: "no-store",
      signal: timeout(),
    });
    if (!response.ok && response.status !== 404) {
      return Response.json({ error: "Could not revoke the screen session" }, { status: response.status });
    }
    return new Response(null, { status: 204 });
  } catch {
    return Response.json({ error: "The phone agent backend is not reachable" }, { status: 502 });
  }
}
