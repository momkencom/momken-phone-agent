import { NextRequest, NextResponse } from "next/server";
import { getAuthCookieHeader } from "@/lib/auth-cookies";
import { isProtectedPath } from "@/lib/route-access";

const backendUrl = (process.env.MOMKEN_BACKEND_URL || "http://127.0.0.1:8765").replace(/\/$/, "");

export async function proxy(request: NextRequest) {
  if (!isProtectedPath(request.nextUrl.pathname)) return NextResponse.next();

  const cookie = getAuthCookieHeader(request.headers.get("cookie") || "");
  let authenticated = false;
  try {
    const response = await fetch(`${backendUrl}/console/session`, {
      headers: { cookie },
      cache: "no-store",
      signal: AbortSignal.timeout(3500),
    });
    authenticated = response.ok;
  } catch {
    authenticated = false;
  }

  if (authenticated) return NextResponse.next();

  if (request.nextUrl.pathname === "/api" || request.nextUrl.pathname.startsWith("/api/")) {
    return NextResponse.json({ error: "unauthorized" }, { status: 401, headers: { "Cache-Control": "no-store" } });
  }

  const login = new URL("/console/login", request.url);
  login.searchParams.set("return_to", request.nextUrl.pathname + request.nextUrl.search);
  return NextResponse.redirect(login);
}

export const config = {
  matcher: ["/((?!_next/static|_next/image|favicon.ico|robots.txt|sitemap.xml).*)"],
};
