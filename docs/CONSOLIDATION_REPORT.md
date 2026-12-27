# Consolidation report — 2026-12-27

Factual record of what was investigated, imported, verified and what remains open. Every
statement here was observed in this consolidation session; nothing is inferred from a
README alone unless it says so.

---

## 1. Destination

| Field | Value |
| --- | --- |
| Repository | `ckgefane-blip/Never-dark-production` (public, default branch `main`) |
| Working branch | `consolidate-project-repos` |
| Consolidated project path | **repository root** (`/`) — see §2 |
| Merge commit | `8e0afedfcfb15b51f779314ac222b849b913f965` |

`main` contained exactly one file, `README.md` ("Production Only Data"). No other branch,
folder, submodule or sparse path exists in the repository (`git ls-tree -r origin/main`
returned `README.md` only; `git branch -a` showed `main` and `consolidate-project-repos`).
There was therefore **no pre-existing designated folder** to populate, and none was
invented: the project was placed at the repository root, which is the repository's only
location. If the intended folder exists in `ckgefane-blip/neverdark`, it could not be seen
— see §6.

## 2. Method

1. Read the destination repository's branches, files and PR list (`gh`): one commit, no
   PRs, no issues.
2. Repository 2 was cloned in full (13 branches, complete history) — it is public.
3. Every branch was compared against the default branch and against the PR #4 branch with
   `git rev-list --left-right --count` and `git diff --name-status`, to establish which
   line is most advanced and what is unique to each.
4. PR #4 was read through the GitHub API (state, head, body): **open**, head
   `bfa283e6d55849951e39e438219fde802840aa96`, not merged.
5. The authoritative branch was fetched and merged into the destination with
   `--allow-unrelated-histories`, importing the tree **and its history**.
6. Unique files from the other twelve branches were extracted into
   `archive/divergent-branches/` with a `MANIFEST.tsv`.
7. Builds, tests and a runtime smoke test were executed in containers against the
   consolidated tree (§5).
8. A secret/PII scan was run over the whole tree (§7).

## 3. Final consolidated structure

```
Never-dark-production/
├── README.md                     project handover (this repository's entry point)
├── HANDOVER.md                   owner-controlled engineering handover
├── STATUS.md                     NEXUS work-package status and release gates
├── CLAUDE_BRIEF.md               owner brief and working preferences
├── env.example                   every env var the code reads, no values
├── .gitignore                    source ignore rules (secrets, data, build output)
├── .github/workflows/
│   └── deploy-backend.yml        manual, owner-gated production deploy
├── backend/                      56 files — Go control plane (stdlib only)
├── app/                          70 files — Flutter client, Kotlin VpnService, AAR
├── transport-manager/            53 files — Go tunnel engine + nexus/* packages
├── edge-worker/                  6 files — Cloudflare Worker (VLESS/WS) + tests
├── deploy/                       deploy/rollback, backups, VPS/Xray setup, landing sync,
│                                 campaign tooling, PRODUCTION_ASSEMBLY/LAUNCH, Caddyfile
├── specs/nexus/                  10 NEXUS specifications
├── reports/                      payment phase/audit reports + 14 NEXUS package reports
├── reconcile-bybit.ps1           Bybit reconciliation helper
├── archive/                      non-authoritative branch material + MANIFEST.tsv
└── docs/                         PROVENANCE.md, CONSOLIDATION_REPORT.md (this file)
```

238 files came from the source branch; `README.md`, `env.example`, `archive/` and `docs/`
were written during consolidation.

## 4. What was imported, and from where

**Repository 2 — `ckgefane-blip/ckgefane-blip-neverdark-base44`, branch
`assemble-production-ecosystem`, commit `bfa283e6d55849951e39e438219fde802840aa96`:**
the entire tree above except the consolidation-written files, plus its full commit
history. Per-component attribution: `docs/PROVENANCE.md` §2.

**Repository 1 — `ckgefane-blip/neverdark`: nothing imported.** The repository is private
and unreadable from this environment (§6). It is named as the canonical repository by the
project's own `AI_DEVELOPER_PROTOCOL.md` (preserved in the archive), so its material is
likely to matter and this is the one real gap in the consolidation.

## 5. Verification actually executed

All commands ran in containers against the consolidated tree, not against a copy.

