import type { Metadata } from "next";
import Link from "next/link";
import { ContactLine, LegalPage } from "@/components/legal/LegalPage";
import { operatorName } from "@/lib/business";

export const metadata: Metadata = { title: "Terms of Service", alternates: { canonical: "/terms" } };

export default function TermsPage() {
  const op = operatorName();
  return (
    <LegalPage title="Terms of Service" intro={`These terms cover your use of the BuildCost Intelligence website and reports, run by ${op}.`}>
      <h2>1. What we provide</h2>
      <p>
        BuildCost Intelligence checks a contractor&apos;s construction quotation (bill of quantities) for a residential
        house against measurement rules based on BIS IS 1200 and against estimated city rates, and gives you a report.
        The 5-City Material Index shows estimated market price bands for common materials.
      </p>
      <h2>2. Reports are estimates, not engineering advice</h2>
      <p>
        Reports are produced automatically from the files and details you give us. They are a guide for discussing
        your quote, not a structural design, a site inspection, a valuation or professional engineering or
        architectural advice. Rates are estimates and real prices vary by supplier, quantity, season and site. Check
        any decision that affects safety or structure with a qualified engineer, and agree final prices in writing
        with your contractor.
      </p>
      <h2>3. Your account</h2>
      <p>
        You sign in with a Google account. Keep it secure, and give us files you have the right to share. Do not
        upload anything unlawful or anyone else&apos;s personal data that is not needed for the audit.
      </p>
      <h2>4. Fees and payment</h2>
      <p>
        Each assessment has a one-time fee based on the house&apos;s built-up area, shown on our{" "}
        <Link href="/#pricing">pricing section</Link> and again before you pay. Prices are in Indian rupees. Payments are
        processed by Razorpay; we never see or store your card or bank details. Refunds follow our{" "}
        <Link href="/refunds">Cancellation and Refund Policy</Link>.
      </p>
      <h2>5. Delivery</h2>
      <p>
        Reports are delivered online in your dashboard and as downloadable files. Nothing is shipped physically. See
        our <Link href="/shipping">Delivery Policy</Link>.
      </p>
      <h2>6. Your files and our content</h2>
      <p>
        You keep ownership of the files you upload. You allow us to process them only to produce your report and to
        keep the service working. The website, the software and the report format belong to us; you may use your
        reports for your own project and share them with your contractor, engineer or lender.
      </p>
      <h2>7. Limits on our liability</h2>
      <p>
        To the extent the law allows, our total liability for any claim about an assessment is limited to the fee
        you paid for it, and we are not liable for indirect losses such as construction delays or price changes.
        Nothing here limits rights you have under the Consumer Protection Act, 2019.
      </p>
      <h2>8. Changes and governing law</h2>
      <p>
        We may update these terms; the date at the top shows the latest version, and changes do not affect
        assessments already paid for. These terms are governed by the laws of India.
      </p>
      <h2>9. Contact</h2>
      <p>
        Write to <ContactLine /> or see our <Link href="/contact">Contact page</Link>.
      </p>
    </LegalPage>
  );
}
