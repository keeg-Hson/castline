# Castline architecture

[Implementation review](docs/architecture.md) · [Roadmap](docs/ROADMAP.md) · [Data handling](docs/threat-model.md)

## Offline report comparison

The [Python reassessment command](cmd/reassess/README.md) reads existing local XCCDF files and writes JSON to standard output. It runs independently of both Go modules and has no network or database integration.

## Two independent Go modules

| Module | Purpose | Evidence |
| --- | --- | --- |
| Repository root | Original application prototype | Source review only. End-to-end device enrollment and ARTEX integration are absent. |
| [docs/inventory](docs/inventory/README.md) | Loopback inventory for fictional records | [Verified v0.7.0-rc.1 build](docs/BUILD.md) on Fedora Linux amd64 |

The modules have separate entry points, storage and test commands. The root test command skips the nested module. The inventory has no connection to the root prototype, ARTEX or industrial equipment.

## Inventory data flow

1. A local browser opens a temporary account link or signs in to saved mode. The Go dashboard binds to loopback. Cedar and Birch have separate SQLite files.
2. A user enters or imports fictional records. General, Software and Hardware are base types. Optional operational technology (OT) fields apply independently to any type.
3. The dashboard validates proposed data and holds the review in memory. Approval commits the change and its history together. An edit checks the record revision. A failed batch leaves no partial registrations.
4. Revocation retains the ID and history. The record becomes read-only and is excluded from new active inventory downloads. It remains in the account database and backups.
5. The single-item preview runs in the browser. CSV and JSON downloads include all active records for that account, independent of filters or selections in the preview.

## Lifetimes

Temporary storage is removed on normal shutdown. Saved mode keeps the two databases and a local sign-in verifier file. Restarting invalidates browser sessions and pending decisions. Previously downloaded files have their own lifetime.

See the [runbook](docs/runbook.md) for recovery and the [inventory roadmap](docs/inventory/ROADMAP.md) for version history.
