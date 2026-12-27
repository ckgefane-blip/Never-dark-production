# Archive — non-authoritative branch material

Everything under this directory is **reference only**. It is not built, not tested and
not wired into the application. The authoritative code is at the repository root.

It exists because the NEVERDARK source repository carried twelve branches that are not
ancestors of the authoritative branch (`assemble-production-ecosystem`), and some of them
contain working components the authoritative tree does not have. Deleting them would lose
real engineering work; merging them into the tree would mix untested, partially
conflicting implementations into a verified suite. So they are kept here, verbatim, with
their origin recorded.

## Layout

```
archive/divergent-branches/
  MANIFEST.tsv                 branch, commit, commit_subject, status, path, sha256, bytes
  <branch>/
    added/<original path>      files that exist only on that branch
    modified/<original path>   that branch's version of a file that also exists at the root
```

`status` in the manifest is the `git diff --name-status` code against the authoritative
tree (`A` = added, `M` = modified). Files marked `EXCLUDED-BINARY` are 25 MB prebuilt
`transport_manager.aar` copies that were deliberately left out; rebuild them from
`transport-manager/`.

Paths inside `<branch>/` are the original repository paths, so
`archive/divergent-branches/payment-fix/added/backend/node_sync.go` was
`backend/node_sync.go` on branch `payment-fix` at commit `46880c3`.

## What is worth knowing about, and why it is not in the tree

| Item | Where | State |
| --- | --- | --- |
| `node_sync.go` + `cmd/neverdark-node-sync` — a signed Xray node-configuration sync service (`NODE_SYNC_SECRET`, `/etc/neverdark/node-sync.env`, `systemctl reload xray`) | `payment-fix/added/backend/`, `source/payment-implementation-001/added/backend/` | Complete component with tests, but only on the `payment-fix` line, which rewrote the payment engine in parallel with the authoritative line. Not compiled here. |
| `telegram_link_card.dart` — the in-app "Link Telegram" card for the Account screen (`GET /v1/link/status`, `POST /v1/link/code`) | `payment-fix/added/app/lib/features/pay/` | Finished widget plus a widget test. The authoritative tree has the backend routes and the bot `/link` command but no in-app trigger. Wiring it in needs a Flutter build that this environment cannot run. |
| `price_table.go`, `pay_fulfilment_integrity_test.go`, `pay_end_to_end_test.go`, `refund_review_flow_test.go`, `order_lookup_auth_test.go`, `safety_fixes_test.go` | `payment-fix/added/backend/` | Tests and a price table from the parallel payment engine (`feat(pay): one payment engine …`). They assert the `payment-fix` API shape, so they do not compile against the authoritative tree as-is. |
| `staging_e2e_test.go`, `telegram_link_test.go`, `telegram_payment_integration_test.go`, `work_unit_*.go` | `source/payment-implementation-001/added/backend/` | Work Unit 6/7/10 tests, including a staging end-to-end test. Reference for coverage the authoritative suite does not have. |
| `deploy/nexus-lab-gateway/` (deploy.sh, gen-test-certs.sh, verify.sh, systemd unit, lab config) | `source/muse/nexus-lab-gates/added/deploy/` | **LAB ONLY — NOT FOR PRODUCTION.** A self-contained bundle to put the frozen NEXUS lab gateway on a public test host. Never deploy it as part of the product. |
| `NEXUS_LAB_BUILD.md`, `reports/PAYMENTS_AUDIT_AND_MIGRATION.md`, `reports/STAGE1_PDF_AUDIT.md` | `source/muse/nexus-lab-gates/added/`, `source/muse/menu-tree/added/`, `payment-fix-audit/added/` | Audit and lab records. `STAGE1_PDF_AUDIT.md` audits `source/payment-implementation-001@ba0b8f5` line by line — useful when reviewing the payment engine. |
| `AI_DEVELOPER_PROTOCOL.md` | `payment-fix/added/`, `source/payment-implementation-001/added/` | The owner's working protocol for AI developers. It names `ckgefane-blip/neverdark` as the canonical repository. |
| App screens: `howto_screen.dart`, `pay_flow_sheet.dart`, `payment_webview.dart`, `dependencies.dart`, `mock/repositories.dart`, `neverdark_logo.png` | `source/muse/update-available/added/`, `source/muse/nexus-lab-gates/added/` | App features from the `source/muse/*` lines. The authoritative `app/` replaced some of them (`app/lib/ui/app.dart`, `features/pay/checkout_plan_screen.dart`). |

## Using archived material

1. Read the manifest row to get the exact source commit.
2. Diff the archived file against the authoritative one before copying anything in:
   `diff -u <root path> archive/divergent-branches/<branch>/added/<path>`.
3. Port it deliberately, with a test, on a branch — never by bulk copy. The two payment
   engines are incompatible by design (`payment-fix` retired Telegram buying; the
   authoritative line implements it behind `PAYMENTS_V2_ENABLED`).
