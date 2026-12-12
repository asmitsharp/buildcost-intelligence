import Link from "next/link";
import { POLICY_UPDATED, business } from "@/lib/business";

export function LegalPage({ title, intro, children }: { title: string; intro?: string; children: React.ReactNode }) {
  return (
    <article className="section" style={{ maxWidth: 820, margin: "0 auto" }}>
      <div className="section-header" style={{ textAlign: "left" }}>
        <span className="section-kicker">Last updated {POLICY_UPDATED}</span>
        <h1 style={{ marginTop: 8 }}>{title}</h1>
        {intro ? <p>{intro}</p> : null}
      </div>
      <div className="card legal-body" style={{ lineHeight: 1.7 }}>
        {children}
      </div>
      <p className="muted" style={{ marginTop: 20, fontSize: 14 }}>
        Questions about this page? <Link href="/contact">Contact us</Link>
        {business.email ? (
          <>
            {" "}or write to <a href={`mailto:${business.email}`}>{business.email}</a>
          </>
        ) : null}
        .
      </p>
    </article>
  );
}

export function ContactLine() {
  return (
    <>
      {business.email ? <a href={`mailto:${business.email}`}>{business.email}</a> : "the email address on our Contact page"}
    </>
  );
}
