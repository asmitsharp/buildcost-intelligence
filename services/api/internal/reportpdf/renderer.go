package reportpdf

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/buildcost/api/internal/qa"
)

// SnapshotView captures top-level fields from a frozen ReportSnapshot payload for PDF rendering.
type SnapshotView struct {
	ProjectCode               string `json:"project_code"`
	Service                   string `json:"service"`
	AssignedTier              string `json:"assigned_tier"`
	ReviewMode                string `json:"review_mode"`
	RuleVersion               string `json:"rule_version"`
	City                      string `json:"city"`
	State                     string `json:"state"`
	BuiltUpAreaSqFt           string `json:"built_up_area_sqft"`
	ContractorTotalExclGSTINR string `json:"contractor_total_excl_gst_inr"`
	AssessedTotalExclGSTINR   string `json:"assessed_total_excl_gst_inr"`
	VarianceINR               string `json:"variance_inr"`
	DisclaimerText            string `json:"disclaimer_text"`
	Findings                  []struct {
		RuleID             string `json:"rule_id"`
		FindingCode        string `json:"finding_code"`
		Severity           string `json:"severity"`
		FinancialImpactINR string `json:"financial_impact_inr"`
		Explanation        string `json:"explanation"`
		ContractorQuestion string `json:"contractor_question"`
	} `json:"findings"`
}

// DeliverableFilename formats canonical artifact names: BC-{PROJECT_CODE}-R{REV}-{DELIVERABLE_NAME}.{ext}.
func DeliverableFilename(projectCode string, revisionNo int, deliverableName, ext string) string {
	return fmt.Sprintf("BC-%s-R%d-%s.%s", projectCode, revisionNo, deliverableName, strings.TrimPrefix(ext, "."))
}

// RenderPDFPair produces Final_Assessment_Report.pdf and Assumptions_and_Exclusions.pdf from a verified ReportSnapshot.
// Attempts Python 3.11 WeasyPrint worker renderer first when present, and falls back to valid spec-compliant Go PDF bytes.
func RenderPDFPair(snapshotPayload []byte, checksum string) (assessmentPDF []byte, assumptionsPDF []byte, err error) {
	if err := qa.VerifySnapshotChecksum(snapshotPayload, checksum); err != nil {
		return nil, nil, err
	}

	var snap SnapshotView
	if err := json.Unmarshal(snapshotPayload, &snap); err != nil {
		return nil, nil, err
	}

	// Attempt Python 3.11 WeasyPrint CLI renderer when repository worker-python exists locally
	if pyAss, pyExcl, ok := tryPythonPDFRenderer(snapshotPayload, checksum); ok {
		return pyAss, pyExcl, nil
	}

	assLines := []string{
		"BUILDCOST INTELLIGENCE - AUTOMATED CONSTRUCTION COST ASSESSMENT",
		fmt.Sprintf("Project: %s | City: %s, %s | Tier: %s", snap.ProjectCode, snap.City, snap.State, snap.AssignedTier),
		fmt.Sprintf("Mode: %s | Rule Version: %s | Snapshot SHA-256: %s", snap.ReviewMode, snap.RuleVersion, checksum[:16]),
		"------------------------------------------------------------------------",
		fmt.Sprintf("01 EXECUTIVE ASSESSMENT (%s sq ft)", snap.BuiltUpAreaSqFt),
		fmt.Sprintf("Contractor Quoted Amount (Excl GST): INR %s", snap.ContractorTotalExclGSTINR),
		fmt.Sprintf("Engine Assessed Amount (Excl GST):   INR %s", snap.AssessedTotalExclGSTINR),
		fmt.Sprintf("Variance Requiring Reconciliation:   INR %s", snap.VarianceINR),
		"------------------------------------------------------------------------",
		fmt.Sprintf("03 AUDIT FINDINGS (%d items)", len(snap.Findings)),
	}
	for i, f := range snap.Findings {
		if i >= 14 {
			assLines = append(assLines, fmt.Sprintf("... and %d additional checklist/finding entries in Detailed_BOQ.xlsx", len(snap.Findings)-i))
			break
		}
		assLines = append(assLines, fmt.Sprintf("[%s] %s (%s) Impact INR %s: %s", f.Severity, f.FindingCode, f.RuleID, f.FinancialImpactINR, truncateASCII(f.Explanation, 80)))
	}
	assLines = append(assLines, "------------------------------------------------------------------------", truncateASCII(snap.DisclaimerText, 100))

	exclLines := []string{
		"BUILDCOST INTELLIGENCE - ASSUMPTIONS, EXCLUSIONS & STANDARDS LOG",
		fmt.Sprintf("Project: %s | Location: %s, %s | Snapshot SHA-256: %s", snap.ProjectCode, snap.City, snap.State, checksum[:16]),
		"------------------------------------------------------------------------",
		"1. Standards Applied: IS 1200 (Parts 1,2,3,5,8,11,12,13,15), IS 456:2000, IS 2, CPWD DAR.",
		"2. Concrete Mix Guard: Nominal mixes capped at M20; M25+ priced as Design Mix (330 kg/m3 baseline).",
		"3. Exclusions: Structural design adequacy, soil testing, municipal permits, interior loose furniture.",
		"4. Automated Disclaimer: " + truncateASCII(snap.DisclaimerText, 100),
	}

	return buildMinimalPDF(assLines), buildMinimalPDF(exclLines), nil
}

