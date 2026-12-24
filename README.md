# Castline

<p align="center">
  <img width="260" alt="Castline" src="https://github.com/user-attachments/assets/2e7aae41-df31-4d95-b889-4535737f925b" />
</p>

<p align="center">
  <a href="https://github.com/keeg-Hson/castline/blob/main/docs/inventory/go.mod"><img alt="Go version" src="https://img.shields.io/github/go-mod/go-version/keeg-Hson/castline?color=99704c" /></a>
  <a href="https://github.com/keeg-Hson/castline/issues"><img alt="Open issues" src="https://img.shields.io/github/issues/keeg-Hson/castline?color=99704c" /></a>
  <a href="https://github.com/keeg-Hson/castline/commits/main/"><img alt="Last commit" src="https://img.shields.io/github/last-commit/keeg-Hson/castline?color=99704c" /></a>
</p>

**Castline Inventory v0.7.0-rc.1** is a local inventory demo for fictional software, hardware and general records. Optional OT fields describe industrial equipment. The [Fedora verification run](docs/BUILD.md) passed at `f12e0a7`.

[Inventory guide](docs/inventory/README.md) · [Project roadmap](docs/ROADMAP.md) · [Architecture](ARCHITECTURE.md) · [Runbook](docs/runbook.md)

## What works today

The standalone dashboard supports two local accounts, reviewed registration and edits, record revocation, history, maintenance summaries, CSV and JSON downloads, reviewed imports and offline recovery.

The original project brief described single-use links, named revocable device checkpoints and ARTEX integration. The root module remains a prototype. Its enrollment client, connected dashboard and ARTEX integration are incomplete. See the [implementation review](docs/architecture.md) for the evidence.

**Scope matters.** Inventory links open local demo accounts. Approving or revoking an inventory record changes stored data only. The dashboard does not enroll devices, monitor endpoints, survey networks or send data to ARTEX.

## Try the inventory

From the repository root on Fedora with Go 1.22 or newer and GCC installed, run the following commands.

```bash
cd docs/inventory
export CGO_ENABLED=1 GOWORK=off
go run ./cmd/dashboard -port 0
```

Open one of the private links printed by this process. Keep the links private. Use fictional records. Ctrl+C stops the temporary demo and removes its records. For persistent storage, see [saved mode](docs/inventory/README.md#keep-records-across-restarts).

## Project direction

The [security review checklist](docs/SECURITY-REVIEW.md) defines the next scope exercise using fictional evidence. Its twelve criteria remain unverified in software.

The [proposed security management roadmap](docs/ROADMAP.md) starts with authorization and offline evidence review for managed assets. The [inventory roadmap](docs/inventory/ROADMAP.md) tracks the separate, tested deliverable. The verified candidate is a local build, with no claim of a published release or production readiness.
