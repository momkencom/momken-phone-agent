import { PHONE_TOOLS } from "@/lib/tools";
import { callPhoneTool } from "@/lib/server/backend";
import { validateToolCall } from "@/lib/validation";


export async function GET() {
  return Response.json({ tools: PHONE_TOOLS }, { headers: { "Cache-Control": "no-store" } });
}

export async function POST(request: Request) {
  const raw = await request.text();
  if (raw.length > 16_384) {
    return Response.json({ error: "Request is too large." }, { status: 413 });
  }

  let body: unknown;
  try {
    body = JSON.parse(raw);
  } catch {
    return Response.json({ error: "Invalid JSON request." }, { status: 400 });
  }

  const parsed = validateToolCall(body);
  if (!parsed.success) {
    return Response.json({ error: parsed.error }, { status: 400 });
  }

  try {
    const result = await callPhoneTool(parsed.data.name, parsed.data.arguments as Record<string, unknown>);
    return Response.json({ result }, { headers: { "Cache-Control": "no-store" } });
  } catch {
    return Response.json({ error: "تعذّر تنفيذ الأمر. تحقق من اتصال الهاتف وصلاحياته." }, { status: 502 });
  }
}
