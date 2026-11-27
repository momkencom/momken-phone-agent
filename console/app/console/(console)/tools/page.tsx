"use client";

import { useConsole } from "@/components/console/locale-provider";
import { ToolExplorer } from "@/components/console/tool-explorer";
import { AndroidWorkflowRunner } from "@/components/console/android-workflow-runner";

export default function ToolsPage() {
  const { locale } = useConsole();
  const ar = locale === "ar";
  return <div className="space-y-6"><div><h1 className="text-2xl font-bold tracking-tight">{ar ? "أدوات التحكم" : "Control tools"}</h1><p className="mt-2 text-sm text-muted-foreground">{ar ? "استكشف أدوات MCP المتاحة، وتأكد من صلاحيات الهاتف قبل تشغيلها." : "Explore available MCP tools and review phone permissions before running them."}</p></div><AndroidWorkflowRunner /><ToolExplorer /></div>;
}
