package memory

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/buildcost/api/internal/billing"
	"github.com/buildcost/api/internal/calc/audit"
	"github.com/buildcost/api/internal/calc/decimalx"
	"github.com/buildcost/api/internal/calc/rates"
	"github.com/buildcost/api/internal/document"
	"github.com/buildcost/api/internal/jobs"
	"github.com/buildcost/api/internal/project"
	"github.com/buildcost/api/internal/qa"
	"github.com/buildcost/api/internal/staging"
	"github.com/buildcost/api/internal/store"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Store implements an in-memory repository pre-seeded with the 5 launch cities, WBS, rates, and billing_settings.
type Store struct {
	mu              sync.RWMutex
	locations       []store.Location
	wbsCatalog      []store.WBSItem
	cityRates       []store.RateBenchmark
	billingSettings billing.Settings
	projects        map[string]store.ProjectRecord
	projectOrder    []string
	revisions       map[string]store.DocumentRevisionRecord
	projectRevs     map[string][]string
	jobsMap         map[string]jobs.BackgroundJob
	jobOrder        []string
	projectStaging  map[string][]staging.StagingRecord
	projectReports  map[string][]store.ReportRecord
	marketQuotes    []store.MarketQuote
	razorpayOrders  map[string]billing.RazorpayOrder
	projectInvoices map[string]billing.InvoiceRecord
	projectTickets  map[string][]store.SupportTicket
	users           map[string]store.UserRecord
	usersBySub      map[string]string
	usersByEmail    map[string]string
	sessions        map[string]time.Time
	invoiceSeq      int
	seq             int
}

