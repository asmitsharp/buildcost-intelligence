package billing_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/buildcost/api/internal/billing"
	"github.com/buildcost/api/internal/calc/decimalx"
)

func TestAreaSlabsAndConfigurableGSTToggle(t *testing.T) {
	cfg := billing.DefaultSettings() // GST disabled by default (DEC-03)

	// Slab 1 (<=1500) with GST OFF -> BILL_OF_SUPPLY, 0 tax
	q1, err := billing.CalculateServiceQuote(cfg, decimalx.D("1450"), "TIER_2_ARCH_QTY", "09")
	if err != nil {
		t.Fatal(err)
	}
	if q1.AreaSlab != billing.SlabUpTo1500 || q1.DocumentKind != "BILL_OF_SUPPLY" || !q1.TotalGSTINR.IsZero() {
		t.Fatalf("unexpected non-GST quote: %+v", q1)
	}
	if !q1.TotalFeeINR.Equal(decimalx.D("2499.00")) {
		t.Fatalf("want 2499.00, got %s", q1.TotalFeeINR.StringFixed(2))
	}

	// Enable GST (DEC-03 toggle ON) -> Intra-state (UP 09 == 09) splits 9% CGST + 9% SGST
	cfg.GSTEnabled = true
	cfg.CompanyGSTIN = "09AABCB1234F1Z5"
	q2, err := billing.CalculateServiceQuote(cfg, decimalx.D("2400"), "TIER_2_ARCH_QTY", "09")
	if err != nil {
		t.Fatal(err)
	}
	if q2.AreaSlab != billing.Slab1501To3000 || q2.DocumentKind != "TAX_INVOICE" {
		t.Fatalf("unexpected intra-state GST quote: %+v", q2)
	}
	if !q2.CGSTINR.Equal(decimalx.D("314.91")) || !q2.SGSTINR.Equal(decimalx.D("314.91")) || !q2.IGSTINR.IsZero() {
		t.Fatalf("expected 314.91 CGST + 314.91 SGST, got %+v", q2)
	}

	// Inter-state (Patna Bihar '10' != UP '09') -> 18% IGST
	q3, err := billing.CalculateServiceQuote(cfg, decimalx.D("3500"), "TIER_3_FULL_BBS", "10")
	if err != nil {
		t.Fatal(err)
	}
	if q3.AreaSlab != billing.Slab3001To5000 || !q3.IGSTINR.Equal(decimalx.D("1259.82")) || !q3.CGSTINR.IsZero() {
		t.Fatalf("expected IGST 1259.82 on 6999, got %+v", q3)
	}

	// > 5000 sq ft custom formula slab
	q4, err := billing.CalculateServiceQuote(cfg, decimalx.D("6000"), "TIER_1_RATE_SCOPE", "07")
	if err != nil {
		t.Fatal(err)
	}
	// Base 2499 + (1000 * 1.50) = 3999.00
	if q4.AreaSlab != billing.SlabAbove5000 || !q4.BaseFeeINR.Equal(decimalx.D("3999.00")) {
		t.Fatalf("expected >5000 base fee 3999.00, got %+v", q4)
	}
}

func TestRazorpayHMACVerification(t *testing.T) {
	secret := "rzp_test_secret"
	payload := `{"event":"payment.captured","order_id":"order_123"}`
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	sig := hex.EncodeToString(mac.Sum(nil))

	if !billing.VerifyRazorpaySignature(payload, sig, secret) {
		t.Fatalf("expected valid razorpay signature to verify")
	}
	if billing.VerifyRazorpaySignature(payload, "deadbeef", secret) {
		t.Fatalf("expected invalid signature rejected")
	}
}
