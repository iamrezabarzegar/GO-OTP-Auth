# OTP Authentication API in Go

A Go backend that signs users in with their phone number: a client requests a six-digit one-time code, sends it back, and receives a JSON Web Token (JWT) for the protected user routes. Redis holds hashed codes and rate-limit counters, PostgreSQL holds the users, and Swagger UI documents the API.

![Swagger UI served by the service at /docs/, listing the two public authentication routes and the three token-protected user routes](docs/images/swagger-ui-routes.png)

*The Swagger UI that the service serves at `/docs/`, captured from a local run on 9 December 2026.*

I built this as a personal project. Codes are written to the server log instead of being sent by SMS, so the service is meant for local use and study, not for production. The [project report](docs/OTP%20Authentication%20API%20in%20Go%20-%20Project%20Report.pdf) covers the design, the tests and a security analysis.

## What it does

| Method and path | Token | Purpose |
|:--|:--|:--|
| `POST /api/v1/auth/request-otp` | no | issue a code for a phone number (three per number every ten minutes) |
| `POST /api/v1/auth/verify-otp` | no | check the code and return a token and the user; the first success creates the user |
| `GET /api/v1/users/me` | yes | the caller's own record |
| `GET /api/v1/users` | yes | users, paged with `limit` and `offset`, searchable with `q` |
| `GET /api/v1/users/{id}` | yes | one user by UUID |

The OpenAPI 3.0 description is in `docs/openapi.yaml`; the service serves it at `/openapi.yaml` and Swagger UI at `/docs/`.

## How it works

![Sequence of the two authentication calls between the client, the API, Redis and PostgreSQL](docs/images/sign-in-sequence.png)

*The two authentication calls. The plain code exists only in the API process and its log; Redis stores only the HMAC digest $`h`$.*

- **Code generation.** `GenerateOTP` reads four bytes from `crypto/rand` and reduces the 32-bit number modulo $10^6$, zero-padded to six digits.
- **Storage.** The service stores $h = \mathrm{HMAC\text{-}SHA256}(k, \text{code})$ under `otp:<phone>` with a 120 s expiry, so a copy of the Redis data does not reveal live codes as long as `JWT_SECRET` stays secret; with the key, all one million codes can be tried offline in under a second. The key $k$ is `JWT_SECRET`, which also signs the tokens.
- **Rate limit.** Each request increments `rate_limit:<phone>`; the first increment sets a 600 s expiry, and a count above 3 returns HTTP 429.
- **Verification.** The service hashes the submitted code, compares it with the stored digest, deletes the key on a match (single use), finds or creates the user in PostgreSQL and signs an HS256 JWT with `sub` (user UUID), `phone`, `iat` and `exp` = `iat` + 24 h.
- **Protected routes.** A chi middleware requires `Authorization: Bearer <token>`, accepts only HMAC-signed tokens and puts the user ID in the request context.

![Components: chi router, authentication handler and service, JWT middleware, user handler and repository, Redis and PostgreSQL](docs/images/service-components.png)

*Handlers decode JSON and map errors to status codes, `auth.Service` owns the rules, and `user.Repository` is the only code that writes SQL.*

## Results

I built the service with Go 1.27.5 and ran it on Linux against PostgreSQL 16.16 and Redis 7.0.15 on 11 December 2026, with the migration applied by golang-migrate 4.18.3. The report records an earlier end-to-end run against Redis 7.4.1 and PostgreSQL 15.10 with the same outcomes. Later that day I updated pgx, chi and golang.org/x/text to releases without known vulnerabilities and repeated every check below against PostgreSQL 16.16-0ubuntu0.24.04.1) and Redis 7.0.15, with the same results.

| Check | Result |
|:--|:--|
| `go build ./...`, `go vet ./...` | no problems |
| `go test ./...` | 2 of 2 unit tests pass (`TestHashOTP`, `TestGenerateOTP`) |
| Migration up, down, up | applies, rolls back and reapplies cleanly |
| Request a code | 200; Redis holds a 64-character digest under `otp:<phone>`, TTL 120 s; counter TTL 600 s |
| Four requests for one number | 200, 200, 200, 429; the counter then reads 4 |
| Wrong code, then the right code, then the right code again | 401, 200 (token and user; key deleted), 401 |
| Token | HS256; `exp` minus `iat` = 86,400 s |
| `/users/me` with and without the token | 200 and 401 |

Verification attempts are not rate-limited. In the report I measured about 620 wrong guesses per second from one local client. If an attacker tries $R$ codes per second during a code's lifetime $T = 120$ s, and requests a fresh code whenever one expires ($n = 18$ codes per hour under the rate limit), the chance of success is

$$p = \frac{RT}{10^6}, \qquad P = 1 - (1 - p)^n$$

which gives $p = 0.074$ per code and $P = 0.75$ after one hour at the measured rate.

![Probability of guessing a code against attack duration for 620, 100 and 10 attempts per second](docs/images/code-guessing-probability.png)

*Probability that an online attacker guesses a code for one phone number, with 3 codes per 600 s, 120 s per code and no limit on verification attempts (from the report).*

## Running it

Go 1.26 or later (the Dockerfile builds with Go 1.27), PostgreSQL (I used 15 and 16) and Redis 7.

