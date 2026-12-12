package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/buildcost/api/internal/calc/audit"
	"github.com/buildcost/api/internal/qa"
	"github.com/shopspring/decimal"
)

// NarrativeOutput holds homeowner-facing explanation and contractor question returned by AI or fallback.
type NarrativeOutput struct {
	HomeownerExplanation string `json:"homeowner_explanation"`
	ContractorQuestion   string `json:"contractor_question"`
	NumericCheckPassed   bool   `json:"numeric_check_passed"`
	UsedFallback         bool   `json:"used_fallback"`
}

// Gateway defines the provider-agnostic structured AI text drafting contract.
type Gateway interface {
	DraftFindingNarrative(ctx context.Context, finding audit.AuditFinding) (NarrativeOutput, error)
}

// DeterministicGateway provides zero-network, zero-hallucination narrative drafting from finding templates.
type DeterministicGateway struct{}

// DraftFindingNarrative formats canonical finding fields directly without calling an external LLM.
func (DeterministicGateway) DraftFindingNarrative(_ context.Context, finding audit.AuditFinding) (NarrativeOutput, error) {
	return NarrativeOutput{
		HomeownerExplanation: finding.Explanation,
		ContractorQuestion:   finding.ContractorQuestion,
		NumericCheckPassed:   true,
		UsedFallback:         false,
	}, nil
}

// OpenAICompatibleGateway calls any OpenAI-compatible JSON chat endpoint behind the deterministic firewall.
type OpenAICompatibleGateway struct {
	APIURL     string
	APIKey     string
	Model      string
	HTTPClient *http.Client
}

// DraftFindingNarrative requests a JSON-mode explanation constrained to structured finding data.
func (g *OpenAICompatibleGateway) DraftFindingNarrative(ctx context.Context, finding audit.AuditFinding) (NarrativeOutput, error) {
	if strings.TrimSpace(g.APIKey) == "" || strings.TrimSpace(g.APIURL) == "" {
		return NarrativeOutput{}, errors.New("ai provider credentials not configured")
	}
	model := g.Model
	if model == "" {
		model = "gpt-4o-mini"
	}
	client := g.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}

	reqBody, err := json.Marshal(map[string]any{
		"model": model,
		"response_format": map[string]string{
			"type": "json_object",
		},
		"messages": []map[string]string{
			{
				"role":    "system",
				"content": "You are a technical Indian construction cost advisor. Never invent new numbers. Only repeat numbers provided in the JSON input. Return JSON with keys homeowner_explanation and contractor_question.",
			},
			{
				"role":    "user",
				"content": fmt.Sprintf("Finding: %+v", finding),
			},
		},
	})
	if err != nil {
		return NarrativeOutput{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.APIURL, bytes.NewReader(reqBody))
	if err != nil {
		return NarrativeOutput{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+g.APIKey)

	resp, err := client.Do(req)
	if err != nil {
		return NarrativeOutput{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return NarrativeOutput{}, fmt.Errorf("ai gateway returned HTTP %d", resp.StatusCode)
	}

	var rawResp struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&rawResp); err != nil || len(rawResp.Choices) == 0 {
		return NarrativeOutput{}, errors.New("invalid ai gateway response")
	}

	var parsed struct {
		HomeownerExplanation string `json:"homeowner_explanation"`
		ContractorQuestion   string `json:"contractor_question"`
	}
	if err := json.Unmarshal([]byte(rawResp.Choices[0].Message.Content), &parsed); err != nil {
		return NarrativeOutput{}, err
	}
	return NarrativeOutput{
		HomeownerExplanation: parsed.HomeownerExplanation,
		ContractorQuestion:   parsed.ContractorQuestion,
	}, nil
}

// GuardedDrafter enforces Go's AI Numeric Verifier over every LLM response, falling back to
// deterministic finding prose on any hallucinated figure or provider error.
type GuardedDrafter struct {
	Provider Gateway
}

// DraftAndVerify runs AI drafting and checks every numeric token against allowedNumbers.
func (d *GuardedDrafter) DraftAndVerify(ctx context.Context, finding audit.AuditFinding, allowedNumbers []decimal.Decimal) NarrativeOutput {
	if d.Provider == nil {
		return NarrativeOutput{
			HomeownerExplanation: finding.Explanation,
			ContractorQuestion:   finding.ContractorQuestion,
			NumericCheckPassed:   true,
			UsedFallback:         true,
		}
	}

	raw, err := d.Provider.DraftFindingNarrative(ctx, finding)
	if err != nil {
		return NarrativeOutput{
			HomeownerExplanation: finding.Explanation,
			ContractorQuestion:   finding.ContractorQuestion,
			NumericCheckPassed:   true,
			UsedFallback:         true,
		}
	}

	verifiedExp, okExp := qa.VerifyNarrativeNumbers(raw.HomeownerExplanation, allowedNumbers, finding.Explanation)
	verifiedQ, okQ := qa.VerifyNarrativeNumbers(raw.ContractorQuestion, allowedNumbers, finding.ContractorQuestion)
	return NarrativeOutput{
		HomeownerExplanation: verifiedExp,
		ContractorQuestion:   verifiedQ,
		NumericCheckPassed:   okExp && okQ,
		UsedFallback:         !(okExp && okQ),
	}
}
