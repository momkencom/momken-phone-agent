const PUBLIC_EXACT_PATHS = new Set(["/", "/robots.txt", "/sitemap.xml", "/favicon.ico"]);

export function isProtectedPath(pathname: string): boolean {
  if (PUBLIC_EXACT_PATHS.has(pathname)) return false;
  return pathname === "/console" || pathname.startsWith("/console/") ||
    pathname === "/api" || pathname.startsWith("/api/");
}
