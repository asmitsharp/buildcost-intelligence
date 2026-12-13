"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { logoutUser } from "@/lib/api";
import { getStoredUser, type AuthUser } from "@/lib/auth";
import { useLang } from "@/lib/i18n";

function LanguageToggle() {
  const { lang, setLang } = useLang();
  return (
    <div className="lang-toggle" role="group" aria-label="Language / भाषा">
      <button type="button" aria-pressed={lang === "en"} onClick={() => setLang("en")}>
        English
      </button>
      <button type="button" aria-pressed={lang === "hi"} onClick={() => setLang("hi")} lang="hi">
        हिंदी
      </button>
    </div>
  );
}

export function PublicShell({ children }: { children: React.ReactNode }) {
  const pathname = usePathname() || "";
  const router = useRouter();
  const { t } = useLang();
  const [user, setUser] = useState<AuthUser | null>(null);
  const [menuOpen, setMenuOpen] = useState(false);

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

  // Close the phone menu whenever the page changes.
  useEffect(() => {
    setMenuOpen(false);
  }, [pathname]);

  if (pathname.startsWith("/admin")) {
    return <>{children}</>;
  }

  async function handleSignOut() {
    await logoutUser();
    setUser(null);
    setMenuOpen(false);
    router.push("/");
  }

  const links = (
    <>
      <Link href="/#sample">{t("Sample report", "नमूना रिपोर्ट")}</Link>
      <Link href="/#price">{t("Price", "कीमत")}</Link>
      <Link href="/market">{t("Material prices", "सामग्री के भाव")}</Link>
      <Link href="/dashboard">{t("My checks", "मेरी जाँचें")}</Link>
      {user ? (
        <button type="button" onClick={handleSignOut} className="btn-quiet" style={{ background: "none", border: 0, cursor: "pointer", padding: 0 }} title={user.email}>
          {t("Sign out", "साइन आउट")}
        </button>
      ) : (
        <Link href="/login">{t("Sign in", "साइन इन")}</Link>
      )}
    </>
  );

  return (
    <>
      <header className="site-header">
        <div className="container header-inner">
          <Link href="/" className="brand" aria-label="BuildCost home">
            <span className="brand-mark" aria-hidden="true" />
            <span>BuildCost</span>
          </Link>
          <nav className="nav-desktop" aria-label={t("Main", "मुख्य")}>
            {links}
            <LanguageToggle />
            <Link href="/start" className="btn btn-primary btn-small">
              {t("Check my quote", "मेरा कोटेशन जाँचें")}
            </Link>
          </nav>
          <div className="header-tools" style={{ display: "flex" }}>
            <button
              type="button"
              className="menu-toggle"
              aria-expanded={menuOpen}
              aria-controls="mobile-menu"
              onClick={() => setMenuOpen((open) => !open)}
            >
              {menuOpen ? t("Close", "बंद करें") : t("Menu", "मेन्यू")}
            </button>
          </div>
        </div>
        {menuOpen && (
          <div className="mobile-menu" id="mobile-menu">
            <div className="container">
              <nav aria-label={t("Main", "मुख्य")}>
                {links}
                <Link href="/start" className="btn btn-primary btn-block">
                  {t("Check my quote", "मेरा कोटेशन जाँचें")}
                </Link>
              </nav>
              <div style={{ marginTop: 16 }}>
                <LanguageToggle />
              </div>
            </div>
          </div>
        )}
      </header>
      <main className="container page">{children}</main>
      <footer className="site-footer">
        <div className="container footer-grid">
          <div>
            <p>
              <strong>BuildCost</strong>
            </p>
            <p>
              {t(
                "An independent check of house construction quotes. We don't sell materials and take no commission from contractors.",
                "मकान बनाने के कोटेशन की स्वतंत्र जाँच। हम सामग्री नहीं बेचते और ठेकेदारों से कोई कमीशन नहीं लेते।",
              )}
            </p>
            <p>{t("Varanasi, Patna, Lucknow, Delhi and Gurgaon", "वाराणसी, पटना, लखनऊ, दिल्ली और गुड़गाँव")}</p>
          </div>
          <nav aria-label={t("Policies", "नीतियाँ")}>
            <Link href="/terms">{t("Terms", "शर्तें")}</Link>
            <Link href="/privacy">{t("Privacy", "गोपनीयता")}</Link>
            <Link href="/refunds">{t("Refunds", "रिफ़ंड")}</Link>
            <Link href="/shipping">{t("Delivery", "डिलीवरी")}</Link>
            <Link href="/contact">{t("Contact", "संपर्क")}</Link>
          </nav>
        </div>
      </footer>
    </>
  );
}
