import { headers } from "next/headers";
import { getConsoleSession } from "@/lib/server/backend";

export async function GET() {
  const requestHeaders = await headers();
  const session = await getConsoleSession(requestHeaders.get("cookie") || "");
  if (!session) {
    return Response.json({ error: "unauthorized" }, { status: 401, headers: { "Cache-Control": "no-store" } });
  }
  return Response.json(session, { headers: { "Cache-Control": "no-store", "Vary": "Cookie" } });
}