// NewSeeded creates a deterministic pre-seeded memory store covering all 5 launch cities.
func NewSeeded() *Store {
	seedDate := "2026-11-01"
	seedRates := []store.RateBenchmark{
		// Varanasi
		{ID: "r-var-02", City: "Varanasi", WBSCode: "WBS-02.01", ItemName: "Earthwork Excavation <=1.5m", Unit: "m3", RateINR: decimalx.D("245.00"), VolatilityTier: "MEDIUM", SourceDetail: "UPPWD Varanasi SOR", EffectiveDate: seedDate},
		{ID: "r-var-03", City: "Varanasi", WBSCode: "WBS-03.01", ItemName: "PCC 1:4:8 Leveling Course", Unit: "m3", RateINR: decimalx.D("4500.00"), VolatilityTier: "MEDIUM", SourceDetail: "UPPWD Varanasi SOR", EffectiveDate: seedDate},
		{ID: "r-var-04", City: "Varanasi", WBSCode: "WBS-04.01", ItemName: "RCC M25 Design Mix", Unit: "m3", RateINR: decimalx.D("6250.00"), VolatilityTier: "MEDIUM", SourceDetail: "UPPWD Varanasi + Local Market", EffectiveDate: seedDate},
		{ID: "r-var-05", City: "Varanasi", WBSCode: "WBS-05.01", ItemName: "Centering & Shuttering", Unit: "m2", RateINR: decimalx.D("420.00"), VolatilityTier: "MEDIUM", SourceDetail: "UPPWD Varanasi SOR", EffectiveDate: seedDate},
		{ID: "r-var-06", City: "Varanasi", WBSCode: "WBS-06.01", ItemName: "TMT Steel Fe 500D", Unit: "kg", RateINR: decimalx.D("80.00"), VolatilityTier: "HIGH", SourceDetail: "UPPWD Varanasi + Local Market", EffectiveDate: seedDate},
		{ID: "r-var-07", City: "Varanasi", WBSCode: "WBS-07.01", ItemName: "230mm Brick Masonry CM 1:6", Unit: "m3", RateINR: decimalx.D("5650.00"), VolatilityTier: "MEDIUM", SourceDetail: "UPPWD Varanasi + Local Market", EffectiveDate: seedDate},
		{ID: "r-var-09", City: "Varanasi", WBSCode: "WBS-09.01", ItemName: "12mm Internal Plaster CM 1:6", Unit: "m2", RateINR: decimalx.D("280.00"), VolatilityTier: "MEDIUM", SourceDetail: "UPPWD Varanasi + Local Market", EffectiveDate: seedDate},
		// Lucknow
		{ID: "r-lko-02", City: "Lucknow", WBSCode: "WBS-02.01", ItemName: "Earthwork Excavation <=1.5m", Unit: "m3", RateINR: decimalx.D("255.00"), VolatilityTier: "MEDIUM", SourceDetail: "UPPWD Lucknow SOR", EffectiveDate: seedDate},
		{ID: "r-lko-04", City: "Lucknow", WBSCode: "WBS-04.01", ItemName: "RCC M25 Design Mix", Unit: "m3", RateINR: decimalx.D("6450.00"), VolatilityTier: "MEDIUM", SourceDetail: "UPPWD Lucknow + Local Market", EffectiveDate: seedDate},
		{ID: "r-lko-06", City: "Lucknow", WBSCode: "WBS-06.01", ItemName: "TMT Steel Fe 500D", Unit: "kg", RateINR: decimalx.D("81.00"), VolatilityTier: "HIGH", SourceDetail: "UPPWD Lucknow + Local Market", EffectiveDate: seedDate},
		{ID: "r-lko-07", City: "Lucknow", WBSCode: "WBS-07.01", ItemName: "230mm Brick Masonry CM 1:6", Unit: "m3", RateINR: decimalx.D("5850.00"), VolatilityTier: "MEDIUM", SourceDetail: "UPPWD Lucknow + Local Market", EffectiveDate: seedDate},
		{ID: "r-lko-09", City: "Lucknow", WBSCode: "WBS-09.01", ItemName: "12mm Internal Plaster CM 1:6", Unit: "m2", RateINR: decimalx.D("295.00"), VolatilityTier: "MEDIUM", SourceDetail: "UPPWD Lucknow + Local Market", EffectiveDate: seedDate},
		// Patna
		{ID: "r-pat-02", City: "Patna", WBSCode: "WBS-02.01", ItemName: "Earthwork Excavation <=1.5m", Unit: "m3", RateINR: decimalx.D("250.00"), VolatilityTier: "MEDIUM", SourceDetail: "Bihar BCD SOR", EffectiveDate: seedDate},
		{ID: "r-pat-04", City: "Patna", WBSCode: "WBS-04.01", ItemName: "RCC M25 Design Mix", Unit: "m3", RateINR: decimalx.D("6400.00"), VolatilityTier: "MEDIUM", SourceDetail: "Bihar BCD SOR + Local Market", EffectiveDate: seedDate},
		{ID: "r-pat-06", City: "Patna", WBSCode: "WBS-06.01", ItemName: "TMT Steel Fe 500D", Unit: "kg", RateINR: decimalx.D("82.00"), VolatilityTier: "HIGH", SourceDetail: "Bihar BCD SOR + Local Market", EffectiveDate: seedDate},
		{ID: "r-pat-07", City: "Patna", WBSCode: "WBS-07.01", ItemName: "230mm Brick Masonry CM 1:6", Unit: "m3", RateINR: decimalx.D("5750.00"), VolatilityTier: "MEDIUM", SourceDetail: "Bihar BCD SOR + Local Market", EffectiveDate: seedDate},
		{ID: "r-pat-09", City: "Patna", WBSCode: "WBS-09.01", ItemName: "12mm Internal Plaster CM 1:6", Unit: "m2", RateINR: decimalx.D("290.00"), VolatilityTier: "MEDIUM", SourceDetail: "Bihar BCD SOR + Local Market", EffectiveDate: seedDate},
		// Delhi
		{ID: "r-del-02", City: "Delhi", WBSCode: "WBS-02.01", ItemName: "Earthwork Excavation <=1.5m", Unit: "m3", RateINR: decimalx.D("280.00"), VolatilityTier: "MEDIUM", SourceDetail: "Delhi CPWD DSR", EffectiveDate: seedDate},
		{ID: "r-del-04", City: "Delhi", WBSCode: "WBS-04.01", ItemName: "RCC M25 Design Mix", Unit: "m3", RateINR: decimalx.D("6800.00"), VolatilityTier: "MEDIUM", SourceDetail: "Delhi CPWD DSR + Local Market", EffectiveDate: seedDate},
		{ID: "r-del-06", City: "Delhi", WBSCode: "WBS-06.01", ItemName: "TMT Steel Fe 500D", Unit: "kg", RateINR: decimalx.D("84.00"), VolatilityTier: "HIGH", SourceDetail: "Delhi CPWD DSR + Local Market", EffectiveDate: seedDate},
		{ID: "r-del-07", City: "Delhi", WBSCode: "WBS-07.01", ItemName: "230mm Brick Masonry CM 1:6", Unit: "m3", RateINR: decimalx.D("6250.00"), VolatilityTier: "MEDIUM", SourceDetail: "Delhi CPWD DSR + Local Market", EffectiveDate: seedDate},
		{ID: "r-del-09", City: "Delhi", WBSCode: "WBS-09.01", ItemName: "12mm Internal Plaster CM 1:6", Unit: "m2", RateINR: decimalx.D("315.00"), VolatilityTier: "MEDIUM", SourceDetail: "Delhi CPWD DSR + Local Market", EffectiveDate: seedDate},
		// Gurgaon
		{ID: "r-ggn-02", City: "Gurgaon", WBSCode: "WBS-02.01", ItemName: "Earthwork Excavation <=1.5m", Unit: "m3", RateINR: decimalx.D("290.00"), VolatilityTier: "MEDIUM", SourceDetail: "Haryana HSR + NCR Market", EffectiveDate: seedDate},
		{ID: "r-ggn-04", City: "Gurgaon", WBSCode: "WBS-04.01", ItemName: "RCC M25 Design Mix", Unit: "m3", RateINR: decimalx.D("6950.00"), VolatilityTier: "MEDIUM", SourceDetail: "Haryana HSR + NCR Market", EffectiveDate: seedDate},
		{ID: "r-ggn-06", City: "Gurgaon", WBSCode: "WBS-06.01", ItemName: "TMT Steel Fe 500D", Unit: "kg", RateINR: decimalx.D("85.00"), VolatilityTier: "HIGH", SourceDetail: "Haryana HSR + NCR Market", EffectiveDate: seedDate},
		{ID: "r-ggn-07", City: "Gurgaon", WBSCode: "WBS-07.01", ItemName: "230mm Brick Masonry CM 1:6", Unit: "m3", RateINR: decimalx.D("6350.00"), VolatilityTier: "MEDIUM", SourceDetail: "Haryana HSR + NCR Market", EffectiveDate: seedDate},
		{ID: "r-ggn-09", City: "Gurgaon", WBSCode: "WBS-09.01", ItemName: "12mm Internal Plaster CM 1:6", Unit: "m2", RateINR: decimalx.D("320.00"), VolatilityTier: "MEDIUM", SourceDetail: "NCR Market Baseline", EffectiveDate: seedDate},
	}

	return &Store{
		billingSettings: billing.DefaultSettings(),
		projects:        make(map[string]store.ProjectRecord),
		revisions:       make(map[string]store.DocumentRevisionRecord),
		projectRevs:     make(map[string][]string),
		jobsMap:         make(map[string]jobs.BackgroundJob),
		projectStaging:  make(map[string][]staging.StagingRecord),
		projectReports:  make(map[string][]store.ReportRecord),
		marketQuotes:    defaultMarketQuotes(),
		razorpayOrders:  make(map[string]billing.RazorpayOrder),
		projectInvoices: make(map[string]billing.InvoiceRecord),
		projectTickets:  make(map[string][]store.SupportTicket),
		users:           make(map[string]store.UserRecord),
		usersBySub:      make(map[string]string),
		usersByEmail:    make(map[string]string),
		sessions:        make(map[string]time.Time),
		cityRates:       seedRates,
		locations: []store.Location{
			{ID: "00000000-0000-0000-0001-000000000001", City: "Varanasi", State: "Uttar Pradesh", StateCode: "09", PinPrefix: "221", GoverningSOR: "UPPWD_SOR", SeismicZone: "ZONE_III", CPWDCostIndex: decimalx.D("0.9400"), IsActiveLaunch: true},
			{ID: "00000000-0000-0000-0001-000000000002", City: "Lucknow", State: "Uttar Pradesh", StateCode: "09", PinPrefix: "226", GoverningSOR: "UPPWD_SOR", SeismicZone: "ZONE_III", CPWDCostIndex: decimalx.D("0.9700"), IsActiveLaunch: true},
			{ID: "00000000-0000-0000-0001-000000000003", City: "Patna", State: "Bihar", StateCode: "10", PinPrefix: "800", GoverningSOR: "BIHAR_BCD_SOR", SeismicZone: "ZONE_IV", CPWDCostIndex: decimalx.D("0.9600"), IsActiveLaunch: true},
			{ID: "00000000-0000-0000-0001-000000000004", City: "Delhi", State: "Delhi", StateCode: "07", PinPrefix: "110", GoverningSOR: "CPWD_DSR", SeismicZone: "ZONE_IV", CPWDCostIndex: decimalx.D("1.0000"), IsActiveLaunch: true},
			{ID: "00000000-0000-0000-0001-000000000005", City: "Gurgaon", State: "Haryana", StateCode: "06", PinPrefix: "122", GoverningSOR: "HARYANA_HSR", SeismicZone: "ZONE_IV", CPWDCostIndex: decimalx.D("1.0400"), IsActiveLaunch: true},
		},
		wbsCatalog: []store.WBSItem{
			{Code: "WBS-02.01", DivisionCode: "DIV-02", DivisionName: "Earthwork", StandardTitle: "Earthwork excavation <= 1.5m lift", CanonicalUnit: "m3", IS1200Part: "Part 1", RuleCode: "IS1200.P1.EXCAVATION"},
			{Code: "WBS-03.01", DivisionCode: "DIV-03", DivisionName: "Plain Cement Concrete (PCC)", StandardTitle: "PCC 1:4:8 leveling course", CanonicalUnit: "m3", IS1200Part: "Part 2", RuleCode: "IS1200.P2.PCC"},
			{Code: "WBS-04.01", DivisionCode: "DIV-04", DivisionName: "Reinforced Cement Concrete (RCC)", StandardTitle: "RCC M25 Design Mix in footings & columns", CanonicalUnit: "m3", IS1200Part: "Part 2", RuleCode: "IS1200.P2.FOOTING"},
			{Code: "WBS-05.01", DivisionCode: "DIV-05", DivisionName: "Formwork / Centering & Shuttering", StandardTitle: "Centering and shuttering for footings & columns", CanonicalUnit: "m2", IS1200Part: "Part 5", RuleCode: "IS1200.P5.FOOTING"},
			{Code: "WBS-06.01", DivisionCode: "DIV-06", DivisionName: "Reinforcement Steel (TMT)", StandardTitle: "TMT Fe 500D cutting, bending & tying", CanonicalUnit: "kg", IS1200Part: "Part 8", RuleCode: "IS1200.P8.BBS"},
			{Code: "WBS-07.01", DivisionCode: "DIV-07", DivisionName: "Masonry & Partition Walls", StandardTitle: "230mm Brick masonry CM 1:6", CanonicalUnit: "m3", IS1200Part: "Part 3", RuleCode: "IS1200.P3.FULL_BRICK"},
			{Code: "WBS-09.01", DivisionCode: "DIV-09", DivisionName: "Plastering, Punning & Pointing", StandardTitle: "12mm Internal cement plaster CM 1:6", CanonicalUnit: "m2", IS1200Part: "Part 12", RuleCode: "IS1200.P12.INT_PLASTER"},
		},
	}
}

