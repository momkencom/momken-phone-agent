import type { Metadata } from "next";
import { cookies } from "next/headers";
import { AIAgentLandingPage } from "@/components/marketing/ai-agent-landing-page";

import { siteUrl } from "@/lib/site-config";
export const metadata: Metadata = {
  title: { absolute: "Connect AI Agents to Your Android Phone | Momken Phone" },
  description: "Connect ChatGPT, Claude and MCP-compatible AI agents to a real Android phone. Explore apps, interact with the device, install builds and test real user experiences.",
  keywords: [
    "AI agent Android phone", "MCP Android", "ChatGPT Android device control",
    "ربط الذكاء الاصطناعي بالهاتف", "وكيل ذكاء اصطناعي أندرويد", "اختبار التطبيقات على هاتف حقيقي",
    "Claude MCP Android", "AI mobile app testing", "real device testing",
    "Android automation", "MCP server for Android", "AI app development testing",
  ],
  alternates: { canonical: siteUrl("/") },
  openGraph: {
    type: "website",
    title: "Connect AI Agents to Your Android Phone | Momken Phone",
    description: "Give MCP-compatible AI agents a way to see and interact with a real Android device.",
    url: siteUrl("/"),
    siteName: "Momken Phone",
    images: ["/brand/opengraph-1200x630.png"],
  },
  twitter: {
    card: "summary_large_image",
    title: "Connect AI Agents to Your Android Phone | Momken Phone",
    description: "Connect ChatGPT, Claude and MCP-compatible agents to a real Android phone.",
    images: ["/brand/opengraph-1200x630.png"],
  },
};

const structuredData = {
  "@context": "https://schema.org",
  "@type": "SoftwareApplication",
  name: "Momken Phone",
  applicationCategory: "DeveloperApplication",
  operatingSystem: "Android",
  description: "An MCP-connected Android device agent bridge for AI-assisted app development, device interaction, diagnostics and real-device testing.",
  url: siteUrl("/"),
  featureList: [
    "MCP connectivity for compatible AI agents",
    "Android app discovery and device interaction",
    "Real-device user interface testing",
    "App installation and workflow verification when connected development tools are available",
    "Permission-aware device diagnostics and screen sharing",
  ],
};

export default async function AIAgentPage() {
  const cookieStore = await cookies();
  const initialLocale = cookieStore.get("momken-console-locale")?.value === "en" ? "en" : "ar";
  return (
    <>
      <script type="application/ld+json" dangerouslySetInnerHTML={{ __html: JSON.stringify(structuredData).replace(/</g, "\\u003c") }} />
      <AIAgentLandingPage initialLocale={initialLocale} />
    </>
  );
}
