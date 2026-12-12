import type { Metadata } from "next";
import { ContactLine, LegalPage } from "@/components/legal/LegalPage";
import { operatorName } from "@/lib/business";

export const metadata: Metadata = { title: "Privacy Policy", alternates: { canonical: "/privacy" } };

export default function PrivacyPage() {
  return (
    <LegalPage
      title="Privacy Policy"
      intro={`How ${operatorName()} collects and uses personal data, in line with the Digital Personal Data Protection Act, 2023.`}
    >
      <h2>What we collect</h2>
      <ul>
        <li>Your name, email address and profile picture from Google when you sign in.</li>
        <li>The files you upload (quotations, drawings) and the house details you enter, such as city, area and floors.</li>
        <li>Payment records from Razorpay: amount, status and order and payment references. We never receive your card, UPI or bank details.</li>
        <li>Basic technical logs (time, page, error) needed to run and protect the service.</li>
      </ul>
      <h2>Why we use it</h2>
      <p>
        To sign you in, produce and deliver your reports, take payment and issue invoices, answer support requests,
        and keep the service secure. We do not sell your data and we do not share your files with contractors,
        suppliers or advertisers.
      </p>
      <h2>Who processes it for us</h2>
      <ul>
        <li>Google, for sign-in.</li>
        <li>Razorpay, for payments.</li>
        <li>Cloudflare, for hosting traffic and storing uploaded files and reports.</li>
      </ul>
      <h2>Where it is stored and for how long</h2>
      <p>
        Account data and files are kept while your account is active so you can download your reports again.
        Payment and invoice records are kept as long as tax law requires. When you ask us to delete your account, we
        delete your files and personal details within 30 days, except records the law requires us to keep.
      </p>
      <h2>Cookies and local storage</h2>
      <p>
        We store a sign-in session in your browser so you stay signed in. We do not use advertising cookies.
      </p>
      <h2>Your rights</h2>
      <p>
        You can ask to see, correct or delete your personal data, or withdraw consent, by writing to <ContactLine />.
        That address is also our contact for grievances; we reply within 7 days.
      </p>
    </LegalPage>
  );
}
