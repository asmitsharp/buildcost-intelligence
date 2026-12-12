package billing

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

// RazorpayOrder represents a created Razorpay checkout order payload returned to the web client.
type RazorpayOrder struct {
	OrderID       string          `json:"order_id"`
	ProjectID     string          `json:"project_id"`
	Receipt       string          `json:"receipt"`
	Currency      string          `json:"currency"`
	AmountPaise   int64           `json:"amount_paise"`
	AmountINR     decimal.Decimal `json:"amount_inr"`
	KeyID         string          `json:"key_id"`
	Mode          string          `json:"mode"` // TEST_SIMULATED | LIVE
	Quote         QuoteBreakdown  `json:"quote"`
	CreatedAt     time.Time       `json:"created_at"`
}

// InvoiceRecord models a generated Payment Receipt (BILL_OF_SUPPLY) or GST Tax Invoice (TAX_INVOICE).
type InvoiceRecord struct {
	ID              string          `json:"id"`
	ProjectID       string          `json:"project_id"`
	ProjectCode     string          `json:"project_code"`
	InvoiceNumber   string          `json:"invoice_number"`
	DocumentKind    string          `json:"document_kind"` // BILL_OF_SUPPLY | TAX_INVOICE
	CompanyName     string          `json:"company_name"`
	CompanyGSTIN    string          `json:"company_gstin,omitempty"`
	CompanyState    string          `json:"company_state_code"`
	CustomerTitle   string          `json:"customer_title"`
	CustomerCity    string          `json:"customer_city"`
	CustomerState   string          `json:"customer_state_code"`
	RazorpayOrderID string          `json:"razorpay_order_id"`
	RazorpayPayID   string          `json:"razorpay_payment_id"`
	Quote           QuoteBreakdown  `json:"quote"`
	S3ObjectKey     string          `json:"s3_object_key"`
	SHA256Checksum  string          `json:"sha256_checksum"`
	IssuedAt        time.Time       `json:"issued_at"`
}

// BuildRazorpayOrder converts a QuoteBreakdown into an INR paise Razorpay order object.
func BuildRazorpayOrder(projectID, projectCode, orderID, keyID string, q QuoteBreakdown, now time.Time) RazorpayOrder {
	if keyID == "" {
		keyID = "rzp_test_buildcost_local"
	}
	mode := "TEST_SIMULATED"
	if strings.HasPrefix(keyID, "rzp_live_") {
		mode = "LIVE"
	}
	paise := q.TotalFeeINR.Mul(decimal.NewFromInt(100)).IntPart()
	return RazorpayOrder{
		OrderID:     orderID,
		ProjectID:   projectID,
		Receipt:     fmt.Sprintf("rcpt_%s", projectCode),
		Currency:    "INR",
		AmountPaise: paise,
		AmountINR:   q.TotalFeeINR,
		KeyID:       keyID,
		Mode:        mode,
		Quote:       q,
		CreatedAt:   now.UTC(),
	}
}

// SignRazorpayPayload computes HMAC-SHA256 hex signature (used for tests and local simulated checkout).
func SignRazorpayPayload(payload string, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	return hex.EncodeToString(mac.Sum(nil))
}

// FormatInvoiceNumber builds a sequential Indian financial-year document number.
func FormatInvoiceNumber(documentKind string, seq int, now time.Time) string {
	prefix := "BC-RCPT"
	if documentKind == "TAX_INVOICE" {
		prefix = "BC-INV"
	}
	yr := now.UTC().Year()
	fyStart := yr % 100
	fyEnd := (yr + 1) % 100
	if now.UTC().Month() < time.April {
		fyStart = (yr - 1) % 100
		fyEnd = yr % 100
	}
	return fmt.Sprintf("%s-%02d%02d-%04d", prefix, fyStart, fyEnd, seq)
}

