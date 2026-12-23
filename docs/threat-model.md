# Threat model

## Main application

Untrusted requests, replay, unauthorized enrollment and sensitive data leakage are primary risks. Demo controls: loopback binding, HTTP timeouts, explicit local consent, token expiry and in-memory replay protection. Missing production controls include authenticated operator sessions, durable replay state, key binding, TLS, rate limiting and audit retention. Do not expose the demo externally.

## Standalone inventory

The local demo assumes one trusted computer owner and fictional data. Temporary mode prints both account links. Anyone with a valid link on that computer can use its account until expiry. Do not share terminal output, links or browser session storage.

Saved mode prints two random account keys on initial setup or explicit reset. The dashboard stores their hashes in `login.v1` and uses a different tab session token after sign-in. A new sign-in replaces that account's previous session. Sign-out ends server access when the request succeeds. If sign-out cannot reach the server, the tab clears its state but server access may continue until expiry or shutdown. Keep account keys out of shared terminals, logs and screenshots.

The dashboard separates account records and rejects stale approvals. This separation does not protect against someone with filesystem access. Saved SQLite files are unencrypted. Keep the directory and backup copies private. Revocation retains the record and its history. It does not erase the label or control a physical device.

Restarting invalidates temporary links, all sessions and pending previews. Saved account keys survive restarts. Stopping all running instances before a reset prevents an older instance from continuing to accept the previous keys. Temporary mode removes its databases on normal shutdown. Saved mode retains them. See the [inventory guide](inventory/README.md) for recovery steps.
