import { describe, expect, it } from "vitest";
import { buildSiteMetadata, isIndexingEnabled } from "./seo-metadata";

describe("Momken Phone SEO metadata", () => {
  it("enables indexing by default unless explicitly disabled", () => {
    expect(isIndexingEnabled(undefined)).toBe(true);
    expect(isIndexingEnabled("true")).toBe(true);
    expect(isIndexingEnabled("false")).toBe(false);
  });

  it("provides Arabic metadata and Arabic social locale by default", () => {
    const metadata = buildSiteMetadata("ar", true);
    expect(metadata.title).toMatchObject({ default: expect.stringContaining("ممكن فون") });
    expect(metadata.openGraph).toMatchObject({ locale: "ar_YE", alternateLocale: ["en_US"] });
    expect(metadata.robots).toMatchObject({ index: true, follow: true });
  });

  it("provides English metadata and English social locale when selected", () => {
    const metadata = buildSiteMetadata("en", true);
    expect(metadata.title).toMatchObject({ default: expect.stringContaining("Momken Phone") });
    expect(metadata.openGraph).toMatchObject({ locale: "en_US", alternateLocale: ["ar_YE"] });
  });

  it("uses a large social preview image for Open Graph and Twitter", () => {
    const metadata = buildSiteMetadata("en", true);
    expect(metadata.openGraph?.images).toEqual(expect.arrayContaining([expect.objectContaining({ url: "/brand/opengraph-1200x630.png", width: 1200, height: 630 })]));
    expect(metadata.twitter).toMatchObject({ card: "summary_large_image", images: [expect.objectContaining({ url: "/brand/opengraph-1200x630.png" })] });
  });

  it("keeps the public description concise and exposes installable app icons", () => {
    const metadata = buildSiteMetadata("en", true);
    expect(String(metadata.description).length).toBeLessThanOrEqual(160);
    expect(metadata.icons).toMatchObject({ apple: expect.arrayContaining([expect.objectContaining({ url: "/apple-touch-icon.png", sizes: "180x180" })]) });
    expect(metadata.manifest).toBe("/site.webmanifest");
  });

  it("keeps the public description concise for search snippets", () => {
    const metadata = buildSiteMetadata("en", true);
    expect(metadata.description).toBeTypeOf("string");
    expect((metadata.description as string).length).toBeLessThanOrEqual(160);
  });

  it("declares an Apple touch icon", () => {
    const metadata = buildSiteMetadata("en", true);
    expect(metadata.icons).toMatchObject({ apple: expect.arrayContaining([expect.objectContaining({ url: "/apple-touch-icon.png", sizes: "180x180" })]) });
  });

  it("can keep the site out of search results when indexing is disabled", () => {
    expect(buildSiteMetadata("ar", false).robots).toMatchObject({ index: false, follow: false });
  });
});
