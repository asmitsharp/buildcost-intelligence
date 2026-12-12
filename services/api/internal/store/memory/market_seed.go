package memory

import (
	"context"
	"strings"
	"time"

	"github.com/buildcost/api/internal/billing"
	"github.com/buildcost/api/internal/calc/decimalx"
	"github.com/buildcost/api/internal/project"
	"github.com/buildcost/api/internal/store"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

func dList(vals ...string) []decimal.Decimal {
	out := make([]decimal.Decimal, len(vals))
	for i, v := range vals {
		out[i] = decimalx.D(v)
	}
	return out
}

func defaultMarketQuotes() []store.MarketQuote {
	now := time.Now().UTC()
	return []store.MarketQuote{
		// Varanasi
		{ID: "mq-var-cem", City: "Varanasi", MaterialCode: "MAT-CEM-50", MaterialName: "OPC 43 / PPC Cement", Specification: "50 kg bag (UltraTech / ACC / Prism indicative)", Unit: "Bag", LowINR: decimalx.D("370.00"), MedianINR: decimalx.D("385.00"), HighINR: decimalx.D("405.00"), Prev7dINR: decimalx.D("380.00"), Delta7dPct: decimalx.D("1.32"), VolatilityTier: "HIGH", SampleCount: 6, SourceSummary: "UP retail aggregator median", Sparkline: dList("376", "378", "380", "382", "381", "384", "385"), CapturedAt: now},
		{ID: "mq-var-tmt", City: "Varanasi", MaterialCode: "MAT-TMT-500D", MaterialName: "TMT Steel Bar Fe500D", Specification: "12mm / 16mm IS 1786 retail bundle", Unit: "kg", LowINR: decimalx.D("61.50"), MedianINR: decimalx.D("64.00"), HighINR: decimalx.D("67.50"), Prev7dINR: decimalx.D("65.20"), Delta7dPct: decimalx.D("-1.84"), VolatilityTier: "HIGH", SampleCount: 6, SourceSummary: "Eastern UP steel mandi index", Sparkline: dList("65.5", "65.2", "64.8", "64.5", "64.4", "64.1", "64.0"), CapturedAt: now},
		{ID: "mq-var-snd", City: "Varanasi", MaterialCode: "MAT-SAND-RIV", MaterialName: "Coarse River Sand (Morrum)", Specification: "Zone II washed river sand (per cft)", Unit: "cft", LowINR: decimalx.D("58.00"), MedianINR: decimalx.D("64.00"), HighINR: decimalx.D("72.00"), Prev7dINR: decimalx.D("62.00"), Delta7dPct: decimalx.D("3.23"), VolatilityTier: "HIGH", SampleCount: 5, SourceSummary: "Sonbhadra/Varanasi retail band", Sparkline: dList("61", "62", "62", "63", "63", "64", "64"), CapturedAt: now},
		{ID: "mq-var-agg", City: "Varanasi", MaterialCode: "MAT-AGG-20", MaterialName: "20mm Crushed Stone Aggregate", Specification: "Hard granite/quartzite graded ballast", Unit: "cft", LowINR: decimalx.D("52.00"), MedianINR: decimalx.D("56.00"), HighINR: decimalx.D("62.00"), Prev7dINR: decimalx.D("56.00"), Delta7dPct: decimalx.D("0.00"), VolatilityTier: "MEDIUM", SampleCount: 5, SourceSummary: "UPPWD / Mirzapur crusher index", Sparkline: dList("56", "56", "55", "56", "56", "56", "56"), CapturedAt: now},
		{ID: "mq-var-brk", City: "Varanasi", MaterialCode: "MAT-BRK-CLAY", MaterialName: "First-Class Clay Bricks", Specification: "Kiln-burnt Class-A modular/traditional", Unit: "1000 Nos", LowINR: decimalx.D("7400.00"), MedianINR: decimalx.D("7900.00"), HighINR: decimalx.D("8600.00"), Prev7dINR: decimalx.D("7800.00"), Delta7dPct: decimalx.D("1.28"), VolatilityTier: "MEDIUM", SampleCount: 5, SourceSummary: "Varanasi brick kiln composite", Sparkline: dList("7750", "7800", "7800", "7850", "7850", "7900", "7900"), CapturedAt: now},
		{ID: "mq-var-aac", City: "Varanasi", MaterialCode: "MAT-AAC-200", MaterialName: "AAC Block 200mm", Specification: "600x200x200mm IS 2185 autoclave block", Unit: "m3", LowINR: decimalx.D("3850.00"), MedianINR: decimalx.D("4150.00"), HighINR: decimalx.D("4450.00"), Prev7dINR: decimalx.D("4100.00"), Delta7dPct: decimalx.D("1.22"), VolatilityTier: "MEDIUM", SampleCount: 4, SourceSummary: "Eastern UP AAC dealer composite", Sparkline: dList("4080", "4100", "4100", "4120", "4120", "4140", "4150"), CapturedAt: now},
		{ID: "mq-var-til", City: "Varanasi", MaterialCode: "MAT-TILE-VIT", MaterialName: "Vitrified Floor Tiles (GVT)", Specification: "600x600mm double-charge / GVT standard", Unit: "sq ft", LowINR: decimalx.D("48.00"), MedianINR: decimalx.D("58.00"), HighINR: decimalx.D("74.00"), Prev7dINR: decimalx.D("58.00"), Delta7dPct: decimalx.D("0.00"), VolatilityTier: "LOW", SampleCount: 5, SourceSummary: "Retail showroom median band", Sparkline: dList("58", "58", "58", "58", "58", "58", "58"), CapturedAt: now},

		// Patna
		{ID: "mq-pat-cem", City: "Patna", MaterialCode: "MAT-CEM-50", MaterialName: "OPC 43 / PPC Cement", Specification: "50 kg bag (UltraTech / Dalmia / ACC indicative)", Unit: "Bag", LowINR: decimalx.D("380.00"), MedianINR: decimalx.D("395.00"), HighINR: decimalx.D("415.00"), Prev7dINR: decimalx.D("390.00"), Delta7dPct: decimalx.D("1.28"), VolatilityTier: "HIGH", SampleCount: 6, SourceSummary: "Bihar retail aggregator median", Sparkline: dList("388", "390", "390", "392", "394", "394", "395"), CapturedAt: now},
		{ID: "mq-pat-tmt", City: "Patna", MaterialCode: "MAT-TMT-500D", MaterialName: "TMT Steel Bar Fe500D", Specification: "12mm / 16mm IS 1786 retail bundle", Unit: "kg", LowINR: decimalx.D("62.50"), MedianINR: decimalx.D("65.50"), HighINR: decimalx.D("69.00"), Prev7dINR: decimalx.D("66.50"), Delta7dPct: decimalx.D("-1.50"), VolatilityTier: "HIGH", SampleCount: 6, SourceSummary: "Patna steel market composite", Sparkline: dList("66.8", "66.5", "66.2", "66.0", "65.8", "65.6", "65.5"), CapturedAt: now},
		{ID: "mq-pat-snd", City: "Patna", MaterialCode: "MAT-SAND-RIV", MaterialName: "Coarse River Sand (Sone)", Specification: "Zone II Sone river sand (per cft)", Unit: "cft", LowINR: decimalx.D("60.00"), MedianINR: decimalx.D("68.00"), HighINR: decimalx.D("76.00"), Prev7dINR: decimalx.D("65.00"), Delta7dPct: decimalx.D("4.62"), VolatilityTier: "HIGH", SampleCount: 5, SourceSummary: "Patna/Bihta ghat retail band", Sparkline: dList("64", "65", "66", "66", "67", "67", "68"), CapturedAt: now},
		{ID: "mq-pat-agg", City: "Patna", MaterialCode: "MAT-AGG-20", MaterialName: "20mm Crushed Stone Aggregate", Specification: "Pakur/Sheikhpura black stone chips", Unit: "cft", LowINR: decimalx.D("58.00"), MedianINR: decimalx.D("64.00"), HighINR: decimalx.D("70.00"), Prev7dINR: decimalx.D("63.00"), Delta7dPct: decimalx.D("1.59"), VolatilityTier: "MEDIUM", SampleCount: 5, SourceSummary: "Bihar BCD / crusher retail band", Sparkline: dList("62", "63", "63", "63", "64", "64", "64"), CapturedAt: now},
		{ID: "mq-pat-brk", City: "Patna", MaterialCode: "MAT-BRK-CLAY", MaterialName: "First-Class Clay Bricks", Specification: "Kiln-burnt Class-A 10-inch brick", Unit: "1000 Nos", LowINR: decimalx.D("8200.00"), MedianINR: decimalx.D("8800.00"), HighINR: decimalx.D("9500.00"), Prev7dINR: decimalx.D("8700.00"), Delta7dPct: decimalx.D("1.15"), VolatilityTier: "MEDIUM", SampleCount: 5, SourceSummary: "Patna suburban kiln composite", Sparkline: dList("8650", "8700", "8700", "8750", "8750", "8800", "8800"), CapturedAt: now},
		{ID: "mq-pat-aac", City: "Patna", MaterialCode: "MAT-AAC-200", MaterialName: "AAC Block 200mm", Specification: "600x200x200mm IS 2185 autoclave block", Unit: "m3", LowINR: decimalx.D("4050.00"), MedianINR: decimalx.D("4350.00"), HighINR: decimalx.D("4650.00"), Prev7dINR: decimalx.D("4300.00"), Delta7dPct: decimalx.D("1.16"), VolatilityTier: "MEDIUM", SampleCount: 4, SourceSummary: "Patna AAC distributor band", Sparkline: dList("4280", "4300", "4310", "4320", "4330", "4340", "4350"), CapturedAt: now},
		{ID: "mq-pat-til", City: "Patna", MaterialCode: "MAT-TILE-VIT", MaterialName: "Vitrified Floor Tiles (GVT)", Specification: "600x600mm double-charge / GVT standard", Unit: "sq ft", LowINR: decimalx.D("50.00"), MedianINR: decimalx.D("60.00"), HighINR: decimalx.D("78.00"), Prev7dINR: decimalx.D("60.00"), Delta7dPct: decimalx.D("0.00"), VolatilityTier: "LOW", SampleCount: 5, SourceSummary: "Patna retail tile index", Sparkline: dList("60", "60", "60", "60", "60", "60", "60"), CapturedAt: now},

		// Lucknow
		{ID: "mq-lko-cem", City: "Lucknow", MaterialCode: "MAT-CEM-50", MaterialName: "OPC 43 / PPC Cement", Specification: "50 kg bag (UltraTech / Birla / ACC indicative)", Unit: "Bag", LowINR: decimalx.D("375.00"), MedianINR: decimalx.D("390.00"), HighINR: decimalx.D("410.00"), Prev7dINR: decimalx.D("385.00"), Delta7dPct: decimalx.D("1.30"), VolatilityTier: "HIGH", SampleCount: 6, SourceSummary: "Central UP retail aggregator", Sparkline: dList("384", "385", "386", "387", "388", "389", "390"), CapturedAt: now},
		{ID: "mq-lko-tmt", City: "Lucknow", MaterialCode: "MAT-TMT-500D", MaterialName: "TMT Steel Bar Fe500D", Specification: "12mm / 16mm IS 1786 retail bundle", Unit: "kg", LowINR: decimalx.D("62.00"), MedianINR: decimalx.D("64.50"), HighINR: decimalx.D("68.00"), Prev7dINR: decimalx.D("65.50"), Delta7dPct: decimalx.D("-1.53"), VolatilityTier: "HIGH", SampleCount: 6, SourceSummary: "Lucknow steel dealer median", Sparkline: dList("65.8", "65.5", "65.1", "64.9", "64.7", "64.6", "64.5"), CapturedAt: now},
		{ID: "mq-lko-snd", City: "Lucknow", MaterialCode: "MAT-SAND-RIV", MaterialName: "Coarse River Sand (Morrum)", Specification: "Zone II Banda/Hamirpur morrum (per cft)", Unit: "cft", LowINR: decimalx.D("62.00"), MedianINR: decimalx.D("69.00"), HighINR: decimalx.D("76.00"), Prev7dINR: decimalx.D("67.00"), Delta7dPct: decimalx.D("2.99"), VolatilityTier: "HIGH", SampleCount: 5, SourceSummary: "Lucknow retail morrum band", Sparkline: dList("66", "67", "67", "68", "68", "69", "69"), CapturedAt: now},
		{ID: "mq-lko-agg", City: "Lucknow", MaterialCode: "MAT-AGG-20", MaterialName: "20mm Crushed Stone Aggregate", Specification: "Hard granite/quartzite graded ballast", Unit: "cft", LowINR: decimalx.D("55.00"), MedianINR: decimalx.D("60.00"), HighINR: decimalx.D("66.00"), Prev7dINR: decimalx.D("60.00"), Delta7dPct: decimalx.D("0.00"), VolatilityTier: "MEDIUM", SampleCount: 5, SourceSummary: "UPPWD / Jhansi ballast index", Sparkline: dList("60", "60", "60", "60", "60", "60", "60"), CapturedAt: now},
		{ID: "mq-lko-brk", City: "Lucknow", MaterialCode: "MAT-BRK-CLAY", MaterialName: "First-Class Clay Bricks", Specification: "Kiln-burnt Class-A brick", Unit: "1000 Nos", LowINR: decimalx.D("7600.00"), MedianINR: decimalx.D("8200.00"), HighINR: decimalx.D("8900.00"), Prev7dINR: decimalx.D("8100.00"), Delta7dPct: decimalx.D("1.23"), VolatilityTier: "MEDIUM", SampleCount: 5, SourceSummary: "Lucknow/Barabanki kiln median", Sparkline: dList("8050", "8100", "8120", "8150", "8180", "8190", "8200"), CapturedAt: now},
		{ID: "mq-lko-aac", City: "Lucknow", MaterialCode: "MAT-AAC-200", MaterialName: "AAC Block 200mm", Specification: "600x200x200mm IS 2185 autoclave block", Unit: "m3", LowINR: decimalx.D("3800.00"), MedianINR: decimalx.D("4100.00"), HighINR: decimalx.D("4400.00"), Prev7dINR: decimalx.D("4050.00"), Delta7dPct: decimalx.D("1.23"), VolatilityTier: "MEDIUM", SampleCount: 4, SourceSummary: "Lucknow AAC supply composite", Sparkline: dList("4030", "4050", "4060", "4070", "4080", "4090", "4100"), CapturedAt: now},
		{ID: "mq-lko-til", City: "Lucknow", MaterialCode: "MAT-TILE-VIT", MaterialName: "Vitrified Floor Tiles (GVT)", Specification: "600x600mm double-charge / GVT standard", Unit: "sq ft", LowINR: decimalx.D("50.00"), MedianINR: decimalx.D("62.00"), HighINR: decimalx.D("80.00"), Prev7dINR: decimalx.D("62.00"), Delta7dPct: decimalx.D("0.00"), VolatilityTier: "LOW", SampleCount: 5, SourceSummary: "Lucknow showroom median band", Sparkline: dList("62", "62", "62", "62", "62", "62", "62"), CapturedAt: now},

		// Delhi
		{ID: "mq-del-cem", City: "Delhi", MaterialCode: "MAT-CEM-50", MaterialName: "OPC 43 / PPC Cement", Specification: "50 kg bag (UltraTech / JK / Ambuja indicative)", Unit: "Bag", LowINR: decimalx.D("385.00"), MedianINR: decimalx.D("405.00"), HighINR: decimalx.D("425.00"), Prev7dINR: decimalx.D("400.00"), Delta7dPct: decimalx.D("1.25"), VolatilityTier: "HIGH", SampleCount: 7, SourceSummary: "Delhi NCR dealer composite", Sparkline: dList("398", "400", "401", "402", "403", "404", "405"), CapturedAt: now},
		{ID: "mq-del-tmt", City: "Delhi", MaterialCode: "MAT-TMT-500D", MaterialName: "TMT Steel Bar Fe500D", Specification: "12mm / 16mm IS 1786 retail bundle", Unit: "kg", LowINR: decimalx.D("63.00"), MedianINR: decimalx.D("66.00"), HighINR: decimalx.D("70.00"), Prev7dINR: decimalx.D("67.20"), Delta7dPct: decimalx.D("-1.79"), VolatilityTier: "HIGH", SampleCount: 7, SourceSummary: "Naraina/NCR steel index", Sparkline: dList("67.5", "67.2", "66.9", "66.6", "66.4", "66.2", "66.0"), CapturedAt: now},
		{ID: "mq-del-snd", City: "Delhi", MaterialCode: "MAT-SAND-RIV", MaterialName: "Coarse River Sand (Badarpur/Yamuna)", Specification: "Zone II washed coarse sand (per cft)", Unit: "cft", LowINR: decimalx.D("66.00"), MedianINR: decimalx.D("74.00"), HighINR: decimalx.D("84.00"), Prev7dINR: decimalx.D("72.00"), Delta7dPct: decimalx.D("2.78"), VolatilityTier: "HIGH", SampleCount: 6, SourceSummary: "Delhi NCR building material band", Sparkline: dList("71", "72", "72", "73", "73", "74", "74"), CapturedAt: now},
		{ID: "mq-del-agg", City: "Delhi", MaterialCode: "MAT-AGG-20", MaterialName: "20mm Crushed Stone Aggregate", Specification: "Haryana/Rajasthan graded stone ballast", Unit: "cft", LowINR: decimalx.D("58.00"), MedianINR: decimalx.D("63.00"), HighINR: decimalx.D("70.00"), Prev7dINR: decimalx.D("63.00"), Delta7dPct: decimalx.D("0.00"), VolatilityTier: "MEDIUM", SampleCount: 6, SourceSummary: "CPWD DSR / NCR retail band", Sparkline: dList("63", "63", "63", "63", "63", "63", "63"), CapturedAt: now},
		{ID: "mq-del-brk", City: "Delhi", MaterialCode: "MAT-BRK-CLAY", MaterialName: "First-Class Clay Bricks", Specification: "Kiln-burnt Class-A brick (NCR supply)", Unit: "1000 Nos", LowINR: decimalx.D("8600.00"), MedianINR: decimalx.D("9200.00"), HighINR: decimalx.D("9900.00"), Prev7dINR: decimalx.D("9100.00"), Delta7dPct: decimalx.D("1.10"), VolatilityTier: "MEDIUM", SampleCount: 5, SourceSummary: "NCR perimeter kiln composite", Sparkline: dList("9050", "9100", "9120", "9140", "9160", "9180", "9200"), CapturedAt: now},
		{ID: "mq-del-aac", City: "Delhi", MaterialCode: "MAT-AAC-200", MaterialName: "AAC Block 200mm", Specification: "600x200x200mm IS 2185 autoclave block", Unit: "m3", LowINR: decimalx.D("3950.00"), MedianINR: decimalx.D("4250.00"), HighINR: decimalx.D("4600.00"), Prev7dINR: decimalx.D("4200.00"), Delta7dPct: decimalx.D("1.19"), VolatilityTier: "MEDIUM", SampleCount: 5, SourceSummary: "NCR AAC factory-direct band", Sparkline: dList("4180", "4200", "4210", "4220", "4230", "4240", "4250"), CapturedAt: now},
		{ID: "mq-del-til", City: "Delhi", MaterialCode: "MAT-TILE-VIT", MaterialName: "Vitrified Floor Tiles (GVT)", Specification: "600x600mm double-charge / GVT standard", Unit: "sq ft", LowINR: decimalx.D("55.00"), MedianINR: decimalx.D("68.00"), HighINR: decimalx.D("88.00"), Prev7dINR: decimalx.D("68.00"), Delta7dPct: decimalx.D("0.00"), VolatilityTier: "LOW", SampleCount: 6, SourceSummary: "Delhi retail showroom band", Sparkline: dList("68", "68", "68", "68", "68", "68", "68"), CapturedAt: now},

		// Gurgaon
		{ID: "mq-ggn-cem", City: "Gurgaon", MaterialCode: "MAT-CEM-50", MaterialName: "OPC 43 / PPC Cement", Specification: "50 kg bag (UltraTech / Ambuja / Shree indicative)", Unit: "Bag", LowINR: decimalx.D("390.00"), MedianINR: decimalx.D("410.00"), HighINR: decimalx.D("430.00"), Prev7dINR: decimalx.D("405.00"), Delta7dPct: decimalx.D("1.23"), VolatilityTier: "HIGH", SampleCount: 7, SourceSummary: "Gurgaon retail aggregator", Sparkline: dList("402", "405", "406", "407", "408", "409", "410"), CapturedAt: now},
		{ID: "mq-ggn-tmt", City: "Gurgaon", MaterialCode: "MAT-TMT-500D", MaterialName: "TMT Steel Bar Fe500D", Specification: "12mm / 16mm IS 1786 retail bundle", Unit: "kg", LowINR: decimalx.D("63.50"), MedianINR: decimalx.D("66.50"), HighINR: decimalx.D("70.50"), Prev7dINR: decimalx.D("67.50"), Delta7dPct: decimalx.D("-1.48"), VolatilityTier: "HIGH", SampleCount: 7, SourceSummary: "Gurgaon/Manesar steel index", Sparkline: dList("67.8", "67.5", "67.2", "67.0", "66.8", "66.6", "66.5"), CapturedAt: now},
		{ID: "mq-ggn-snd", City: "Gurgaon", MaterialCode: "MAT-SAND-RIV", MaterialName: "Coarse River Sand / Washed M-Sand", Specification: "Zone II coarse sand (per cft)", Unit: "cft", LowINR: decimalx.D("68.00"), MedianINR: decimalx.D("76.00"), HighINR: decimalx.D("86.00"), Prev7dINR: decimalx.D("74.00"), Delta7dPct: decimalx.D("2.70"), VolatilityTier: "HIGH", SampleCount: 6, SourceSummary: "Gurgaon/Sohna retail band", Sparkline: dList("73", "74", "74", "75", "75", "76", "76"), CapturedAt: now},
		{ID: "mq-ggn-agg", City: "Gurgaon", MaterialCode: "MAT-AGG-20", MaterialName: "20mm Crushed Stone Aggregate", Specification: "Aravalli/Rajasthan graded ballast", Unit: "cft", LowINR: decimalx.D("60.00"), MedianINR: decimalx.D("65.00"), HighINR: decimalx.D("72.00"), Prev7dINR: decimalx.D("65.00"), Delta7dPct: decimalx.D("0.00"), VolatilityTier: "MEDIUM", SampleCount: 6, SourceSummary: "Haryana HSR / Gurgaon band", Sparkline: dList("65", "65", "65", "65", "65", "65", "65"), CapturedAt: now},
		{ID: "mq-ggn-brk", City: "Gurgaon", MaterialCode: "MAT-BRK-CLAY", MaterialName: "First-Class Clay Bricks", Specification: "Kiln-burnt Class-A brick (Jhajjar/Sohna)", Unit: "1000 Nos", LowINR: decimalx.D("8800.00"), MedianINR: decimalx.D("9500.00"), HighINR: decimalx.D("10200.00"), Prev7dINR: decimalx.D("9400.00"), Delta7dPct: decimalx.D("1.06"), VolatilityTier: "MEDIUM", SampleCount: 5, SourceSummary: "Jhajjar/Sohna kiln composite", Sparkline: dList("9350", "9400", "9420", "9440", "9460", "9480", "9500"), CapturedAt: now},
		{ID: "mq-ggn-aac", City: "Gurgaon", MaterialCode: "MAT-AAC-200", MaterialName: "AAC Block 200mm", Specification: "600x200x200mm IS 2185 autoclave block", Unit: "m3", LowINR: decimalx.D("4000.00"), MedianINR: decimalx.D("4300.00"), HighINR: decimalx.D("4650.00"), Prev7dINR: decimalx.D("4250.00"), Delta7dPct: decimalx.D("1.18"), VolatilityTier: "MEDIUM", SampleCount: 5, SourceSummary: "Gurgaon AAC distributor band", Sparkline: dList("4230", "4250", "4260", "4270", "4280", "4290", "4300"), CapturedAt: now},
		{ID: "mq-ggn-til", City: "Gurgaon", MaterialCode: "MAT-TILE-VIT", MaterialName: "Vitrified Floor Tiles (GVT)", Specification: "600x600mm double-charge / GVT standard", Unit: "sq ft", LowINR: decimalx.D("58.00"), MedianINR: decimalx.D("72.00"), HighINR: decimalx.D("92.00"), Prev7dINR: decimalx.D("72.00"), Delta7dPct: decimalx.D("0.00"), VolatilityTier: "LOW", SampleCount: 6, SourceSummary: "Gurgaon retail showroom band", Sparkline: dList("72", "72", "72", "72", "72", "72", "72"), CapturedAt: now},
	}
}

func (s *Store) ListMarketQuotes(_ context.Context, city string) ([]store.MarketQuote, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]store.MarketQuote, 0, len(s.marketQuotes))
	for _, q := range s.marketQuotes {
		if city == "" || strings.EqualFold(q.City, city) {
			out = append(out, q)
		}
	}
	return out, nil
}

