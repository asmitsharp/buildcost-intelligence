package billing_test

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/buildcost/api/internal/billing"
	"github.com/buildcost/api/internal/calc/decimalx"
)

func TestBuildRazorpayOrderAndRenderInvoices(t *testing.T) {
	now := time.Date(2026, 11, 21, 10, 0, 0, 0, time.UTC)

	// 1. Non-GST mode (BILL_OF_SUPPLY)
	cfgNoGST := billing.DefaultSettings()
	qNoGST, err := billing.CalculateServiceQuote(cfgNoGST, decimalx.D("2200"), "TIER_2_ARCH_QTY", "09")
	if err != nil {
		t.Fatalf("quote failed: %v", err)
	}
	ord := billing.BuildRazorpayOrder("proj-1", "BC-2026-0001", "order_test_001", "", qNoGST, now)
	if ord.AmountPaise != 349900 {
		t.Fatalf("expected 349900 paise, got %d", ord.AmountPaise)
	}
	invNo := billing.FormatInvoiceNumber(qNoGST.DocumentKind, 1, now)
	if !strings.HasPrefix(invNo, "BC-RCPT-2627-") {
		t.Fatalf("unexpected receipt number: %s", invNo)
	}

	pdfBytes := billing.RenderInvoicePDF(billing.InvoiceRecord{
		ProjectID:       "proj-1",
		ProjectCode:     "BC-2026-0001",
		InvoiceNumber:   invNo,
		DocumentKind:    qNoGST.DocumentKind,
		CompanyName:     cfgNoGST.CompanyLegalName,
		CompanyState:    cfgNoGST.CompanyStateCode,
		CustomerTitle:   "Varanasi G+2 House",
		CustomerCity:    "Varanasi",
		CustomerState:   "09",
		RazorpayOrderID: ord.OrderID,
		RazorpayPayID:   "pay_test_001",
		Quote:           qNoGST,
		IssuedAt:        now,
	})
	if !bytes.HasPrefix(pdfBytes, []byte("%PDF-1.4")) {
		t.Fatalf("expected valid %%PDF-1.4 header")
	}
	if !bytes.Contains(pdfBytes, []byte("PAYMENT RECEIPT / BILL OF SUPPLY")) {
		t.Fatalf("expected BILL_OF_SUPPLY heading in PDF")
	}

	// 2. GST mode (TAX_INVOICE)
	cfgGST := billing.DefaultSettings()
	cfgGST.GSTEnabled = true
	cfgGST.CompanyGSTIN = "09AABCB1234F1Z5"
	qGST, err := billing.CalculateServiceQuote(cfgGST, decimalx.D("2200"), "TIER_2_ARCH_QTY", "07") // inter-state Delhi -> IGST
	if err != nil {
		t.Fatalf("gst quote failed: %v", err)
	}
	invTaxNo := billing.FormatInvoiceNumber(qGST.DocumentKind, 2, now)
	if !strings.HasPrefix(invTaxNo, "BC-INV-2627-") {
		t.Fatalf("unexpected tax invoice number: %s", invTaxNo)
	}
	taxPDF := billing.RenderInvoicePDF(billing.InvoiceRecord{
		ProjectID:       "proj-2",
		ProjectCode:     "BC-2026-0002",
		InvoiceNumber:   invTaxNo,
		DocumentKind:    qGST.DocumentKind,
		CompanyName:     cfgGST.CompanyLegalName,
		CompanyGSTIN:    cfgGST.CompanyGSTIN,
		CompanyState:    cfgGST.CompanyStateCode,
		CustomerTitle:   "Delhi Residence",
		CustomerCity:    "Delhi",
		CustomerState:   "07",
		RazorpayOrderID: "order_test_002",
		RazorpayPayID:   "pay_test_002",
		Quote:           qGST,
		IssuedAt:        now,
	})
	if !bytes.Contains(taxPDF, []byte("GST TAX INVOICE")) || !bytes.Contains(taxPDF, []byte("998349")) {
		t.Fatalf("expected GST TAX INVOICE and SAC 998349 in PDF")
	}
}
