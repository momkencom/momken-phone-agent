const configuredBaseUrl = process.env.NEXT_PUBLIC_PHONE_BASE_URL?.trim();

export const siteBaseUrl = (configuredBaseUrl || "https://phone.momken.com").replace(/\/+$/, "");
export const mcpServerUrl = `${siteBaseUrl}/mcp`;
export const siteUrl = (path = "") => `${siteBaseUrl}${path.startsWith("/") || !path ? path : `/${path}`}`;

export function configuredServiceHostname(): string {
  try {
    const configured = process.env.NEXT_PUBLIC_PHONE_BASE_URL?.trim() || "https://phone.momken.com";
    const url = new URL(configured);
    return url.protocol === "https:" ? url.hostname.toLowerCase() : "phone.momken.com";
  } catch {
    return "phone.momken.com";
  }
}
