import type { Metadata } from "next";
import { ContactLine, LegalPage } from "@/components/legal/LegalPage";

export const metadata: Metadata = { title: "Delivery Policy", alternates: { canonical: "/shipping" } };

export default function ShippingPage() {
  return (
    <LegalPage title="Shipping and Delivery Policy" intro="BuildCost Intelligence sells digital reports only. Nothing is shipped physically.">
      <h2>How you receive your report</h2>
      <p>
        After payment and file checks, your report is generated online and appears in <strong>My Assessments</strong>,
        where you can download the report files at any time while your account is active.
      </p>
      <h2>How long it takes</h2>
      <p>
        Most reports are ready within minutes. If yours is not delivered within 48 hours of payment, you can ask for a
        full refund under our Cancellation and Refund Policy.
      </p>
      <h2>Problems</h2>
      <p>
        If a report does not appear or a download fails, write to <ContactLine />.
      </p>
    </LegalPage>
  );
}
