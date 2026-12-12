package billing

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// RazorpayClient creates real orders through Razorpay's Orders API.
//
// Decision: when RAZORPAY_KEY_ID and RAZORPAY_KEY_SECRET are set, every checkout creates
// the order at Razorpay (test or live keys alike); the local fake order id is used only
// when no keys are configured.
// Reason: Razorpay Checkout rejects an order id it did not issue, so locally generated ids
// could never take a real payment, and the old code treated rzp_test_ keys as "simulated"
// and leaked a signed test webhook to the browser.
type RazorpayClient struct {
	KeyID     string
	KeySecret string
	BaseURL   string // defaults to https://api.razorpay.com
	HTTP      *http.Client
}

// Configured reports whether real API keys are present.
func (c RazorpayClient) Configured() bool {
	return strings.TrimSpace(c.KeyID) != "" && strings.TrimSpace(c.KeySecret) != ""
}

type razorpayOrderRequest struct {
	Amount   int64             `json:"amount"`
	Currency string            `json:"currency"`
	Receipt  string            `json:"receipt"`
	Notes    map[string]string `json:"notes,omitempty"`
}

type razorpayOrderResponse struct {
	ID       string `json:"id"`
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
	Status   string `json:"status"`
}

// CreateOrder calls POST /v1/orders and returns Razorpay's order id.
func (c RazorpayClient) CreateOrder(ctx context.Context, ord RazorpayOrder) (string, error) {
	base := strings.TrimRight(c.BaseURL, "/")
	if base == "" {
		base = "https://api.razorpay.com"
	}
	receipt := ord.Receipt
	if len(receipt) > 40 { // Razorpay limit
		receipt = receipt[:40]
	}
	body, _ := json.Marshal(razorpayOrderRequest{
		Amount:   ord.AmountPaise,
		Currency: "INR",
		Receipt:  receipt,
		Notes:    map[string]string{"project_id": ord.ProjectID},
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/v1/orders", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.SetBasicAuth(c.KeyID, c.KeySecret)
	req.Header.Set("Content-Type", "application/json")
	hc := c.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 15 * time.Second}
	}
	resp, err := hc.Do(req)
	if err != nil {
		return "", fmt.Errorf("razorpay order request failed: %w", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
	if resp.StatusCode/100 != 2 {
		return "", fmt.Errorf("razorpay order request returned %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	var out razorpayOrderResponse
	if err := json.Unmarshal(raw, &out); err != nil || out.ID == "" {
		return "", fmt.Errorf("razorpay order response unreadable: %s", strings.TrimSpace(string(raw)))
	}
	if out.Amount != ord.AmountPaise {
		return "", fmt.Errorf("razorpay order amount %d differs from quote %d", out.Amount, ord.AmountPaise)
	}
	return out.ID, nil
}

// RazorpayWebhookEvent is the part of a Razorpay webhook the API needs.
type RazorpayWebhookEvent struct {
	Event       string
	OrderID     string
	PaymentID   string
	AmountPaise int64
	Currency    string
}

// ParseRazorpayWebhook reads Razorpay's real webhook shape
// ({"event":..., "payload":{"payment":{"entity":{...}}, "order":{"entity":{...}}}})
// and, for local simulated checkout, the older flat {"event","order_id","payment_id"} body.
func ParseRazorpayWebhook(raw []byte) (RazorpayWebhookEvent, error) {
	var env struct {
		Event   string `json:"event"`
		OrderID string `json:"order_id"`
		PayID   string `json:"payment_id"`
		Payload struct {
			Payment struct {
				Entity struct {
					ID       string `json:"id"`
					OrderID  string `json:"order_id"`
					Amount   int64  `json:"amount"`
					Currency string `json:"currency"`
					Status   string `json:"status"`
				} `json:"entity"`
			} `json:"payment"`
			Order struct {
				Entity struct {
					ID         string `json:"id"`
					AmountPaid int64  `json:"amount_paid"`
					Currency   string `json:"currency"`
				} `json:"entity"`
			} `json:"order"`
		} `json:"payload"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return RazorpayWebhookEvent{}, err
	}
	evt := RazorpayWebhookEvent{Event: env.Event}
	pay := env.Payload.Payment.Entity
	ord := env.Payload.Order.Entity
	switch {
	case pay.OrderID != "":
		evt.OrderID, evt.PaymentID, evt.AmountPaise, evt.Currency = pay.OrderID, pay.ID, pay.Amount, pay.Currency
	case ord.ID != "":
		evt.OrderID, evt.AmountPaise, evt.Currency = ord.ID, ord.AmountPaid, ord.Currency
	default:
		evt.OrderID, evt.PaymentID = env.OrderID, env.PayID
	}
	if evt.OrderID == "" {
		return evt, fmt.Errorf("webhook has no order id")
	}
	return evt, nil
}

// VerifyCheckoutSignature checks the signature Razorpay Checkout returns to the browser:
// HMAC-SHA256(order_id + "|" + payment_id, key_secret).
func VerifyCheckoutSignature(orderID, paymentID, signature, keySecret string) bool {
	return VerifyRazorpaySignature(orderID+"|"+paymentID, signature, keySecret)
}