| Check | Command | Result |
| --- | --- | --- |
| Backend vet | `go vet ./...` (golang:1.24) | clean |
| Backend build | `go build -trimpath -ldflags="-s -w"` | 7,823,544 bytes |
| Backend tests, production posture | `DISABLE_LEGACY_V1_PAYMENTS=1 go test ./... -count=1` | `ok github.com/otsi/neverdark/backend 0.369s` |
| Backend tests, legacy routes enabled | `go test ./... -count=1` | `ok … 0.359s` |
| Backend runtime smoke test | binary on `:8080`, curl | `/health` → `{"ok":true,"service":"neverdark-control-plane",…}`; `/` → 200, 187,937 bytes, `<title>NEVERDARK VPN: The internet you expected</title>`; `/admin` → 200, `<title>NEVERDARK · Owner Console</title>`; `/apk-meta` → `{"build":39,"version":"2.0.0",…}`; `/v2/admin/claims` without a secret → **401** |
| Transport manager vet | `go vet ./...` (golang:1.26) | clean |
| Transport manager tests | `go test ./... -count=1` | root package `ok 6.085s`; `nexus/connectip`, `gateway`, `ladder`, `protection`, `recipes`, `relay`, `shield`, `weave`, `winservice` all `ok`; `cmd/*` have no test files |
| Edge worker tests | `npm test` → `node --test test/vless.test.mjs` (node 22) | `# tests 9 / # pass 9 / # fail 0` |
| Flutter tests | `flutter pub get && flutter test` (ghcr.io/cirruslabs/flutter:stable, Flutter 3.44.0) | `All tests passed!` (29 tests, 4 s) |
| Source tree fidelity | `diff -rq` source tarball vs merged tree | only the added `README.md`; 238 files byte-identical |

Not executed, and why:

- **Flutter analyze** and an **APK build** — `flutter analyze` was not run; an APK build
  needs the Android SDK + NDK 28.2.13676358 and a keystore, neither of which exists here.
  The Kotlin sources therefore compile nowhere in this session.
- **`gomobile bind`** for `transport_manager.aar` — needs the Android NDK; the committed
  AAR was used as-is.
- **Anything against production** — no deploy, no SSH, no DNS, no Telegram call, no
  payment. Deliberately not attempted.

Incidental finding: running `flutter pub get` rewrote `app/pubspec.lock` (15 dependency
versions resolved differently by the newer Flutter) and running `go test -mod=mod`
rewrote `transport-manager/go.mod` (Go 1.26 reclassified direct/indirect requires). Both
were **reverted** with `git checkout --`; the committed manifests are the source's.
Plain `go vet ./... && go test ./...` works in default module mode without touching
`go.mod`. Expect to re-run `flutter pub get` and commit the resulting lock file
deliberately if the Flutter toolchain is upgraded.

## 6. Repository 1 — the open item

`ckgefane-blip/neverdark` is **private**:

- `GET https://api.github.com/repos/ckgefane-blip/neverdark` → `404 Not Found`
- `GET https://github.com/ckgefane-blip/neverdark.git/info/refs?service=git-upload-pack`
  → `401` (an unauthenticated probe distinguishes "private" from "missing")
- `git clone` from the sandbox → `fatal: could not read Username for 'https://github.com'`
- The session's `gh` access is scoped to `Never-dark-production` only, and the sandbox
  holds no GitHub credential (`/run/base44/app.env` contains one unrelated key).

To close this, one of the following is needed, and then the same investigation can be
repeated for it:

1. Make the repository public (or temporarily public) — read-only clone is enough.
2. Add `ckgefane-blip/neverdark` to this app's GitHub App installation, so the session's
   `gh`/git access covers it.
3. Provide a read-only fine-grained token for that repository through the secure secrets
   card (never in chat).

Nothing in this tree claims to contain repository 1 material. Once access exists, its
components should be diffed against the same authoritative branch and the same
provenance/archive treatment applied.

## 7. Secrets, credentials and customer data

A scan of the consolidated tree found:

- no `.env` file, no `*.pem`, `*.key`, `*.p12`, `*.jks`, `*.keystore`, `key.properties`;
- no Telegram bot token, no AWS key, no `ghp_`/`sk_live_` token, no `BEGIN … PRIVATE KEY`;
- no `backend/data/` directory, no `payments.json`, no customer records, no APK.

The source `.gitignore` (which excludes `.env*`, keys, `backend/data/`, `releases/`,
`*.apk`, build output) is preserved unchanged. `env.example` lists variable **names** with
empty values only.

Operational details that already existed in the public source repository were carried over
verbatim, because removing them would break the handover: the production host and SSH port,
the exit-node IP, the SPKI pins, and the owner's Bybit UID. No private key, password or
token is among them. Treat the repository as public when editing those files.

