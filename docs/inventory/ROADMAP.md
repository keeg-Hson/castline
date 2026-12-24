# Castline Inventory roadmap

[Project roadmap](https://github.com/keeg-Hson/castline/blob/main/docs/ROADMAP.md) · [Verification history](https://github.com/keeg-Hson/castline/blob/main/docs/BUILD.md)

The standalone inventory tracks equipment records locally. The last fully packaged and verified baseline is v0.7.0-rc.1 (`f12e0a7`) on Fedora Linux amd64.

## v0.2.0 · Local storage and reliability

- **Implemented and tested in Go** — Opt-in saved mode retains separate records, revocations and history for Cedar and Birch. Temporary mode remains the default. The rc.1 build passed all 34 Go tests on Fedora.
- **Implemented in rc.2** — Saved accounts use persistent Castline keys with sign-in, sign-out and replacement of old sessions. Temporary mode still prints two links.
- **Implemented in rc.3** — Optional fixed loopback port, HTTP health check, session countdown and automatic inventory reads after a lost connection.
- **Implemented in rc.4** — Offline backup and restore to new private directories. Five SQLite recovery tests passed. The browser check now reopens a restored copy and checks both histories with the original keys.
- **Verified on 2026-12-23** — The full Fedora run passed all 40 Go tests, five offline recovery tests, Chromium checks and the archive checksum.
- **Acceptance check** — Give Cedar and Birch different labels under the same ID. Revoke Cedar's record. Restart with the same directory. Check that each account retains its own label, state and history, and that previous sessions fail while saved account keys continue working.

## v0.3.0 · Operational technology inventory

**v0.3.0-rc.1 implemented** — New fictional registrations can include ten manually entered equipment fields. The approval preview, saved record and revoked record show the same details. The account database stores the optional fields in a separate table. Older records remain unclassified.

**Verified on Fedora · 2026-12-23** — The full `bash release.sh` run passed 44 Go tests, five offline recovery tests, Chromium checks and the Linux amd64 archive checksum. The browser verified that Cedar retained its OT fields through revocation, restart and restore while Birch used the same ID without OT fields.

**Later work** — Reviewed offline imports were verified in v0.7.0-rc.1. Protocol labels and provenance remain proposals. All examples use fictional records and require no connection to equipment.

| Field | Examples or intended use |
| --- | --- |
| Asset class | PLC, HMI, RTU, SCADA server, engineering workstation |
| Manufacturer, model and firmware | As recorded by the equipment owner |
| Facility and zone | Owner-defined site and area labels |
| Criticality | Low, medium, high, critical or unknown |
| Protocol labels | Modbus, DNP3, OPC UA and other declared protocols |
| Maintenance | Last service, next review and change notes |
| Provenance | Manual entry or import reference, review date |

A blank field is unspecified. Criticality also supports an explicit unknown value. Keep credentials and access links out of inventory fields and exports.

**Acceptance check** — Upgrade a copy of a fictional inventory, add a sample OT record, and verify that existing labels, history and account boundaries survive. Reject invalid classifications. Imports require approval before saving. A cancelled import must leave no changes.

## v0.4.0 · Inventory views

**v0.4.0-rc.1 implemented** — The standard inventory remains the default. Optional views separate records with and without equipment details. Filters cover class, facility, zone, criticality and review date. The summary highlights active critical records and overdue or upcoming reviews.

Registered items support reviewed label and equipment edits. Approval checks the record revision and saves the change and history together. Revoked records remain read-only. The [manual exercise](README.md#edit-a-record-and-try-the-filters) covers cancellation, approval and reminders.

**Verified on Fedora · 2026-12-23** — The full release check passed 47 Go tests, five Python recovery tests, Chromium lifecycle checks and the Linux amd64 archive checksum. The browser exercised combined filters, edit cancellation, approval and the restored account histories.

**Later work** — An optional Purdue model view from manually declared classifications remains planned.

## v0.5.0 · Software and hardware

**v0.5.0-rc.1 implemented** — Software records support publisher, version, license type and lifecycle. Hardware records support device type, manufacturer, model and asset tag. General remains the default for earlier items. OT details can accompany all three types. The type filter combines with status, search and OT filters.

Use the [manual type exercise](README.md#try-software-and-hardware) to check type changes and cancellation. The Fedora run at `a31b084` passed 51 Go tests, five recovery tests, Chromium and the Linux amd64 archive checksum.

## v0.6.0 · Local report preview

**v0.6.0-rc.1 implemented** — A registered record offers a [field-by-field preview](README.md#preview-a-report-locally). It starts empty, clears on close and is unavailable for revoked records after refresh. It works entirely on the displayed fictional inventory. It provides no device enrollment, telemetry or external transfer.

**Verified on Fedora · 2026-12-24** — The full run passed 51 Go tests, five recovery tests, Chromium and the Linux amd64 archive checksum. Chromium verified field selection, clearing on close, no network requests during preview and removal of the preview option after revocation.

## v0.7.0 · Offline exports and imports

**v0.7.0-rc.1 implemented** — Active registrations can be downloaded as CSV or JSON for the signed-in account. The maintenance summary lists upcoming and overdue reviews. The import preview shows proposed fields and rejects duplicate or reserved IDs. Approval writes the complete batch and its history in one transaction.

**Verified on Fedora · 2026-12-24** — The full run passed 56 Go tests, five recovery tests, Chromium checks and the Linux amd64 archive checksum. Chromium exercised downloads, reserved IDs, cancellation, maintenance reminders and a JSON-to-CSV round trip in a restored copy. The [manual exercise](README.md#test-an-import-with-fictional-items) covers cancellation, duplicates and a cross-account copy using fictional records.