func (s *Store) ListLocations(_ context.Context) ([]store.Location, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]store.Location, len(s.locations))
	copy(out, s.locations)
	return out, nil
}

func (s *Store) ListWBSCatalog(_ context.Context) ([]store.WBSItem, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]store.WBSItem, len(s.wbsCatalog))
	copy(out, s.wbsCatalog)
	return out, nil
}

func (s *Store) ListCityRates(ctx context.Context, city string) ([]store.RateBenchmark, error) {
	return s.ListAllRates(ctx, city)
}

func (s *Store) ListAllRates(_ context.Context, city string) ([]store.RateBenchmark, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	now := time.Now().UTC()
	var out []store.RateBenchmark
	for _, r := range s.cityRates {
		if city == "" || strings.EqualFold(r.City, city) {
			cp := r
			if eff, err := time.Parse("2006-01-02", cp.EffectiveDate); err == nil {
				cp.Staleness = string(rates.CheckStaleness(cp.VolatilityTier, eff, now))
			}
			out = append(out, cp)
		}
	}
	return out, nil
}

func (s *Store) UpsertRate(_ context.Context, rb store.RateBenchmark) (store.RateBenchmark, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if rb.EffectiveDate == "" {
		rb.EffectiveDate = time.Now().UTC().Format("2006-01-02")
	}
	if rb.VolatilityTier == "" {
		rb.VolatilityTier = "MEDIUM"
	}
	for i := range s.cityRates {
		if strings.EqualFold(s.cityRates[i].City, rb.City) && s.cityRates[i].WBSCode == rb.WBSCode {
			rb.ID = s.cityRates[i].ID
			s.cityRates[i] = rb
			return rb, nil
		}
	}
	if rb.ID == "" {
		rb.ID = uuid.NewString()
	}
	s.cityRates = append(s.cityRates, rb)
	return rb, nil
}

