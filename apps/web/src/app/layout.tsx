import type { Metadata, Viewport } from "next";
import { Kalam, Mukta } from "next/font/google";
import { PublicShell } from "@/components/PublicShell";
import { LanguageProvider } from "@/lib/i18n";
import "./globals.css";

const siteUrl = process.env.NEXT_PUBLIC_SITE_URL || "https://buildcost.in";

// Mukta covers English and Hindi in one family; Kalam is the pen used for notes on the quote.
const mukta = Mukta({
  subsets: ["latin", "devanagari"],
  weight: ["400", "600", "700", "800"],
  display: "swap",
  variable: "--font-mukta",
});

const kalam = Kalam({
  subsets: ["latin", "devanagari"],
  weight: ["400"],
  display: "swap",
  variable: "--font-kalam",
});

export const metadata: Metadata = {
  metadataBase: new URL(siteUrl),
  title: {
    default: "BuildCost | Find out if your house construction quote is fair",
    template: "%s | BuildCost",
  },
  description:
    "Upload your contractor's quote. BuildCost checks every rate against your city's prices and every quantity against your house, and tells you what to ask before you sign. Varanasi, Patna, Lucknow, Delhi and Gurgaon.",
  openGraph: {
    siteName: "BuildCost",
    locale: "en_IN",
    type: "website",
  },
  twitter: {
    card: "summary_large_image",
  },
};

export const viewport: Viewport = {
  width: "device-width",
  initialScale: 1,
  themeColor: "#ecede8",
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en" className={`${mukta.variable} ${kalam.variable}`}>
      <body>
        <LanguageProvider>
          <PublicShell>{children}</PublicShell>
        </LanguageProvider>
      </body>
    </html>
  );
}
