import type { Metadata } from "next";
import { PublicShell } from "@/components/PublicShell";
import "./globals.css";

const siteUrl = process.env.NEXT_PUBLIC_SITE_URL || "https://buildcost.in";

export const metadata: Metadata = {
  metadataBase: new URL(siteUrl),
  title: {
    default: "BuildCost Intelligence | House Construction Quote Audit & 5-City Material Index",
    template: "%s | BuildCost Intelligence",
  },
  description:
    "Independent BIS IS 1200 construction BOQ audit and 5-city estimated material price index across Varanasi, Patna, Lucknow, Delhi, and Gurgaon.",
  openGraph: {
    siteName: "BuildCost Intelligence",
    locale: "en_IN",
    type: "website",
  },
  twitter: {
    card: "summary_large_image",
  },
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body>
        <PublicShell>{children}</PublicShell>
      </body>
    </html>
  );
}
