import type { Metadata } from "next";
import { FAQS } from "@/components/landing/content";
import { LandingBody } from "@/components/landing/LandingBody";

export const metadata: Metadata = {
  title: "BuildCost | Find out if your house construction quote is fair",
  description:
    "Upload your contractor's quote. BuildCost checks every rate against your city's prices and every quantity against your house, and tells you what to ask before you sign. From ₹1,299, with a full refund if your report isn't delivered within 48 hours.",
  keywords: [
    "house construction quote check",
    "contractor quote verification India",
    "construction cost check Varanasi Patna Lucknow Delhi Gurgaon",
    "thekedar quotation check",
    "construction material prices",
  ],
  alternates: { canonical: "/" },
  openGraph: {
    title: "BuildCost: find out if your construction quote is fair",
    description:
      "An independent check of your contractor's quote, with the money at risk and the questions to ask before you sign.",
    type: "website",
  },
};

export default function LandingPage() {
  const jsonLd = {
    "@context": "https://schema.org",
    "@graph": [
      {
        "@type": "Organization",
        name: "BuildCost",
        description:
          "An independent check of house construction quotes in India.",
        areaServed: ["Varanasi", "Patna", "Lucknow", "Delhi", "Gurgaon"],
      },
      {
        "@type": "SoftwareApplication",
        name: "BuildCost quote check",
        applicationCategory: "BusinessApplication",
        operatingSystem: "Web",
        offers: {
          "@type": "AggregateOffer",
          priceCurrency: "INR",
          lowPrice: "1299",
          highPrice: "7499",
        },
      },
      {
        "@type": "FAQPage",
        mainEntity: FAQS.map((item) => ({
          "@type": "Question",
          name: item.q.en,
          acceptedAnswer: { "@type": "Answer", text: item.a.en },
        })),
      },
    ],
  };

  return (
    <>
      <script type="application/ld+json" dangerouslySetInnerHTML={{ __html: JSON.stringify(jsonLd) }} />
      <LandingBody />
    </>
  );
}
