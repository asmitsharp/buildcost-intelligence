"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useRef, useState } from "react";
import { fetchAuthConfig, loginWithDevGoogle, loginWithGoogleToken } from "@/lib/api";
import { setAuthSession } from "@/lib/auth";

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
            router.push("/dashboard");
          } catch (err) {
            setError(err instanceof Error ? err.message : "Google Sign-In failed");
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
      router.push("/dashboard");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Local dev sign-in failed");
    } finally {
      setBusy(false);
    }
  }

  return (
    <div style={{ maxWidth: 460, margin: "36px auto" }} className="animate-fade-up">
      <div className="card" style={{ padding: 32 }}>
        <span className="section-kicker">Customer Account</span>
        <h1 style={{ margin: "0 0 8px", fontSize: 26, color: "var(--navy)" }}>
          Sign in with Google
        </h1>
        <p className="muted" style={{ margin: "0 0 22px", fontSize: 14.5 }}>
          Keep your BOQ audits, 5-file deliverable packs, and payment receipts private to your Google account.
        </p>

        {error && <div className="alert alert-error">{error}</div>}

        {loading ? (
          <div className="muted" style={{ fontSize: 14 }}>Checking sign-in configuration...</div>
        ) : googleClientId ? (
          <div style={{ display: "flex", flexDirection: "column", alignItems: "center", gap: 12, padding: "12px 0" }}>
            <div ref={googleBtnRef} />
            {busy && <div className="muted" style={{ fontSize: 13 }}>Signing you in...</div>}
          </div>
        ) : devEnabled ? (
          <div>
            <div className="alert alert-info" style={{ fontSize: 13 }}>
              <strong>Local Dev Mode:</strong> Set <code className="mono">GOOGLE_CLIENT_ID</code> on the Go API to
              enable live Google Sign-In. Meanwhile, you can sign in locally below to test private project ownership.
            </div>
            <form onSubmit={handleDevSubmit}>
              <div className="field">
                <label htmlFor="dev-email">Google Email (Local Dev)</label>
                <input
                  id="dev-email"
                  type="email"
                  value={devEmail}
                  onChange={(e) => setDevEmail(e.target.value)}
                  required
                />
              </div>
              <div className="field">
                <label htmlFor="dev-name">Full Name</label>
                <input
                  id="dev-name"
                  value={devName}
                  onChange={(e) => setDevName(e.target.value)}
                  required
                />
              </div>
              <button type="submit" className="btn btn-navy" style={{ width: "100%" }} disabled={busy}>
                {busy ? "Signing in..." : "Continue with Google (Local Dev)"}
              </button>
            </form>
          </div>
        ) : (
          <div className="alert alert-warn">
            Google Sign-In is not configured yet. Please set <code className="mono">GOOGLE_CLIENT_ID</code>.
          </div>
        )}

        <div style={{ marginTop: 20, paddingTop: 16, borderTop: "1px solid var(--border)", fontSize: 13 }} className="muted">
          Just browsing material rates?{" "}
          <Link href="/market" style={{ color: "var(--brand)", fontWeight: 600 }}>
            View 5-City Material Index →
          </Link>
        </div>
      </div>
    </div>
  );
}
