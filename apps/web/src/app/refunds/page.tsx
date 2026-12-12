import type { Metadata } from "next";
import { ContactLine, LegalPage } from "@/components/legal/LegalPage";

export const metadata: Metadata = { title: "Cancellation and Refund Policy", alternates: { canonical: "/refunds" } };

export default function RefundsPage() {
  return (
    <LegalPage title="Cancellation and Refund Policy" intro="Each assessment is a one-time payment for a digital report.">
      <h2>Full refund</h2>
      <p>You get a full refund when:</p>
      <ul>
        <li>you cancel before your report starts being generated;</li>
        <li>we cannot read or process the files you uploaded and you choose not to upload new ones;</li>
        <li>your report is not delivered within 48 hours of payment;</li>
        <li>you were charged twice or charged the wrong amount.</li>
      </ul>
      <h2>After delivery</h2>
      <p>
        Once a report has been delivered, the fee is not refundable, because the work has been done. If the report has
        a mistake caused by our system, tell us and we will fix it and send a corrected report free of charge. Every
        paid assessment also includes one free re-run within 48 hours of delivery if your contractor revises the quote.
      </p>
      <h2>How to ask</h2>
      <p>
        Write to <ContactLine /> with the email you signed in with and your payment reference. We reply within 2
        working days.
      </p>
      <h2>When the money arrives</h2>
      <p>
        Approved refunds are sent back to the original payment method through Razorpay within 5 to 7 working days.
        Your bank may take a few more days to show it.
      </p>
    </LegalPage>
  );
}
