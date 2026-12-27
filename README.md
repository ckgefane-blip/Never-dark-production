# NEVERDARK — Production Repository

This is the authoritative working repository for the NEVERDARK VPN product. It was
consolidated from the existing NEVERDARK source repositories on 2026-12-27 and now
carries the complete application source, deployment material, specifications and
operational documentation.

The repository was created empty ("Production Only Data"). The consolidated project
therefore lives at the repository root — there is no pre-existing sub-folder in this
repository, and none was invented. Every top-level directory below is real project
material imported from the source repositories, not a skeleton.

Provenance for every imported component: [`docs/PROVENANCE.md`](docs/PROVENANCE.md).
What was verified while consolidating, and what is still missing:
[`docs/CONSOLIDATION_REPORT.md`](docs/CONSOLIDATION_REPORT.md).

---

## 1. What NEVERDARK is

NEVERDARK is a paid VPN service for Android, sold and operated from one Go service.

| Part | What it is |
| --- | --- |
| **Android client** (`app/`) | Flutter app (package `com.otsi.neverdark`) with an embedded Kotlin `VpnService` and a Go tunnel engine. Connects to Xray exit nodes, shows account/plan state, opens the payment flow, checks for app updates. |
| **Tunnel engine** (`transport-manager/`) | Go library built with `gomobile bind` into `transport_manager.aar`. Parses `vless://` / `trojan://` / `ss://` / raw Xray JSON, runs Xray-core with tun2socks, hunts the best exit candidate, and hosts the NEXUS research transport (`nexus/*`). |
| **Control plane + landing + owner console + payments + Telegram bot** (`backend/`) | One Go binary serving `api.otsi.cc`: `/` landing page (embedded HTML), `/admin` owner console, `/v1/*` account/policy/node APIs, `/v2/*` payment lifecycle, `/apk-meta` release metadata, Telegram bot long-polling. |
| **Edge worker** (`edge-worker/`) | Cloudflare Worker that carries VLESS over WebSocket (`edge-r5`) as an alternative transport. |
| **Deployment** (`deploy/`, `.github/workflows/`) | Passenger shared-hosting deploy/rollback scripts, manual GitHub Actions deploy workflow, backups, VPS/Xray bootstrap scripts, landing-page sync, Telegram campaign tooling. |
| **NEXUS specs and reports** (`specs/nexus/`, `reports/`) | Wire format, session state machine, certificate profile, recipe packs, API contract, blind-relay legal memo, promise ledger — plus the 14 work-package reports and the payment phase/audit reports. |
| **Archived branch work** (`archive/`) | Unique files from the source repository's other branches that are *not* part of the authoritative tree. Reference only — see [`archive/README.md`](archive/README.md). |

## 2. Verified architecture (single origin, Go backend authoritative)

```
Android app (Flutter + Kotlin VpnService + transport_manager.aar)
   |  HTTPS, account key in flutter_secure_storage
   v
api.otsi.cc  =  ONE Go binary behind Passenger (shared hosting)
   |-- GET  /                 landing page (embedded backend/landing.html)
   |-- GET  /admin            owner console (backend/admin_ui.go)
   |-- /v1/*                  accounts, policy (Ed25519-signed), servers, sessions,
   |                          telemetry, gifts, egress, weather, nexus endpoints
   |-- /v2/*                  payment catalogue, orders, claims, admin approve/reject,
   |                          ledger, settings  (backend/pay_*.go)
   |-- GET  /apk-meta         release info for the app and the landing download block
   |-- Telegram bot           long-polling process inside the same binary
   |
   +--> Xray exit nodes (sg-01 Singapore: R1 VLESS+Reality :443, R3 VLESS+xhttp :8443)
   +--> data/state.json + data/payments.json  (atomic JSON persistence, restart-safe)
   +--> optional: Cloudflare edge worker (VLESS over WebSocket)
```

- The landing page is **embedded in the Go binary** (`backend/landing.html`, served by
  `backend/landing_ui.go`); `deploy/landing.html` is the deployed copy kept in sync by
  `deploy/sync-landing.sh`.
