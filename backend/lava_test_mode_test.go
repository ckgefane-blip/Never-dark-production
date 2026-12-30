package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

func TestLavaOwnerTestModeAllowlistAndFailClosed(t *testing.T) {
	t.Setenv("LAVA_ENABLED", "false")
	t.Setenv("LAVA_API_KEY", "test-api-key")
	t.Setenv("LAVA_OFFER_ID", "test-offer-id")
	t.Setenv("LAVA_BASE_URL", "https://gate.lava.top")

	// Missing allowlists: deny everyone even when test mode switch is on.
	t.Setenv("LAVA_TEST_MODE_ENABLED", "true")
	t.Setenv("LAVA_TEST_OWNER_ACCOUNTS", "")
	t.Setenv("LAVA_TEST_OWNER_TELEGRAM_IDS", "")
	cfg := lavaConfigFromEnv()
	if allowed, _ := cfg.canCreateInvoiceForAccount("acct-owner"); allowed {
		t.Fatal("empty account allowlist must deny everyone")
	}
	if allowed, _ := cfg.canCreateInvoiceForTelegram(1712475264); allowed {
		t.Fatal("empty telegram allowlist must deny everyone")
	}

	// Username / non-numeric entries in Telegram allowlist must be ignored.
	t.Setenv("LAVA_TEST_OWNER_TELEGRAM_IDS", "@owner_username,abc,0,-5,1712475264")
	t.Setenv("LAVA_TEST_OWNER_ACCOUNTS", "acct-owner, acct-second")
	cfg = lavaConfigFromEnv()

	if allowed, isTest := cfg.canCreateInvoiceForAccount("acct-owner"); !allowed || !isTest {
		t.Fatalf("allowlisted owner should be allowed as test: allowed=%v isTest=%v", allowed, isTest)
	}
	if allowed, _ := cfg.canCreateInvoiceForAccount("acct-stranger"); allowed {
		t.Fatal("non-owner account must be denied")
	}
	if allowed, _ := cfg.canCreateInvoiceForAccount(""); allowed {
		t.Fatal("empty account must be denied")
	}
	if allowed, isTest := cfg.canCreateInvoiceForTelegram(1712475264); !allowed || !isTest {
		t.Fatalf("allowlisted numeric Telegram ID should be allowed as test: allowed=%v isTest=%v", allowed, isTest)
	}
	if allowed, _ := cfg.canCreateInvoiceForTelegram(9999999); allowed {
		t.Fatal("non-owner Telegram ID must be denied")
	}
	if allowed, _ := cfg.canCreateInvoiceForTelegram(0); allowed {
		t.Fatal("zero Telegram ID must be denied")
	}

	// Test mode master flag off must deny even allowlisted owner when LAVA_ENABLED=false.
	t.Setenv("LAVA_TEST_MODE_ENABLED", "false")
	cfg = lavaConfigFromEnv()
	if allowed, _ := cfg.canCreateInvoiceForAccount("acct-owner"); allowed {
		t.Fatal("disabled test mode must deny owner when LAVA_ENABLED=false")
	}
	if allowed, _ := cfg.canCreateInvoiceForTelegram(1712475264); allowed {
		t.Fatal("disabled test mode must deny Telegram owner when LAVA_ENABLED=false")
	}
}

