/** Format numeric string or number in Indian Lakhs/Crores currency notation (en-IN). */
export function formatINR(amount: string | number | undefined): string {
  if (amount === undefined || amount === null || amount === "") {
    return "₹0.00";
  }
  const num = typeof amount === "string" ? Number(amount) : amount;
  if (Number.isNaN(num)) {
    return `₹${amount}`;
  }
  return new Intl.NumberFormat("en-IN", {
    style: "currency",
    currency: "INR",
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  }).format(num);
}

/** Compute SHA-256 lowercase hex digest of a browser File via WebCrypto. */
export async function sha256Hex(file: File): Promise<string> {
  const buf = await file.arrayBuffer();
  const digest = await crypto.subtle.digest("SHA-256", buf);
  return Array.from(new Uint8Array(digest))
    .map((b) => b.toString(16).padStart(2, "0"))
    .join("");
}

/** Resolve built-up area slab label preview matching DEC-01 rules. */
export function previewAreaSlab(sqft: number): string {
  if (!Number.isFinite(sqft) || sqft <= 0) return "Enter area";
  if (sqft <= 1500) return "Up to 1,500 sq ft";
  if (sqft <= 3000) return "1,501 – 3,000 sq ft";
  if (sqft <= 5000) return "3,001 – 5,000 sq ft";
  return "> 5,000 sq ft (Base + ₹1.50/sq ft)";
}
