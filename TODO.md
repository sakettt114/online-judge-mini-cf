# Mini Codeforces TODO

Open tasks only. See [PROGRESS.md](PROGRESS.md) for completed work.

## Phase 1, Step 2 — API fundamentals

- [ ] Practice decoding a JSON request body and return `400 Bad Request` for malformed JSON or invalid fields.
- [ ] Use a consistent JSON error format for the problem endpoints.
- [ ] Add simple request-logging middleware and verify that it runs for requests to the API.
- [ ] Add initial handler tests with `net/http/httptest` for successful responses, invalid input, and missing problems.
- [ ] Run `go test ./...`, review the handlers together, and record the Step 2 results in `PROGRESS.md`.