func TestLavaOwnerTestModeAppRouteIsolation(t *testing.T) {
	var invoiceCalls int64
	var lastUTM map[string]string
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&invoiceCalls, 1)
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		if utm, ok := body["clientUtm"].(map[string]any); ok {
			lastUTM = map[string]string{}
			for k, v := range utm {
				if s, ok := v.(string); ok {
					lastUTM[k] = s
				}
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":         "inv-test-owner-1",
			"paymentUrl": "https://app.lava.top/pay/inv-test-owner-1",
			"status":     "pending",
		})
	}))
	defer fake.Close()

	srv, st, ownerAcc := newLavaTestEnv(t)
	otherAcc := st.RegisterAccount("dev-lava-other", "Other", "android")

	t.Setenv("LAVA_ENABLED", "false")
	t.Setenv("LAVA_TEST_MODE_ENABLED", "true")
	t.Setenv("LAVA_TEST_OWNER_ACCOUNTS", ownerAcc.Key)
	t.Setenv("LAVA_API_KEY", "test-lava-key")
	t.Setenv("LAVA_WEBHOOK_SECRET", "test-wh-secret-64hex")
	t.Setenv("LAVA_OFFER_ID", "offer-uuid-test")
	t.Setenv("LAVA_BASE_URL", fake.URL)

	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	// 1. Unauthenticated request refused (client-supplied owner/test flags ignored).
	unauthReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/v2/orders?test=true&owner=true",
		bytes.NewBufferString(`{"plan":"1m","way":"sbp","devices":1,"isOwner":true,"testMode":true}`))
	unauthReq.Header.Set("Content-Type", "application/json")
	unauthReq.Header.Set("X-Owner", "true")
	unauthResp, err := ts.Client().Do(unauthReq)
	if err != nil {
		t.Fatal(err)
	}
	_ = unauthResp.Body.Close()
	if unauthResp.StatusCode != http.StatusUnauthorized || atomic.LoadInt64(&invoiceCalls) != 0 {
		t.Fatalf("unauth status=%d calls=%d, want 401 and 0", unauthResp.StatusCode, atomic.LoadInt64(&invoiceCalls))
	}

	// 2. Authenticated non-owner with forged flags gets NO Lava.top invoice.
	nonOwnerReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/v2/orders?test=true&account="+ownerAcc.Key,
		bytes.NewBufferString(`{"plan":"1m","way":"sbp","devices":1,"isOwner":true,"testMode":true,"account":"`+ownerAcc.Key+`"}`))
	nonOwnerReq.Header.Set("Content-Type", "application/json")
	nonOwnerReq.Header.Set("X-Account-Key", otherAcc.Key)
	nonOwnerResp, err := ts.Client().Do(nonOwnerReq)
	if err != nil {
		t.Fatal(err)
	}
	nonOwnerBody, _ := io.ReadAll(nonOwnerResp.Body)
	_ = nonOwnerResp.Body.Close()
	if strings.Contains(string(nonOwnerBody), "lava.top") || atomic.LoadInt64(&invoiceCalls) != 0 {
		t.Fatalf("non-owner triggered Lava invoice: calls=%d body=%s", atomic.LoadInt64(&invoiceCalls), string(nonOwnerBody))
	}

	// 3. Authenticated allowlisted owner creates a test-tagged Lava.top invoice.
	ownerReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/v2/orders",
		bytes.NewBufferString(`{"plan":"1m","way":"sbp","devices":1}`))
	ownerReq.Header.Set("Content-Type", "application/json")
	ownerReq.Header.Set("X-Account-Key", ownerAcc.Key)
	ownerResp, err := ts.Client().Do(ownerReq)
	if err != nil {
		t.Fatal(err)
	}
	var view PayOrderView
	_ = json.NewDecoder(ownerResp.Body).Decode(&view)
	_ = ownerResp.Body.Close()
	if ownerResp.StatusCode != http.StatusCreated {
		t.Fatalf("owner order status=%d, want 201", ownerResp.StatusCode)
	}
	if atomic.LoadInt64(&invoiceCalls) != 1 || view.CheckoutURL != "https://app.lava.top/pay/inv-test-owner-1" {
		t.Fatalf("expected 1 test invoice, got calls=%d url=%q", atomic.LoadInt64(&invoiceCalls), view.CheckoutURL)
	}
	if lastUTM["utm_source"] != "neverdark_test" {
		t.Fatalf("expected utm_source=neverdark_test, got %+v", lastUTM)
	}
	stored, err := srv.paySvc.GetAdmin(view.ID)
	if err != nil || !stored.IsTest || stored.ProviderInvoiceID != "inv-test-owner-1" {
		t.Fatalf("expected IsTest=true & invoice bound to order, got err=%v ord=%+v", err, stored)
	}
}

