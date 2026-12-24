# Castline Inventory roadmap

The standalone inventory tracks equipment records locally. The last fully packaged and verified baseline is v0.2.0-rc.4 (`1fb6bfb`) on Fedora Linux amd64.

## v0.2.0 · Local storage and reliability

- **Implemented and tested in Go** — Opt-in saved mode retains separate records, revocations and history for Cedar and Birch. Temporary mode remains the default. The rc.1 build passed all 34 Go tests on Fedora.
- **Implemented in rc.2** — Saved accounts use persistent Castline keys with sign-in, sign-out and replacement of old sessions. Temporary mode still prints two links.
- **Implemented in rc.3** — Optional fixed loopback port, HTTP health check, session countdown and automatic inventory reads after a lost connection.
- **Implemented in rc.4** — Offline backup and restore to new private directories. Five SQLite recovery tests passed. The browser check now reopens a restored copy and checks both histories with the original keys.
- **Verified on 2026-12-23** — The full Fedora run passed all 40 Go tests, five offline recovery tests, Chromium checks and the archive checksum. This is the baseline for testing optional offline OT metadata with fictional records.
- **Acceptance check** — Give Cedar and Birch different labels under the same ID. Revoke Cedar's record. Restart with the same directory. Check that each account retains its own label, state and history, and that previous sessions fail while saved account keys continue working.

## v0.3.0 · Operational technology inventory

Integrate operational technology (OT) into the existing inventory. Start with owner-entered metadata and reviewed offline asset lists. Keep the same registration, account separation, revocation and history rules. No live equipment connections are required.

| Field | Examples or intended use |
| --- | --- |
| Asset class | PLC, HMI, RTU, SCADA server, engineering workstation |
| Manufacturer, model and firmware | As recorded by the equipment owner |
| Facility and zone | Owner-defined site and area labels |
| Criticality | Low, medium, high, critical or unknown |
| Protocol labels | Modbus, DNP3, OPC UA and other declared protocols |
| Maintenance | Last service, next review and change notes |
| Provenance | Manual entry or import reference, review date |

Use optional metadata linked to an existing record. Preserve older records without assigning an OT class automatically. Distinguish unknown values from confirmed absence. Keep credentials and access links out of inventory fields and exports.

**Acceptance check** — Upgrade a copy of a fictional inventory, add a sample OT record, and verify that existing labels, history and account boundaries survive. Reject invalid classifications. Require approval before committing an import. A cancelled import must leave no changes.

## v0.4.0 · Inventory views

Add filters by class, facility, zone and criticality. Add an optional Purdue model view from owner-declared classifications. Keep unclassified records visible.

## v0.5.0 · Reporting and imports

Add account-scoped exports, reviewed bulk imports, duplicate reporting and maintenance summaries. Test round trips with fictional fixtures and verify that one account cannot read another account's reports.