func (s *Store) UpsertMarketQuote(_ context.Context, q store.MarketQuote) (store.MarketQuote, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if q.CapturedAt.IsZero() {
		q.CapturedAt = time.Now().UTC()
	}
	for i := range s.marketQuotes {
		if strings.EqualFold(s.marketQuotes[i].City, q.City) && strings.EqualFold(s.marketQuotes[i].MaterialCode, q.MaterialCode) {
			q.ID = s.marketQuotes[i].ID
			if len(q.Sparkline) == 0 {
				spark := append([]decimal.Decimal(nil), s.marketQuotes[i].Sparkline...)
				spark = append(spark, q.MedianINR)
				if len(spark) > 7 {
					spark = spark[len(spark)-7:]
				}
				q.Sparkline = spark
			}
			s.marketQuotes[i] = q
			return q, nil
		}
	}
	if q.ID == "" {
		q.ID = uuid.NewString()
	}
	if len(q.Sparkline) == 0 {
		q.Sparkline = []decimal.Decimal{q.Prev7dINR, q.MedianINR}
	}
	s.marketQuotes = append(s.marketQuotes, q)
	return q, nil
}

func (s *Store) SaveRazorpayOrder(_ context.Context, ord billing.RazorpayOrder) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.razorpayOrders[ord.OrderID] = ord
	return nil
}

