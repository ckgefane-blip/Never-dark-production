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
// and confirms RUB / PAY2ME / SBP approval in the Lava.top dashboard.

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
	Enabled         bool
	BaseURL         string
	APIKey          string
	WebhookSecret   string
	OfferID         string
	PaymentProvider string
	PaymentMethod   string
	BuyerEmail      string
	Client          *http.Client
}

func lavaConfigFromEnv() lavaConfig {
	base := strings.TrimSpace(os.Getenv("LAVA_BASE_URL"))
	if base == "" {
		base = defaultLavaBaseURL
	}
	apiKey := strings.TrimSpace(os.Getenv("LAVA_API_KEY"))
	whSecret := strings.TrimSpace(os.Getenv("LAVA_WEBHOOK_SECRET"))
	if whSecret == "" {
		whSecret = apiKey
	}
	prov := strings.TrimSpace(os.Getenv("LAVA_PAYMENT_PROVIDER"))
	if prov == "" {
		prov = "PAY2ME"
	}
	method := strings.TrimSpace(os.Getenv("LAVA_PAYMENT_METHOD"))
	if method == "" {
		method = "SBP"
	}
	email := strings.TrimSpace(os.Getenv("LAVA_BUYER_EMAIL"))
	if email == "" {
		email = "noreply@otsi.cc"
	}
	return lavaConfig{
		Enabled:         envBool("LAVA_ENABLED"),
		BaseURL:         strings.TrimRight(base, "/"),
		APIKey:          apiKey,
		WebhookSecret:   whSecret,
		OfferID:         strings.TrimSpace(os.Getenv("LAVA_OFFER_ID")),
		PaymentProvider: prov,
		PaymentMethod:   method,
		BuyerEmail:      email,
		Client:          &http.Client{Timeout: 15 * time.Second},
	}
}

func (c lavaConfig) readyForInvoice() bool {
	return c.Enabled && c.APIKey != "" && c.OfferID != "" && c.BaseURL != ""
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
func lavaCreateInvoice(ctx context.Context, cfg lavaConfig, o PayOrder) (lavaInvoiceResult, error) {
	if cfg.APIKey == "" || cfg.OfferID == "" || cfg.BaseURL == "" {
		return lavaInvoiceResult{}, ErrLavaNotConfigured
	}
	if !strings.EqualFold(o.Currency, "RUB") {
		return lavaInvoiceResult{}, errors.New("lava.top invoice supports RUB only")
	}
	if o.TotalMinor <= 0 {
		return lavaInvoiceResult{}, ErrPayBadAmount
	}

	// Exact decimal amount (e.g. 14999 -> 149.99) without rounding upward.
	amtFloat := float64(o.TotalMinor) / 100.0
	payload := map[string]any{
		"email":           cfg.BuyerEmail,
		"offerId":         cfg.OfferID,
		"currency":        "RUB",
		"amount":          amtFloat,
		"paymentProvider": cfg.PaymentProvider,
		"paymentMethod":   cfg.PaymentMethod,
		"clientUtm": map[string]string{
			"utm_source":   "neverdark",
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
	s.mu.Lock()
	defer s.mu.Unlock()
	o, ok := s.st.Orders[orderID]
	if !ok {
		return PayOrder{}, ErrPayNotFound
	}
	if o.ProviderInvoiceID != "" && o.ProviderInvoiceID != invoiceID {
		return *o, ErrPayBadState
	}
	prevProv, prevInv, prevURL, prevSt := o.Provider, o.ProviderInvoiceID, o.CheckoutURL, o.ProviderStatus
	prevAuditLen := len(s.st.Audit)

	o.Provider = provider
	o.ProviderInvoiceID = invoiceID
	o.CheckoutURL = checkoutURL
	o.ProviderStatus = status
	s.auditLocked("system", "provider_invoice", o.ID, fmt.Sprintf("%s invoice=%s", provider, invoiceID))
	if err := s.save(); err != nil {
		o.Provider, o.ProviderInvoiceID, o.CheckoutURL, o.ProviderStatus = prevProv, prevInv, prevURL, prevSt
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
		return PayOrder{}, "", ErrLavaUnknownOrder
	}

	if currency != "" && !strings.EqualFold(o.Currency, currency) {
		return *o, "", ErrLavaMismatch
	}
	if eventType == "payment.success" && minor != o.TotalMinor {
		return *o, "", ErrLavaMismatch
	}

	now := s.now()
	switch eventType {
	case "payment.success":
		if o.Status == PayActive {
			s.st.ProcessedWebhooks[eventKey] = now
			_ = s.save()
			return *o, "duplicate", nil
		}
		res, err := s.confirmLocked(o, "lava_top_webhook", minor, now)
		if err != nil {
			return res, "", err
		}
		o.ProviderStatus = eventType
		s.st.ProcessedWebhooks[eventKey] = now
		if err := s.save(); err != nil {
			return *o, "", err
		}
		return *o, "confirmed", nil

	case "payment.failed":
		// Out-of-order safety: never downgrade an already active order.
		if o.Status == PayActive {
			s.st.ProcessedWebhooks[eventKey] = now
			_ = s.save()
			return *o, "ignored", nil
		}
		o.ProviderStatus = eventType
		s.st.ProcessedWebhooks[eventKey] = now
		s.auditLocked("lava_top_webhook", "provider_failed", o.ID, fmt.Sprintf("invoice=%s", contractID))
		if err := s.save(); err != nil {
			return *o, "", err
		}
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
