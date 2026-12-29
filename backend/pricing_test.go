package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

// The landing pricing catalogue must list every plan, currency, period and method
// the page can click, and its prices must come from the server catalogue.
func TestPricingCatalogueListsEverythingUnhidden(t *testing.T) {
	srv := &Server{}
	cat := srv.pricingCatalogue()

	if len(cat.Plans) != 4 {
		t.Fatalf("plans = %d, want 4", len(cat.Plans))
	}
	wantDevices := []int{1, 3, 5, 10}
	wantCodes := []string{"solo", "plus", "family", "max"}
	for i, p := range cat.Plans {
		if p.Code != wantCodes[i] || p.Devices != wantDevices[i] {
			t.Fatalf("plan %d = %s/%d, want %s/%d", i, p.Code, p.Devices, wantCodes[i], wantDevices[i])
		}
		want := cataloguePrices(p.Devices)["RUB"]
		if want <= 0 || p.Prices["RUB"] != want {
			t.Fatalf("%s RUB price = %d, want server catalogue %d", p.Code, p.Prices["RUB"], want)
		}
	}
	if len(cat.Currencies) != 4 || len(cat.Methods) != 4 {
		t.Fatalf("currencies=%d methods=%d, want 4/4", len(cat.Currencies), len(cat.Methods))
	}
	if len(cat.Periods) != 3 {
		t.Fatalf("periods = %d, want 3", len(cat.Periods))
	}
	for _, p := range cat.Periods {
		if !p.Enabled {
			t.Fatalf("%s must be enabled", p.Code)
		}
	}
	for _, p := range cat.Plans {
		for _, period := range []string{"1m", "6m", "12m"} {
			if _, ok := p.Wired[period]; !ok {
				t.Fatalf("%s has no wired map for %s", p.Code, period)
			}
			if _, ok := p.PeriodPrices[period]; !ok {
				t.Fatalf("%s has no period prices for %s", p.Code, period)
			}
		}
	}
}

func TestOwnerSetDevicePriceRejectsUnknownCurrency(t *testing.T) {
	r := newRig(t)
	err := r.svc.UpdateSettings("owner", func(p *PaySettings) {
		p.Prices["solo"] = map[string]int64{"XAU": 100}
	})
	if err != ErrPayBadSettings {
		t.Fatalf("got %v, want ErrPayBadSettings", err)
	}
}

// The HTTP layer refuses an unwired billing period before any order exists.
func TestOrderHTTPRefusesUnwiredPeriod(t *testing.T) {
	r := newRig(t)
	h := &PayHTTP{
		Svc:     r.svc,
		Account: func(*http.Request) (string, bool) { return "acc1", true },
		Prefix:  "/v2",
	}
	mux := http.NewServeMux()
	h.Register(mux)

	body := strings.NewReader(`{"plan":"solo","period":"6m","way":"usdt"}`)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v2/orders", body))

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	var got map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("body: %v", err)
	}
	if got["error"] == "" {
		t.Fatalf("expected error message in %s", rec.Body.String())
	}
	if len(r.svc.st.Orders) != 0 {
		t.Fatal("no order may be created for an unwired period")
	}
}

// The device-tier prices are exactly the ones the price source of truth serves,
// and the periods are the ones the payment engine sells (1m, 6m, 12m).
func TestCatalogueMatchesPriceSourceOfTruth(t *testing.T) {
	want := map[string]int64{"solo": 14999, "plus": 35999, "family": 52499, "max": 89999}
	for code, minor := range want {
		plan, ok := landingPricePlan(code)
		if !ok {
			t.Fatalf("plan %s missing", code)
		}
		if got := cataloguePrices(plan.Devices)["RUB"]; got != minor {
			t.Fatalf("%s RUB = %d, want %d", code, got, minor)
		}
	}
	codes := []string{}
	for _, p := range landingPeriods {
		codes = append(codes, p.Code)
	}
	if strings.Join(codes, ",") != "1m,6m,12m" {
		t.Fatalf("periods = %v, want 1m,6m,12m", codes)
	}
	for _, code := range []string{"1m", "6m", "12m"} {
		per, _ := pricePeriodByCode(code)
		if !per.Enabled {
			t.Fatalf("%s must be wired to the landing checkout", code)
		}
	}
	if got := periodPriceMinor(14999, mustPeriod(t, "6m")); got != 80994 {
		t.Fatalf("solo 6m price = %d, want 80994", got)
	}
	if got := periodPriceMinor(14999, mustPeriod(t, "12m")); got != 143990 {
		t.Fatalf("solo 12m price = %d, want 143990", got)
	}
}

