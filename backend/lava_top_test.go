package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"
)

func newLavaTestEnv(t *testing.T) (*Server, *Store, *Account) {
	t.Helper()
	t.Setenv("ADMIN_SECRET", "adm-lava")
	dir := t.TempDir()
	st, err := NewStore(filepath.Join(dir, "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	srv := NewServer(st)
	if srv.paySvc == nil {
		t.Fatalf("paySvc nil: %v", srv.payInitErr)
	}
	if err := srv.paySvc.UpdateSettings("owner", func(p *PaySettings) {
		p.WaysOn["sbp"] = true
		p.WaysOn["ngn"] = true
		p.WaysOn["usdt"] = true
		p.Details["sbp"] = map[string]string{"bank": "Lava", "phone": "api", "recipient": "Lava.top"}
		p.Details["ngn"] = map[string]string{"bank": "TestNGN", "account_number": "0123456789", "account_name": "Test"}
		p.Details["usdt"] = map[string]string{"bybit_uid": "777888999"}
		p.TierPrices = map[int]map[string]map[string]int64{
			1: {"1m": {"sbp": 14999, "ngn": 2999, "usdt": 1990000}},
		}
	}); err != nil {
		t.Fatal(err)
	}
	acc := st.RegisterAccount("dev-lava-1", "Phone", "android")
	return srv, st, acc
}

func TestLavaCreateInvoiceExactAmountAndErrors(t *testing.T) {
	var gotKey string
	var gotBody map[string]any
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v3/invoice" || r.Method != http.MethodPost {
			http.Error(w, "not found", 404)
			return
		}
		gotKey = r.Header.Get("X-Api-Key")
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":         "inv-rub-14999",
			"paymentUrl": "https://app.lava.top/pay/inv-rub-14999",
			"status":     "pending",
		})
	}))
	defer fake.Close()

	srv, _, acc := newLavaTestEnv(t)
	ord, err := srv.paySvc.CreateOrderForProduct(acc.Key, "1m", "sbp", "", 1)
	if err != nil {
		t.Fatal(err)
	}
	if ord.TotalMinor != 14999 || ord.OffsetMinor != 0 {
		t.Fatalf("expected exact 14999 RUB, got total=%d offset=%d", ord.TotalMinor, ord.OffsetMinor)
	}

	// Missing credentials must fail closed.
	if _, err := lavaCreateInvoice(context.Background(), lavaConfig{BaseURL: fake.URL}, ord); !errors.Is(err, ErrLavaNotConfigured) {
		t.Fatalf("expected ErrLavaNotConfigured, got %v", err)
	}

	cfg := lavaConfig{
		Enabled:       true,
		BaseURL:       fake.URL,
		APIKey:        "test-lava-key",
		OfferID:       "offer-uuid-1",
		PaymentMethod: "SBP",
		BuyerEmail:    "noreply@otsi.cc",
		Client:        fake.Client(),
	}
	inv, err := lavaCreateInvoice(context.Background(), cfg, ord)
	if err != nil {
		t.Fatalf("lavaCreateInvoice failed: %v", err)
	}
	if gotKey != "test-lava-key" {
		t.Fatalf("missing X-Api-Key header")
	}
	if _, hasProvider := gotBody["paymentProvider"]; hasProvider {
		t.Fatalf("paymentProvider must be omitted for SBP invoices, got: %+v", gotBody)
	}
	if gotBody["offerId"] != "offer-uuid-1" || gotBody["currency"] != "RUB" || gotBody["paymentMethod"] != "SBP" {
		t.Fatalf("unexpected invoice payload: %+v", gotBody)
	}
	if gotBody["amount"] != 149.99 {
		t.Fatalf("expected exact amount 149.99, got %#v", gotBody["amount"])
	}
	if inv.ID != "inv-rub-14999" || inv.PaymentURL == "" {
		t.Fatalf("unexpected invoice result: %+v", inv)
	}

	// Provider 500 error handled safely.
	errSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer errSrv.Close()
	cfg.BaseURL = errSrv.URL
	cfg.Client = errSrv.Client()
	if _, err := lavaCreateInvoice(context.Background(), cfg, ord); err == nil {
		t.Fatal("expected error on HTTP 500")
	}

	// Timeout handled safely.
	slowSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(150 * time.Millisecond)
		w.WriteHeader(200)
	}))
	defer slowSrv.Close()
	cfg.BaseURL = slowSrv.URL
	cfg.Client = &http.Client{Timeout: 30 * time.Millisecond}
	if _, err := lavaCreateInvoice(context.Background(), cfg, ord); err == nil {
		t.Fatal("expected timeout error")
	}
}

