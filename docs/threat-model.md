# Threat model

## Main application

The root prototype has no verified device authorization or monitoring service. Its isolated demonstrations provide no evidence of durable device consent, remote access revocation or protection for a deployed service. Keep testing local with fictional data. See the [scope decisions](ROADMAP.md#decisions-still-open).

## Standalone inventory

The local demo assumes one trusted computer owner and fictional data. Temporary mode prints both account links. Anyone with a valid link on that computer can use its account until expiry. Do not share terminal output, links or browser session storage.

Saved mode prints two random account keys on initial setup or explicit reset. The dashboard stores their hashes in `login.v1` and uses a different tab session token after sign-in. A new sign-in replaces that account's previous session. Sign-out ends server access when the request succeeds. If sign-out cannot reach the server, the tab clears its state but server access may continue until expiry or shutdown. Keep account keys out of shared terminals, logs and screenshots.

The dashboard separates account records and rejects stale approvals. This separation does not protect against someone with filesystem access. Saved SQLite files are unencrypted. Keep the directory and backup copies private. Revocation retains the record and its history. It does not erase the label or control a physical device.

Restarting invalidates temporary links, all sessions and pending previews. Saved account keys survive restarts. Stopping all running instances before a reset prevents an older instance from continuing to accept the previous keys. Temporary mode removes its databases on normal shutdown. Saved mode retains them. See the [inventory guide](inventory/README.md) for recovery steps.

## Data leaving the inventory

The single-record preview uses the last loaded local record. Its selections apply only to that preview. CSV and JSON downloads include all active registrations in the account with their full metadata, independent of filters. Tags, locations and notes may appear in these files. Closing a tab or revoking a record cannot recall downloaded copies.

Review imported files as untrusted data. A file can contain incorrect or misleading descriptions even when its format is valid. Confirm the destination account and each proposed record. Import approval changes inventory data only.

Backups contain both account databases, history and sign-in verifiers. A checksum can detect accidental damage but cannot prove who supplied a backup. Restoring an old copy can restore old sign-in verifiers. Keep trusted copies private and verify them in a new directory.

## Limits of the evidence

A typed software version or OT classification is a user assertion. It provides no independent evidence of device identity, security status, owner permission or current network conditions.
