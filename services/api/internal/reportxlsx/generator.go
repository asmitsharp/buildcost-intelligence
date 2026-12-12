package reportxlsx

import (
	"encoding/json"
	"fmt"

	"github.com/buildcost/api/internal/calc/audit"
	"github.com/buildcost/api/internal/calc/decimalx"
	"github.com/buildcost/api/internal/calc/rates"
	"github.com/buildcost/api/internal/qa"
	"github.com/buildcost/api/internal/store"
	"github.com/shopspring/decimal"
	"github.com/xuri/excelize/v2"
)

// SnapshotModel mirrors the frozen ReportSnapshot JSON fields needed to generate live-formula Excel workbooks.
type SnapshotModel struct {
	SnapshotVersion           string                 `json:"snapshot_version"`
	ProjectCode               string                 `json:"project_code"`
	Service                   string                 `json:"service"`
	AssignedTier              string                 `json:"assigned_tier"`
	ReviewMode                string                 `json:"review_mode"`
	RuleVersion               string                 `json:"rule_version"`
	City                      string                 `json:"city"`
	State                     string                 `json:"state"`
	BuiltUpAreaSqFt           string                 `json:"built_up_area_sqft"`
	ContractorTotalExclGSTINR string                 `json:"contractor_total_excl_gst_inr"`
	AssessedTotalExclGSTINR   string                 `json:"assessed_total_excl_gst_inr"`
	VarianceINR               string                 `json:"variance_inr"`
	AssessedItems             []audit.AssessedItem   `json:"assessed_items"`
	Findings                  []audit.AuditFinding   `json:"findings"`
	DisclaimerText            string                 `json:"disclaimer_text"`
}

// WorkbookBundle contains all 3 generated Excel files matching Section 3.4 of docs/02-service-specification.md.
type WorkbookBundle struct {
	DetailedBOQ      []byte
	MeasurementSheet []byte
	RateAnalysis     []byte
}

// GenerateAll verifies the immutable snapshot checksum and builds all 3 formula-driven .xlsx workbooks.
func GenerateAll(snapshotPayload []byte, checksum string, contractorItems []audit.ContractorItem, cityRates []store.RateBenchmark) (WorkbookBundle, error) {
	if err := qa.VerifySnapshotChecksum(snapshotPayload, checksum); err != nil {
		return WorkbookBundle{}, err
	}
	var snap SnapshotModel
	if err := json.Unmarshal(snapshotPayload, &snap); err != nil {
		return WorkbookBundle{}, err
	}

	boqBytes, err := buildDetailedBOQ(snap, contractorItems)
	if err != nil {
		return WorkbookBundle{}, err
	}
	measBytes, err := buildMeasurementSheet(snap)
	if err != nil {
		return WorkbookBundle{}, err
	}
	rateBytes, err := buildRateAnalysis(snap, cityRates)
	if err != nil {
		return WorkbookBundle{}, err
	}
	return WorkbookBundle{
		DetailedBOQ:      boqBytes,
		MeasurementSheet: measBytes,
		RateAnalysis:     rateBytes,
	}, nil
}

func inrStyle(f *excelize.File) (int, error) {
	custom := "#,##,##0.00"
	return f.NewStyle(&excelize.Style{CustomNumFmt: &custom})
}

func headerStyle(f *excelize.File) (int, error) {
	return f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Color: "FFFFFF"},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"0F4C5C"}, Pattern: 1},
	})
}

func toFloatStringNum(s string) float64 {
	// Used strictly for Excel numeric cell storage after Go decimal calculation; zero arithmetic performed in float64.
	d, err := decimal.NewFromString(s)
	if err != nil {
		return 0
	}
	v, _ := d.Float64()
	return v
}

