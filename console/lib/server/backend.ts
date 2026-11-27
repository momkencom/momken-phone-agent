import "server-only";
import { randomUUID } from "node:crypto";
import type { AllowedToolName } from "../validation";

export type ConsoleStatus = {
  backend: { state: "online" | "offline"; checkedAt: string };
  device: { state: "connected" | "disconnected" | "unknown"; lastSeen: string | null };
};

type ServerEnvironment = Record<string, string | undefined>;

type Fetcher = typeof fetch;
const DEFAULT_BACKEND_URL = "http://127.0.0.1:8765";
const REQUEST_TIMEOUT_MS = 4500;

function backendUrl(env: ServerEnvironment): string {
  return (env.MOMKEN_BACKEND_URL || DEFAULT_BACKEND_URL).replace(/\/$/, "");
}

async function request(fetcher: Fetcher, url: string, init: RequestInit = {}, timeoutMs = REQUEST_TIMEOUT_MS): Promise<Response> {
  return fetcher(url, {
    ...init,
    cache: "no-store",
    signal: AbortSignal.timeout(timeoutMs),
  });
}

export async function getConsoleStatus(
  fetcher: Fetcher = fetch,
  env: ServerEnvironment = process.env,
): Promise<ConsoleStatus> {
  const baseUrl = backendUrl(env);
  const checkedAt = new Date().toISOString();
  let backendOnline = false;
  try {
    const health = await request(fetcher, `${baseUrl}/healthz`);
    backendOnline = health.ok;
  } catch {
    backendOnline = false;
  }

  if (!env.MOMKEN_DEVICE_TOKEN) {
    return {
      backend: { state: backendOnline ? "online" : "offline", checkedAt },
      device: { state: "unknown", lastSeen: null },
    };
  }

  try {
    const response = await request(fetcher, `${baseUrl}/agent/status`, {
      headers: { Authorization: `Bearer ${env.MOMKEN_DEVICE_TOKEN}` },
    });
    if (!response.ok) throw new Error("Device status unavailable");
    const payload = await response.json() as { connected?: unknown; lastSeen?: unknown };
    return {
      backend: { state: backendOnline ? "online" : "offline", checkedAt },
      device: {
        state: payload.connected === true ? "connected" : "disconnected",
        lastSeen: typeof payload.lastSeen === "string" ? payload.lastSeen : null,
      },
    };
  } catch {
    return {
      backend: { state: backendOnline ? "online" : "offline", checkedAt },
      device: { state: "disconnected", lastSeen: null },
    };
  }
}

export type ConsoleSession = {
  authenticated: boolean;
  user: { subject: string; email: string };
  expires_at: string;
};

export async function getConsoleSession(
  cookieHeader: string,
  fetcher: Fetcher = fetch,
  env: ServerEnvironment = process.env,
): Promise<ConsoleSession | null> {
  const allowed = cookieHeader
    .split(";")
    .map((part) => part.trim())
    .filter((part) => part.startsWith("momken_phone_session=") || part.startsWith("momken_device_session="));
  if (allowed.length === 0) return null;

  try {
    const response = await request(fetcher, `${backendUrl(env)}/console/session`, {
      headers: { cookie: allowed.join("; ") },
    }, 3_500);
    if (!response.ok) return null;
    const session = await response.json() as ConsoleSession;
    if (session.authenticated !== true || typeof session.user?.subject !== "string" || typeof session.expires_at !== "string") return null;
    return session;
  } catch {
    return null;
  }
}

export async function callPhoneTool(
  name: AllowedToolName,
  args: Record<string, unknown>,
  fetcher: Fetcher = fetch,
  env: ServerEnvironment = process.env,
): Promise<unknown> {
  if (!env.MOMKEN_MCP_TOKEN) throw new Error("MCP is not configured");

  const response = await request(fetcher, `${backendUrl(env)}/mcp`, {
    method: "POST",
    headers: {
      Authorization: `Bearer ${env.MOMKEN_MCP_TOKEN}`,
      "Content-Type": "application/json",
    },
    body: JSON.stringify({
      jsonrpc: "2.0",
      id: randomUUID(),
      method: "tools/call",
      params: { name, arguments: args },
    }),
  }, 32_000);
  if (!response.ok) throw new Error("Phone agent backend request failed");

  const payload = await response.json() as {
    error?: { code?: number; message?: string };
    result?: unknown;
  };
  if (payload.error) throw new Error(`Phone agent rejected the request (${payload.error.code ?? "unknown"})`);
  if (!payload.result) throw new Error("Phone agent returned an empty response");
  return payload.result;
}
