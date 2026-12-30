package main

// lava_top.go — Production Lava.top v3 API invoice & webhook integration
// wired directly into the single authoritative PayService engine.
//
// Official API docs: https://developers.lava.top/en
//   - Invoice endpoint: POST https://gate.lava.top/api/v3/invoice
//   - Auth header:      X-Api-Key: <LAVA_API_KEY>
//   - Webhook auth:     X-Api-Key header (or HTTP Basic password)
//   - Documented events: payment.success, payment.failed, refund.success, chargeback.initiated
//
// Feature flag: LAVA_ENABLED defaults to false so live RUB checkout stays on
// its existing flow until the merchant configures LAVA_API_KEY, LAVA_OFFER_ID,
// and confirms product moderation & SBP approval in the Lava.top dashboard.

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

const defaultLavaBaseURL = "https://gate.lava.top"

var (
	ErrLavaNotConfigured = errors.New("lava.top is not configured")
	ErrLavaUnauthorized  = errors.New("invalid lava.top webhook authentication")
	ErrLavaBadPayload    = errors.New("invalid lava.top webhook payload")
	ErrLavaMismatch      = errors.New("lava.top amount or currency mismatch")
	ErrLavaUnknownOrder  = errors.New("unknown lava.top invoice id")
)

type lavaConfig struct {
	Enabled              bool
	TestModeEnabled      bool
	TestOwnerAccounts    map[string]bool
	TestOwnerTelegramIDs map[int64]bool
	BaseURL              string
	APIKey               string
	WebhookSecret        string
	OfferID              string
	PaymentMethod        string
	BuyerEmail           string
	Client               *http.Client
}

func parseLavaAllowlist(raw string) map[string]bool {
	out := make(map[string]bool)
	for _, part := range strings.Split(raw, ",") {
		v := strings.TrimSpace(part)
		if v != "" {
			out[v] = true
		}
	}
	return out
}

func parseLavaTelegramIDAllowlist(raw string) map[int64]bool {
	out := make(map[int64]bool)
	for _, part := range strings.Split(raw, ",") {
		v := strings.TrimSpace(part)
		if v == "" {
			continue
		}
		id, err := strconv.ParseInt(v, 10, 64)
		if err != nil || id <= 0 {
			continue
		}
		out[id] = true
	}
	return out
}

func lavaConfigFromEnv() lavaConfig {
	base := strings.TrimSpace(os.Getenv("LAVA_BASE_URL"))
	if base == "" {
		base = defaultLavaBaseURL
	}
	apiKey := strings.TrimSpace(os.Getenv("LAVA_API_KEY"))
	whSecret := strings.TrimSpace(os.Getenv("LAVA_WEBHOOK_SECRET"))
	method := strings.TrimSpace(os.Getenv("LAVA_PAYMENT_METHOD"))
	if method == "" {
		method = "SBP"
	}
	email := strings.TrimSpace(os.Getenv("LAVA_BUYER_EMAIL"))
	if email == "" {
		email = "noreply@otsi.cc"
	}
	return lavaConfig{
		Enabled:              envBool("LAVA_ENABLED"),
		TestModeEnabled:      envBool("LAVA_TEST_MODE_ENABLED"),
		TestOwnerAccounts:    parseLavaAllowlist(os.Getenv("LAVA_TEST_OWNER_ACCOUNTS")),
		TestOwnerTelegramIDs: parseLavaTelegramIDAllowlist(os.Getenv("LAVA_TEST_OWNER_TELEGRAM_IDS")),
		BaseURL:              strings.TrimRight(base, "/"),
		APIKey:               apiKey,
		WebhookSecret:        whSecret,
		OfferID:              strings.TrimSpace(os.Getenv("LAVA_OFFER_ID")),
		PaymentMethod:        method,
		BuyerEmail:           email,
		Client:               &http.Client{Timeout: 15 * time.Second},
	}
}

func (c lavaConfig) credsReady() bool {
	return c.APIKey != "" && c.OfferID != "" && c.BaseURL != ""
}

func (c lavaConfig) readyForInvoice() bool {
	return c.Enabled && c.credsReady()
}

