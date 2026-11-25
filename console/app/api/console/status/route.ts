import { getConsoleStatus } from "@/lib/server/backend";


export async function GET() {
  const status = await getConsoleStatus();
  return Response.json(status, { headers: { "Cache-Control": "no-store" } });
}
