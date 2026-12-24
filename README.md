<p align="center">
  <img width="260" alt="Castline" src="https://github.com/user-attachments/assets/2e7aae41-df31-4d95-b889-4535737f925b" />
</p>

<h1 align="center">Castline</h1>

<p align="center">
  <a href="https://github.com/keeg-Hson/castline/blob/main/docs/inventory/go.mod"><img alt="Go 1.22 or newer" src="https://img.shields.io/badge/Go-1.22%2B-99704c" /></a>
  <a href="https://github.com/keeg-Hson/castline/issues"><img alt="Open issues" src="https://img.shields.io/github/issues/keeg-Hson/castline?color=99704c" /></a>
  <a href="https://github.com/keeg-Hson/castline/commits/main/"><img alt="Last commit" src="https://img.shields.io/github/last-commit/keeg-Hson/castline?color=99704c" /></a>
</p>

Castline is a prototype for security teams reviewing devices with their owners’ permission. The goal is to let an owner accept a one-time invitation to register a named device, share an approved security report with ARTEX and withdraw access later.

Try [Castline Inventory](docs/inventory/README.md), a standalone local dashboard for fictional software, hardware and general assets. It supports optional operational technology (OT) details entered by hand.

[Quick start](#quick-start) · [Project status](#project-status) · [Roadmap](docs/ROADMAP.md) · [Runbook](docs/runbook.md)

## Quick start

On Fedora, install Go 1.22 or newer, GCC and Git. From the repository root, start a temporary dashboard on an available local port.

```bash
cd docs/inventory
export CGO_ENABLED=1 GOWORK=off
go run ./cmd/dashboard -port 0
```

Open the full **Cedar** link printed in the terminal on this computer. Keep both account links private. They expire after 15 minutes.

1. Choose a sample item, review its details and approve it.
2. Open **Registered**, select the item and revoke its registration.
3. Check **Account history** for both events. Open **Birch** in a second tab to confirm the change stayed in Cedar.

Press **Ctrl+C** to stop the demo and remove temporary records. To keep records between sessions, use [saved mode](docs/inventory/README.md#keep-records-across-restarts).

## Project status

| Component | Current state |
| --- | --- |
| Local inventory | Reviewed registrations and edits, revocation, account history, maintenance summaries, CSV and JSON exports, reviewed imports and offline recovery |
| Optional OT details | Descriptive fields for fictional equipment. The dashboard never connects to industrial systems. |
| Device enrollment and ARTEX | The [root prototype](docs/architecture.md) has no working end-to-end enrollment or ARTEX reporting flow. |
| Authorized review | The [12 acceptance cases](docs/SECURITY-REVIEW.md) cover permission, evidence and follow-up. They remain unverified in software. |

**Revoking a record changes the inventory only.** The demo links open local accounts. They grant no device access. The dashboard does not monitor endpoints, scan networks or send data to ARTEX.

## Verification

The **v0.7.0-rc.1** inventory candidate passed its [Fedora build checks](docs/BUILD.md) at [`f12e0a7`](https://github.com/keeg-Hson/castline/commit/f12e0a7). Those checks covered 56 Go tests with race detection, five recovery tests, Chromium workflows and the archive checksum. The [inventory feature set](docs/inventory/ROADMAP.md) is frozen at this local build.

See the [architecture overview](ARCHITECTURE.md) for how the inventory and root prototype differ.
