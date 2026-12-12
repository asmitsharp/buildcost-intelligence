import type { MetadataRoute } from "next";

export default function sitemap(): MetadataRoute.Sitemap {
  const siteUrl = process.env.NEXT_PUBLIC_SITE_URL || "https://buildcost.in";
  const now = new Date();
  return [
    { url: `${siteUrl}/`, lastModified: now, changeFrequency: "weekly", priority: 1.0 },
    { url: `${siteUrl}/market`, lastModified: now, changeFrequency: "daily", priority: 0.9 },
    { url: `${siteUrl}/start`, lastModified: now, changeFrequency: "monthly", priority: 0.8 },
    ...["/terms", "/privacy", "/refunds", "/shipping", "/contact"].map((path) => ({
      url: `${siteUrl}${path}`,
      lastModified: now,
      changeFrequency: "yearly" as const,
      priority: 0.3,
    })),
  ];
}