func (s *Store) GetRazorpayOrder(_ context.Context, orderID string) (billing.RazorpayOrder, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ord, ok := s.razorpayOrders[orderID]
	if !ok {
		return billing.RazorpayOrder{}, store.ErrNotFound
	}
	return ord, nil
}

func (s *Store) SaveInvoice(_ context.Context, inv billing.InvoiceRecord) (billing.InvoiceRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if inv.ID == "" {
		inv.ID = uuid.NewString()
	}
	s.projectInvoices[inv.ProjectID] = inv
	return inv, nil
}

func (s *Store) GetProjectInvoice(_ context.Context, projectID string) (billing.InvoiceRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	inv, ok := s.projectInvoices[projectID]
	if !ok {
		return billing.InvoiceRecord{}, store.ErrNotFound
	}
	return inv, nil
}

func (s *Store) NextInvoiceSeq(_ context.Context) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.invoiceSeq++
	return s.invoiceSeq
}

func (s *Store) MarkFreeRerunUsed(_ context.Context, projectID string) (store.ProjectRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, ok := s.projects[projectID]
	if !ok {
		return store.ProjectRecord{}, store.ErrNotFound
	}
	rec.FreeRerunUsed = true
	rec.Status = project.StatusNeedsUserConfirmation
	rec.UpdatedAt = time.Now().UTC()
	s.projects[projectID] = rec
	return rec, nil
}

func (s *Store) CreateSupportTicket(_ context.Context, t store.SupportTicket) (store.SupportTicket, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.projects[t.ProjectID]; !ok {
		return store.SupportTicket{}, store.ErrNotFound
	}
	if t.ID == "" {
		t.ID = uuid.NewString()
	}
	if t.Status == "" {
		t.Status = "OPEN"
	}
	t.CreatedAt = time.Now().UTC()
	s.projectTickets[t.ProjectID] = append(s.projectTickets[t.ProjectID], t)
	return t, nil
}

func (s *Store) ListSupportTickets(_ context.Context, projectID string) ([]store.SupportTicket, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if _, ok := s.projects[projectID]; !ok {
		return nil, store.ErrNotFound
	}
	list := s.projectTickets[projectID]
	out := make([]store.SupportTicket, len(list))
	copy(out, list)
	return out, nil
}
