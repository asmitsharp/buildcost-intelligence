package decimalx

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/shopspring/decimal"
)

// RuleVersionV1 identifies the baseline IS 1200 / IS 456 deterministic ruleset.
const RuleVersionV1 = "IS1200_V1"

// BrassMode disambiguates regional Indian "Brass" billing units.
type BrassMode string

const (
	BrassUnknown BrassMode = ""
	BrassVolume  BrassMode = "VOLUME"
	BrassSurface BrassMode = "SURFACE"
)

var (
	// ErrAmbiguousBrassUnit is returned when a contractor quote states "Brass" without volume/surface confirmation.
	ErrAmbiguousBrassUnit = errors.New("ambiguous regional unit 'brass': requires customer confirmation of volume (100 cu ft) vs surface (100 sq ft)")
	// ErrUnsupportedUnit is returned when a unit cannot be safely normalized without user input.
	ErrUnsupportedUnit = errors.New("unsupported or unrecognized measurement unit")
	// ErrNegativeSqrt is returned when attempting sqrt on a negative decimal.
	ErrNegativeSqrt = errors.New("cannot compute square root of negative decimal")
)

var (
	zero = decimal.Zero
	one  = decimal.NewFromInt(1)
	two  = decimal.NewFromInt(2)
	ten  = decimal.NewFromInt(10)

	ftToM      = D("0.3048")
	sqftToSqm  = D("0.09290304")
	cuftToCum  = D("0.0283168466")
	brassToCum = D("2.83168466")
	brassToSqm = D("9.290304")
	bagToKg    = D("50")
	quintalKg  = D("100")
	mtToKg     = D("1000")
)

// D parses a decimal literal string and panics only if malformed (intended for compile-time constants).
func D(s string) decimal.Decimal {
	v, err := decimal.NewFromString(strings.TrimSpace(s))
	if err != nil {
		panic(fmt.Sprintf("decimalx.D invalid literal %q: %v", s, err))
	}
	return v
}

// ParseDecimal parses an external decimal input string safely.
func ParseDecimal(s string) (decimal.Decimal, error) {
	return decimal.NewFromString(strings.TrimSpace(s))
}

// Round2 applies IS 2 / IS 1200 standard half-up rounding to 2 decimal places (0.01 m2, m3, kg, INR).
func Round2(v decimal.Decimal) decimal.Decimal {
	return v.Round(2)
}

// Round4 applies 4-decimal precision booking for intermediate normalized storage (NUMERIC(14,4)).
func Round4(v decimal.Decimal) decimal.Decimal {
	return v.Round(4)
}

// Sqrt computes a deterministic fixed-point square root via Newton-Raphson without float64.
func Sqrt(x decimal.Decimal, scale int32) (decimal.Decimal, error) {
	if x.IsNegative() {
		return zero, ErrNegativeSqrt
	}
	if x.IsZero() {
		return zero, nil
	}
	if scale < 4 {
		scale = 4
	}
	workScale := scale + 6
	eps := one.Shift(-workScale)

	guess := x.Div(two)
	if x.LessThan(one) {
		guess = one
	}
	for i := 0; i < 80; i++ {
		next := guess.Add(x.DivRound(guess, workScale)).DivRound(two, workScale)
		if next.Sub(guess).Abs().LessThanOrEqual(eps) {
			return next.Round(scale), nil
		}
		guess = next
	}
	return guess.Round(scale), nil
}

// ConvertToCanonical normalizes Indian contractor units into canonical SI units.
func ConvertToCanonical(qty decimal.Decimal, rawUnit string, brassMode BrassMode) (decimal.Decimal, string, error) {
	u := strings.ToLower(strings.TrimSpace(rawUnit))
	u = strings.ReplaceAll(u, ".", "")
	u = strings.Join(strings.Fields(u), " ")

	switch u {
	case "m", "rm", "rmt", "meter", "metre":
		return qty, "m", nil
	case "m2", "m²", "sqm", "sq m", "sqmt", "sq mtr":
		return qty, "m2", nil
	case "m3", "m³", "cum", "cu m", "cubic meter", "cubic metre":
		return qty, "m3", nil
	case "kg", "kgs":
		return qty, "kg", nil
	case "mt", "tonne", "tonnes":
		return qty.Mul(mtToKg), "kg", nil
	case "quintal", "qtl":
		return qty.Mul(quintalKg), "kg", nil
	case "bag", "bags":
		return qty.Mul(bagToKg), "kg", nil
	case "nos", "no", "each", "pc", "pcs", "unit":
		return qty, "Nos", nil
	case "point", "points", "pt", "pts":
		return qty, "Point", nil
	case "ls", "lump sum", "lumpsum", "job":
		return qty, "LS", nil
	case "ft", "rft", "feet", "foot":
		return qty.Mul(ftToM), "m", nil
	case "sqft", "sq ft", "sft", "sqfeet":
		return qty.Mul(sqftToSqm), "m2", nil
	case "cuft", "cu ft", "cft":
		return qty.Mul(cuftToCum), "m3", nil
	case "brass":
		switch brassMode {
		case BrassVolume:
			return qty.Mul(brassToCum), "m3", nil
		case BrassSurface:
			return qty.Mul(brassToSqm), "m2", nil
		default:
			return zero, "", ErrAmbiguousBrassUnit
		}
	default:
		return zero, "", fmt.Errorf("%w: %q", ErrUnsupportedUnit, rawUnit)
	}
}

// CalculationTrace captures an immutable deterministic formula audit record.
type CalculationTrace struct {
	RuleVersion  string          `json:"rule_version"`
	FormulaID    string          `json:"formula_id"`
	InputsJSON   json.RawMessage `json:"inputs_json"`
	RawOutput    decimal.Decimal `json:"raw_output"`
	BookedOutput decimal.Decimal `json:"booked_output"`
	Unit         string          `json:"unit"`
	SHA256Trace  string          `json:"sha256_trace"`
}

// NewTrace serializes inputs canonically and computes a deterministic SHA-256 verification digest.
func NewTrace(formulaID string, inputs any, raw decimal.Decimal, booked decimal.Decimal, unit string) (CalculationTrace, error) {
	inBytes, err := json.Marshal(inputs)
	if err != nil {
		return CalculationTrace{}, err
	}
	payload := fmt.Sprintf("%s|%s|%s|%s|%s|%s",
		RuleVersionV1, formulaID, string(inBytes), raw.String(), booked.String(), unit)
	sum := sha256.Sum256([]byte(payload))
	return CalculationTrace{
		RuleVersion:  RuleVersionV1,
		FormulaID:    formulaID,
		InputsJSON:   inBytes,
		RawOutput:    raw,
		BookedOutput: booked,
		Unit:         unit,
		SHA256Trace:  hex.EncodeToString(sum[:]),
	}, nil
}
