# castline

<p align="center">
  <img width="260" alt="Castline" src="https://github.com/user-attachments/assets/2e7aae41-df31-4d95-b889-4535737f925b" />
</p>

<p align="center">
  <a href="https://github.com/keeg-Hson/castline/blob/main/go.mod"><img alt="Go version" src="https://img.shields.io/github/go-mod/go-version/keeg-Hson/castline?color=99704c" /></a>
  <a href="https://github.com/keeg-Hson/castline/issues"><img alt="Open issues" src="https://img.shields.io/github/issues/keeg-Hson/castline?color=99704c" /></a>
  <a href="https://github.com/keeg-Hson/castline/commits/main/"><img alt="Last commit" src="https://img.shields.io/github/last-commit/keeg-Hson/castline?color=99704c" /></a>
</p>

Single-use enrollment links that turn a recipient's machine into a named,
revocable checkpoint, and feed the result into ARTEX.

## Standalone inventory

[Run the dashboard](docs/inventory/README.md) · [Verification history](docs/BUILD.md) · [OT roadmap](docs/inventory/ROADMAP.md) · [Architecture](ARCHITECTURE.md)

The local inventory demo uses fictional records and supports temporary or saved SQLite storage. Its Go module lives in `docs/inventory`. The build commands and implementation status below apply to the main application at the repository root.

## Build

    go mod tidy
    make sensor        # linux/amd64, static
    make client
    make mirror

## Layout

    cmd/anchor-api      our side: mint, enroll, relay, log sink
    cmd/anchorctl       operator CLI
    cmd/graph-mirror    pulls ARTEX state out over the checkpoint
    cmd/anchor-client   ships to the other side
    cmd/anchor-sensor   ships to the other side
    internal/           private packages
    web/lure/           pretext pages, embedded

## Status

Implemented: `netinfo`, `artex` (MCP + REST), `scope`, `recon`,
`anchor-sensor`, `graph-mirror`.
Stubbed: `anchor-api` handlers, `enroll`, `tunnel`, `relay`, `store`,
`anchor-client`, dashboard.

## Rule

`anchor-sensor` must not depend on `internal/store` or `database/sql`.
CI fails if it does.

## Runbook

[Local runbook](docs/runbook.md).