- The same origin serves the owner console, the APIs, payments and the Telegram bot.
  There is no separate frontend application and no second backend.
- **Base44 is not part of this architecture.** It is a development preview environment
  and cannot host the Go service. Do not replace the Go backend with a Base44 frontend
  or any other application that bypasses it.
- Persistence is JSON files under `backend/data/` (`DATA_FILE`, default
  `data/state.json`; payments in `data/payments.json`). Nothing in the repository
  contains production state — that lives only on the server.

## 3. Directory map

| Path | Purpose |
| --- | --- |
| `backend/` | Go control plane: HTTP server, store, payment engine (`pay_*`), landing page, owner console, Telegram bot, releases, NEXUS endpoints. Stdlib only — `go.mod` has no external requirements. |
| `app/` | Flutter application: `lib/` (data, domain, features/pay, platform bridge, services, theme, ui, l10n), `android/` (Kotlin VPN service, manifests, network-security pins, prebuilt `transport_manager.aar`), `test/`. |
| `transport-manager/` | Go tunnel engine + `nexus/` packages (connectip, gateway, ladder, protection, recipes, relay, shield, weave, winservice) + `cmd/` helpers. Built into the AAR. |
| `edge-worker/` | Cloudflare Worker `edge-r5`: VLESS over WebSocket, with `node --test` unit tests. |
| `deploy/` | Deploy/rollback scripts, backup script, Caddyfile, systemd unit, VPS/Xray setup scripts, landing sync, campaign/release tooling, `PRODUCTION_ASSEMBLY.md`, `PRODUCTION_LAUNCH.md`, `GITHUB_ACTIONS_SETUP.md`. |
| `.github/workflows/deploy-backend.yml` | Manual production deploy workflow (see §7). |
| `specs/nexus/` | NEXUS protocol specifications 01–10. |
| `reports/` | Payment phase/audit reports and the 14 NEXUS work-package reports. |
| `archive/` | Unique files from non-authoritative source branches, with `MANIFEST.tsv`. |
| `HANDOVER.md` | Owner-controlled engineering handover (file map, live infrastructure, runbook, bugs that must not regress). Read it before touching the app or the tunnel. |
| `STATUS.md` | NEXUS work-package status matrix and human-gated release gates. |
| `CLAUDE_BRIEF.md` | Owner brief: current state, priorities, gotchas, working preferences. |
| `env.example` | Every environment variable the code reads, grouped, with **no values**. |

## 4. Install, build, test

The Go toolchains are the only requirement for the server-side code; the Flutter
toolchain is required only for the Android client. The vet/build/test commands below were
executed against this tree during consolidation — `flutter test` passed, while
`flutter analyze`, the APK build and `gomobile bind` were **not** run (no Android SDK/NDK
in the consolidation environment). Results: [`docs/CONSOLIDATION_REPORT.md`](docs/CONSOLIDATION_REPORT.md) §5.

### Backend (Go 1.24, stdlib only)

```sh
cd backend
go vet ./...
go build -trimpath -ldflags="-s -w" -o neverdark-backend .
DISABLE_LEGACY_V1_PAYMENTS=1 go test ./... -count=1   # production posture
```

`DISABLE_LEGACY_V1_PAYMENTS=1` is the production posture: the legacy `/v1/payments/*`
routes are not registered. Run the suite in that posture before shipping.

### Transport manager (Go 1.26, Xray-core + tun2socks + utls)

```sh
cd transport-manager
go vet ./...
go test ./... -count=1
```

Rebuild the Android binding after any change (requires the Android SDK + NDK 28.2.13676358
and `gomobile`):

```sh
gomobile bind -target="android/arm64,android/arm" -androidapi 23 -trimpath \
  -ldflags="-s -w" -o ../app/android/app/libs/transport_manager.aar .
```

### Edge worker (Node 22)

```sh
cd edge-worker
npm test        # node --test test/vless.test.mjs
```

### Flutter app

