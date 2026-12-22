# Mini Codeforces progress

## Phase 1 — Core backend foundations

**Current step as of 2026-12-15. Step 4 — Users and authentication.**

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

Issue an expiring JWT after a successful password check. [TODO.md](TODO.md) tracks Step 4.

### Phase 1, Step 3 — PostgreSQL integration

- Started the local PostgreSQL 16 instance and ran `SELECT 1;` successfully in `psql`, as confirmed on 2026-12-15. (completed)
- Used `pgxpool` to connect to the local `mini_codeforces` database as `mini_cf_app`. The user confirmed that `cmd/dbcheck` successfully pinged PostgreSQL and returned `1` from `SELECT 1`. (completed)
- Wrote and reviewed the first migration pair for the `problems` table with `id`, `title`, and `difficulty`. (completed)
- Applied migration `000001` to the local `mini_codeforces` database. The terminal reported `1/u create_problems`. (completed)
- Verified the migrated `problems` table in `psql` and inserted and read back the sample problem, as confirmed by the user. (completed)
- Used `QueryRow` with a `$1` parameter and `Scan` in `cmd/dbcheck`. The user confirmed that Go read the sample title and difficulty from PostgreSQL. (completed)
- Created one PostgreSQL pool at API startup. The user confirmed that the startup `Ping` succeeded and the API ran. `go test ./...` passed. (completed)
- Connected the problem detail handler to PostgreSQL. The user confirmed that a known ID returns the stored problem and an unknown ID returns `404`. The automated tests still pass. (completed)
- Closed Step 3 after verifying the migration, connection pool, and database-backed detail endpoint. (completed)

### Phase 1, Step 4 — Users and authentication

- Created the `users` migration with unique usernames and emails and a required `password_hash` column. The user confirmed that the migration and table inspection worked on 2026-12-16. (completed)
- Added JSON decoding to `POST /api/v1/auth/register`. The user confirmed that a valid JSON body reaches the temporary `204 No Content` response in Postman.
- Implemented registration with field validation, bcrypt hashing, and a PostgreSQL insert that returns the new user ID. The user confirmed the Postman and PostgreSQL checks, including preservation of spaces in usernames. `go test ./...` passed. (completed)
- Implemented login with the API's shared PostgreSQL pool and bcrypt password verification. Temporary handler tests with a fake lookup verified success and error responses. Commit `fab62a4` includes these changes and trailing JSON rejection for login and registration. The user confirmed in Postman that both new users could register and log in against PostgreSQL, a wrong password and an unknown username returned 401, and trailing JSON returned 400. Credential verification is complete.
- Switched `GET /api/v1/problems` to PostgreSQL and kept the optional `limit` parameter. The user confirmed the list, valid limit, and invalid limit in Postman. `go test ./...` passed. (completed)