// RenderInvoicePDF generates a valid, deterministic %PDF-1.4 document for either
// a non-GST Payment Receipt (BILL_OF_SUPPLY) or a GST-compliant Tax Invoice (TAX_INVOICE).
func RenderInvoicePDF(inv InvoiceRecord) []byte {
	title := "PAYMENT RECEIPT / BILL OF SUPPLY"
	taxNotice := "Supplier currently unregistered under GST (< Rs. 20 Lakh threshold). 0% GST charged."
	if inv.DocumentKind == "TAX_INVOICE" {
		title = "GST TAX INVOICE"
		taxNotice = fmt.Sprintf("GSTIN: %s | SAC: %s | GST Rate: %s%%", inv.CompanyGSTIN, inv.Quote.SACCode, inv.Quote.GSTRatePct.StringFixed(2))
	}

	lines := []string{
		title,
		fmt.Sprintf("%s (State Code: %s)", inv.CompanyName, inv.CompanyState),
		"----------------------------------------------------------------",
		fmt.Sprintf("Document No: %s", inv.InvoiceNumber),
		fmt.Sprintf("Issued Date: %s", inv.IssuedAt.UTC().Format("02 Jan 2006 15:04 UTC")),
		fmt.Sprintf("Project: %s (%s)", inv.CustomerTitle, inv.ProjectCode),
		fmt.Sprintf("Location: %s (State Code: %s)", inv.CustomerCity, inv.CustomerState),
		fmt.Sprintf("Razorpay Order: %s | Payment ID: %s", inv.RazorpayOrderID, inv.RazorpayPayID),
		"----------------------------------------------------------------",
		fmt.Sprintf("Service Tier: %s | Area Slab: %s", inv.Quote.Tier, inv.Quote.AreaSlab),
		fmt.Sprintf("Base Service Fee: INR %s", inv.Quote.BaseFeeINR.StringFixed(2)),
	}

	if inv.Quote.GSTApplied {
		if inv.Quote.CGSTINR.GreaterThan(decimal.Zero) || inv.Quote.SGSTINR.GreaterThan(decimal.Zero) {
			lines = append(lines,
				fmt.Sprintf("CGST: INR %s | SGST: INR %s", inv.Quote.CGSTINR.StringFixed(2), inv.Quote.SGSTINR.StringFixed(2)),
			)
		} else {
			lines = append(lines,
				fmt.Sprintf("IGST: INR %s", inv.Quote.IGSTINR.StringFixed(2)),
			)
		}
		lines = append(lines, fmt.Sprintf("Total GST: INR %s", inv.Quote.TotalGSTINR.StringFixed(2)))
	}

	lines = append(lines,
		fmt.Sprintf("TOTAL PAID: INR %s", inv.Quote.TotalFeeINR.StringFixed(2)),
		"----------------------------------------------------------------",
		taxNotice,
		"Independent Construction Cost Intelligence & BOQ Audit Platform.",
		"No contractor/material commissions. Computer-generated document.",
	)

	return buildSimplePDF(lines)
}

func buildSimplePDF(lines []string) []byte {
	var stream bytes.Buffer
	stream.WriteString("BT\n/F1 11 Tf\n50 760 Td\n16 TL\n")
	for i, line := range lines {
		escaped := escapePDFText(line)
		if i == 0 {
			stream.WriteString(fmt.Sprintf("(%s) Tj\n", escaped))
		} else {
			stream.WriteString(fmt.Sprintf("T* (%s) Tj\n", escaped))
		}
	}
	stream.WriteString("ET\n")
	streamBytes := stream.Bytes()

	var pdf bytes.Buffer
	pdf.WriteString("%PDF-1.4\n")

	offsets := make([]int, 0, 6)
	writeObj := func(obj string) {
		offsets = append(offsets, pdf.Len())
		pdf.WriteString(obj)
	}

	writeObj("1 0 obj\n<< /Type /Catalog /Pages 2 0 R >>\nendobj\n")
	writeObj("2 0 obj\n<< /Type /Pages /Kids [3 0 R] /Count 1 >>\nendobj\n")
	writeObj("3 0 obj\n<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources << /Font << /F1 4 0 R >> >> /Contents 5 0 R >>\nendobj\n")
	writeObj("4 0 obj\n<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>\nendobj\n")
	writeObj(fmt.Sprintf("5 0 obj\n<< /Length %d >>\nstream\n%sendstream\nendobj\n", len(streamBytes), streamBytes))

	xrefStart := pdf.Len()
	pdf.WriteString(fmt.Sprintf("xref\n0 %d\n", len(offsets)+1))
	pdf.WriteString("0000000000 65535 f \n")
	for _, off := range offsets {
		pdf.WriteString(fmt.Sprintf("%010d 00000 n \n", off))
	}
	pdf.WriteString(fmt.Sprintf("trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets)+1, xrefStart))
	return pdf.Bytes()
}

func escapePDFText(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "(", "\\(")
	s = strings.ReplaceAll(s, ")", "\\)")
	return s
}
