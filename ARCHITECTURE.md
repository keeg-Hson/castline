# Castline architecture index

The repository contains two Go modules with separate build and test commands.

| Module | Scope | Documentation |
| --- | --- | --- |
| Repository root | Main application | [Application architecture](docs/architecture.md) |
| `docs/inventory` | Standalone local inventory for fictional records | [User guide](docs/inventory/README.md) · [Build and verification](docs/BUILD.md) |

## Standalone inventory

The browser sends requests to the loopback dashboard. Each demo account has its own session and SQLite database. Previewing a record holds it in memory. Approval writes the reviewed fields and a history event. Revocation retains the record, its ID and the event history.

Temporary mode discards the databases on normal shutdown. Saved mode reopens the same account files and checks their owner labels. Saved mode verifies a generated account key against the local verifier file and issues an in-memory session. Account keys survive restarts. Temporary links, sessions and pending decisions do not. See the [storage and session boundaries](docs/threat-model.md).

The [OT roadmap](docs/inventory/ROADMAP.md) describes planned metadata for offline inventory. It does not describe a deployed integration.
