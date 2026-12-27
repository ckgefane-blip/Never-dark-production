# Source provenance record

Every file in this repository came from an existing NEVERDARK source repository. This
document records where, when and at which commit, so a future developer can trace any
component back to its origin without this conversation.

Consolidation performed: **2026-12-27**. Destination: `ckgefane-blip/Never-dark-production`,
branch `consolidate-project-repos`.

---

## 1. Source repositories

| # | Repository | Visibility at consolidation time | Read by this session |
| --- | --- | --- | --- |
| 1 | `ckgefane-blip/neverdark` | private during the first pass; **public on 2026-12-27** | Yes, in a second pass on 2026-12-27 — full clone of all 6 branches with history (§1.1). The earlier attempt, while it was private, returned 401 to a clone and 404 to the REST API. |
| 2 | `ckgefane-blip/ckgefane-blip-neverdark-base44` | public | Yes — full clone of all 13 branches with history. |
| — | `ckgefane-blip/Never-dark-production` (destination) | public | Yes — connected workspace, branch `consolidate-project-repos`. |

Repository 1 is referenced by the project's own `archive/divergent-branches/payment-fix/added/AI_DEVELOPER_PROTOCOL.md`
as the "canonical repository" and by `HANDOVER.md` as the working tree
(`D:\OTSI-Workspace\NEVERDARK`). It was read in full once it became public; §1.1 records
what it contains and why none of it is missing from this tree.

### 1.1 Repository 1 — read and verified on 2026-12-27

Cloned in full (`git clone https://github.com/ckgefane-blip/neverdark.git`): 12 commits,
225 tracked files, 2 tags (`neverdark-payments-phase-0-baseline`,
`neverdark-vpn-verified-baseline`).

| Branch | Head commit | Subject | Present here as |
| --- | --- | --- | --- |
| `main` | `e28ac22023de0d995418d4301dcca151f94cc8b9` | Add deployment workflow source and placement instructions (workflows permission pending) | `archive/divergent-branches/source/main` (same commit, also as `implement-safety-fixes`) |
| `fix-payment-logic` | `e28ac22…` — same commit as `main` | — | same commit |
| `payment-implementation-001` | `ba0b8f53c011282ee649f97c61eccfbe718f4381` | Work Unit 10: v2 order idempotency, soft revocation, refund review… | `archive/…/source/payment-implementation-001` |
| `muse/menu-tree` | `8f995e9ecb89d79ef4b9ff5b90da2b5d6a20e50c` | app: fix payment currency fallbacks, period tabs, order resume/sync… | `archive/…/source/muse/menu-tree` |
| `muse/nexus-lab-gates` | `a2d2c773359a97e21971246914bbf01d945cd66f` | Add NEXUS_LAB_BUILD.md (lab build record) | `archive/…/source/muse/nexus-lab-gates` |
| `muse/update-available` | `cf9dc5a7173368bdd119e273d33b733c340a7561` | Add Update Available notice and What's new sheet (build 39) | `archive/…/source/muse/update-available` |

Every branch head is the commit already archived from repository 2, which is a fork of
repository 1 that continued past it. `diff -rq` of repository 1's `main` tree against this
repository reported **no file that exists only in repository 1**; the 12 files that differ
are older versions of files this tree has moved past:

| Repository 1 `main` | This tree |
| --- | --- |
| `payPlanDays`/`payPlanUSD` keyed `1m`/`3m`/`12m` | `1m`/`6m`/`12m` — the six-month catalogue |
| landing page HTML generated inside `backend/landing_ui.go` (1,690 lines) | `backend/landing.html` embedded with `go:embed`, synced to `deploy/landing.html` by `deploy/sync-landing.sh`, enforced by `TestLandingPageInSync` |
| no `pricing.go`, `apk_meta.go`, `bp_notify.go`, `landing_test.go` | present |
| no device tiers (`solo`/`plus`/`family`/`max`), no `SetPaidDeviceLimit`, no `ErrPayComingSoon`, no `CreateOrderForPeriod` | present |
| `deploy/github-actions/deploy-backend.yml` default SSH port 22 | default 21098 |
| `deploy/landing.html` 1,431 lines | 2,155 lines |

Repository 1's tree is a strict subset of this one, so importing the later line lost
nothing and overwrote nothing of its work. Its branch material stays reference-only in
`archive/`, on the same terms as repository 2's other branches.