func (s *Store) GetBillingSettings(_ context.Context) (billing.Settings, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.billingSettings, nil
}

func (s *Store) UpdateBillingSettings(_ context.Context, cfg billing.Settings) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.billingSettings = cfg
	return nil
}

func (s *Store) CreateProject(_ context.Context, in store.CreateProjectInput) (store.ProjectRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seq++
	sqm, _, err := decimalx.ConvertToCanonical(in.BuiltUpAreaSqFt, "sqft", decimalx.BrassUnknown)
	if err != nil {
		return store.ProjectRecord{}, err
	}
	now := time.Now().UTC()
	rec := store.ProjectRecord{
		ID:              uuid.NewString(),
		OwnerUserID:     in.OwnerUserID,
		ProjectCode:     fmt.Sprintf("BC-2026-%04d", s.seq),
		CityName:        in.CityName,
		StateName:       in.StateName,
		StateCode:       in.StateCode,
		PinCode:         in.PinCode,
		Title:           in.Title,
		Service:         in.Service,
		AssignedTier:    in.AssignedTier,
		ReviewMode:      "AUTOMATED",
		Status:          project.StatusDraft,
		BuildingType:    in.BuildingType,
		FloorsLabel:     in.FloorsLabel,
		BuiltUpAreaSqFt: decimalx.Round4(in.BuiltUpAreaSqFt),
		BuiltUpAreaSqM:  decimalx.Round4(sqm),
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	s.projects[rec.ID] = rec
	s.projectOrder = append(s.projectOrder, rec.ID)
	return rec, nil
}

func (s *Store) ListProjects(_ context.Context) ([]store.ProjectRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]store.ProjectRecord, 0, len(s.projectOrder))
	for _, id := range s.projectOrder {
		out = append(out, s.projects[id])
	}
	return out, nil
}