func TestLavaWebhookAuthValidationIdempotencyAndFulfilment(t *testing.T) {
	srv, st, acc := newLavaTestEnv(t)
	ord, err := srv.paySvc.CreateOrderForProduct(acc.Key, "1m", "sbp", "", 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := srv.paySvc.AttachProviderInvoice(ord.ID, "lava_top", "inv-wh-1", "https://app.lava.top/pay/inv-wh-1", "pending"); err != nil {
		t.Fatal(err)
	}

	const secret = "wh-secret-test"
	t.Setenv("LAVA_WEBHOOK_SECRET", secret)
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()
	postWH := func(key, body string) int {
		req, _ := http.NewRequest(http.MethodPost, ts.URL+"/v1/webhooks/lava_top", bytes.NewReader([]byte(body)))
		req.Header.Set("Content-Type", "application/json")
		if key != "" {
			req.Header.Set("X-Api-Key", key)
		}
		resp, err := ts.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		return resp.StatusCode
	}

	// 1. Invalid auth rejected.
	if code := postWH("wrong", `{"eventType":"payment.success","contractId":"inv-wh-1","amount":149.99,"currency":"RUB"}`); code != http.StatusUnauthorized {
		t.Fatalf("invalid auth=%d, want 401", code)
	}
	// 2. Amount mismatch rejected.
	if code := postWH(secret, `{"eventType":"payment.success","contractId":"inv-wh-1","amount":149.98,"currency":"RUB"}`); code != http.StatusConflict {
		t.Fatalf("amount mismatch=%d, want 409", code)
	}
	// 3. Currency mismatch rejected.
	if code := postWH(secret, `{"eventType":"payment.success","contractId":"inv-wh-1","amount":149.99,"currency":"USD"}`); code != http.StatusConflict {
		t.Fatalf("currency mismatch=%d, want 409", code)
	}
	// 4. Unknown invoice rejected.
	if code := postWH(secret, `{"eventType":"payment.success","contractId":"inv-unknown","amount":149.99,"currency":"RUB"}`); code != http.StatusNotFound {
		t.Fatalf("unknown invoice=%d, want 404", code)
	}

	beforeAcc, _ := st.GetAccount(acc.Key, "", "", "")
	beforeExp := beforeAcc.ExpiresAt

	// 5. Valid payment.success activates exactly once.
	okBody := `{"eventType":"payment.success","contractId":"inv-wh-1","amount":149.99,"currency":"RUB"}`
	if code := postWH(secret, okBody); code != http.StatusOK {
		t.Fatalf("valid webhook=%d, want 200", code)
	}
	afterFirst, _ := st.GetAccount(acc.Key, "", "", "")
	if !afterFirst.ExpiresAt.After(beforeExp.AddDate(0, 0, 29)) || afterFirst.PaidDeviceLimit != 1 {
		t.Fatalf("expected ~30d & 1 device, got exp=%v limit=%d", afterFirst.ExpiresAt, afterFirst.PaidDeviceLimit)
	}

	// 6. Duplicate/replayed webhook returns 200 and does NOT extend again.
	if code := postWH(secret, okBody); code != http.StatusOK {
		t.Fatalf("duplicate webhook=%d, want 200", code)
	}
	afterDup, _ := st.GetAccount(acc.Key, "", "", "")
	if !afterDup.ExpiresAt.Equal(afterFirst.ExpiresAt) {
		t.Fatalf("duplicate webhook extended twice: %v -> %v", afterFirst.ExpiresAt, afterDup.ExpiresAt)
	}

	// 7. Out-of-order payment.failed never downgrades active order.
	if code := postWH(secret, `{"eventType":"payment.failed","contractId":"inv-wh-1","amount":149.99,"currency":"RUB"}`); code != http.StatusOK {
		t.Fatalf("out-of-order failed=%d, want 200", code)
	}
	gotOrd, _ := srv.paySvc.Get(ord.ID, acc.Key)
	if gotOrd.Status != PayActive {
		t.Fatalf("active order downgraded by out-of-order failure: %s", gotOrd.Status)
	}

	// 8. NGN and USDT remain fully operational.
	if _, err := srv.paySvc.CreateOrderForProduct(acc.Key, "1m", "ngn", "", 1); err != nil {
		t.Fatalf("NGN regression: %v", err)
	}
	if _, err := srv.paySvc.CreateOrderForProduct(acc.Key, "1m", "usdt", "bybit_uid", 1); err != nil {
		t.Fatalf("USDT regression: %v", err)
	}
}

func TestLavaWebhookRejectsEmptySecretAndAPIKeyFallback(t *testing.T) {
	srv, _, _ := newLavaTestEnv(t)
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	postWH := func(key, body string) int {
		req, _ := http.NewRequest(http.MethodPost, ts.URL+"/v1/webhooks/lava_top", bytes.NewReader([]byte(body)))
		req.Header.Set("Content-Type", "application/json")
		if key != "" {
			req.Header.Set("X-Api-Key", key)
		}
		resp, err := ts.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		return resp.StatusCode
	}

	const apiKey = "lava-api-key-must-not-auth-webhook"
	const whSecret = "separate-webhook-secret-64hex"
	pingBody := `{"eventType":"ping","contractId":"auth-check"}`

	// Empty LAVA_WEBHOOK_SECRET must fail closed even when LAVA_API_KEY is set.
	t.Setenv("LAVA_API_KEY", apiKey)
	t.Setenv("LAVA_WEBHOOK_SECRET", "")
	if code := postWH("", pingBody); code != http.StatusUnauthorized {
		t.Fatalf("empty secret + missing header=%d, want 401", code)
	}
	if code := postWH(apiKey, pingBody); code != http.StatusUnauthorized {
		t.Fatalf("empty secret + API key=%d, want 401", code)
	}

	// Separate LAVA_WEBHOOK_SECRET set: missing, wrong, and API key must all return 401.
	t.Setenv("LAVA_WEBHOOK_SECRET", whSecret)
	if code := postWH("", pingBody); code != http.StatusUnauthorized {
		t.Fatalf("missing header=%d, want 401", code)
	}
	if code := postWH("wrong-secret", pingBody); code != http.StatusUnauthorized {
		t.Fatalf("wrong secret=%d, want 401", code)
	}
	if code := postWH(apiKey, pingBody); code != http.StatusUnauthorized {
		t.Fatalf("API key accepted as webhook secret=%d, want 401", code)
	}
	// Separate webhook secret is accepted harmlessly (outcome=ignored, no state mutation).
	if code := postWH(whSecret, pingBody); code != http.StatusOK {
		t.Fatalf("valid webhook secret=%d, want 200", code)
	}
}
