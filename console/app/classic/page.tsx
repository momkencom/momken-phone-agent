import type { Metadata } from "next";
import { cookies } from "next/headers";
import { LandingPage } from "@/components/marketing/landing-page";

import { siteUrl } from "@/lib/site-config";
export const metadata: Metadata = {
  title: "Momken Phone — Original landing page",
  alternates: { canonical: siteUrl("/") },
  robots: { index: false, follow: true },
};

export default async function ClassicHomePage() {
  const cookieStore = await cookies();
  const initialLocale = cookieStore.get("momken-console-locale")?.value === "en" ? "en" : "ar";
  return <LandingPage initialLocale={initialLocale} />;
}
