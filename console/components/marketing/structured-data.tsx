import { siteBaseUrl } from "@/lib/site-config";

const graph = {
  "@context": "https://schema.org",
  "@graph": [
    {
      "@type": "Organization",
      "@id": `${siteBaseUrl}/#organization`,
      name: "Momken",
      url: `${siteBaseUrl}/`,
      logo: `${siteBaseUrl}/brand/mark.svg`,
    },
    {
      "@type": "SoftwareApplication",
      "@id": `${siteBaseUrl}/#software`,
      name: "Momken Phone",
      url: `${siteBaseUrl}/`,
      applicationCategory: "DeveloperApplication",
      operatingSystem: "Android",
      inLanguage: ["ar", "en"],
      description: "Connect ChatGPT, Claude and MCP-compatible AI agents to a real Android phone. Inspect apps, interact with the device and test workflows using enabled tools and Android permissions.",
      featureList: [
        "MCP tools for supported AI agents",
        "Real Android device inspection and interaction",
        "Permission-aware screen sharing with Android approval",
        "App launch, installation and testing workflows",
      ],
      publisher: { "@id": `${siteBaseUrl}/#organization` },
    },
    {
      "@type": "WebPage",
      "@id": `${siteBaseUrl}/#webpage`,
      name: "Momken Phone — AI agents on a real Android device",
      url: `${siteBaseUrl}/`,
      description: "Connect MCP-compatible AI agents to a real Android phone for app inspection and real-device testing.",
      isPartOf: { "@id": `${siteBaseUrl}/#website` },
      about: { "@id": `${siteBaseUrl}/#software` },
      inLanguage: ["ar", "en"],
    },
    {
      "@type": "WebSite",
      "@id": `${siteBaseUrl}/#website`,
      name: "Momken Phone",
      url: `${siteBaseUrl}/`,
      publisher: { "@id": `${siteBaseUrl}/#organization` },
      inLanguage: ["ar", "en"],
    },
  ],
};

export function MarketingStructuredData() {
  const serialized = JSON.stringify(graph).replace(/</g, "\\u003c");
  return <script type="application/ld+json" dangerouslySetInnerHTML={{ __html: serialized }} />;
}