// canCreateInvoiceForAccount reports whether an authenticated NEVERDARK account
// may create a Lava.top invoice. When LAVA_ENABLED=false, only explicitly
// allowlisted owner accounts with LAVA_TEST_MODE_ENABLED=true are permitted.
// An empty or missing allowlist denies everyone.
func (c lavaConfig) canCreateInvoiceForAccount(accountKey string) (allowed bool, isTest bool) {
	if !c.credsReady() {
		return false, false
	}
	if c.Enabled {
		return true, false
	}
	acct := strings.TrimSpace(accountKey)
	if c.TestModeEnabled && acct != "" && c.TestOwnerAccounts[acct] {
		return true, true
	}
	return false, false
}

// canCreateInvoiceForTelegram reports whether a Telegram sender (identified
// strictly by numeric user ID, never username) may create a Lava.top invoice.
func (c lavaConfig) canCreateInvoiceForTelegram(tgUserID int64) (allowed bool, isTest bool) {
	if !c.credsReady() {
		return false, false
	}
	if c.Enabled {
		return true, false
	}
	if c.TestModeEnabled && tgUserID > 0 && c.TestOwnerTelegramIDs[tgUserID] {
		return true, true
	}
	return false, false
}

func (c lavaConfig) httpClient() *http.Client {
	if c.Client != nil {
		return c.Client
	}
	return &http.Client{Timeout: 15 * time.Second}
}

type lavaInvoiceResult struct {
	ID         string
	PaymentURL string
	Status     string
}

// lavaCreateInvoice creates a dynamic-amount RUB invoice via POST /api/v3/invoice.
// Amount is derived strictly from order.TotalMinor (exact kopecks -> 2-decimal RUB).
// NOTE: A test-mode invoice sent to gate.lava.top is still an ordinary payable invoice.
func lavaCreateInvoice(ctx context.Context, cfg lavaConfig, o PayOrder) (lavaInvoiceResult, error) {
	return lavaCreateInvoiceWithMode(ctx, cfg, o, false)
}