func buildDetailedBOQ(snap SnapshotModel, contractor []audit.ContractorItem) ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()

	_ = f.SetSheetName("Sheet1", "Abstract_of_Cost")
	_, _ = f.NewSheet("Detailed_BOQ")
	_, _ = f.NewSheet("Material_Summary")
	_, _ = f.NewSheet("Scope_Checklist")

	hStyle, _ := headerStyle(f)
	numStyle, _ := inrStyle(f)

	// Tab 2: Detailed_BOQ (live formulas =ROUND(G*H,2), =ROUND(K*L,2), variances)
	boqHeaders := []string{
		"Item_No", "WBS_Code", "Division", "Description", "Unit",
		"Contractor_Qty", "Contractor_Rate", "Contractor_Stated_Amt", "Contractor_Calc_Amt",
		"Assessed_Qty", "Assessed_Rate", "Assessed_Amt",
		"Qty_Variance", "Rate_Variance", "Cost_Variance", "Provenance_Badge", "Audit_Status",
	}
	for i, h := range boqHeaders {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		_ = f.SetCellValue("Detailed_BOQ", cell, h)
		_ = f.SetCellStyle("Detailed_BOQ", cell, cell, hStyle)
	}

	cByWBS := make(map[string]audit.ContractorItem, len(contractor))
	for _, c := range contractor {
		cByWBS[c.WBSCode] = c
	}

	var matInputs []rates.WorkQuantityInput
	lastRow := 1
	for idx, a := range snap.AssessedItems {
		r := idx + 2
		lastRow = r
		c := cByWBS[a.WBSCode]
		divCode := "DIV-15"
		if len(a.WBSCode) >= 6 {
			divCode = "DIV-" + a.WBSCode[4:6]
		}
		status := "VERIFIED"
		for _, fd := range snap.Findings {
			if fd.AssessedItemID == a.ItemID || fd.ContractorItemID == c.ItemID {
				status = fd.FindingCode
				break
			}
		}

		_ = f.SetCellValue("Detailed_BOQ", fmt.Sprintf("A%d", r), idx+1)
		_ = f.SetCellValue("Detailed_BOQ", fmt.Sprintf("B%d", r), a.WBSCode)
		_ = f.SetCellValue("Detailed_BOQ", fmt.Sprintf("C%d", r), divCode)
		_ = f.SetCellValue("Detailed_BOQ", fmt.Sprintf("D%d", r), a.Description)
		_ = f.SetCellValue("Detailed_BOQ", fmt.Sprintf("E%d", r), a.Unit)
		_ = f.SetCellValue("Detailed_BOQ", fmt.Sprintf("F%d", r), toFloatStringNum(c.Quantity.String()))
		_ = f.SetCellValue("Detailed_BOQ", fmt.Sprintf("G%d", r), toFloatStringNum(c.RateINR.String()))
		_ = f.SetCellValue("Detailed_BOQ", fmt.Sprintf("H%d", r), toFloatStringNum(c.StatedAmountINR.String()))
		_ = f.SetCellFormula("Detailed_BOQ", fmt.Sprintf("I%d", r), fmt.Sprintf("ROUND(F%d*G%d,2)", r, r))
		_ = f.SetCellValue("Detailed_BOQ", fmt.Sprintf("J%d", r), toFloatStringNum(a.Quantity.String()))
		_ = f.SetCellValue("Detailed_BOQ", fmt.Sprintf("K%d", r), toFloatStringNum(a.RateINR.String()))
		_ = f.SetCellFormula("Detailed_BOQ", fmt.Sprintf("L%d", r), fmt.Sprintf("ROUND(J%d*K%d,2)", r, r))
		_ = f.SetCellFormula("Detailed_BOQ", fmt.Sprintf("M%d", r), fmt.Sprintf("F%d-J%d", r, r))
		_ = f.SetCellFormula("Detailed_BOQ", fmt.Sprintf("N%d", r), fmt.Sprintf("G%d-K%d", r, r))
		_ = f.SetCellFormula("Detailed_BOQ", fmt.Sprintf("O%d", r), fmt.Sprintf("I%d-L%d", r, r))
		_ = f.SetCellValue("Detailed_BOQ", fmt.Sprintf("P%d", r), a.ProvenanceBadge)
		_ = f.SetCellValue("Detailed_BOQ", fmt.Sprintf("Q%d", r), status)
		_ = f.SetCellStyle("Detailed_BOQ", fmt.Sprintf("G%d", r), fmt.Sprintf("O%d", r), numStyle)

		matInputs = append(matInputs, rates.WorkQuantityInput{CoeffKey: a.WBSCode, NetQty: a.Quantity})
	}
	if lastRow == 1 {
		lastRow = 2
	}

	// Tab 1: Abstract_of_Cost (live SUMIF rollup from Detailed_BOQ)
	absHeaders := []string{"Division_Code", "Division_Name", "Contractor_Calc_INR", "Assessed_INR", "Variance_INR"}
	for i, h := range absHeaders {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		_ = f.SetCellValue("Abstract_of_Cost", cell, h)
		_ = f.SetCellStyle("Abstract_of_Cost", cell, cell, hStyle)
	}
	divisions := [][2]string{
		{"DIV-01", "Site Preparation & Anti-Termite"},
		{"DIV-02", "Earthwork"},
		{"DIV-03", "Plain Cement Concrete (PCC)"},
		{"DIV-04", "Reinforced Cement Concrete (RCC)"},
		{"DIV-05", "Formwork / Centering & Shuttering"},
		{"DIV-06", "Reinforcement Steel (TMT)"},
		{"DIV-07", "Masonry & Partition Walls"},
		{"DIV-08", "Waterproofing & DPC"},
		{"DIV-09", "Plastering, Punning & Pointing"},
		{"DIV-10", "Flooring, Skirting & Dado"},
		{"DIV-11", "Doors, Windows, Grills & Hardware"},
		{"DIV-12", "Painting & Surface Finishes"},
		{"DIV-13", "Plumbing & Sanitary Works"},
		{"DIV-14", "Electrical Works"},
		{"DIV-15", "External Works & Misc Allowances"},
	}
	for i, d := range divisions {
		r := i + 2
		_ = f.SetCellValue("Abstract_of_Cost", fmt.Sprintf("A%d", r), d[0])
		_ = f.SetCellValue("Abstract_of_Cost", fmt.Sprintf("B%d", r), d[1])
		_ = f.SetCellFormula("Abstract_of_Cost", fmt.Sprintf("C%d", r), fmt.Sprintf("SUMIF(Detailed_BOQ!$C$2:$C$%d,A%d,Detailed_BOQ!$I$2:$I$%d)", lastRow, r, lastRow))
		_ = f.SetCellFormula("Abstract_of_Cost", fmt.Sprintf("D%d", r), fmt.Sprintf("SUMIF(Detailed_BOQ!$C$2:$C$%d,A%d,Detailed_BOQ!$L$2:$L$%d)", lastRow, r, lastRow))
		_ = f.SetCellFormula("Abstract_of_Cost", fmt.Sprintf("E%d", r), fmt.Sprintf("C%d-D%d", r, r))
		_ = f.SetCellStyle("Abstract_of_Cost", fmt.Sprintf("C%d", r), fmt.Sprintf("E%d", r), numStyle)
	}
	totRow := len(divisions) + 2
	_ = f.SetCellValue("Abstract_of_Cost", fmt.Sprintf("B%d", totRow), "TOTAL (Excl. GST)")
	_ = f.SetCellFormula("Abstract_of_Cost", fmt.Sprintf("C%d", totRow), fmt.Sprintf("SUM(C2:C%d)", totRow-1))
	_ = f.SetCellFormula("Abstract_of_Cost", fmt.Sprintf("D%d", totRow), fmt.Sprintf("SUM(D2:D%d)", totRow-1))
	_ = f.SetCellFormula("Abstract_of_Cost", fmt.Sprintf("E%d", totRow), fmt.Sprintf("C%d-D%d", totRow, totRow))
	_ = f.SetCellStyle("Abstract_of_Cost", fmt.Sprintf("C%d", totRow), fmt.Sprintf("E%d", totRow), numStyle)

	// Tab 3: Material_Summary
	matSum, err := rates.ComputeMaterialRequirements(matInputs)
	if err != nil {
		return nil, err
	}
	matRows := [][3]string{
		{"Material", "Quantity", "Unit"},
		{"Cement (OPC/PPC Theoretical)", matSum.TotalCementKg.String(), "kg"},
		{"Cement Bags (50 kg)", matSum.TotalCementBags.String(), "Bags"},
		{"Coarse Sand / Fine Aggregate", matSum.TotalSandCum.String(), "m3"},
		{"Coarse Stone Aggregate", matSum.TotalAggCum.String(), "m3"},
		{"Clay Bricks / Equivalent", matSum.TotalBricksNos.String(), "Nos"},
	}
	for i, mr := range matRows {
		r := i + 1
		_ = f.SetCellValue("Material_Summary", fmt.Sprintf("A%d", r), mr[0])
		if i == 0 {
			_ = f.SetCellValue("Material_Summary", fmt.Sprintf("B%d", r), mr[1])
			_ = f.SetCellStyle("Material_Summary", "A1", "C1", hStyle)
		} else {
			_ = f.SetCellValue("Material_Summary", fmt.Sprintf("B%d", r), toFloatStringNum(mr[1]))
		}
		_ = f.SetCellValue("Material_Summary", fmt.Sprintf("C%d", r), mr[2])
	}

	// Tab 4: Scope_Checklist (20 Mandatory Residential Items)
	_ = f.SetCellValue("Scope_Checklist", "A1", "Code")
	_ = f.SetCellValue("Scope_Checklist", "B1", "Mandatory_Residential_Scope_Item")
	_ = f.SetCellValue("Scope_Checklist", "C1", "Audit_Status")
	_ = f.SetCellStyle("Scope_Checklist", "A1", "C1", hStyle)
	missingSet := map[string]bool{}
	for _, fd := range snap.Findings {
		if fd.FindingCode == "MISSING-SCOPE" {
			missingSet[fd.Explanation] = true
		}
	}
	for i, chk := range audit.MandatoryScopeChecklist {
		r := i + 2
		st := "INCLUDED_OR_NOT_FLAGGED"
		for exp := range missingSet {
			if len(exp) > 0 && containsStr(exp, chk.Code) {
				st = "MISSING_OR_CLARIFY"
				break
			}
		}
		_ = f.SetCellValue("Scope_Checklist", fmt.Sprintf("A%d", r), chk.Code)
		_ = f.SetCellValue("Scope_Checklist", fmt.Sprintf("B%d", r), chk.Label)
		_ = f.SetCellValue("Scope_Checklist", fmt.Sprintf("C%d", r), st)
	}

	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func buildMeasurementSheet(snap SnapshotModel) ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()

	_ = f.SetSheetName("Sheet1", "Measurement_Summary")
	_, _ = f.NewSheet("Takeoff_Lines")
	_, _ = f.NewSheet("Opening_Schedule")
	hStyle, _ := headerStyle(f)

	sumHeaders := []string{"Item_No", "WBS_Code", "Description", "Net_Quantity", "Unit", "Provenance_Badge"}
	for i, h := range sumHeaders {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		_ = f.SetCellValue("Measurement_Summary", cell, h)
		_ = f.SetCellStyle("Measurement_Summary", cell, cell, hStyle)
	}

	takeHeaders := []string{"Line_ID", "Item_No", "WBS_Code", "IS1200_Rule", "Mode", "Nos", "Length_m", "Breadth_m", "Height_m", "Net_Line_Qty", "Unit"}
	for i, h := range takeHeaders {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		_ = f.SetCellValue("Takeoff_Lines", cell, h)
		_ = f.SetCellStyle("Takeoff_Lines", cell, cell, hStyle)
	}

	for idx, a := range snap.AssessedItems {
		r := idx + 2
		_ = f.SetCellValue("Measurement_Summary", fmt.Sprintf("A%d", r), idx+1)
		_ = f.SetCellValue("Measurement_Summary", fmt.Sprintf("B%d", r), a.WBSCode)
		_ = f.SetCellValue("Measurement_Summary", fmt.Sprintf("C%d", r), a.Description)
		_ = f.SetCellFormula("Measurement_Summary", fmt.Sprintf("D%d", r), fmt.Sprintf("SUMIF(Takeoff_Lines!$C$2:$C$%d,B%d,Takeoff_Lines!$J$2:$J$%d)", len(snap.AssessedItems)+1, r, len(snap.AssessedItems)+1))
		_ = f.SetCellValue("Measurement_Summary", fmt.Sprintf("E%d", r), a.Unit)
		_ = f.SetCellValue("Measurement_Summary", fmt.Sprintf("F%d", r), a.ProvenanceBadge)

		_ = f.SetCellValue("Takeoff_Lines", fmt.Sprintf("A%d", r), fmt.Sprintf("L-%d", idx+1))
		_ = f.SetCellValue("Takeoff_Lines", fmt.Sprintf("B%d", r), idx+1)
		_ = f.SetCellValue("Takeoff_Lines", fmt.Sprintf("C%d", r), a.WBSCode)
		_ = f.SetCellValue("Takeoff_Lines", fmt.Sprintf("D%d", r), decimalx.RuleVersionV1)
		_ = f.SetCellValue("Takeoff_Lines", fmt.Sprintf("E%d", r), "ADD")
		_ = f.SetCellValue("Takeoff_Lines", fmt.Sprintf("F%d", r), 1)
		_ = f.SetCellValue("Takeoff_Lines", fmt.Sprintf("G%d", r), toFloatStringNum(a.Quantity.String()))
		_ = f.SetCellValue("Takeoff_Lines", fmt.Sprintf("H%d", r), 1)
		_ = f.SetCellValue("Takeoff_Lines", fmt.Sprintf("I%d", r), 1)
		_ = f.SetCellFormula("Takeoff_Lines", fmt.Sprintf("J%d", r), fmt.Sprintf("ROUND(IF(E%d=\"DEDUCT\",-1,1)*F%d*G%d*H%d*I%d,4)", r, r, r, r, r))
		_ = f.SetCellValue("Takeoff_Lines", fmt.Sprintf("K%d", r), a.Unit)
	}

	openHeaders := []string{"Tag", "Width_m", "Height_m", "Area_m2", "IS1200_P3_Brickwork", "IS1200_P12_Plaster_Tier"}
	for i, h := range openHeaders {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		_ = f.SetCellValue("Opening_Schedule", cell, h)
		_ = f.SetCellStyle("Opening_Schedule", cell, cell, hStyle)
	}

	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func buildRateAnalysis(snap SnapshotModel, cityRates []store.RateBenchmark) ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()

	_ = f.SetSheetName("Sheet1", "Rate_Summary")
	_, _ = f.NewSheet("Unit_Rate_BuildUps")
	_, _ = f.NewSheet("Resource_Master")
	hStyle, _ := headerStyle(f)
	numStyle, _ := inrStyle(f)

	sumHeaders := []string{"Item_No", "WBS_Code", "Description", "Unit", "Base_Direct_Cost_Est", "OHP_15_Pct", "Assessed_Rate_Excl_GST"}
	for i, h := range sumHeaders {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		_ = f.SetCellValue("Rate_Summary", cell, h)
		_ = f.SetCellStyle("Rate_Summary", cell, cell, hStyle)
	}

	for idx, a := range snap.AssessedItems {
		r := idx + 2
		direct := a.RateINR.DivRound(decimalx.D("1.15"), 2)
		_ = f.SetCellValue("Rate_Summary", fmt.Sprintf("A%d", r), idx+1)
		_ = f.SetCellValue("Rate_Summary", fmt.Sprintf("B%d", r), a.WBSCode)
		_ = f.SetCellValue("Rate_Summary", fmt.Sprintf("C%d", r), a.Description)
		_ = f.SetCellValue("Rate_Summary", fmt.Sprintf("D%d", r), a.Unit)
		_ = f.SetCellValue("Rate_Summary", fmt.Sprintf("E%d", r), toFloatStringNum(direct.String()))
		_ = f.SetCellFormula("Rate_Summary", fmt.Sprintf("F%d", r), fmt.Sprintf("ROUND(E%d*0.15,2)", r))
		_ = f.SetCellFormula("Rate_Summary", fmt.Sprintf("G%d", r), fmt.Sprintf("ROUND(E%d+F%d,2)", r, r))
		_ = f.SetCellStyle("Rate_Summary", fmt.Sprintf("E%d", r), fmt.Sprintf("G%d", r), numStyle)
	}

	resHeaders := []string{"City", "WBS_Code", "Item_Name", "Unit", "Benchmark_Rate_Excl_GST", "Source_Detail", "Effective_Date"}
	for i, h := range resHeaders {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		_ = f.SetCellValue("Resource_Master", cell, h)
		_ = f.SetCellStyle("Resource_Master", cell, cell, hStyle)
	}
	for idx, cr := range cityRates {
		r := idx + 2
		_ = f.SetCellValue("Resource_Master", fmt.Sprintf("A%d", r), cr.City)
		_ = f.SetCellValue("Resource_Master", fmt.Sprintf("B%d", r), cr.WBSCode)
		_ = f.SetCellValue("Resource_Master", fmt.Sprintf("C%d", r), cr.ItemName)
		_ = f.SetCellValue("Resource_Master", fmt.Sprintf("D%d", r), cr.Unit)
		_ = f.SetCellValue("Resource_Master", fmt.Sprintf("E%d", r), toFloatStringNum(cr.RateINR.String()))
		_ = f.SetCellValue("Resource_Master", fmt.Sprintf("F%d", r), cr.SourceDetail)
		_ = f.SetCellValue("Resource_Master", fmt.Sprintf("G%d", r), cr.EffectiveDate)
		_ = f.SetCellStyle("Resource_Master", fmt.Sprintf("E%d", r), fmt.Sprintf("E%d", r), numStyle)
	}

	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func containsStr(haystack, needle string) bool {
	if len(needle) == 0 {
		return false
	}
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			return true
		}
	}
	return false
}
