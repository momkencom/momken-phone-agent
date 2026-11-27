import type { Metadata } from "next";
import { LegalPage } from "@/components/marketing/legal-page";

import { siteUrl } from "@/lib/site-config";
export const metadata: Metadata = {
  title: "Terms of Service",
  description: "Terms for using Momken Phone Agent, its Android app, MCP service and device-control features.",
  alternates: { canonical: siteUrl("/terms") },
  robots: { index: process.env.SITE_INDEXING_ENABLED !== "false", follow: process.env.SITE_INDEXING_ENABLED !== "false" },
};

export default function TermsPage() {
  return <LegalPage
    title="Terms of Service | شروط الاستخدام"
    updated="Last updated: 27 November 2026 | آخر تحديث: 27 نوفمبر 2026"
    intro="By installing or using Momken Phone Agent, its website, MCP endpoint or connected services, you agree to these terms. If you do not agree, do not connect a device or enable device-control permissions. هذه الصفحة منشورة حالياً باللغة الإنجليزية، ويجب استكمال ترجمتها ومراجعتها قانونياً قبل الإطلاق العام."
    sections={[
      { title: "1. Service | الخدمة", paragraphs: [
        "Momken Phone Agent provides an Android companion app and MCP interface for authorized device inspection, app interaction, diagnostics, screen capture and testing workflows. Features depend on Android version, device manufacturer, enabled permissions, service availability and the capabilities of the MCP client.",
        "The service is a device-control bridge. It is not, by itself, a source-code editor, compiler, app-store publisher or guarantee that an AI agent can independently build or repair an application."
      ]},
      { title: "2. Authorization and device ownership | التفويض وملكية الجهاز", paragraphs: [
        "You must own the device or have explicit permission from its owner and any affected organization to pair it, inspect apps, capture its screen or execute actions. You are responsible for obtaining any required consent from people whose information may appear on the screen."
      ]},
      { title: "3. Permissions and AI actions | الصلاحيات وأفعال الذكاء الاصطناعي", paragraphs: [
        "You control pairing, MCP authorization scopes, Android Accessibility access, screen-capture consent and the device control mode. Full-control tools can perform actions such as tapping, typing, scrolling, opening apps and installing packages where Android allows them. Review tool requests and keep the device in read-only mode when interaction is not required.",
        "AI agents can make mistakes. You are responsible for reviewing actions, supervising workflows, checking the results and preventing access to sensitive accounts or data."
      ]},
      { title: "4. Acceptable use | الاستخدام المقبول", bullets: [
        "Do not use the service to access devices, accounts, apps or information without authorization.",
        "Do not use it for harassment, surveillance, fraud, credential theft, bypassing security controls or unlawful activity.",
        "Do not attempt to disrupt the service, evade permission checks or interfere with other users.",
        "Comply with applicable laws, platform terms, Android policies and third-party app terms."
      ]},
      { title: "5. Third-party services | خدمات الأطراف الثالثة", paragraphs: [
        "You may connect third-party AI clients, identity providers, development tools and Android applications. Those services are governed by their own terms and privacy policies. We are not responsible for their availability, decisions, content, data handling or retention."
      ]},
      { title: "6. Availability, warranties and liability | التوفر والمسؤولية", paragraphs: [
        "The service is provided on an evolving basis and may change, become unavailable or contain errors. To the extent permitted by law, the service is provided without warranties of uninterrupted operation, fitness for a particular purpose or error-free AI actions.",
        "To the extent permitted by law, Momken is not liable for indirect or consequential loss, data loss, device damage, actions performed by a connected AI client, or disclosure of information you choose to display during an authorized screen-sharing session. Nothing in these terms excludes liability that cannot lawfully be excluded."
      ]},
      { title: "7. Suspension and termination | الإيقاف والإنهاء", paragraphs: [
        "You may stop using the service, revoke a paired device and disable Android permissions at any time. We may suspend access where necessary to protect the service, comply with law or address abuse."
      ]},
      { title: "8. Changes and contact | التعديلات والتواصل", paragraphs: [
        "We may update these terms as the product evolves. Continued use after an update means you accept the revised terms. Questions can be sent to phone@momken.com through the support channel at https://phone.momken.com/support."
      ]}
    ]}
  />;
}