## 2. Authoritative import

| Field | Value |
| --- | --- |
| Source repository | `ckgefane-blip/ckgefane-blip-neverdark-base44` |
| Source branch | `assemble-production-ecosystem` |
| Source commit | `bfa283e6d55849951e39e438219fde802840aa96` — "Harden deploy workflow and add settings nil-map regression test" (2026-12-27) |
| Pull request | #4 "Complete Telegram payment journey and make the suite pass in production posture" — **open, not merged** at consolidation time; head still `bfa283e` |
| Import method | `git fetch` + `git merge --allow-unrelated-histories` |
| Merge commit in this repository | `8e0afedfcfb15b51f779314ac222b849b913f965` |

The merge imported the **entire source tree at the repository root** and the **complete
commit history** of that branch, so `git log` in this repository now shows the real
development history from `e75e3e0 Import NEVERDARK VPN and NEXUS Android lab`
(2026-12-05) forward. The only file added on top of the source tree is this repository's
own `README.md` (rewritten as the project handover) and the `docs/` and `archive/`
directories described below.

Verification: `diff -rq` between a fresh clone at `bfa283e` and this working tree reported
**only** the consolidation-written paths (`README.md`, `env.example`, `docs/`, `archive/`);
every source file is byte-identical. 236 of the source's 238 tracked files are committed
here: the two 45 MB `transport_manager.aar` copies are present in the working tree but
excluded from git by the platform's per-file size limit (see
`docs/CONSOLIDATION_REPORT.md` §5).

### Why this branch is authoritative

`assemble-production-ecosystem` is the most advanced line of the repository:

- It is `source/fix-payment-logic` (the repository's default branch, `306bc96`) plus four
  commits, and 0 commits behind it (`git rev-list --left-right --count` → `0 4`).
- The other twelve branches diverged from a common ancestor on 2026-12-05 (`833d362`) and
  are 5–49 commits away from the default branch; none of them contains the six-month
  catalogue, the embedded landing page, `pricing.go`, `apk_meta.go` or the Telegram
  journey together.
- PR #4 documents the verification of this line (full suite in production posture, the
  journey integration test, the concurrency test, a static production build).

### Components and the commits that produced them

All paths are relative to the repository root.

| Component | Path | Origin |
| --- | --- | --- |
| Go control plane, store, NEXUS endpoints, payment engine | `backend/*.go` | `source/fix-payment-logic` line; base import `e75e3e0`/`7b60271` (2026-12-17) |
| Embedded landing page | `backend/landing.html`, `backend/landing_ui.go` | `ed184f9` "Deploy approved landing page and six-month pricing correction" |
| Pricing catalogue | `backend/pricing.go`, `backend/pricing_test.go` | `ed184f9` |
| Release metadata for app + download block | `backend/apk_meta.go`, `backend/apk_meta_test.go` | `ed184f9` |
| Owner console settings/claims UI | `backend/admin_ui.go`, `backend/pay_ext.go` | `ed184f9` and earlier |
| Telegram journey (link, plans, claim, owner alert, customer confirmation) | `backend/telegram_bot_safe.go`, `backend/bp_notify.go`, `backend/pay_blueprint.go` | `7283e1e` "Complete Telegram payment journey…" |
| Exactly-once owner approval | `backend/pay_blueprint.go`, `backend/bp_approval_concurrency_test.go` | `048748b`, `0a5e016` |
| Settings nil-map regression guard | `backend/pay_settings_regression_test.go` | `bfa283e` |
| Six-month catalogue labels | `backend/landing.html`, `deploy/landing.html`, `backend/pay_orders_test.go` | `306bc96` |
| Manual deploy workflow | `.github/workflows/deploy-backend.yml`, `deploy/github-actions/deploy-backend.yml` | `ed184f9`, `a3ae525`, `048748b`, `bfa283e` |
| Assembly/architecture document | `deploy/PRODUCTION_ASSEMBLY.md` | `7283e1e`, extended by `048748b` and `bfa283e` |
| Flutter client + Kotlin VPN service | `app/` | base import `e75e3e0`, app work through `source/muse/*` and `source/fix-payment-logic` |
| Go tunnel engine and NEXUS packages | `transport-manager/` | base import `e75e3e0`, NEXUS packages per `reports/nexus/*` |
| Cloudflare edge worker | `edge-worker/` | base import and later commits |
| Deploy scripts, VPS/Xray bootstrap, backups, campaign tooling | `deploy/` | base import and later commits |
| NEXUS specifications | `specs/nexus/` | base import `e75e3e0` |
| NEXUS and payment reports | `reports/` | base import and later commits |
| Owner-controlled docs | `HANDOVER.md`, `STATUS.md`, `CLAUDE_BRIEF.md` | base import and later commits |
| Bybit reconciliation helper | `reconcile-bybit.ps1` | `a551079` "Add Bybit reconciliation flow" |

