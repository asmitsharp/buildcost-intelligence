package billing

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCreateOrderCallsRazorpayWithBasicAuth(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		if !ok || user != "rzp_test_key" || pass != "secret" || r.URL.Path != "/v1/orders" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		var req razorpayOrderRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		_ = json.NewEncoder(w).Encode(razorpayOrderResponse{ID: "order_REAL123", Amount: req.Amount, Currency: "INR", Status: "created"})
	}))
	defer srv.Close()
	c := RazorpayClient{KeyID: "rzp_test_key", KeySecret: "secret", BaseURL: srv.URL}
	id, err := c.CreateOrder(context.Background(), RazorpayOrder{ProjectID: "p1", Receipt: "rcpt_X", AmountPaise: 129900})
	if err != nil || id != "order_REAL123" {
		t.Fatalf("got %q %v", id, err)
	}
}

func TestParseRazorpayWebhookRealShape(t *testing.T) {
	raw := []byte(`{"entity":"event","event":"payment.captured","payload":{"payment":{"entity":{"id":"pay_A1","order_id":"order_B2","amount":129900,"currency":"INR","status":"captured"}}}}`)
	evt, err := ParseRazorpayWebhook(raw)
	if err != nil {
		t.Fatal(err)
	}
	if evt.OrderID != "order_B2" || evt.PaymentID != "pay_A1" || evt.AmountPaise != 129900 {
		t.Fatalf("unexpected event %+v", evt)
	}
}

func TestParseRazorpayWebhookOrderPaid(t *testing.T) {
	raw := []byte(`{"event":"order.paid","payload":{"order":{"entity":{"id":"order_C3","amount_paid":5000,"currency":"INR"}}}}`)
	evt, err := ParseRazorpayWebhook(raw)
	if err != nil || evt.OrderID != "order_C3" || evt.AmountPaise != 5000 {
		t.Fatalf("unexpected %+v %v", evt, err)
	}
}

func TestVerifyCheckoutSignature(t *testing.T) {
	sig := SignRazorpayPayload("order_1|pay_1", "k")
	if !VerifyCheckoutSignature("order_1", "pay_1", sig, "k") || VerifyCheckoutSignature("order_1", "pay_2", sig, "k") {
		t.Fatal("checkout signature check wrong")
	}
}