func (s *Store) GetProject(_ context.Context, id string) (store.ProjectRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	rec, ok := s.projects[id]
	if !ok {
		return store.ProjectRecord{}, store.ErrNotFound
	}
	return rec, nil
}

func (s *Store) UpdateProjectStatus(_ context.Context, id string, to project.Status) (store.ProjectRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, ok := s.projects[id]
	if !ok {
		return store.ProjectRecord{}, store.ErrNotFound
	}
	next, err := project.Transition(rec.Status, to)
	if err != nil {
		return store.ProjectRecord{}, err
	}
	rec.Status = next
	rec.UpdatedAt = time.Now().UTC()
	s.projects[id] = rec
	return rec, nil
}

func (s *Store) SaveProjectQuote(_ context.Context, id string, q billing.QuoteBreakdown) (store.ProjectRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, ok := s.projects[id]
	if !ok {
		return store.ProjectRecord{}, store.ErrNotFound
	}
	if rec.Status == project.StatusDraft || rec.Status == project.StatusFailedNeedsReupload {
		next, err := project.Transition(rec.Status, project.StatusAutoPrecheck)
		if err != nil {
			return store.ProjectRecord{}, err
		}
		rec.Status = next
	}
	next, err := project.Transition(rec.Status, project.StatusQuoted)
	if err != nil {
		return store.ProjectRecord{}, err
	}
	rec.Status = next
	rec.AssignedTier = q.Tier
	rec.LatestQuote = &q
	rec.UpdatedAt = time.Now().UTC()
	s.projects[id] = rec
	return rec, nil
}

