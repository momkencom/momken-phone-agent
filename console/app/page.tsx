import { AIAgentLandingPage } from "@/components/marketing/ai-agent-landing-page";
import { MarketingStructuredData } from "@/components/marketing/structured-data";

export default function HomePage() {
  return (<>
    <MarketingStructuredData />
    <AIAgentLandingPage initialLocale="ar" />
  </>);
}