func TestLavaOwnerTestModeTelegramAndBlueprintRoutes(t *testing.T) {
	var invoiceCalls int64
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&invoiceCalls, 1)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":         "inv-tg-test-1",
			"paymentUrl": "https://app.lava.top/pay/inv-tg-test-1",
			"url":        "https://app.lava.top/pay/inv-tg-test-1",
			"status":     "pending",
		})
	}))
	defer fake.Close()

	srv, st, ownerAcc := newLavaTestEnv(t)
	otherAcc := st.RegisterAccount("dev-tg-other", "OtherTG", "android")
	const ownerTGID int64 = 1712475264
	const otherTGID int64 = 987654321

	ownerCode, err := srv.paySvc.LinkCode(ownerAcc.Key)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := srv.paySvc.LinkRedeem(ownerCode, ownerTGID); err != nil {
		t.Fatal(err)
	}
	otherCode, err := srv.paySvc.LinkCode(otherAcc.Key)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := srv.paySvc.LinkRedeem(otherCode, otherTGID); err != nil {
		t.Fatal(err)
	}

	t.Setenv("LAVA_ENABLED", "false")
	t.Setenv("LAVA_TEST_MODE_ENABLED", "true")
	t.Setenv("LAVA_TEST_OWNER_ACCOUNTS", ownerAcc.Key)
	t.Setenv("LAVA_TEST_OWNER_TELEGRAM_IDS", "1712475264")
	t.Setenv("LAVA_API_KEY", "test-lava-key")
	t.Setenv("LAVA_OFFER_ID", "offer-uuid-test")
	t.Setenv("LAVA_BASE_URL", fake.URL)

	var msgs []string
	var msgMu sync.Mutex
	tgSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var p map[string]any
		_ = json.NewDecoder(r.Body).Decode(&p)
		if txt, ok := p["text"].(string); ok {
			msgMu.Lock()
			msgs = append(msgs, txt)
			msgMu.Unlock()
		}
		_, _ = w.Write([]byte(`{"ok":true,"result":{}}`))
	}))
	defer tgSrv.Close()

	bot := &safeTelegramBot{
		apiBase: tgSrv.URL,
		token:   "test-bot-token",
		client:  tgSrv.Client(),
		paySvc:  srv.paySvc,
	}

	// Non-owner Telegram numeric ID must NOT create a Lava.top invoice.
	bot.handlePayServiceCallback(otherTGID, otherTGID, "cb-1", "pay:create:1:1m:sbp")
	if atomic.LoadInt64(&invoiceCalls) != 0 {
		t.Fatalf("non-owner Telegram user triggered Lava invoice: calls=%d", atomic.LoadInt64(&invoiceCalls))
	}

	// Owner numeric Telegram ID DOES create a test Lava.top invoice.
	bot.handlePayServiceCallback(ownerTGID, ownerTGID, "cb-2", "pay:create:1:1m:sbp")
	if atomic.LoadInt64(&invoiceCalls) != 1 {
		t.Fatalf("owner Telegram user expected 1 Lava invoice, got %d", atomic.LoadInt64(&invoiceCalls))
	}

	// Legacy Blueprint route: public bpMethodEnabled("sbp") remains false while LAVA_ENABLED=false.
	if bpMethodEnabled("sbp") {
		t.Fatal("bpMethodEnabled(sbp) must stay false when LAVA_ENABLED=false")
	}
	t.Setenv("PAYMENTS_V2_ENABLED", "true")
	bpSrv := NewServer(st)
	bp := bpSrv.bp()
	bp.providers["lava_top"] = &bpHTTPProvider{
		id: "lava_top", baseURL: fake.URL, apiKey: "test-lava-key", webhookKey: "wh-sec", client: fake.Client(),
	}
	if _, code, err := bp.CreateOrder(context.Background(), otherAcc.Key, 1, "RUB", "sbp", "app", "bp-nonowner-1", ""); err == nil || code != http.StatusUnprocessableEntity {
		t.Fatalf("Blueprint non-owner must be refused: code=%d err=%v", code, err)
	}
	if bpOrd, code, err := bp.CreateOrder(context.Background(), ownerAcc.Key, 1, "RUB", "sbp", "app", "bp-owner-1", ""); err != nil || bpOrd == nil || code != http.StatusCreated {
		t.Fatalf("Blueprint allowlisted owner failed: code=%d err=%v", code, err)
	}
}

