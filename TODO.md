# Mini Codeforces TODO

Open tasks only. See [PROGRESS.md](PROGRESS.md) for completed work.

## Phase 1, Step 3 — PostgreSQL integration

- [ ] Learn how pgx and connection pooling let the Go API talk to PostgreSQL.
- [ ] Create a local `mini_codeforces` database and a `mini_cf_app` login role. Verify the app role can connect over TCP and run `SELECT 1;`.
- [ ] Run `cmd/dbcheck` with the PostgreSQL environment variables and verify that `Ping` succeeds.
- [ ] Learn how migrations track schema changes and write the initial migration.
- [ ] Connect the Go API to PostgreSQL and verify basic database operations.