## 8. Implementation conflicts found, and how they were resolved

| Conflict | Evidence | Resolution |
| --- | --- | --- |
| Two payment engines on two lines | `payment-fix` (`46880c3`, 49 commits ahead of the 2026-12-05 fork point) contains "feat(pay): one payment engine — blueprint creation and telegram buy retired"; the authoritative line implements the Telegram buy journey behind `PAYMENTS_V2_ENABLED` | Authoritative line wins for the tree: it is the default branch's descendant, carries the six-month catalogue, the embedded landing page, the owner console, and PR #4's verified suite. `payment-fix`'s unique files are archived, not merged. |
| Owner approval semantics | `payment-fix` "retire telegram buying in the app"; PR #4 "AdminAccept now accepts a *claimed* order" | Authoritative line: approval of a claimed order is required and is exactly-once (`bp_approval_concurrency_test.go`). Archived line is reference only. |
| Landing page ownership | `source/main` has no `backend/landing.html` (landing generated in `landing_ui.go`); the default line has a 2,155-line `backend/landing.html` plus `pricing.go`/`apk_meta.go` | Authoritative line; the older generation is left to history. |
| App screens | `source/muse/*` add `pay_flow_sheet.dart`, `howto_screen.dart`, `payment_webview.dart`, `dependencies.dart`, a logo asset | Archived. The authoritative `app/` has its own `ui/app.dart` and `features/pay/checkout_plan_screen.dart`; porting the muse screens would need a Flutter build that cannot run here. |
| In-app Telegram link | Authoritative tree: backend routes + bot `/link`, no in-app widget. `payment-fix`: finished `telegram_link_card.dart` + test | Archived, documented in `archive/README.md` as the obvious candidate to wire in on a branch with a Flutter toolchain. |
| Node sync service | Exists only on `payment-fix` / `source/payment-implementation-001` | Archived; `env.example` still documents `NODE_SYNC_SECRET` because the authoritative backend reads it. |
| Duplicate 45 MB AAR | `app/android/app/libs/transport_manager.aar` and `app/android/app/src/debug/libs/transport_manager.aar` are identical 45 MB binaries in the source | Kept as-is (the Gradle build references both paths). Older 25 MB copies from `source/muse/*` were **not** archived (marked `EXCLUDED-BINARY`). |
| Branch ordering | `source/main` = `implement-safety-fixes` = `e28ac22` (2026-12-17), an ancestor of the default branch | Not archived as a separate line of work beyond its unique files; it is history, now present in this repository's `git log`. |

## 9. Missing or incomplete components

From the code and PR #4's own status matrix, not from assumption:

- Bot never exercised against the real `@neverdark_vpn_bot` (no token in any session).
- Provider-verified payments (Bybit API, Lava, CryptoBot, Paystack/Stripe/YooKassa/NGN) are
  coded, disabled by default and unverified. Reconciliation is manual.
- No staging environment; one production deploy is blocked on the missing `DEPLOY_PORT`
  secret in the GitHub `production` environment (the last dispatched run failed on port 22
  because it was unset).
- Device-tier prices for USD/USDT/NGN and the real receiving details must be set before
  those landing methods stop showing "coming soon"; placeholders are refused by
  `backend/usdt_details.go`.
- One exit node only (`sg-01`, Singapore); an EU gateway is required before a paid launch.
- Android: no in-app Telegram link screen on this line (see §8); Kotlin was not compiled
  in this session.
- `app/pubspec.yaml` says `version: 2.0.0+55` while its own comment and
  `backend/release_info.go` say the shipped build is `2.0.0+39` and `/apk-meta` serves
  build 39. Left unchanged — it is the owner's release decision.
- Repository 1 material (§6).

## 10. Confirmations

- **Both source repositories are unchanged.** Repository 2 was only read (`git clone`,
  tarball download, API reads); its `pushed_at` was `2026-12-27T19:05:32Z` before and after
  the work. Repository 1 was never written to — it could not even be read. No force-push,
  branch deletion or rewrite was performed anywhere; PR #4 was not merged or modified.
- **No live production operation was performed.** No deploy workflow was dispatched, no
  SSH connection made, no DNS change, no production environment variable touched, no
  Telegram message sent, no payment created, no customer entitlement changed, no payment
  provider enabled. The only processes started were a throwaway backend container on
  `localhost:8099` (stopped) and test containers.
- **No credentials or customer data were transferred** (§7).
- **The consolidated tree is the authoritative branch's tree, byte for byte**, plus the
  documentation described in §3.
