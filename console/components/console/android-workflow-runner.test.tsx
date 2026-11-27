// @vitest-environment jsdom
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { AndroidWorkflowRunner } from "./android-workflow-runner";
import { LocaleProvider } from "./locale-provider";

vi.mock("next/image", () => ({ default: (props: React.ImgHTMLAttributes<HTMLImageElement>) => <span data-alt={props.alt} /> }));

afterEach(() => vi.unstubAllGlobals());

describe("AndroidWorkflowRunner", () => {
  it("accepts the legacy workflow payload returned by the previously deployed MCP server", async () => {
    const legacy = { completedSteps: 1, returnedToChatGPT: false, steps: [
      { step: 1, tool: "get_device_info", status: "passed", durationMs: 90, result: { model: "EVR-N29" } },
      { step: 2, tool: "take_screenshot", status: "failed", durationMs: 20, error: "capture failed" },
    ] };
    const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
      if (String(input).includes("/status")) return new Response(JSON.stringify({ backend: { state: "online", checkedAt: "now" }, device: { state: "connected", lastSeen: "now" } }), { status: 200 });
      return new Response(JSON.stringify({ result: { content: [{ type: "text", text: JSON.stringify(legacy) }] } }), { status: 200 });
    });
    vi.stubGlobal("fetch", fetchMock);
    render(<LocaleProvider><AndroidWorkflowRunner /></LocaleProvider>);
    fireEvent.click(await screen.findByRole("button", { name: "تشغيل الاختبار" }));
    expect(await screen.findByText("تقرير التنفيذ")).toBeTruthy();
    expect(screen.getByText("50.0%")).toBeTruthy();
    expect(screen.getByText("capture failed")).toBeTruthy();
  });

  it("renders the structured workflow report after a successful run", async () => {
    const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
      if (String(input).includes("/status")) return new Response(JSON.stringify({ backend: { state: "online", checkedAt: "now" }, device: { state: "connected", lastSeen: "now" } }), { status: 200 });
      return new Response(JSON.stringify({ result: { content: [{ type: "text", text: JSON.stringify({ report: { summary: { total: 2, passed: 2, failed: 0, skipped: 0, successRate: 100, durationMs: 325 }, steps: [{ step: 1, tool: "get_device_info", status: "passed", durationMs: 100, result: { model: "EVR-N29" } }, { step: 2, tool: "take_screenshot", status: "passed", durationMs: 225, evidence: { type: "image", mimeType: "image/jpeg", attached: true } }] } }) }] } }), { status: 200 });
    });
    vi.stubGlobal("fetch", fetchMock);
    render(<LocaleProvider><AndroidWorkflowRunner /></LocaleProvider>);
    const run = await screen.findByRole("button", { name: "تشغيل الاختبار" });
    fireEvent.click(run);
    expect(await screen.findByText("تقرير التنفيذ")).toBeTruthy();
    expect(screen.getByText("get_device_info")).toBeTruthy();
    expect(screen.getByText("100.0%")).toBeTruthy();
    expect(screen.getByText("تم إرفاق دليل لقطة الشاشة")).toBeTruthy();
    await waitFor(() => expect(fetchMock).toHaveBeenCalledWith("/api/console/tools", expect.objectContaining({ method: "POST" })));
  });
});
