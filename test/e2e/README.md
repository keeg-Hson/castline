# End-to-end test scope

## Standalone inventory

Run the [build checks](../../docs/BUILD.md#reproduce-the-standalone-checks) in `docs/inventory`. The repository root test command skips this nested Go module.

| Command | Coverage |
| --- | --- |
| `bash release.sh check` | Module verification, vet, Go tests with race detection including HTTP lifecycle checks, and Python SQLite recovery tests |
| `bash release.sh` | All fast checks plus the compiled dashboard in Chromium, packaging and verification of the archive checksum |

The browser suite uses disposable fixtures. It checks account isolation, registration and revocation, recovery from a lost approval response, saved sign-in, logout, restart, restore, software and hardware fields, optional OT data, editing, filters and the local report preview. It also checks exports, reserved IDs, cancellation and batch import on a restored copy.

See [recorded results](../../docs/BUILD.md#full-inventory-verification-history) and the [manual file exercise](../../docs/inventory/README.md#test-an-import-with-fictional-items).

## Root application

The inventory suite does not exercise the root application. There is no end-to-end test of device enrollment, connected checkpoints, remote revocation or ARTEX transfer. See the [implementation review](../../docs/architecture.md).

## Proposed security review

The [authorization, evidence and remediation cases](../../docs/SECURITY-REVIEW.md#acceptance-checklist) are a separate requirements exercise. None are counted in the inventory test totals. Record actual observations and evidence for each case before reporting a pass. The [worked example](../../docs/SECURITY-REVIEW.md#worked-example) illustrates expected decisions only.
