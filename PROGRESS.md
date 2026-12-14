# Mini Codeforces progress

## Phase 1 — Core backend foundations

**Current step as of 2026-12-14. Step 3 — PostgreSQL integration.**

### Completed and verified

- Read chatgpt.md in full and inspected the project directory. (completed)
- Verified the project-local Git root and the mini-codeforces module with chi declared in go.mod. (completed)
- Verified that Go, Git, curl, and the Postman launcher are available. (completed)

#### Phase 1, Step 1 — Project initialization

- Run git init in online_judge_thing and verify that git rev-parse --show-toplevel reports the project directory. (completed)
- Run go mod init mini-codeforces, or use the GitHub repository path if you already know it. Verify that go.mod records the chosen module path. (completed)
- Add chi with go get github.com/go-chi/chi/v5. (completed)
- Create cmd/api/main.go with package main and func main(). (completed)
- Create a chi router and register GET /health to return 200 OK with the body ok. (completed)
- Start the server on 127.0.0.1:8080 and log any startup error. (completed)
- Format with gofmt -w cmd/api/main.go and start the server with go run ./cmd/api. (completed)
- Review the implementation together before starting the problem endpoints. (completed)
- Define a small Problem struct and seed a few example problems in memory. (completed)
- Implement GET /api/v1/problems to list the seeded problems as JSON. (completed)
- Implement GET /api/v1/problems/{id} to return a matching problem as JSON or 404 Not Found for an unknown ID. (completed)
- Review the implementation and record the in-process HTTP check results in PROGRESS.md. (completed)
- Close Step 1 based on those checks and your confirmation on 2026-12-12. (completed)

#### Phase 1, Step 2 — API fundamentals

- Encode the problem list and detail responses as JSON with Content-Type: application/json. (completed)
- Read {id} with chi.URLParam and return 400 Bad Request for a non-integer ID or 404 Not Found for an unknown integer ID. (completed)
- Read and validate `limit` on `GET /api/v1/problems`. Confirmed that no limit returns all 10 problems, `limit=1` returns one, and `abc`, `0`, and `-1` return `400 Bad Request`. (completed)
- Decode and validate the body of `POST /api/v1/problems/validate`. In-process HTTP checks verified a JSON echo for valid input and `400 Bad Request` for missing titles, blank titles, malformed JSON, trailing text, and a second JSON object. (completed)

- Use a consistent JSON error format for the problem endpoints. Six in-process checks verified the status, JSON content type, and error body. (completed)

- Register request-logging middleware. In-process checks verified one log line per request and the expected responses for health, problem listing, and an unknown route. (completed)
- Test the health response, missing problem, and invalid limit with `net/http/httptest`. All three tests passed with status and body assertions. (completed)
- Review the handler behavior and run `go test ./...` to close Step 2. (completed)

### Concepts introduced

- Go modules and packages, executable entry points under `cmd/`, and the purpose of `internal/`.
- How `net/http` serves requests and chi routes a request to a handler by method and path.

### Files changed and checks

- Created `PROGRESS.md`. The API compiles and `cmd/api/main.go` passes the formatting check.
- Created `TODO.md` to track individual tasks.

### Decisions and open issues

- Use `cmd/api/main.go` for the first executable. Keep the project layout incremental.
- Start with a local `GET /health` liveness endpoint.
- Reviewed the health, list, and detail handlers. In-process HTTP checks verified response bodies, content types, and status codes for health, unknown route, list, known ID, unknown ID, and malformed ID.

### Next steps

Resume with the Bash commands that supply connection settings to `cmd/dbcheck`. Verify the app-role connection before wiring the pool into the API. [TODO.md](TODO.md) lists the Step 3 tasks.

### Phase 1, Step 3 — PostgreSQL integration

- Started the local PostgreSQL 16 instance and ran `SELECT 1;` successfully in `psql`, as confirmed on 2026-12-15. (completed)
- Added `cmd/dbcheck`, a standalone program that creates a `pgxpool` and calls `Ping` with a five-second timeout. The program builds. A successful database connection from Go is still pending verification.