func TestLavaTestModeConcurrentWebhookAndReconcileLogging(t *testing.T) {
	var logBuf bytes.Buffer
	origOut := log.Writer()
	log.SetOutput(&logBuf)
	defer log.SetOutput(origOut)

	srv, st, ownerAcc := newLavaTestEnv(t)
	t.Setenv("LAVA_ENABLED", "false")
	t.Setenv("LAVA_WEBHOOK_SECRET", "separate-wh-secret-test")
	t.Setenv("LAVA_API_KEY", "separate-api-key-test")

	ord, err := srv.paySvc.CreateOrderForProduct(ownerAcc.Key, "1m", "sbp", "", 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := srv.paySvc.AttachProviderInvoiceWithMode(ord.ID, "lava_top", "inv-conc-1", "https://app.lava.top/pay/inv-conc-1", "pending", true); err != nil {
		t.Fatal(err)
	}

	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()
	postWH := func(key, body string) int {
		req, _ := http.NewRequest(http.MethodPost, ts.URL+"/v1/webhooks/lava_top", strings.NewReader(body))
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

	// Mismatch logs before 409, leaks no secrets, and grants no access.
	beforeAcc, _ := st.GetAccount(ownerAcc.Key, "", "", "")
	beforeExp := beforeAcc.ExpiresAt
	if code := postWH("separate-wh-secret-test", `{"eventType":"payment.success","contractId":"inv-conc-1","amount":149.98,"currency":"RUB"}`); code != http.StatusConflict {
		t.Fatalf("mismatch status=%d, want 409", code)
	}
	afterMis, _ := st.GetAccount(ownerAcc.Key, "", "", "")
	if !afterMis.ExpiresAt.Equal(beforeExp) {
		t.Fatal("mismatch changed account expiry")
	}
	logs := logBuf.String()
	if !strings.Contains(logs, "outcome=amount_mismatch") || !strings.Contains(logs, "received_minor=14998") || !strings.Contains(logs, "expected_minor=14999") {
		t.Fatalf("expected reconciliation mismatch log, got:\n%s", logs)
	}
	if strings.Contains(logs, "separate-wh-secret-test") || strings.Contains(logs, "separate-api-key-test") {
		t.Fatal("secret leaked into logs!")
	}

	// Concurrent valid webhook deliveries grant access exactly once.
	okBody := `{"eventType":"payment.success","contractId":"inv-conc-1","amount":149.99,"currency":"RUB"}`
	var wg sync.WaitGroup
	codes := make([]int, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			codes[idx] = postWH("separate-wh-secret-test", okBody)
		}(i)
	}
	wg.Wait()
	for i, c := range codes {
		if c != http.StatusOK {
			t.Fatalf("concurrent webhook[%d] status=%d, want 200", i, c)
		}
	}
	afterOK, _ := st.GetAccount(ownerAcc.Key, "", "", "")
	diffDays := afterOK.ExpiresAt.Sub(beforeExp).Hours() / 24.0
	if diffDays < 29.5 || diffDays > 30.5 {
		t.Fatalf("expected ~30d renewal extension once, got %.2f days", diffDays)
	}
}

func TestLavaTestOrderPersistenceAndLegacyDefault(t *testing.T) {
	dir := t.TempDir()
	payPath := filepath.Join(dir, "payments.json")
	st, err := NewStore(filepath.Join(dir, "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	acc := st.RegisterAccount("dev-persist-1", "Phone", "android")

	svc1, err := NewPayService(payPath, st)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc1.UpdateSettings("owner", func(p *PaySettings) {
		p.WaysOn["sbp"] = true
		p.Details["sbp"] = map[string]string{"bank": "Lava", "phone": "api", "recipient": "Lava.top"}
		p.TierPrices = map[int]map[string]map[string]int64{
			1: {"1m": {"sbp": 14999}},
		}
	}); err != nil {
		t.Fatal(err)
	}

	testOrd, err := svc1.CreateOrderForProduct(acc.Key, "1m", "sbp", "", 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc1.AttachProviderInvoiceWithMode(testOrd.ID, "lava_top", "inv-persist-test", "https://app.lava.top/pay/inv-persist-test", "pending", true); err != nil {
		t.Fatal(err)
	}

	// Simulate an older persisted order JSON without the "isTest" field.
	raw, err := os.ReadFile(payPath)
	if err != nil {
		t.Fatal(err)
	}
	var disk map[string]any
	if err := json.Unmarshal(raw, &disk); err != nil {
		t.Fatal(err)
	}
	orders, _ := disk["orders"].(map[string]any)
	orders["po_legacy_no_istest"] = map[string]any{
		"id":          "po_legacy_no_istest",
		"code":        "NV-0001",
		"accountKey":  acc.Key,
		"plan":        "1m",
		"way":         "sbp",
		"currency":    "RUB",
		"baseMinor":   14999,
		"totalMinor":  14999,
		"days":        30,
		"status":      "awaiting",
		"provider":    "lava_top",
		"checkoutUrl": "https://app.lava.top/pay/legacy",
	}
	updated, err := json.MarshalIndent(disk, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(payPath, updated, 0o600); err != nil {
		t.Fatal(err)
	}

	// Reload through normal production persistence mechanism.
	svc2, err := NewPayService(payPath, st)
	if err != nil {
		t.Fatal(err)
	}
	reloaded, err := svc2.Get(testOrd.ID, acc.Key)
	if err != nil {
		t.Fatalf("reload test order failed: %v", err)
	}
	if !reloaded.IsTest || reloaded.AccountKey != acc.Key || reloaded.ProviderInvoiceID != "inv-persist-test" {
		t.Fatalf("unexpected reloaded test order: isTest=%v invoice=%q acctMatch=%v",
			reloaded.IsTest, reloaded.ProviderInvoiceID, reloaded.AccountKey == acc.Key)
	}
	legacy, err := svc2.Get("po_legacy_no_istest", acc.Key)
	if err != nil {
		t.Fatalf("reload legacy order failed: %v", err)
	}
	if legacy.IsTest {
		t.Fatal("legacy order without isTest field must load as false")
	}
}

func TestLavaTestOrderStatusAndWebhookAfterFlagsTurnedOff(t *testing.T) {
	var invoiceCalls int64
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&invoiceCalls, 1)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":         "inv-after-off-1",
			"paymentUrl": "https://app.lava.top/pay/inv-after-off-1",
			"status":     "pending",
		})
	}))
	defer fake.Close()

	srv, st, ownerAcc := newLavaTestEnv(t)
	otherAcc := st.RegisterAccount("dev-status-other", "Other", "android")

	t.Setenv("LAVA_ENABLED", "false")
	t.Setenv("LAVA_TEST_MODE_ENABLED", "true")
	t.Setenv("LAVA_TEST_OWNER_ACCOUNTS", ownerAcc.Key)
	t.Setenv("LAVA_API_KEY", "fake-api-key")
	t.Setenv("LAVA_WEBHOOK_SECRET", "fake-wh-secret")
	t.Setenv("LAVA_OFFER_ID", "offer-uuid-test")
	t.Setenv("LAVA_BASE_URL", fake.URL)

	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	// Create authorized test order while test mode is ON.
	createReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/v2/orders", bytes.NewBufferString(`{"plan":"1m","way":"sbp","devices":1}`))
	createReq.Header.Set("Content-Type", "application/json")
	createReq.Header.Set("X-Account-Key", ownerAcc.Key)
	createResp, err := ts.Client().Do(createReq)
	if err != nil {
		t.Fatal(err)
	}
	var created PayOrderView
	_ = json.NewDecoder(createResp.Body).Decode(&created)
	_ = createResp.Body.Close()
	if createResp.StatusCode != http.StatusCreated || atomic.LoadInt64(&invoiceCalls) != 1 {
		t.Fatalf("create test order status=%d calls=%d", createResp.StatusCode, atomic.LoadInt64(&invoiceCalls))
	}

	// Switch BOTH flags OFF.
	t.Setenv("LAVA_ENABLED", "false")
	t.Setenv("LAVA_TEST_MODE_ENABLED", "false")

	// Owner can still read status via GET /v2/orders/{id}.
	getOwnerReq, _ := http.NewRequest(http.MethodGet, ts.URL+"/v2/orders/"+created.ID, nil)
	getOwnerReq.Header.Set("X-Account-Key", ownerAcc.Key)
	getOwnerResp, err := ts.Client().Do(getOwnerReq)
	if err != nil {
		t.Fatal(err)
	}
	var viewBefore PayOrderView
	_ = json.NewDecoder(getOwnerResp.Body).Decode(&viewBefore)
	_ = getOwnerResp.Body.Close()
	if getOwnerResp.StatusCode != http.StatusOK || viewBefore.ID != created.ID {
		t.Fatalf("owner GET status=%d id=%q, want 200 and %q", getOwnerResp.StatusCode, viewBefore.ID, created.ID)
	}

	// Another account is refused GET /v2/orders/{id}.
	getOtherReq, _ := http.NewRequest(http.MethodGet, ts.URL+"/v2/orders/"+created.ID, nil)
	getOtherReq.Header.Set("X-Account-Key", otherAcc.Key)
	getOtherResp, err := ts.Client().Do(getOtherReq)
	if err != nil {
		t.Fatal(err)
	}
	_ = getOtherResp.Body.Close()
	if getOtherResp.StatusCode == http.StatusOK {
		t.Fatalf("other account must be refused GET /v2/orders/{id}, got %d", getOtherResp.StatusCode)
	}

	// No new test invoice can be created while both flags are OFF.
	secondReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/v2/orders", bytes.NewBufferString(`{"plan":"1m","way":"sbp","devices":1}`))
	secondReq.Header.Set("Content-Type", "application/json")
	secondReq.Header.Set("X-Account-Key", ownerAcc.Key)
	secondResp, err := ts.Client().Do(secondReq)
	if err != nil {
		t.Fatal(err)
	}
	_ = secondResp.Body.Close()
	if atomic.LoadInt64(&invoiceCalls) != 1 {
		t.Fatalf("new test invoice created after flags disabled: calls=%d", atomic.LoadInt64(&invoiceCalls))
	}

	// Legitimate webhook for the existing test order is still processed.
	whReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/v1/webhooks/lava_top",
		bytes.NewBufferString(`{"eventType":"payment.success","contractId":"inv-after-off-1","amount":149.99,"currency":"RUB"}`))
	whReq.Header.Set("Content-Type", "application/json")
	whReq.Header.Set("X-Api-Key", "fake-wh-secret")
	whResp, err := ts.Client().Do(whReq)
	if err != nil {
		t.Fatal(err)
	}
	_ = whResp.Body.Close()
	if whResp.StatusCode != http.StatusOK {
		t.Fatalf("webhook after flags off status=%d, want 200", whResp.StatusCode)
	}

	getAfterReq, _ := http.NewRequest(http.MethodGet, ts.URL+"/v2/orders/"+created.ID, nil)
	getAfterReq.Header.Set("X-Account-Key", ownerAcc.Key)
	getAfterResp, err := ts.Client().Do(getAfterReq)
	if err != nil {
		t.Fatal(err)
	}
	var viewAfter PayOrderView
	_ = json.NewDecoder(getAfterResp.Body).Decode(&viewAfter)
	_ = getAfterResp.Body.Close()
	if getAfterResp.StatusCode != http.StatusOK || viewAfter.Status != PayActive {
		t.Fatalf("expected active status after webhook, got http=%d status=%q", getAfterResp.StatusCode, viewAfter.Status)
	}
}