func tryPythonPDFRenderer(snapshotPayload []byte, checksum string) ([]byte, []byte, bool) {
	pyBin := os.Getenv("PYTHON_BIN")
	if pyBin == "" {
		pyBin = "/opt/homebrew/bin/python3.11"
	}
	if _, err := os.Stat(pyBin); err != nil {
		var lookErr error
		pyBin, lookErr = exec.LookPath("python3")
		if lookErr != nil {
			return nil, nil, false
		}
	}

	workerSrc := ""
	for _, cand := range []string{
		os.Getenv("WORKER_SRC"),
		"services/worker-python/src",
		"../worker-python/src",
		"../../worker-python/src",
		"../../../worker-python/src",
	} {
		if cand == "" {
			continue
		}
		if st, err := os.Stat(cand); err == nil && st.IsDir() {
			abs, _ := filepath.Abs(cand)
			workerSrc = abs
			break
		}
	}
	if workerSrc == "" {
		return nil, nil, false
	}

	tmpDir, err := os.MkdirTemp("", "buildcost-pdf-*")
	if err != nil {
		return nil, nil, false
	}
	defer os.RemoveAll(tmpDir)

	snapPath := filepath.Join(tmpDir, "snapshot.json")
	if err := os.WriteFile(snapPath, snapshotPayload, 0o600); err != nil {
		return nil, nil, false
	}

	cmd := exec.Command(pyBin, "-m", "worker.pdfgen.renderer", "--snapshot", snapPath, "--checksum", checksum, "--out-dir", tmpDir)
	cmd.Env = append(os.Environ(), "PYTHONPATH="+workerSrc)
	if err := cmd.Run(); err != nil {
		return nil, nil, false
	}

	assBytes, err1 := os.ReadFile(filepath.Join(tmpDir, "Final_Assessment_Report.pdf"))
	exclBytes, err2 := os.ReadFile(filepath.Join(tmpDir, "Assumptions_and_Exclusions.pdf"))
	if err1 != nil || err2 != nil || !bytes.HasPrefix(assBytes, []byte("%PDF-")) || !bytes.HasPrefix(exclBytes, []byte("%PDF-")) {
		return nil, nil, false
	}
	return assBytes, exclBytes, true
}

func buildMinimalPDF(lines []string) []byte {
	var stream strings.Builder
	stream.WriteString("BT\n/F1 10 Tf\n40 780 Td\n14 TL\n")
	for _, ln := range lines {
		esc := sanitizePDFText(ln)
		stream.WriteString("(" + esc + ") Tj T*\n")
	}
	stream.WriteString("ET\n")
	streamData := stream.String()

	var buf bytes.Buffer
	buf.WriteString("%PDF-1.4\n")
	var offsets []int
	writeObj := func(id int, body string) {
		offsets = append(offsets, buf.Len())
		buf.WriteString(fmt.Sprintf("%d 0 obj\n%s\nendobj\n", id, body))
	}

	writeObj(1, "<< /Type /Catalog /Pages 2 0 R >>")
	writeObj(2, "<< /Type /Pages /Kids [3 0 R] /Count 1 >>")
	writeObj(3, "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources << /Font << /F1 4 0 R >> >> /Contents 5 0 R >>")
	writeObj(4, "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>")
	writeObj(5, fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", len(streamData), streamData))

	xrefPos := buf.Len()
	buf.WriteString(fmt.Sprintf("xref\n0 %d\n0000000000 65535 f \n", len(offsets)+1))
	for _, off := range offsets {
		buf.WriteString(fmt.Sprintf("%010d 00000 n \n", off))
	}
	buf.WriteString(fmt.Sprintf("trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets)+1, xrefPos))
	return buf.Bytes()
}

func sanitizePDFText(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r == '\\' || r == '(' || r == ')' {
			b.WriteByte('\\')
			b.WriteRune(r)
		} else if r >= 32 && r <= 126 {
			b.WriteRune(r)
		} else if r == '₹' {
			b.WriteString("INR ")
		} else {
			b.WriteByte(' ')
		}
	}
	return b.String()
}

func truncateASCII(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}
