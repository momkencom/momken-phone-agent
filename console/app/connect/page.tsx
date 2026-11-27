import type { Metadata } from "next";
import { ConnectPageContent } from "./connect-page-content";

export const metadata: Metadata = {
  title: "Connect an MCP client | Momken Phone",
  description: "Set up Momken Phone as a remote MCP server in ChatGPT, Claude, Cursor, Claude Code, or another compatible MCP client.",
  alternates: { canonical: "/connect" },
};

export default function ConnectPage() {
  return <ConnectPageContent />;
}