func TestLavaTestOrderCrossAccountIsolation(t *testing.T) {
	srv, st, firstAcc := newLavaTestEnv(t)
	secondAcc := st.RegisterAccount("dev-iso-second", "Second", "android")

	t.Setenv("LAVA_ENABLED", "false")
	t.Setenv("LAVA_TEST_MODE_ENABLED", "false")
	t.Setenv("LAVA_WEBHOOK_SECRET", "fake-wh-secret-iso")

	beforeFirst, _ := st.GetAccount(firstAcc.Key, "", "", "")
	firstExpBefore := beforeFirst.ExpiresAt
	beforeSecond, _ := st.GetAccount(secondAcc.Key, "", "", "")
	secondExpBefore := beforeSecond.ExpiresAt
	secondPlanBefore := beforeSecond.PlanCode
	secondLimitBefore := beforeSecond.PaidDeviceLimit
	secondRevokedBefore := beforeSecond.Revoked

	ord, err := srv.paySvc.CreateOrderForProduct(firstAcc.Key, "1m", "sbp", "", 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := srv.paySvc.AttachProviderInvoiceWithMode(ord.ID, "lava_top", "inv-iso-1", "https://app.lava.top/pay/inv-iso-1", "pending", true); err != nil {
		t.Fatal(err)
	}

	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()
	whReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/v1/webhooks/lava_top",
		bytes.NewBufferString(`{"eventType":"payment.success","contractId":"inv-iso-1","amount":149.99,"currency":"RUB"}`))
	whReq.Header.Set("Content-Type", "application/json")
	whReq.Header.Set("X-Api-Key", "fake-wh-secret-iso")
	whResp, err := ts.Client().Do(whReq)
	if err != nil {
		t.Fatal(err)
	}
	_ = whResp.Body.Close()
	if whResp.StatusCode != http.StatusOK {
		t.Fatalf("webhook status=%d, want 200", whResp.StatusCode)
	}

	afterFirst, _ := st.GetAccount(firstAcc.Key, "", "", "")
	if !afterFirst.ExpiresAt.After(firstExpBefore.AddDate(0, 0, 29)) || afterFirst.PaidDeviceLimit != 1 {
		t.Fatalf("first account did not receive expected access: limit=%d", afterFirst.PaidDeviceLimit)
	}
	afterSecond, _ := st.GetAccount(secondAcc.Key, "", "", "")
	if !afterSecond.ExpiresAt.Equal(secondExpBefore) ||
		afterSecond.PlanCode != secondPlanBefore ||
		afterSecond.PaidDeviceLimit != secondLimitBefore ||
		afterSecond.Revoked != secondRevokedBefore {
		t.Fatalf("second account state mutated: plan=%q/%q limit=%d/%d revoked=%v/%v expEqual=%v",
			afterSecond.PlanCode, secondPlanBefore,
			afterSecond.PaidDeviceLimit, secondLimitBefore,
			afterSecond.Revoked, secondRevokedBefore,
			afterSecond.ExpiresAt.Equal(secondExpBefore))
	}
}
