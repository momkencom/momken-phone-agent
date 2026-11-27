const AUTH_COOKIE_NAMES = new Set(["momken_phone_session", "momken_device_session"]);

export function getAuthCookieHeader(cookieHeader: string): string {
  return cookieHeader
    .split(";")
    .map((part) => part.trim())
    .filter((part) => {
      const separator = part.indexOf("=");
      return separator > 0 && AUTH_COOKIE_NAMES.has(part.slice(0, separator));
    })
    .join("; ");
}