func (s *Store) SaveProjectPrecheck(_ context.Context, id string, pre document.PrecheckResult, q *billing.QuoteBreakdown) (store.ProjectRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, ok := s.projects[id]
	if !ok {
		return store.ProjectRecord{}, store.ErrNotFound
	}
	if rec.Status == project.StatusDraft || rec.Status == project.StatusFailedNeedsReupload {
		next, err := project.Transition(rec.Status, project.StatusAutoPrecheck)
		if err != nil {
			return store.ProjectRecord{}, err
		}
		rec.Status = next
	}
	target := project.StatusFailedNeedsReupload
	if pre.Passed {
		target = project.StatusQuoted
		rec.AssignedTier = pre.AssignedTier
	}
	next, err := project.Transition(rec.Status, target)
	if err != nil {
		return store.ProjectRecord{}, err
	}
	rec.Status = next
	rec.PrecheckResult = &pre
	rec.LatestQuote = q
	rec.UpdatedAt = time.Now().UTC()
	s.projects[id] = rec
	return rec, nil
}

func (s *Store) SaveProjectEvaluation(_ context.Context, id string, contractorItems []audit.ContractorItem, gate qa.GateResult) (store.ProjectRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, ok := s.projects[id]
	if !ok {
		return store.ProjectRecord{}, store.ErrNotFound
	}
	rec.ContractorItems = contractorItems
	rec.LatestGate = &gate
	rec.UpdatedAt = time.Now().UTC()
	s.projects[id] = rec
	return rec, nil
}

func (s *Store) CreateDocumentRevision(_ context.Context, projectID string, in store.CommitDocumentInput) (store.DocumentRevisionRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.projects[projectID]; !ok {
		return store.DocumentRevisionRecord{}, store.ErrNotFound
	}
	revNo := 1
	for _, rid := range s.projectRevs[projectID] {
		if existing := s.revisions[rid]; existing.OriginalFilename == in.OriginalFilename && existing.RevisionNo >= revNo {
			revNo = existing.RevisionNo + 1
		}
	}
	rec := store.DocumentRevisionRecord{
		ID:               uuid.NewString(),
		DocumentID:       uuid.NewString(),
		ProjectID:        projectID,
		RevisionNo:       revNo,
		Category:         in.Category,
		OriginalFilename: in.OriginalFilename,
		MimeType:         in.MimeType,
		FileSizeBytes:    in.FileSizeBytes,
		SHA256Checksum:   in.SHA256Checksum,
		S3ObjectKey:      in.S3ObjectKey,
		IsReadable:       in.IsReadable,
		CorruptReason:    in.CorruptReason,
		HasVectorScale:   in.HasVectorScale,
		CreatedAt:        time.Now().UTC(),
	}
	s.revisions[rec.ID] = rec
	s.projectRevs[projectID] = append(s.projectRevs[projectID], rec.ID)
	return rec, nil
}

func (s *Store) ListProjectDocuments(_ context.Context, projectID string) ([]store.DocumentRevisionRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if _, ok := s.projects[projectID]; !ok {
		return nil, store.ErrNotFound
	}
	ids := s.projectRevs[projectID]
	out := make([]store.DocumentRevisionRecord, 0, len(ids))
	for _, id := range ids {
		out = append(out, s.revisions[id])
	}
	return out, nil
}

func (s *Store) GetRevision(_ context.Context, revID string) (store.DocumentRevisionRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	rec, ok := s.revisions[revID]
	if !ok {
		return store.DocumentRevisionRecord{}, store.ErrNotFound
	}
	return rec, nil
}

func (s *Store) UpdateRevisionCalibration(_ context.Context, revID string, pxPerMeter decimal.Decimal, actor string) (store.DocumentRevisionRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, ok := s.revisions[revID]
	if !ok {
		return store.DocumentRevisionRecord{}, store.ErrNotFound
	}
	val := decimalx.Round4(pxPerMeter)
	rec.CalibrationPxPerM = &val
	rec.ScaleConfirmedBy = actor
	s.revisions[revID] = rec
	return rec, nil
}

func (s *Store) EnqueueJob(_ context.Context, job jobs.BackgroundJob) (jobs.BackgroundJob, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC()
	if job.ID == "" {
		job.ID = uuid.NewString()
	}
	if job.Status == "" {
		job.Status = jobs.StatusQueued
	}
	if job.MaxAttempts <= 0 {
		job.MaxAttempts = jobs.DefaultMaxAttempts
	}
	if job.RunAfter.IsZero() {
		job.RunAfter = now
	}
	job.CreatedAt = now
	job.UpdatedAt = now
	s.jobsMap[job.ID] = job
	s.jobOrder = append(s.jobOrder, job.ID)
	return job, nil
}

