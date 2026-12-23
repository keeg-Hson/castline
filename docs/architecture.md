# Architecture

## Main application

Five command entrypoints and internal packages preserve the proposed boundaries. The API is loopback-only; sensor prints minimal inventory locally; enrollment guard and event log are independent in-memory demonstrations. ARTEX, storage and tunnel adapters are interfaces or placeholders. The transparent enrollment page replaces pretext pages. No credential, EDR or active probe implementation.

## Standalone inventory

The [architecture index](../ARCHITECTURE.md) describes the separate module in `docs/inventory`, its local SQLite accounts and the lifetime of sessions and records. Its [verification history](BUILD.md) covers the standalone dashboard independently of the main application.
