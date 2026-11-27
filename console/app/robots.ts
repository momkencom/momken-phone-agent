import type { MetadataRoute } from "next";
import { isIndexingEnabled } from "@/lib/seo-metadata";
import { siteUrl } from "@/lib/site-config";

export default function robots(): MetadataRoute.Robots {
  const indexingEnabled = isIndexingEnabled(process.env.SITE_INDEXING_ENABLED);
  return {
    rules: indexingEnabled
      ? { userAgent: "*", allow: "/", disallow: ["/console", "/api", "/identity", "/device", "/agent", "/oauth", "/mcp", "/screenstream", "/.well-known", "/healthz"] }
      : { userAgent: "*", disallow: "/" },
    sitemap: siteUrl("/sitemap.xml"),
  };
}
