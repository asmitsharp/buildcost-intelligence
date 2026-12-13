"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useRef, useState } from "react";
import { fetchAuthConfig, loginWithDevGoogle, loginWithGoogleToken } from "@/lib/api";
import { setAuthSession } from "@/lib/auth";
import { useLang } from "@/lib/i18n";

// Only same-site paths are allowed as the place to return to after signing in.
function safeNext(): string {
  if (typeof window === "undefined") return "/dashboard";
  const next = new URLSearchParams(window.location.search).get("next") || "";
  return next.startsWith("/") && !next.startsWith("//") ? next : "/dashboard";
}

declare global {
  interface Window {
    google?: {
      accounts?: {
        id?: {
          initialize: (opts: {
            client_id: string;
            callback: (resp: { credential?: string }) => void;
          }) => void;
          renderButton: (el: HTMLElement, opts: Record<string, unknown>) => void;
        };
      };
    };
  }
}

export default function LoginPage() {
  const router = useRouter();
  const { t } = useLang();
  const googleBtnRef = useRef<HTMLDivElement>(null);

  const [googleClientId, setGoogleClientId] = useState("");
  const [devEnabled, setDevEnabled] = useState(false);
  const [devEmail, setDevEmail] = useState("homeowner@example.com");
  const [devName, setDevName] = useState("Homeowner Demo");
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    fetchAuthConfig()
      .then((cfg) => {
        const cid = cfg.google_client_id || process.env.NEXT_PUBLIC_GOOGLE_CLIENT_ID || "";
        setGoogleClientId(cid);
        setDevEnabled(cfg.dev_login_enabled);
      })
      .catch(() => {
        setDevEnabled(true);
      })
      .finally(() => setLoading(false));
  }, []);

  useEffect(() => {
    if (!googleClientId || !googleBtnRef.current) return;

    const initGoogle = () => {
      const g = window.google?.accounts?.id;
      if (!g || !googleBtnRef.current) return;
      g.initialize({
        client_id: googleClientId,
        callback: async (resp) => {
          if (!resp.credential) return;
          setBusy(true);
          setError(null);
          try {
            const session = await loginWithGoogleToken(resp.credential);
            setAuthSession(session.token, session.user);
            router.push(safeNext());
          } catch (err) {
            setError(t("Google sign-in didn't work. Please try again.", "Google से साइन इन नहीं हुआ। कृपया फिर कोशिश करें।") + (err instanceof Error ? ` (${err.message})` : ""));
          } finally {
            setBusy(false);
          }
        },
      });
      googleBtnRef.current.innerHTML = "";
      g.renderButton(googleBtnRef.current, {
        theme: "outline",
        size: "large",
        width: 320,
        text: "continue_with",
        shape: "pill",
      });
    };

    if (window.google?.accounts?.id) {
      initGoogle();
      return;
    }

    const script = document.createElement("script");
    script.src = "https://accounts.google.com/gsi/client";
    script.async = true;
    script.defer = true;
    script.onload = initGoogle;
    document.body.appendChild(script);
  }, [googleClientId, router]);

  async function handleDevSubmit(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError(null);
    try {
      const session = await loginWithDevGoogle(devEmail, devName);
      setAuthSession(session.token, session.user);
      router.push(safeNext());
    } catch (err) {
      setError(t("Test sign-in didn't work.", "टेस्ट साइन इन नहीं हुआ।") + (err instanceof Error ? ` (${err.message})` : ""));
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="narrow" style={{ maxWidth: 480 }}>
      <div className="panel">
        <h1 style={{ margin: "0 0 8px" }}>{t("Sign in", "साइन इन करें")}</h1>
        <p className="panel-lead">
          {t(
            "Sign in with your Google account so only you can see your files, reports and receipts.",
            "अपने Google खाते से साइन इन करें, ताकि आपकी फ़ाइलें, रिपोर्ट और रसीदें सिर्फ़ आप देख सकें।",
          )}
        </p>

        {error && (
          <div className="notice notice-error" role="alert">
            {error}
          </div>
        )}

        {loading ? (
          <p className="muted">{t("One moment…", "एक पल…")}</p>
        ) : googleClientId ? (
          <div style={{ display: "flex", flexDirection: "column", alignItems: "center", gap: 12, padding: "8px 0" }}>
            <div ref={googleBtnRef} />
            {busy && <p className="small muted">{t("Signing you in…", "साइन इन हो रहा है…")}</p>}
          </div>
        ) : devEnabled ? (
          <div>
            <div className="notice notice-info small">
              {t(
                "Test sign-in: Google sign-in isn't set up on this server yet, so you can sign in with any email to try the app.",
                "टेस्ट साइन इन: इस सर्वर पर Google साइन इन अभी सेट नहीं है, इसलिए ऐप आज़माने के लिए किसी भी ईमेल से साइन इन कर सकते हैं।",
              )}
            </div>
            <form onSubmit={handleDevSubmit}>
              <div className="field">
                <label htmlFor="dev-email">{t("Email", "ईमेल")}</label>
                <input id="dev-email" type="email" value={devEmail} onChange={(e) => setDevEmail(e.target.value)} required />
              </div>
              <div className="field">
                <label htmlFor="dev-name">{t("Your name", "आपका नाम")}</label>
                <input id="dev-name" value={devName} onChange={(e) => setDevName(e.target.value)} required />
              </div>
              <button type="submit" className="btn btn-primary btn-block" disabled={busy}>
                {busy ? t("Signing in…", "साइन इन हो रहा है…") : t("Sign in", "साइन इन करें")}
              </button>
            </form>
          </div>
        ) : (
          <div className="notice notice-warn">
            {t("Sign-in isn't available right now. Please try again later.", "साइन इन अभी उपलब्ध नहीं है। कृपया बाद में कोशिश करें।")}
          </div>
        )}

        <p className="small muted" style={{ marginTop: 20 }}>
          {t("Only looking at material prices?", "सिर्फ़ सामग्री के दाम देखने हैं?")}{" "}
          <Link href="/market">{t("See today's prices", "आज के दाम देखें")}</Link>
        </p>
      </div>
    </div>
  );
}
