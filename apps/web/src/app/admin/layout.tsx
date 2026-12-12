import Link from "next/link";

export default function AdminLayout({ children }: { children: React.ReactNode }) {
  return (
    <div className="admin-shell">
      <header className="admin-topbar">
        <div style={{ display: "flex", alignItems: "center", gap: 12 }}>
          <span
            style={{
              background: "#dc2626",
              color: "#ffffff",
              fontWeight: 800,
              fontSize: 11,
              padding: "4px 8px",
              borderRadius: 6,
              letterSpacing: "0.06em",
            }}
          >
            INTERNAL OPS
          </span>
          <strong>BuildCost Intelligence — Founder Admin Console</strong>
        </div>
        <Link href="/" style={{ fontSize: 13, color: "#94a3b8" }}>
          ← Return to Public Site
        </Link>
      </header>
      <main className="container" style={{ paddingTop: 28, paddingBottom: 64 }}>
        {children}
      </main>
    </div>
  );
}
