import { beforeEach, describe, expect, it, vi } from "vitest";
vi.mock("server-only", () => ({}));
import { callPhoneTool, getConsoleSession, getConsoleStatus } from "../server/backend";

const env = {
  MOMKEN_BACKEND_URL: "http://127.0.0.1:8765",
  MOMKEN_DEVICE_TOKEN: "device-secret-test",
  MOMKEN_MCP_TOKEN: "mcp-secret-test",
};

describe("server backend adapter", () => {
  beforeEach(() => vi.restoreAllMocks());

  it("returns real backend and connected-device status without serializing credentials", async () => {
    const calls: Array<{ url: string; init?: RequestInit }> = [];
    const fetcher = (async (input: RequestInfo | URL, init?: RequestInit) => {
      calls.push({ url: String(input), init });
      if (String(input).endsWith("/healthz")) return new Response("ok", { status: 200 });
      return Response.json({ connected: true, lastSeen: "2026-11-25T10:00:00.000Z" });
    }) as typeof fetch;

    const status = await getConsoleStatus(fetcher, env);
    expect(status.backend.state).toBe("online");
    expect(status.device.state).toBe("connected");
    expect(status.device.lastSeen).toBe("2026-11-25T10:00:00.000Z");
    expect(new Headers(calls[1].init?.headers).get("authorization")).toBe("Bearer device-secret-test");
    expect(JSON.stringify(status)).not.toContain("secret");
  });

  it("reports unknown device state when the server-side device token is missing", async () => {
    let calls = 0;
    const fetcher = (async () => { calls += 1; return new Response("ok", { status: 200 }); }) as typeof fetch;
    const status = await getConsoleStatus(fetcher, { MOMKEN_BACKEND_URL: env.MOMKEN_BACKEND_URL });
    expect(status.backend.state).toBe("online");
    expect(status.device.state).toBe("unknown");
    expect(calls).toBe(1);
  });

  it("dispatches an allow-listed tool over MCP without returning its bearer token", async () => {
    let sent: { url: string; init?: RequestInit } | undefined;
    const fetcher = (async (input: RequestInfo | URL, init?: RequestInit) => {
      sent = { url: String(input), init };
      return Response.json({ jsonrpc: "2.0", id: "test", result: { content: [{ type: "text", text: "Pixel 7" }] } });
    }) as typeof fetch;

    const result = await callPhoneTool("get_device_info", {}, fetcher, env);
    expect(sent?.url).toBe("http://127.0.0.1:8765/mcp");
    expect(new Headers(sent?.init?.headers).get("authorization")).toBe("Bearer mcp-secret-test");
    expect(JSON.parse(String(sent?.init?.body))).toMatchObject({ method: "tools/call", params: { name: "get_device_info", arguments: {} } });
    expect(JSON.stringify(result)).not.toContain("mcp-secret-test");
  });

  it("dispatches an Android dev workflow through the MCP server", async () => {
    let sent: { init?: RequestInit } | undefined;
    const fetcher = (async (_input: RequestInfo | URL, init?: RequestInit) => {
      sent = { init };
      return Response.json({ jsonrpc: "2.0", id: "test", result: { content: [{ type: "text", text: "workflow report" }] } });
    }) as typeof fetch;
    await callPhoneTool("android_dev_workflow", { steps: [{ tool: "get_device_info", arguments: {} }] }, fetcher, env);
    expect(JSON.parse(String(sent?.init?.body))).toMatchObject({ method: "tools/call", params: { name: "android_dev_workflow" } });
  });

  it("allows enough time for the Go relay to complete a phone tool call", async () => {
    const timeout = vi.spyOn(AbortSignal, "timeout");
    const fetcher = (async () => Response.json({ jsonrpc: "2.0", id: "test", result: { content: [{ type: "text", text: "ok" }] } })) as typeof fetch;
    await callPhoneTool("get_device_info", {}, fetcher, env);
    expect(timeout).toHaveBeenCalledWith(32_000);
    timeout.mockRestore();
  });

  it("restores the authenticated account from the durable HttpOnly session cookie only", async () => {
    let sent: { url: string; init?: RequestInit } | undefined;
    const fetcher = (async (input: RequestInfo | URL, init?: RequestInit) => {
      sent = { url: String(input), init };
      return Response.json({ authenticated: true, user: { subject: "identity-subject", email: "owner@example.test" }, expires_at: "2026-11-26T10:00:00Z" });
    }) as typeof fetch;
    const session = await getConsoleSession("theme=dark; momken_phone_session=opaque-session; other=value", fetcher, env);
    expect(session?.authenticated).toBe(true);
    expect(session?.user.email).toBe("owner@example.test");
    expect(sent?.url).toBe("http://127.0.0.1:8765/console/session");
    expect(new Headers(sent?.init?.headers).get("cookie")).toBe("momken_phone_session=opaque-session");
  });

  it("does not send MCP requests when the server token is absent", async () => {
    const fetcher = vi.fn() as unknown as typeof fetch;
    await expect(callPhoneTool("get_device_info", {}, fetcher, {})).rejects.toThrow("MCP is not configured");
    expect(fetcher).not.toHaveBeenCalled();
  });
});
