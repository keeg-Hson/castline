# Anchor — consent-first development scaffold

Standard-library Go prototype. Run `make` to test and build. `go run ./cmd/anchor-api` serves a loopback-only demo on port 8080. `go run ./cmd/anchor-sensor -consent` prints a minimal local inventory; nothing is transmitted. `anchorctl` generates demonstration tokens locally, not registered with the API. Client, mirror, tunnel and relay are deliberately disconnected interfaces or local demonstrations. No remote installation, credential collection, network discovery, or remote access. Do not deploy as a production service. See docs/runbook.md.
