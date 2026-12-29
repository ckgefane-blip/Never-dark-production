package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestTelegramPayServiceFullCustomerJourney(t *testing.T) {
	srv, accA, accB, bot, sent, mu := newWU6EnvWithMu(t)
	const (
		custA = int64(71001)
		custB = int64(71002)
		admin = int64(999001)
	)

	// 1. Unlinked customer cannot buy or view orders.
	if k := bot.handleUpdate(makeTGTextUpdate(1, custA, "/buy")); k != "pay_buy_unlinked" {
		t.Fatalf("unlinked /buy=%s, want pay_buy_unlinked", k)
	}
	if k := bot.handleUpdate(makeTGCallbackUpdate(2, custA, "pay:plan:1m")); k != "pay_callback_unlinked" {
		t.Fatalf("unlinked callback=%s, want pay_callback_unlinked", k)
	}

	// 2. Link customer A via PayService code.
	code, err := srv.paySvc.LinkCode(accA.Key)
	if err != nil {
		t.Fatal(err)
	}
	if k := bot.handleUpdate(makeTGTextUpdate(3, custA, "/link "+code)); k != "bp_link_ok" {
		t.Fatalf("/link=%s, want bp_link_ok", k)
	}
	// Reusing or invalid code rejected.
	if k := bot.handleUpdate(makeTGTextUpdate(4, custB, "/link "+code)); k != "bp_link_invalid" {
		t.Fatalf("reused /link=%s, want bp_link_invalid", k)
	}
	if k := bot.handleUpdate(makeTGTextUpdate(5, custB, "/link BADCODE1")); k != "bp_link_invalid" {
		t.Fatalf("invalid /link=%s, want bp_link_invalid", k)
	}

	// 3. Configure device-tier pricing too (Solo 1 dev, 1m, usdt = 3.00 USDT).
	if err := srv.paySvc.UpdateSettings("owner", func(p *PaySettings) {
		p.TierPrices = map[int]map[string]map[string]int64{
			1: {"1m": {"usdt": 3000000}},
		}
	}); err != nil {
		t.Fatal(err)
	}

	// 4. Customer opens /buy -> tier -> duration -> creates persistent order.
	if k := bot.handleUpdate(makeTGTextUpdate(6, custA, "/buy")); k != "pay_buy_menu" {
		t.Fatalf("/buy=%s, want pay_buy_menu", k)
	}
	if k := bot.handleUpdate(makeTGCallbackUpdate(7, custA, "pay:tier:1")); k != "pay_tier_menu" {
		t.Fatalf("pay:tier:1=%s, want pay_tier_menu", k)
	}
	if k := bot.handleUpdate(makeTGCallbackUpdate(8, custA, "pay:dur:1:1m")); k != "pay_ways_menu" {
		t.Fatalf("pay:dur:1:1m=%s, want pay_ways_menu", k)
	}
	if k := bot.handleUpdate(makeTGCallbackUpdate(9, custA, "pay:create:1:1m:usdt:bybit_uid")); k != "pay_order_created" {
		t.Fatalf("pay:create=%s, want pay_order_created", k)
	}

	orders := srv.paySvc.ListForAccount(accA.Key)
	if len(orders) != 1 {
		t.Fatalf("expected 1 order, got %d", len(orders))
	}
	ord := orders[0]
	if ord.Status != PayCreated || ord.Devices != 1 || ord.Days != 30 {
		t.Fatalf("unexpected order: %+v", ord)
	}
	mu.Lock()
	instr := lastMessageFor(*sent, custA)
	mu.Unlock()
	if !strings.Contains(instr, ord.Code) || !strings.Contains(instr, "555666") || !strings.Contains(instr, "/tx "+ord.Code) {
		t.Fatalf("payment instructions incomplete: %q", instr)
	}

	// 5. Order creation must NOT activate entitlement.
	beforeAcc, _ := srv.store.GetAccount(accA.Key, "", "", "")
	beforeExp := beforeAcc.ExpiresAt

	// 6. Customer submits payment proof -> owner alerted immediately, NOT activated.
	if k := bot.handleUpdate(makeTGTextUpdate(10, custA, "/tx "+ord.Code+" 987654321")); k != "pay_tx_ok" {
		t.Fatalf("/tx=%s, want pay_tx_ok", k)
	}
	midAcc, _ := srv.store.GetAccount(accA.Key, "", "", "")
	if !midAcc.ExpiresAt.Equal(beforeExp) {
		t.Fatalf("entitlement changed before owner approval: before=%v after=%v", beforeExp, midAcc.ExpiresAt)
	}
	mu.Lock()
	alert := lastMessageFor(*sent, admin)
	mu.Unlock()
	if !strings.Contains(alert, "PAYMENT CLAIM") || !strings.Contains(alert, ord.Code) {
		t.Fatalf("expected owner claim alert for %s, got %q", ord.Code, alert)
	}

	// 7. Customer cannot run owner commands.
	if k := bot.handleUpdate(makeTGTextUpdate(11, custA, "/done "+ord.Code)); k != "pay_admin_denied" {
		t.Fatalf("customer /done=%s, want pay_admin_denied", k)
	}
	if k := bot.handleUpdate(makeTGTextUpdate(12, custA, "/reject "+ord.Code+" nope")); k != "pay_admin_denied" {
		t.Fatalf("customer /reject=%s, want pay_admin_denied", k)
	}

	// 8. Owner approves -> activated once -> customer confirmed immediately.
	if k := bot.handleUpdate(makeTGTextUpdate(13, admin, "/done "+ord.Code)); k != "pay_done_ok" {
		t.Fatalf("owner /done=%s, want pay_done_ok", k)
	}
	afterAcc, _ := srv.store.GetAccount(accA.Key, "", "", "")
	if !afterAcc.ExpiresAt.After(beforeExp.AddDate(0, 0, 29)) || afterAcc.PaidDeviceLimit != 1 {
		t.Fatalf("expected ~30d & 1 device, got exp=%v (before=%v) limit=%d", afterAcc.ExpiresAt, beforeExp, afterAcc.PaidDeviceLimit)
	}
	mu.Lock()
	confirmMsg := lastMessageFor(*sent, custA)
	mu.Unlock()
	if !strings.Contains(confirmMsg, "Payment confirmed") || !strings.Contains(confirmMsg, ord.Code) {
		t.Fatalf("expected customer activation confirmation, got %q", confirmMsg)
	}

	// 9. Repeated /done is idempotent (no second extension).
	expAfterFirst := afterAcc.ExpiresAt
	if k := bot.handleUpdate(makeTGTextUpdate(14, admin, "/done "+ord.Code)); k != "pay_done_ok" {
		t.Fatalf("repeat /done=%s, want pay_done_ok", k)
	}
	afterRepeat, _ := srv.store.GetAccount(accA.Key, "", "", "")
	if !afterRepeat.ExpiresAt.Equal(expAfterFirst) {
		t.Fatalf("repeat /done extended again: %v -> %v", expAfterFirst, afterRepeat.ExpiresAt)
	}

	// 10. Reject flow works and notifies customer.
	ord2, err := srv.paySvc.CreateOrderForProduct(accA.Key, "1m", "usdt", "bybit_uid", 1)
	if err != nil {
		t.Fatal(err)
	}
	if k := bot.handleUpdate(makeTGTextUpdate(15, admin, "/reject "+ord2.Code+" transfer not found")); k != "pay_reject_ok" {
		t.Fatalf("owner /reject=%s, want pay_reject_ok", k)
	}
	got2, _ := srv.paySvc.Get(ord2.ID, accA.Key)
	if got2.Status != PayRejected {
		t.Fatalf("expected PayRejected, got %s", got2.Status)
	}
	mu.Lock()
	rejMsg := lastMessageFor(*sent, custA)
	mu.Unlock()
	if !strings.Contains(rejMsg, ord2.Code) || !strings.Contains(rejMsg, "transfer not found") {
		t.Fatalf("expected customer rejection notification, got %q", rejMsg)
	}

	// 11. Persistence across restart: orders & link survive reopening payments.json.
	payPath := filepath.Join(filepath.Dir(srv.store.filePath), "payments.json")
	reopened, err := NewPayService(payPath, srv.store)
	if err != nil {
		t.Fatalf("reopen PayService: %v", err)
	}
	if acct, ok := reopened.AccountForTelegram(custA); !ok || acct != accA.Key {
		t.Fatalf("telegram link lost across restart: %q ok=%v", acct, ok)
	}
	if got, err := reopened.Get(ord.ID, accA.Key); err != nil || got.Status != PayActive {
		t.Fatalf("active order lost across restart: %+v err=%v", got, err)
	}
	if _, err := reopened.Get(ord.ID, accB.Key); err == nil {
		t.Fatal("account B must not read account A's order")
	}
}