**With Docker Compose**, from the repository root:

```sh
cp .env.example .env
docker compose up --build
```

In a second terminal, create the `users` table with [golang-migrate](https://github.com/golang-migrate/migrate):

```sh
go install -tags postgres github.com/golang-migrate/migrate/v4/cmd/migrate@latest
migrate -path migrations -database "postgres://postgres:mysecretpassword@127.0.0.1:5432/auth_db?sslmode=disable" up
```

The API is then on `http://localhost:8080` and the documentation on `http://localhost:8080/docs/`.

**Without Docker**, start PostgreSQL and Redis yourself, then create the database, apply the migration and run the service with its four variables. These are the steps I ran on 11 December 2026, except that I used non-default ports and a fixed local test secret:

```sh
psql -h 127.0.0.1 -U postgres -c "CREATE DATABASE auth_db;"
migrate -path migrations -database "postgres://postgres@127.0.0.1:5432/auth_db?sslmode=disable" up
export APP_PORT=8080 JWT_SECRET="$(openssl rand -hex 32)" REDIS_ADDR=127.0.0.1:6379
export POSTGRES_DSN="postgres://postgres@127.0.0.1:5432/auth_db?sslmode=disable"
go build -o server ./cmd/app && ./server
```

Run the service from the repository root so that it finds `docs/` for Swagger UI.

**Configuration.** `.env.example` and `docker-compose.yml` hold local development defaults only: the PostgreSQL password `mysecretpassword` and a placeholder `JWT_SECRET`. They are not real credentials. Set a long random `JWT_SECRET` before running the service anywhere but your own machine; the service does not check that it is set.

## Signing in

A session from my local run on 11 December 2026, with the service started with `TZ=Asia/Tehran`, `API` set to its base URL (`http://localhost:8080/api/v1` by default) and a phone number that cannot be assigned. The UUID and the token are shortened here.

```console
$ curl -X POST $API/auth/request-otp -H "Content-Type: application/json" -d '{"phone": "+98 000 000 0000"}'
{"message":"OTP sent successfully"}

# service log: OTP for +98 000 000 0000: 922315

$ curl -X POST $API/auth/verify-otp -H "Content-Type: application/json" -d '{"phone": "+98 000 000 0000", "otp": "000000"}'
{"error":"Invalid OTP"}                     # HTTP 401

$ curl -X POST $API/auth/verify-otp -H "Content-Type: application/json" -d '{"phone": "+98 000 000 0000", "otp": "922315"}'
{"token":"eyJhbGciOiJIUzI1NiIs…","user":{"id":"…","phone_number":"+98 000 000 0000","created_at":"2026-12-11T13:41:14.950352+03:30"}}

$ curl $API/users/me -H "Authorization: Bearer $TOKEN"
{"id":"…","phone_number":"+98 000 000 0000","created_at":"2026-12-11T13:41:14.950352+03:30"}

$ curl $API/users/me
Authorization header required               # HTTP 401
```

## Tests

```sh
go test ./...
```

The two unit tests in `pkg/utils/otp_test.go` cover the code generator and the HMAC. The handlers, the service and the middleware have no automated tests; I checked them end to end against real Redis and PostgreSQL servers, as listed under Results and in the report.

## Project layout

```
cmd/app/                 entry point: configuration, connections, routes
internal/api/handlers/   HTTP handlers and JSON helpers
internal/auth/           rate limiting, code generation and checking, token signing
internal/middleware/     bearer-token check for the user routes
internal/user/           user repository (SQL)
internal/store/          PostgreSQL and Redis connections
internal/config/         environment variables
pkg/utils/               code generator and HMAC, with unit tests
migrations/              golang-migrate schema for the users table
docs/                    OpenAPI file, Swagger UI (third-party files), the report and images
```

`Go_OTP_Authentication_Backend.ipynb` walks through every file and the original September 2025 test run, with screenshots.

## Limitations

- Verification attempts are not limited, so a code can be guessed by trying many values while it is valid (see Results). Only code requests are rate-limited.
- Two simultaneous requests with the correct code can both succeed, because the code is read and deleted in separate steps.
- The request limit is keyed only by phone number, so anyone can block sign-in for a number for ten minutes by requesting three codes for it.
- `GenerateOTP` relies on a 64-bit `int`; built for a 32-bit target it produces malformed codes.
- Codes are logged, not delivered. Phone numbers are not validated or normalized; a number longer than 20 characters is accepted at request time and fails with 500 at verification.
- Any signed-in user can list every user. Tokens cannot be revoked before they expire.
- A malformed user ID returns 500 instead of 400, a search with no matches returns `"items": null`, and the middleware's 401 responses are plain text rather than JSON.

## Report

- [OTP Authentication API in Go - Project Report (PDF)](docs/OTP%20Authentication%20API%20in%20Go%20-%20Project%20Report.pdf)
- [OTP Authentication API in Go - Project Report (Word)](docs/OTP%20Authentication%20API%20in%20Go%20-%20Project%20Report.docx)

## License

MIT. See [LICENSE](LICENSE).

## Author

Reza Barzegar, B.Sc. student in Mechanical Engineering, Sharif University of Technology