// GET /v1/public/catalog is the landing page's only price source.
func TestPublicCatalogServesPricingForLanding(t *testing.T) {
	store, err := NewStore(filepath.Join(t.TempDir(), "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	srv := NewServer(store)
	rec := httptest.NewRecorder()
	srv.handlePublicCatalog(rec, httptest.NewRequest(http.MethodGet, "/v1/public/catalog", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var got struct {
		Pricing struct {
			Plans []struct {
				Code         string                       `json:"code"`
				Prices       map[string]int64             `json:"prices"`
				PeriodPrices map[string]map[string]int64  `json:"periodPrices"`
				Wired        map[string]map[string]bool   `json:"wired"`
			} `json:"plans"`
			Periods []struct {
				Code    string `json:"code"`
				Enabled bool   `json:"enabled"`
			} `json:"periods"`
			Methods []struct {
				Code     string `json:"code"`
				Currency string `json:"currency"`
				Enabled  bool   `json:"enabled"`
			} `json:"methods"`
		} `json:"pricing"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("body: %v", err)
	}
	want := map[string]int64{"solo": 14999, "plus": 35999, "family": 52499, "max": 89999}
	if len(got.Pricing.Plans) != 4 {
		t.Fatalf("plans = %d, want 4", len(got.Pricing.Plans))
	}
	for _, p := range got.Pricing.Plans {
		if p.Prices["RUB"] != want[p.Code] {
			t.Fatalf("%s RUB = %d, want %d", p.Code, p.Prices["RUB"], want[p.Code])
		}
		for _, period := range []string{"1m", "6m", "12m"} {
			for _, cur := range []string{"RUB", "USD", "NGN", "USDT"} {
				if _, ok := p.Wired[period][cur]; !ok {
					t.Fatalf("%s/%s has no wired flag for %s", p.Code, period, cur)
				}
				// A fresh server has no receiving details, so nothing is purchasable.
				if p.Wired[period][cur] {
					t.Fatalf("%s/%s/%s is wired without receiving details", p.Code, period, cur)
				}
			}
		}
		if p.PeriodPrices["6m"]["RUB"] != p.Prices["RUB"]*6*90/100 {
			t.Fatalf("%s 6m RUB = %d, want 6-month discount price", p.Code, p.PeriodPrices["6m"]["RUB"])
		}
	}
	if len(got.Pricing.Periods) != 3 || !got.Pricing.Periods[0].Enabled {
		t.Fatalf("periods = %+v", got.Pricing.Periods)
	}
	if len(got.Pricing.Methods) != 4 {
		t.Fatalf("methods = %d, want 4", len(got.Pricing.Methods))
	}
}

// A confirmed device-tier order grants the device count that was sold, so a Max
// purchase really covers 10 devices instead of the 3-device default.
func TestDevicePlanConfirmRecordsDeviceLimit(t *testing.T) {
	store, err := NewStore(filepath.Join(t.TempDir(), "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	acc := store.RegisterAccountWithTrial("dev-max", "Phone", "android", false)
	svc, err := NewPayService(filepath.Join(t.TempDir(), "payments.json"), store)
	if err != nil {
		t.Fatal(err)
	}
	svc.st.Settings.WaysOn["sbp"] = true
	svc.st.Settings.Details["sbp"] = map[string]string{"phone": "+7 900 000-00-00", "bank": "T-Bank", "recipient": "OTSI"}
	svc.st.Settings.TierPrices = map[int]map[string]map[string]int64{
		10: {"1m": {"sbp": 89999}},
	}

	o, err := svc.CreateOrderForProduct(acc.Key, "1m", "sbp", "", 10)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := svc.Claim(o.ID, acc.Key, "tx 0xtest"); err != nil {
		t.Fatalf("claim: %v", err)
	}
	if _, err := svc.Confirm(o.ID, "owner", 0); err != nil {
		t.Fatalf("confirm: %v", err)
	}
	got, err := store.GetAccount(acc.Key, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if got.PaidDeviceLimit != 10 {
		t.Fatalf("paidDeviceLimit = %d, want 10", got.PaidDeviceLimit)
	}
}

func mustPeriod(t *testing.T, code string) pricePeriod {
	t.Helper()
	per, ok := pricePeriodByCode(code)
	if !ok {
		t.Fatalf("period %s missing", code)
	}
	return per
}


