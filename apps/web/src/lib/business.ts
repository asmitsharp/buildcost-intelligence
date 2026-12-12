// Business details shown on the policy and contact pages. Razorpay checks these pages before
// it activates live payments, so they come from the deployment's settings, never from code.
export const business = {
  brand: "BuildCost Intelligence",
  legalName: process.env.NEXT_PUBLIC_LEGAL_NAME || "",
  email: process.env.NEXT_PUBLIC_CONTACT_EMAIL || "",
  phone: process.env.NEXT_PUBLIC_CONTACT_PHONE || "",
  address: process.env.NEXT_PUBLIC_CONTACT_ADDRESS || "",
};

// Name used in legal text: the registered name when set, otherwise the brand.
export function operatorName(): string {
  return business.legalName ? `${business.legalName} (trading as ${business.brand})` : business.brand;
}

export const POLICY_UPDATED = "12 December 2026";
