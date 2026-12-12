import type { Metadata } from "next";
import { LegalPage } from "@/components/legal/LegalPage";
import { business, operatorName } from "@/lib/business";

export const metadata: Metadata = { title: "Contact Us", alternates: { canonical: "/contact" } };

export default function ContactPage() {
  return (
    <LegalPage title="Contact Us" intro="Questions about an assessment, a payment or your account? We reply within 2 working days.">
      <dl style={{ display: "grid", gridTemplateColumns: "max-content 1fr", gap: "10px 24px", margin: 0 }}>
        <dt><strong>Business</strong></dt>
        <dd style={{ margin: 0 }}>{operatorName()}</dd>
        {business.email ? (
          <>
            <dt><strong>Email</strong></dt>
            <dd style={{ margin: 0 }}><a href={`mailto:${business.email}`}>{business.email}</a></dd>
          </>
        ) : null}
        {business.phone ? (
          <>
            <dt><strong>Phone</strong></dt>
            <dd style={{ margin: 0 }}><a href={`tel:${business.phone.replace(/\s+/g, "")}`}>{business.phone}</a></dd>
          </>
        ) : null}
        {business.address ? (
          <>
            <dt><strong>Address</strong></dt>
            <dd style={{ margin: 0, whiteSpace: "pre-line" }}>{business.address}</dd>
          </>
        ) : null}
      </dl>
    </LegalPage>
  );
}
