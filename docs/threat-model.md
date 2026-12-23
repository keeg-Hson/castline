# Threat model

## Main application

Untrusted requests, replay, unauthorized enrollment and sensitive data leakage are primary risks. Demo controls: loopback binding, HTTP timeouts, explicit local consent, token expiry and in-memory replay protection. Missing production controls include authenticated operator sessions, durable replay state, key binding, TLS, rate limiting and audit retention. Do not expose the demo externally.

## Standalone inventory

The local demo assumes one trusted computer owner and fictional data. A running process prints both account links. Anyone with a valid link on that computer can use its account until expiry. Do not share terminal output, links or browser session storage.

The dashboard separates account records and rejects stale approvals. This separation does not protect against someone with filesystem access. Saved SQLite files are unencrypted. Keep the directory and backup copies private. Revocation retains the record and its history. It does not erase the label or control a physical device.

Restarting invalidates both links and pending previews. Temporary mode removes its databases on normal shutdown. Saved mode retains them. See the [inventory guide](inventory/README.md) for recovery steps.