## 3. Preserved non-authoritative branch work

Twelve branches of repository 2 are not ancestors of the authoritative branch. Their
unique files (files that exist only on that branch, and versions of files that differ from
the authoritative tree) are preserved verbatim under
`archive/divergent-branches/<branch>/added|modified/<original path>`.

Machine-readable index: `archive/divergent-branches/MANIFEST.tsv`
(`branch`, `commit`, `commit_subject`, `status`, `path`, `sha256`, `bytes`).

Repository 1's six branches are the same commits as the `source/*` rows below — checked by
commit hash on 2026-12-27 (`main` and `fix-payment-logic` = `e28ac22`, also archived as
`implement-safety-fixes`) — so no work from repository 1 is absent from this archive.

| Branch | Commit | Subject | Unique files kept |
| --- | --- | --- | --- |
| `source/fix-payment-logic` | `306bc9676add2c8a842c737543a15ceb689fa75b` | Fix six-month catalogue labels and payment tests | 5 (older versions of 5 files) |
| `fix/six-month-catalogue-tests` | `677514b75caf04bb92556da817ecc7f80f381a13` | Sync localized landing copy to deploy bundle | 5 |
| `implement-safety-fixes` | `e28ac22023de0d995418d4301dcca151f94cc8b9` | Add deployment workflow source and placement instructions | 12 |
| `integrate-payment-landing` | `0e261ed12c36acbd4953fed7b79d70261575f5c4` | Activate manual production deployment workflow | 8 |
| `payment-fix` | `46880c3e64cb6bf9558d44e63ee39b6bd16f4dfe` | Fix /apk-meta request error on landing page | 76 |
| `payment-fix-audit` | `2f78c8b0abda0ce6570e74cfc53067814107ddb5` | docs: move work to base44/payment-fix … | 15 |
| `pricing-section-update` | `dabf34871d83304a6d9880cb84281c6e6977b122` | Fix Ghost Split toggle functionality and update documentation | 15 |
| `source/main` | `e28ac22023de0d995418d4301dcca151f94cc8b9` | Add deployment workflow source and placement instructions | 12 |
| `source/muse/menu-tree` | `8f995e9ecb89d79ef4b9ff5b90da2b5d6a20e50c` | app: fix payment currency fallbacks, period tabs, order resume/sync… | 27 |
| `source/muse/nexus-lab-gates` | `a2d2c773359a97e21971246914bbf01d945cd66f` | Add NEXUS_LAB_BUILD.md (lab build record) | 77 |
| `source/muse/update-available` | `cf9dc5a7173368bdd119e273d33b733c340a7561` | Add Update Available notice and What's new sheet (build 39) | 63 |
| `source/payment-implementation-001` | `ba0b8f53c011282ee649f97c61eccfbe718f4381` | Work Unit 10: v2 order idempotency, soft revocation, refund review… | 60 |

Four binary `transport_manager.aar` copies from the `source/muse/*` branches were **not**
archived (25 MB each, no source value); they are marked `EXCLUDED-BINARY` in the manifest
and are reproducible from `transport-manager/` at the recorded commit.

Archived material is **not** compiled or tested by this tree. It is reference material —
see `archive/README.md` for what is notable in it.

## 4. What was deliberately not imported

- No file from `ckgefane-blip/neverdark`: after it became public, its tree was compared
  and has no file that this tree lacks (§1.1).
- No `.env`, keystore, `.jks`, `.pem`, `.key`, `backend/data/`, APK/AAB or `releases/`
  content — none exists in the source tree either; the source `.gitignore` excludes them
  and that `.gitignore` is preserved unchanged.
- No generated build output (`build/`, `.dart_tool/`, `node_modules/`, `.wrangler/`).
- No production database or payment records.