```sh
cd app
flutter pub get                 # rewrites pubspec.lock on a newer Flutter — commit it deliberately
flutter test                    # passed: 29 tests
flutter analyze --no-pub --no-fatal-infos   # not run during consolidation
flutter build apk --release \   # not run during consolidation (needs Android SDK + NDK)
  --dart-define=CONTROL_PLANE_URL=https://api.otsi.cc --dart-define=ENV=prod
```

## 5. Run the backend locally

```sh
cd backend
DATA_FILE=/tmp/neverdark/data/state.json PORT=8080 go run .
curl -s http://localhost:8080/health
```

With no environment variables set the server starts with every payment provider
disabled and no Telegram bot — that is the intended default. The landing page is at
`/`, the owner console at `/admin` (it needs `ADMIN_SECRET` to do anything), and the
JSON state is written under `DATA_FILE`'s directory. Never point a local run at a
production data file.

## 6. Configuration and integrations

Every variable the code reads is listed in [`env.example`](env.example). Nothing in it
holds a value; secrets live only in the server environment (`~/private_vpn/neverdark.env`
on the production host) and in the GitHub `production` environment for the deploy
workflow.

Rules that the code itself enforces, and that must not be relaxed:

- Payment providers are **off by default**. `PAYMENTS_V2_ENABLED`, `BYBIT_ENABLED`,
  `LAVA_ENABLED` and the other provider flags must stay unset unless the owner
  authorises them.
- **Telegram Stars stay paused.** The Stars code path exists but is gated and must stay
  that way.
- The landing page refuses to invent prices or receiving details. Device-tier prices per
  currency and the real Bybit UID / SBP / NGN details are set through the owner console
  or environment; placeholders are rejected (`backend/usdt_details.go`).
- `ADMIN_SECRET` (32+ chars) and optionally `ADMIN_TOTP_SECRET` / `CONFIRMER_SECRET`
  gate the owner console and `/v2/admin/*`.
- `TELEGRAM_BOT_TOKEN` + `TELEGRAM_ADMIN_CHAT_ID` are needed for the bot and for owner
  alerts. The bot is `@neverdark_vpn_bot`; never create a replacement bot.

## 7. Deployment

Production is **manual and owner-gated**; nothing in this repository deploys by itself.

1. `.github/workflows/deploy-backend.yml` (Actions → "Deploy backend (manual)") requires
   the operator to type `DEPLOY` and pass `expected_live_build`; it runs `go vet`, a
   static build and `go test ./...`, then uploads the binary as an artifact. Run it with
   `dry_run: true` first.
2. `deploy/server/neverdark-deploy` installs the binary on the host and restarts the
   Passenger app (`tmp/restart.txt`); `deploy/server/neverdark-rollback` restores the
   previous binary.
3. `deploy/backup-payments.sh <data-dir> <backup-dir>` archives the JSON state.
4. SSH to the production host is port **21098** (`DEPLOY_PORT`); the workflow defaults to
   it. Full runbook: `deploy/PRODUCTION_LAUNCH.md`, `deploy/GITHUB_ACTIONS_SETUP.md`,
   `deploy/PRODUCTION_ASSEMBLY.md` §6.

The APK is uploaded by hand to `https://otsi.cc/downloads/neverdark-vpn/neverdark-vpn-release.apk`
and `backend/release_info.go` must be bumped with it.

## 8. Payment system — lifecycle and integrity rules

Code: `backend/pay_http.go` (routes), `pay_orders.go` (state machine), `pay_blueprint.go`
(creation, owner approval, notification), `pay_ext.go` (codes, admin overview, ledger),
`pay_auth.go` (owner auth), `store.go` (persistence), `bp_notify.go` (owner alert and
customer confirmation).

State machine: `created → claimed → active`, with `partial`, `expired`, `rejected`,
`refunded`, `void`.

Rules that must be preserved (all covered by tests in `backend/`):

- Submitting a payment claim **never** activates an entitlement. Owner approval is
  mandatory; a transaction ID alone grants nothing.
