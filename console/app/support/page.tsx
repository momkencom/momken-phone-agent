import type { Metadata } from "next";
import { LegalPage } from "@/components/marketing/legal-page";

import { siteUrl } from "@/lib/site-config";
export const metadata: Metadata = {
  title: "Support",
  description: "Troubleshooting and help for Momken Phone Agent Android, device pairing, MCP connection, permissions and screen sharing.",
  alternates: { canonical: siteUrl("/support") },
  robots: { index: process.env.SITE_INDEXING_ENABLED !== "false", follow: process.env.SITE_INDEXING_ENABLED !== "false" },
};

export default function SupportPage() {
  return <LegalPage
    title="Support | الدعم الفني"
    updated="Momken Phone Agent — Help Center"
    intro="Use this page to diagnose common connection and Android permission issues. For safety, never send passwords, access tokens, device pairing codes or private screen captures when requesting help."
    sections={[
      { title: "Device pairing", paragraphs: [
        "Confirm that the phone has internet access, the configured service endpoint is reachable, and the pairing request is approved by the intended account. If a pairing code expires, cancel the old request and start a new one."
      ]},
      { title: "MCP connection", paragraphs: [
        "Check that the MCP client supports remote MCP over HTTPS and OAuth authorization, and that the correct production or development endpoint has been configured. Re-authorize the MCP client if its access grant has expired."
      ]},
      { title: "Accessibility and interaction", paragraphs: [
        "If screen text or UI actions are unavailable, open Android Settings → Accessibility → Installed apps and confirm Momken Phone Agent Accessibility is enabled. Android manufacturers may use different menu names. Disable and re-enable the service if Android reports it as disconnected."
      ]},
      { title: "Screen sharing", paragraphs: [
        "Start screen sharing from the app and approve Android's system prompt. Keep the app's foreground service notification visible. Android can stop screen capture when the user ends the session, the system revokes the projection, or the device enters certain restricted states."
      ]},
      { title: "Diagnostics to collect", bullets: [
        "App version and Android version.",
        "Phone manufacturer and model.",
        "Whether device pairing and MCP authorization succeed.",
        "The exact error message with all secrets, tokens, pairing codes and personal data removed.",
        "Whether the issue affects read-only tools, full-control tools, or screen sharing only."
      ]},
      { title: "Contact and service status", paragraphs: [
        "For product support, contact phone@momken.com. Include the app version, Android version and a description of the issue. Never send passwords, OAuth tokens, pairing codes, private messages or unredacted screen captures. Support requests are handled by email; response times are not guaranteed."
      ]}
    ]}
  />;
}
