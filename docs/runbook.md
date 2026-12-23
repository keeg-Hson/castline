# Local runbook
1. Run `make`.
2. Start `bin/anchor-api` and visit http://127.0.0.1:8080/dashboard/.
3. Run `bin/anchor-sensor -consent` to print local inventory.
4. Run `bin/anchorctl mint` to demonstrate token generation; the token is not registered anywhere.
5. Stop the API with Ctrl-C. There are no enrolled devices to revoke.