func (s *Store) ClaimNextJob(_ context.Context, workerID string, leaseSeconds int) (*jobs.BackgroundJob, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC()
	for _, id := range s.jobOrder {
		j := s.jobsMap[id]
		if j.Status == jobs.StatusQueued && !j.RunAfter.After(now) {
			j.Status = jobs.StatusRunning
			j.Attempts++
			j.LockedBy = workerID
			exp := now.Add(time.Duration(leaseSeconds) * time.Second)
			j.LockedUntil = &exp
			j.UpdatedAt = now
			s.jobsMap[id] = j
			cp := j
			return &cp, nil
		}
	}
	return nil, nil
}

func (s *Store) CompleteJob(_ context.Context, jobID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	j, ok := s.jobsMap[jobID]
	if !ok {
		return store.ErrNotFound
	}
	j.Status = jobs.StatusSucceeded
	j.LockedUntil = nil
	j.UpdatedAt = time.Now().UTC()
	s.jobsMap[jobID] = j
	return nil
}

func (s *Store) FailJob(_ context.Context, jobID string, errMsg string) (jobs.BackgroundJob, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	j, ok := s.jobsMap[jobID]
	if !ok {
		return jobs.BackgroundJob{}, store.ErrNotFound
	}
	now := time.Now().UTC()
	j.LastError = errMsg
	j.LockedBy = ""
	j.LockedUntil = nil
	j.UpdatedAt = now
	if j.Attempts >= j.MaxAttempts {
		j.Status = jobs.StatusDeadLetter
	} else {
		j.Status = jobs.StatusQueued
		j.RunAfter = now.Add(jobs.NextRetryDelay(j.Attempts))
	}
	s.jobsMap[jobID] = j
	return j, nil
}

func (s *Store) ListJobs(_ context.Context, projectID string) ([]jobs.BackgroundJob, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]jobs.BackgroundJob, 0, len(s.jobOrder))
	for _, id := range s.jobOrder {
		j := s.jobsMap[id]
		if projectID == "" || j.ProjectID == projectID {
			out = append(out, j)
		}
	}
	return out, nil
}

func (s *Store) RetryJob(_ context.Context, jobID string) (jobs.BackgroundJob, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	j, ok := s.jobsMap[jobID]
	if !ok {
		return jobs.BackgroundJob{}, store.ErrNotFound
	}
	now := time.Now().UTC()
	j.Status = jobs.StatusQueued
	j.Attempts = 0
	j.RunAfter = now
	j.LastError = ""
	j.UpdatedAt = now
	s.jobsMap[jobID] = j
	return j, nil
}

func (s *Store) ReplaceProjectStagingRecords(_ context.Context, projectID string, recs []staging.StagingRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.projects[projectID]; !ok {
		return store.ErrNotFound
	}
	cp := make([]staging.StagingRecord, len(recs))
	copy(cp, recs)
	s.projectStaging[projectID] = cp
	return nil
}

func (s *Store) ListProjectStagingRecords(_ context.Context, projectID string) ([]staging.StagingRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	recs := s.projectStaging[projectID]
	out := make([]staging.StagingRecord, len(recs))
	copy(out, recs)
	return out, nil
}

func (s *Store) SaveProjectReports(_ context.Context, projectID string, reps []store.ReportRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.projects[projectID]; !ok {
		return store.ErrNotFound
	}
	cp := make([]store.ReportRecord, len(reps))
	copy(cp, reps)
	s.projectReports[projectID] = cp
	return nil
}

func (s *Store) ListProjectReports(_ context.Context, projectID string) ([]store.ReportRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if _, ok := s.projects[projectID]; !ok {
		return nil, store.ErrNotFound
	}
	reps := s.projectReports[projectID]
	out := make([]store.ReportRecord, len(reps))
	copy(out, reps)
	return out, nil
}

func (s *Store) GetProjectReport(_ context.Context, projectID, reportID string) (store.ReportRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, r := range s.projectReports[projectID] {
		if r.ID == reportID {
			return r, nil
		}
	}
	return store.ReportRecord{}, store.ErrNotFound
}