func lavaCreateInvoiceWithMode(ctx context.Context, cfg lavaConfig, o PayOrder, isTest bool) (lavaInvoiceResult, error) {
	if cfg.APIKey == "" || cfg.OfferID == "" || cfg.BaseURL == "" {
		return lavaInvoiceResult{}, ErrLavaNotConfigured
	}
	if !strings.EqualFold(o.Currency, "RUB") {
		return lavaInvoiceResult{}, errors.New("lava.top invoice supports RUB only")
	}
	if o.TotalMinor <= 0 {
		return lavaInvoiceResult{}, ErrPayBadAmount
	}

	utmSource := "neverdark"
	if isTest {
		utmSource = "neverdark_test"
	}

	// Exact decimal amount (e.g. 14999 -> 149.99) without rounding upward.
	// Per Lava.top support: send paymentMethod: "SBP" and omit paymentProvider entirely.
	amtFloat := float64(o.TotalMinor) / 100.0
	payload := map[string]any{
		"email":         cfg.BuyerEmail,
		"offerId":       cfg.OfferID,
		"currency":      "RUB",
		"amount":        amtFloat,
		"paymentMethod": cfg.PaymentMethod,
		"clientUtm": map[string]string{
			"utm_source":   utmSource,
			"utm_campaign": o.Code,
			"utm_content":  o.ID,
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return lavaInvoiceResult{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, cfg.BaseURL+"/api/v3/invoice", bytes.NewReader(body))
	if err != nil {
		return lavaInvoiceResult{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Api-Key", cfg.APIKey)

	resp, err := cfg.httpClient().Do(req)
	if err != nil {
		return lavaInvoiceResult{}, fmt.Errorf("lava.top request error: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return lavaInvoiceResult{}, fmt.Errorf("lava.top read error: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return lavaInvoiceResult{}, fmt.Errorf("lava.top invoice HTTP %d", resp.StatusCode)
	}

	var parsed struct {
		ID         string `json:"id"`
		PaymentURL string `json:"paymentUrl"`
		Status     string `json:"status"`
	}
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return lavaInvoiceResult{}, errors.New("lava.top bad response JSON")
	}
	if strings.TrimSpace(parsed.ID) == "" || strings.TrimSpace(parsed.PaymentURL) == "" {
		return lavaInvoiceResult{}, errors.New("lava.top response missing id or paymentUrl")
	}
	return lavaInvoiceResult{
		ID:         strings.TrimSpace(parsed.ID),
		PaymentURL: strings.TrimSpace(parsed.PaymentURL),
		Status:     strings.TrimSpace(parsed.Status),
	}, nil
}

// lavaParseAmountMinor converts a JSON number or decimal string amount (e.g. 149.99 or "149.99")
// into exact integer minor units (14999) without floating-point rounding drift.
func lavaParseAmountMinor(raw json.RawMessage, currency string) (int64, bool) {
	s := strings.TrimSpace(string(raw))
	if s == "" || s == "null" {
		return 0, false
	}
	if strings.HasPrefix(s, `"`) && strings.HasSuffix(s, `"`) {
		var str string
		if err := json.Unmarshal(raw, &str); err != nil {
			return 0, false
		}
		s = strings.TrimSpace(str)
	} else {
		var f float64
		if err := json.Unmarshal(raw, &f); err != nil || math.IsNaN(f) || math.IsInf(f, 0) || f <= 0 {
			return 0, false
		}
		s = strconv.FormatFloat(f, 'f', -1, 64)
	}
	return bpParseDecimalMinor(s, bpScale(strings.ToUpper(currency)))
}

type lavaWebhookPayload struct {
	EventType  string          `json:"eventType"`
	ContractID string          `json:"contractId"`
	ID         string          `json:"id"`
	Status     string          `json:"status"`
	Amount     json.RawMessage `json:"amount"`
	Currency   string          `json:"currency"`
	Timestamp  string          `json:"timestamp"`
}

func lavaVerifyWebhookAuth(headers http.Header, secret string) bool {
	if secret == "" {
		return false
	}
	got := strings.TrimSpace(headers.Get("X-Api-Key"))
	if got == "" {
		if _, pass, ok := (&http.Request{Header: headers}).BasicAuth(); ok {
			got = pass
		}
	}
	if got == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(got), []byte(secret)) == 1
}

// AttachProviderInvoice stores Lava.top invoice metadata on an existing PayOrder.
func (s *PayService) AttachProviderInvoice(orderID, provider, invoiceID, checkoutURL, status string) (PayOrder, error) {
	return s.AttachProviderInvoiceWithMode(orderID, provider, invoiceID, checkoutURL, status, false)
}

func (s *PayService) AttachProviderInvoiceWithMode(orderID, provider, invoiceID, checkoutURL, status string, isTest bool) (PayOrder, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	o, ok := s.st.Orders[orderID]
	if !ok {
		return PayOrder{}, ErrPayNotFound
	}
	if o.ProviderInvoiceID != "" && o.ProviderInvoiceID != invoiceID {
		return *o, ErrPayBadState
	}
	prevProv, prevInv, prevURL, prevSt, prevTest := o.Provider, o.ProviderInvoiceID, o.CheckoutURL, o.ProviderStatus, o.IsTest
	prevAuditLen := len(s.st.Audit)

	o.Provider = provider
	o.ProviderInvoiceID = invoiceID
	o.CheckoutURL = checkoutURL
	o.ProviderStatus = status
	if isTest {
		o.IsTest = true
	}
	mode := "live"
	if o.IsTest {
		mode = "test"
	}
	s.auditLocked("system", "provider_invoice", o.ID, fmt.Sprintf("%s invoice=%s mode=%s", provider, invoiceID, mode))
	if err := s.save(); err != nil {
		o.Provider, o.ProviderInvoiceID, o.CheckoutURL, o.ProviderStatus, o.IsTest = prevProv, prevInv, prevURL, prevSt, prevTest
		s.st.Audit = s.st.Audit[:prevAuditLen]
		return PayOrder{}, err
	}
	return *o, nil
}

// HandleLavaWebhook authenticates, validates, deduplicates, and processes
// a Lava.top webhook event through the single authoritative PayService engine.
// Returns (order, outcome, err) where outcome is one of:
// "confirmed" | "failed" | "refund_review" | "chargeback_review" | "duplicate" | "ignored".
func (s *PayService) HandleLavaWebhook(headers http.Header, raw []byte, secret string) (PayOrder, string, error) {
	if !lavaVerifyWebhookAuth(headers, secret) {
		return PayOrder{}, "", ErrLavaUnauthorized
	}
	var p lavaWebhookPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return PayOrder{}, "", ErrLavaBadPayload
	}
	eventType := strings.ToLower(strings.TrimSpace(p.EventType))
	contractID := strings.TrimSpace(p.ContractID)
	if contractID == "" {
		contractID = strings.TrimSpace(p.ID)
	}
	if eventType == "" || contractID == "" {
		return PayOrder{}, "", ErrLavaBadPayload
	}

	switch eventType {
	case "payment.success", "payment.failed", "refund.success", "chargeback.initiated":
	default:
		return PayOrder{}, "ignored", nil
	}

	currency := strings.ToUpper(strings.TrimSpace(p.Currency))
	if eventType == "payment.success" {
		if currency == "" {
			return PayOrder{}, "", ErrLavaBadPayload
		}
		if currency != "RUB" {
			return PayOrder{}, "", ErrLavaMismatch
		}
	}

	var minor int64
	if len(p.Amount) > 0 && string(p.Amount) != "null" {
		var ok bool
		minor, ok = lavaParseAmountMinor(p.Amount, firstNonEmpty(currency, "RUB"))
		if !ok {
			return PayOrder{}, "", ErrLavaBadPayload
		}
	} else if eventType == "payment.success" {
		return PayOrder{}, "", ErrLavaBadPayload
	}

	eventKey := "lava_top|" + eventType + "|" + contractID

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.st.ProcessedWebhooks == nil {
		s.st.ProcessedWebhooks = map[string]time.Time{}
	}
	if _, seen := s.st.ProcessedWebhooks[eventKey]; seen {
		return PayOrder{}, "duplicate", nil
	}

	var o *PayOrder
	for _, cand := range s.st.Orders {
		if cand != nil && cand.ProviderInvoiceID == contractID {
			o = cand
			break
		}
	}
	if o == nil {
		log.Printf("lava_top reconcile: invoice_id=%s event=%s received_minor=%d received_currency=%s outcome=unknown_invoice",
			contractID, eventType, minor, currency)
		return PayOrder{}, "", ErrLavaUnknownOrder
	}

	if currency != "" && !strings.EqualFold(o.Currency, currency) {
		log.Printf("lava_top reconcile: invoice_id=%s event=%s order=%s is_test=%t received_minor=%d received_currency=%s expected_minor=%d expected_currency=%s outcome=currency_mismatch",
			contractID, eventType, o.Code, o.IsTest, minor, currency, o.TotalMinor, o.Currency)
		return *o, "", ErrLavaMismatch
	}
	if eventType == "payment.success" && minor != o.TotalMinor {
		log.Printf("lava_top reconcile: invoice_id=%s event=%s order=%s is_test=%t received_minor=%d received_currency=%s expected_minor=%d expected_currency=%s outcome=amount_mismatch",
			contractID, eventType, o.Code, o.IsTest, minor, currency, o.TotalMinor, o.Currency)
		return *o, "", ErrLavaMismatch
	}

	now := s.now()
	switch eventType {
	case "payment.success":
		if o.Status == PayActive {
			s.st.ProcessedWebhooks[eventKey] = now
			_ = s.save()
			log.Printf("lava_top reconcile: invoice_id=%s event=%s order=%s is_test=%t received_minor=%d received_currency=%s expected_minor=%d expected_currency=%s outcome=duplicate",
				contractID, eventType, o.Code, o.IsTest, minor, currency, o.TotalMinor, o.Currency)
			return *o, "duplicate", nil
		}
		res, err := s.confirmLocked(o, "lava_top_webhook", minor, now)
		if err != nil {
			log.Printf("lava_top reconcile: invoice_id=%s event=%s order=%s is_test=%t received_minor=%d received_currency=%s expected_minor=%d expected_currency=%s outcome=confirm_error",
				contractID, eventType, o.Code, o.IsTest, minor, currency, o.TotalMinor, o.Currency)
			return res, "", err
		}
		o.ProviderStatus = eventType
		s.st.ProcessedWebhooks[eventKey] = now
		if err := s.save(); err != nil {
			return *o, "", err
		}
		log.Printf("lava_top reconcile: invoice_id=%s event=%s order=%s is_test=%t received_minor=%d received_currency=%s expected_minor=%d expected_currency=%s outcome=match",
			contractID, eventType, o.Code, o.IsTest, minor, currency, o.TotalMinor, o.Currency)
		return *o, "confirmed", nil

	case "payment.failed":
		// Out-of-order safety: never downgrade an already active order.
		if o.Status == PayActive {
			s.st.ProcessedWebhooks[eventKey] = now
			_ = s.save()
			log.Printf("lava_top reconcile: invoice_id=%s event=%s order=%s is_test=%t received_minor=%d received_currency=%s expected_minor=%d expected_currency=%s outcome=ignored",
				contractID, eventType, o.Code, o.IsTest, minor, currency, o.TotalMinor, o.Currency)
			return *o, "ignored", nil
		}
		o.ProviderStatus = eventType
		s.st.ProcessedWebhooks[eventKey] = now
		s.auditLocked("lava_top_webhook", "provider_failed", o.ID, fmt.Sprintf("invoice=%s", contractID))
		if err := s.save(); err != nil {
			return *o, "", err
		}
		log.Printf("lava_top reconcile: invoice_id=%s event=%s order=%s is_test=%t received_minor=%d received_currency=%s expected_minor=%d expected_currency=%s outcome=failed",
			contractID, eventType, o.Code, o.IsTest, minor, currency, o.TotalMinor, o.Currency)
		return *o, "failed", nil

	case "refund.success":
		o.ProviderStatus = eventType
		if o.RefundStatus == "" {
			o.RefundStatus = "review_required"
		}
		s.st.ProcessedWebhooks[eventKey] = now
		s.auditLocked("lava_top_webhook", "refund_webhook_review", o.ID, fmt.Sprintf("invoice=%s", contractID))
		if err := s.save(); err != nil {
			return *o, "", err
		}
		return *o, "refund_review", nil

	case "chargeback.initiated":
		o.ProviderStatus = eventType
		if o.RefundStatus == "" {
			o.RefundStatus = "review_required"
		}
		s.st.ProcessedWebhooks[eventKey] = now
		s.auditLocked("lava_top_webhook", "chargeback_review", o.ID, fmt.Sprintf("invoice=%s", contractID))
		if err := s.save(); err != nil {
			return *o, "", err
		}
		return *o, "chargeback_review", nil
	}
	return *o, "ignored", nil
}

func (s *Server) handleLavaTopWebhook(w http.ResponseWriter, r *http.Request) {
	if s.paySvc == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "PAY_UNAVAILABLE"})
		return
	}
	cfg := lavaConfigFromEnv()
	raw, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "BAD_BODY"})
		return
	}
	ord, outcome, err := s.paySvc.HandleLavaWebhook(r.Header, raw, cfg.WebhookSecret)
	if err != nil {
		log.Printf("lava_top webhook rejected: err=%v", err)
		switch {
		case errors.Is(err, ErrLavaUnauthorized):
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "UNAUTHORIZED"})
		case errors.Is(err, ErrLavaBadPayload):
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "BAD_PAYLOAD"})
		case errors.Is(err, ErrLavaUnknownOrder):
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "UNKNOWN_INVOICE"})
		case errors.Is(err, ErrLavaMismatch):
			writeJSON(w, http.StatusConflict, map[string]string{"error": "MISMATCH"})
		default:
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "INTERNAL"})
		}
		return
	}
	log.Printf("lava_top webhook processed: outcome=%s order=%s", outcome, ord.Code)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "outcome": outcome, "orderCode": ord.Code})
}
