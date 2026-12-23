# End-to-end test scope

## Standalone inventory

From `docs/inventory` run `bash release.sh check` to verify modules, run vet and run race-enabled Go tests, including a loopback HTTP lifecycle test. The repository root test command skips this nested module.

The full `bash release.sh` also starts the compiled dashboard in Chromium. It checks account separation, revocation, history, temporary cleanup and saved-mode restart with existing keys, invalid key rejection and sign-out. It also checks the session countdown and HTTP health endpoint, restarts on the same port and drops an approval response. The recovery request must read the list without repeating the approval. A successful Go check alone does not verify the browser or archive.

See the [test prerequisites](../../docs/inventory/README.md) and [recorded results](../../docs/BUILD.md).

## Main application

End-to-end enrollment is not implemented. Use unit tests and local health endpoint smoke tests.
