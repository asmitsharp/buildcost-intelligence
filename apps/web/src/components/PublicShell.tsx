"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { logoutUser } from "@/lib/api";
import { getStoredUser, type AuthUser } from "@/lib/auth";

export function PublicShell({ children }: { children: React.ReactNode }) {
  const pathname = usePathname() || "";
  const router = useRouter();
  const [user, setUser] = useState<AuthUser | null>(null);

  useEffect(() => {
    const sync = () => setUser(getStoredUser());
    sync();
    window.addEventListener("buildcost-auth-changed", sync);
    window.addEventListener("storage", sync);
    return () => {
      window.removeEventListener("buildcost-auth-changed", sync);
      window.removeEventListener("storage", sync);
    };
  }, []);

  if (pathname.startsWith("/admin")) {
    return <>{children}</>;
  }

  async function handleSignOut() {
    await logoutUser();
    setUser(null);
    router.push("/");
  }

  return (
    <>
      <header className="topbar">
        <div className="container topbar-inner">
          <Link href="/" className="brand">
            <span className="brand-mark">BC</span>
            <span>
              <strong>BuildCost</strong> Intelligence
            </span>
          </Link>
          <nav className="nav-links" aria-label="Primary Navigation">
            <Link href="/market">5-City Material Index</Link>
            <Link href="/#how-it-works">How It Works</Link>
            <Link href="/#pricing">Pricing</Link>
            <Link href="/dashboard">My Assessments</Link>
            {user ? (
              <button
                type="button"
                onClick={handleSignOut}
                className="btn"
                style={{ padding: "7px 13px", fontSize: 13 }}
                title={`Signed in as ${user.email}`}
              >
                {user.full_name.split(" ")[0]} · Sign Out
              </button>
            ) : (
              <Link href="/login">Sign In</Link>
            )}
            <Link href="/start" className="nav-cta">
              Start Audit
            </Link>
          </nav>
        </div>
      </header>
      <main className="container main-content">{children}</main>
      <footer className="site-footer">
        <div className="container footer-grid">
          <div>
            <strong style={{ color: "var(--navy)" }}>BuildCost Intelligence</strong> — Independent Indian Residential Construction Cost Audit &amp; IS 1200 BOQ Engine.
          </div>
          <div>
            Launch Cities: Varanasi · Patna · Lucknow · Delhi · Gurgaon · Zero Contractor Commissions
          </div>
          <nav aria-label="Policies" style={{ display: "flex", flexWrap: "wrap", gap: "6px 16px", fontSize: 14 }}>
            <Link href="/#pricing">Pricing</Link>
            <Link href="/terms">Terms</Link>
            <Link href="/privacy">Privacy</Link>
            <Link href="/refunds">Refunds</Link>
            <Link href="/shipping">Delivery</Link>
            <Link href="/contact">Contact</Link>
          </nav>
        </div>
      </footer>
    </>
  );
}