- Approval is idempotent and exactly-once under concurrency
  (`bp_approval_concurrency_test.go`).
- Duplicate claims are handled safely; orders and claims survive a restart
  (`pay_orders_test.go`, `pay_settings_regression_test.go`).
- Amounts are made unique per order (cents/kopecks) so the owner can match transfers.
- The ledger is append-only and auditable (`/v2/admin/ledger.csv`).
- Existing partial-payment and refund policies are unchanged.

Telegram customer journey (`backend/telegram_bot_safe.go`, `bp_notify.go`): `/link CODE`
redeems an app-issued link code, `/plans` (`/pay`, `/buy`) shows device tiers, a
plan → currency → method tap creates the order and returns the amount and receiving UID,
"I have paid" submits the claim and alerts the owner, and approval notifies the customer.
It is all behind `PAYMENTS_V2_ENABLED`; with the flag off the bot keeps its previous
"payments in the app" behaviour.

## 9. What is implemented, and what is not

Implemented and tested (details in `deploy/PRODUCTION_ASSEMBLY.md` §8 and
`docs/CONSOLIDATION_REPORT.md`): landing page and catalogue, account registration and
account keys, owner console page and API gates, the `/v2` payment lifecycle, the Telegram
journey against a mock Telegram API, exactly-once approval, restart recovery, the NEXUS
transport and its 14 work packages, the Cloudflare edge worker.

Not done / not verified:

- The bot has never been run against the real `@neverdark_vpn_bot` (no token here).
- Provider-verified automatic payments (Bybit API, Lava, CryptoBot, NGN) are implemented
  but disabled and unverified; reconciliation is manual.
- The Android app has no in-app "Link Telegram" trigger on this line. A finished
  `TelegramLinkCard` widget exists in `archive/divergent-branches/payment-fix/` but is not
  wired into `app/`.
- `node_sync` (Xray node configuration sync) exists only in
  `archive/divergent-branches/payment-fix/`; it is not part of this tree.
- No staging environment exists. One production deploy is blocked on the missing
  `DEPLOY_PORT` secret in the GitHub `production` environment.
- Only one exit node (`sg-01`, Singapore) is live; a second EU gateway is required before
  a paid launch.
- Flutter analysis/tests and an APK build were **not** executed during consolidation
  (no Flutter SDK in the consolidation environment). See the consolidation report.

## 10. Production restrictions

- Do not deploy, change DNS, restart production services, modify production environment
  variables, trigger the deploy workflow, or process real payments without the owner's
  explicit go-ahead.
- Do not contact the live Telegram bot from a development environment.
- Never commit secrets, keystores, `neverdark.env`, customer data or `backend/data/`.
- Never create a second bot, a second backend or a competing landing page.
- Keep the "do not regress" list in `HANDOVER.md` §4 intact (IPv4-only TUN, `"CONNECTED"`
  check after `notifyNetworkChange()`, SOCKS5-proxied egress check, R1 preference,
  MTU 1380, 20 s watchdog).

## 11. Where things came from

`docs/PROVENANCE.md` records, for each imported component, the source repository, branch
and commit. In short:

- `ckgefane-blip/ckgefane-blip-neverdark-base44`, branch
  `assemble-production-ecosystem` at `bfa283e6d55849951e39e438219fde802840aa96`
  (open PR #4, never merged) supplied the whole tree at the root of this repository,
  including its full commit history.
- Unique files from the other twelve branches of that repository are preserved under
  `archive/divergent-branches/` with `MANIFEST.tsv`.
- `ckgefane-blip/neverdark` (repository 1) was read in full once it became public on
  2026-12-27: all six of its branches are commits this tree already has (`main` and
  `fix-payment-logic` = `e28ac22`, archived as `source/main`; the other four match the
  archived `source/*` heads by hash), and no file exists only in it. Its tree is a strict
  subset of this one — the 12 files that differ are older versions. Details:
  `docs/PROVENANCE.md` §1.1 and `docs/CONSOLIDATION_REPORT.md` §6.
