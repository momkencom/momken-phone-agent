import type { Metadata } from "next";
import { siteBaseUrl } from "@/lib/site-config";

const image = {
  url: "/brand/opengraph-1200x630.png",
  width: 1200,
  height: 630,
  alt: "Momken Phone — Connect AI agents to a real Android device",
};

export function isIndexingEnabled(setting: string | undefined): boolean {
  return setting !== "false";
}

export function buildSiteMetadata(locale: "ar" | "en", indexingEnabled: boolean): Metadata {
  const english = locale === "en";
  const title = english
    ? "Momken Phone — Connect AI Agents to Your Android Phone"
    : "ممكن فون — اربط وكلاء الذكاء الاصطناعي بهاتف Android";
  const description = english
    ? "Connect ChatGPT, Claude, and MCP agents to a real Android phone. Inspect apps, interact with your device, and test mobile workflows with your permission."
    : "اربط ChatGPT وClaude بوكلاء MCP على هاتف Android حقيقي. استكشف التطبيقات وتفاعل مع جهازك واختبرها بصلاحياتك.";
  const robots = {
    index: indexingEnabled,
    follow: indexingEnabled,
    googleBot: {
      index: indexingEnabled,
      follow: indexingEnabled,
      "max-image-preview": "large" as const,
      "max-snippet": -1,
      "max-video-preview": -1,
    },
  };

  return {
    metadataBase: new URL(siteBaseUrl),
    title: { default: title, template: english ? "%s | Momken Phone" : "%s | ممكن فون" },
    description,
    applicationName: "Momken Phone",
    category: "technology",
    keywords: [
      "Momken Phone", "ممكن فون", "Android AI agent", "وكيل ذكاء اصطناعي Android",
      "MCP Android", "Model Context Protocol", "ChatGPT Android control",
      "Claude MCP", "Android device automation", "real device testing", "اختبار تطبيقات Android",
    ],
    authors: [{ name: "Momken", url: "https://momken.com" }],
    creator: "Momken",
    publisher: "Momken",
    referrer: "strict-origin-when-cross-origin",
    formatDetection: { telephone: false, date: false, address: false, email: false },
    alternates: { canonical: siteBaseUrl + "/" },
    manifest: "/site.webmanifest",
    icons: {
      icon: [{ url: "/icon.svg", type: "image/svg+xml" }],
      apple: [{ url: "/apple-touch-icon.png", sizes: "180x180", type: "image/png" }],
    },
    openGraph: {
      type: "website",
      siteName: "Momken Phone",
      title,
      description,
      url: siteBaseUrl + "/",
      images: [image],
      locale: english ? "en_US" : "ar_YE",
      alternateLocale: [english ? "ar_YE" : "en_US"],
    },
    twitter: {
      card: "summary_large_image",
      title: english ? "Momken Phone — Your Android, connected to AI" : "ممكن فون — هاتفك متصل بالذكاء الاصطناعي",
      description,
      images: [{ url: "/brand/opengraph-1200x630.png", alt: image.alt }],
      ...(process.env.NEXT_PUBLIC_X_HANDLE ? { site: process.env.NEXT_PUBLIC_X_HANDLE } : {}),
    },
    robots,
  };
}
