package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

// TestDualChannelIndependentCheckoutAcceptance proves that Website Checkout
// (pure HTTP, zero Telegram dependency) and Telegram Checkout (@neverdark_vpn_bot)
// share the exact same PayService engine, catalogue, prices, receiving details,
// owner approval, and exactly-once device-tier entitlement fulfilment.
func TestDualChannelIndependentCheckoutAcceptance(t *testing.T) {
	t.Setenv("ADMIN_SECRET", "adm-accept")
	t.Setenv("TELEGRAM_LINK_ENABLED", "true")
	t.Setenv("TELEGRAM_BOT_USERNAME", "neverdark_vpn_bot")

	dir := t.TempDir()
	st, err := NewStore(filepath.Join(dir, "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	srv := NewServer(st)
	if srv.paySvc == nil {
		t.Fatalf("paySvc nil: %v", srv.payInitErr)
	}

	// Load the exact 4-tier x 3-duration x 3-currency commercial matrix.
	tierPrices := map[int]map[string]map[string]int64{
		1:  {"1m": {"sbp": 14999, "ngn": 2999, "usdt": 1990000}, "3m": {"sbp": 40497, "ngn": 8097, "usdt": 5373000}, "12m": {"sbp": 143990, "ngn": 28790, "usdt": 19104000}},
		3:  {"1m": {"sbp": 35999, "ngn": 7499, "usdt": 4990000}, "3m": {"sbp": 97197, "ngn": 20247, "usdt": 13473000}, "12m": {"sbp": 345590, "ngn": 71990, "usdt": 47904000}},
		5:  {"1m": {"sbp": 52499, "ngn": 10499, "usdt": 6990000}, "3m": {"sbp": 141747, "ngn": 28347, "usdt": 18873000}, "12m": {"sbp": 503990, "ngn": 100790, "usdt": 67104000}},
		10: {"1m": {"sbp": 89999, "ngn": 17999, "usdt": 11990000}, "3m": {"sbp": 242997, "ngn": 48597, "usdt": 32373000}, "12m": {"sbp": 863990, "ngn": 172790, "usdt": 115104000}},
	}
	if err := srv.paySvc.UpdateSettings("owner", func(p *PaySettings) {
		p.WaysOn["sbp"] = true
		p.WaysOn["ngn"] = true
		p.WaysOn["usdt"] = true
		p.Details["sbp"] = map[string]string{"bank": "TestBank", "phone": "+79990001122", "recipient": "Test Owner"}
		p.Details["ngn"] = map[string]string{"bank": "TestNGN", "account_number": "0123456789", "account_name": "Test Owner"}
		p.Details["usdt"] = map[string]string{"bybit_uid": "777888999"}
		p.TierPrices = tierPrices
	}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}

	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()
	client := ts.Client()

	// 1. Verify all 36 offers are wired identically on GET /v1/public/catalog.
	resp, err := client.Get(ts.URL + "/v1/public/catalog")
	if err != nil {
		t.Fatal(err)
	}
	var pub struct {
		Pricing pricingCatalogue `json:"pricing"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&pub); err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	wired := 0
	for _, p := range pub.Pricing.Plans {
		for _, per := range []string{"1m", "3m", "12m"} {
			for _, cur := range []string{"RUB", "NGN", "USDT"} {
				if p.Wired[per][cur] {
					wired++
				}
			}
		}
	}
	if wired != 36 {
		t.Fatalf("expected 36/36 wired offers on public catalog, got %d", wired)
	}

	// 2. CHANNEL A — INDEPENDENT WEBSITE CHECKOUT (no Telegram involved at all).
	regReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/v1/accounts/register", bytes.NewReader([]byte(`{"deviceId":"web-accept-1","deviceName":"Web browser","platform":"web"}`)))
	regReq.Header.Set("Content-Type", "application/json")
	regResp, err := client.Do(regReq)
	if err != nil || regResp.StatusCode != http.StatusCreated {
		t.Fatalf("web register failed: %v status=%v", err, regResp.StatusCode)
	}
	var webAcct struct {
		Key string `json:"key"`
	}
	_ = json.NewDecoder(regResp.Body).Decode(&webAcct)
	_ = regResp.Body.Close()
	if webAcct.Key == "" {
		t.Fatal("web register returned empty account key")
	}

	ordReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/v2/orders", bytes.NewReader([]byte(`{"plan":"3m","devices":5,"way":"sbp"}`)))
	ordReq.Header.Set("Content-Type", "application/json")
	ordReq.Header.Set("X-Account-Key", webAcct.Key)
	ordResp, err := client.Do(ordReq)
	if err != nil || ordResp.StatusCode != http.StatusCreated {
		t.Fatalf("web create order failed: %v status=%v", err, ordResp.StatusCode)
	}
	var webOrder PayOrderView
	_ = json.NewDecoder(ordResp.Body).Decode(&webOrder)
	_ = ordResp.Body.Close()
	if webOrder.Devices != 5 || webOrder.Plan != "3m" || webOrder.Currency != "RUB" || webOrder.Status != PayCreated {
		t.Fatalf("unexpected web order: %+v", webOrder)
	}
	if webOrder.PayTo["phone"] != "+79990001122" {
		t.Fatalf("web order missing receiving phone: %+v", webOrder.PayTo)
	}
	if webOrder.AmountMinor <= 141747 {
		t.Fatalf("web order amountMinor=%d must include unique offset above base 141747", webOrder.AmountMinor)
	}

	// Website customer submits claim via browser API.
	claimReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/v2/orders/"+webOrder.ID+"/claim", bytes.NewReader([]byte(`{"note":"SBP-WEB-REF-001"}`)))
	claimReq.Header.Set("Content-Type", "application/json")
	claimReq.Header.Set("X-Account-Key", webAcct.Key)
	claimResp, err := client.Do(claimReq)
	if err != nil || claimResp.StatusCode != http.StatusOK {
		t.Fatalf("web claim failed: %v status=%v", err, claimResp.StatusCode)
	}
	_ = claimResp.Body.Close()

	// Admin Console sees the website order in /v2/admin/claims and approves it twice (idempotent).
	claimsReq, _ := http.NewRequest(http.MethodGet, ts.URL+"/v2/admin/claims", nil)
	claimsReq.Header.Set("X-Admin-Secret", "adm-accept")
	claimsResp, err := client.Do(claimsReq)
	if err != nil || claimsResp.StatusCode != http.StatusOK {
		t.Fatalf("admin claims failed: %v status=%v", err, claimsResp.StatusCode)
	}
	_ = claimsResp.Body.Close()

	confirmURL := ts.URL + "/v2/admin/orders/" + webOrder.ID + "/confirm"
	for i := 0; i < 2; i++ {
		cReq, _ := http.NewRequest(http.MethodPost, confirmURL, bytes.NewReader([]byte(`{}`)))
		cReq.Header.Set("Content-Type", "application/json")
		cReq.Header.Set("X-Admin-Secret", "adm-accept")
		cResp, err := client.Do(cReq)
		if err != nil || cResp.StatusCode != http.StatusOK {
			t.Fatalf("admin confirm #%d failed: %v status=%v", i+1, err, cResp.StatusCode)
		}
		_ = cResp.Body.Close()
	}
	webAfter, err := st.GetAccount(webAcct.Key, "", "", "")
	if err != nil || webAfter.PaidDeviceLimit != 5 || webAfter.PlanCode != "FAMILY" {
		t.Fatalf("web entitlement mismatch: %+v err=%v", webAfter, err)
	}

	// 3. CHANNEL B — INDEPENDENT TELEGRAM CHECKOUT (same PayService engine & pricing).
	tgAcct := st.RegisterAccount("tg-accept-1", "Phone", "android")
	bot, sent, mu := newMockTelegramBot(t, srv, "999001")
	bot.paySvc = srv.paySvc
	srv.paySvc.AdminChatID = func() int64 { return 999001 }

	code, err := srv.paySvc.LinkCode(tgAcct.Key)
	if err != nil {
		t.Fatal(err)
	}
	if k := bot.handleUpdate(makeTGTextUpdate(1, 88100, "/link "+code)); k != "bp_link_ok" {
		t.Fatalf("tg /link=%s", k)
	}
	if k := bot.handleUpdate(makeTGTextUpdate(2, 88100, "/buy")); k != "pay_buy_menu" {
		t.Fatalf("tg /buy=%s", k)
	}
	if k := bot.handleUpdate(makeTGCallbackUpdate(3, 88100, "pay:create:5:3m:sbp")); k != "pay_order_created" {
		t.Fatalf("tg create=%s", k)
	}
	// Duplicate callback retry with the same callback_query ID must return the same order (no duplicate).
	if k := bot.handleUpdate(makeTGCallbackUpdate(3, 88100, "pay:create:5:3m:sbp")); k != "pay_order_created" {
		t.Fatalf("tg create retry=%s", k)
	}
	tgOrders := srv.paySvc.ListForAccount(tgAcct.Key)
	if len(tgOrders) != 1 || tgOrders[0].BaseMinor != 141747 || tgOrders[0].Devices != 5 || tgOrders[0].Days != 90 {
		t.Fatalf("tg order mismatch vs website (or duplicate created): %+v", tgOrders)
	}
	tgOrd := tgOrders[0]
	if k := bot.handleUpdate(makeTGTextUpdate(4, 88100, "/tx "+tgOrd.Code+" SBP-TG-REF-001")); k != "pay_tx_ok" {
		t.Fatalf("tg /tx=%s", k)
	}
	if k := bot.handleUpdate(makeTGTextUpdate(5, 999001, "/done "+tgOrd.Code)); k != "pay_done_ok" {
		t.Fatalf("tg /done=%s", k)
	}
	tgAfter, err := st.GetAccount(tgAcct.Key, "", "", "")
	if err != nil || tgAfter.PaidDeviceLimit != 5 || tgAfter.PlanCode != "FAMILY" {
		t.Fatalf("tg entitlement mismatch: %+v err=%v", tgAfter, err)
	}
	mu.Lock()
	tgConfirm := lastMessageFor(*sent, 88100)
	mu.Unlock()
	if !strings.Contains(tgConfirm, "Payment confirmed") || !strings.Contains(tgConfirm, tgOrd.Code) {
		t.Fatalf("tg confirmation missing: %q", tgConfirm)
	}
}
