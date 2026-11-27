const graph = {
  "@context": "https://schema.org",
  "@graph": [
    {
      "@type": "Organization",
      "@id": "https://phone.momken.com/#organization",
      name: "Momken",
      url: "https://phone.momken.com/",
      logo: "https://phone.momken.com/brand/mark.svg",
    },
    {
      "@type": "SoftwareApplication",
      "@id": "https://phone.momken.com/#software",
      name: "Momken Phone",
      url: "https://phone.momken.com/",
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
      publisher: { "@id": "https://phone.momken.com/#organization" },
    },
    {
      "@type": "WebPage",
      "@id": "https://phone.momken.com/#webpage",
      name: "Momken Phone — AI agents on a real Android device",
      url: "https://phone.momken.com/",
      description: "Connect MCP-compatible AI agents to a real Android phone for app inspection and real-device testing.",
      isPartOf: { "@id": "https://phone.momken.com/#website" },
      about: { "@id": "https://phone.momken.com/#software" },
      inLanguage: ["ar", "en"],
    },
    {
      "@type": "WebSite",
      "@id": "https://phone.momken.com/#website",
      name: "Momken Phone",
      url: "https://phone.momken.com/",
      publisher: { "@id": "https://phone.momken.com/#organization" },
      inLanguage: ["ar", "en"],
    },
  ],
};

export function MarketingStructuredData() {
  const serialized = JSON.stringify(graph).replace(/</g, "\\u003c");
  return <script type="application/ld+json" dangerouslySetInnerHTML={{ __html: serialized }} />;
}
