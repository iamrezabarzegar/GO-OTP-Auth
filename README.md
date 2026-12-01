# OTP Authentication API in Go

A Go backend that signs users in with their phone number. A client requests a six-digit one-time code, sends it back, and receives a JSON Web Token for the protected user routes; the first successful verification creates the user. Redis holds the codes (as HMAC-SHA256 digests, for two minutes) and the rate-limit counters, PostgreSQL holds the users, and Docker Compose runs the three together. This is a personal project; codes are written to the server log instead of being sent by SMS, so it is meant for local use and study, not for production.

The full write-up, with the design, the test results and a security analysis, is in [docs/OTP Authentication API in Go - Project Report.pdf](<docs/OTP Authentication API in Go - Project Report.pdf>).

## What it does

| Method and path | Token | Purpose |
|:--|:--|:--|
| `POST /api/v1/auth/request-otp` | no | issue a code for a phone number (three per number every ten minutes) |
| `POST /api/v1/auth/verify-otp` | no | check the code and return a token and the user |
| `GET /api/v1/users/me` | yes | the caller's own record |
| `GET /api/v1/users` | yes | users, paged with `limit` and `offset`, searchable with `q` |
| `GET /api/v1/users/{id}` | yes | one user by UUID |

Codes are six random digits from Go's `crypto/rand`, stored under `otp:<phone>` with a 120 s expiry and deleted after a successful match. Tokens are HS256 JWTs with the user's UUID in `sub` and a lifetime of 24 hours. The OpenAPI description is in `docs/openapi.yaml`, and the service serves Swagger UI at `/docs/`.

## How it is built

Go 1.24 with chi for routing, go-redis, pgx through `database/sql`, golang-jwt and godotenv; Redis 7 and PostgreSQL 15.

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
docs/                    OpenAPI file, Swagger UI and the project report
```

`Go_OTP_Authentication_Backend.ipynb` walks through every file and the test run, with screenshots.

## Running it

With Docker, from the repository root:

```sh
cp .env.example .env
docker compose up --build
```

In a second terminal, create the `users` table with [golang-migrate](https://github.com/golang-migrate/migrate):

```sh
go install -tags postgres github.com/golang-migrate/migrate/v4/cmd/migrate@latest
migrate -path migrations -database "postgres://postgres:mysecretpassword@127.0.0.1:5432/auth_db?sslmode=disable" up
```

The API is then on `http://localhost:8080` and the documentation on `http://localhost:8080/docs/`. Change `JWT_SECRET` in `.env` before using it for anything but a local test: the service does not check that it is set.

Without Docker, start Redis and PostgreSQL yourself, apply the migration, and run the service with the four variables set:

```sh
export APP_PORT=8080 JWT_SECRET=a-long-random-string REDIS_ADDR=127.0.0.1:6379
export POSTGRES_DSN="postgres://postgres@127.0.0.1:5432/auth_db?sslmode=disable"
go run ./cmd/app
```

## Signing in

```sh
curl -X POST localhost:8080/api/v1/auth/request-otp -H "Content-Type: application/json" -d '{"phone": "+15551234567"}'
```

The code appears in the service log (`docker compose logs app`) as `OTP for +15551234567: 123456`. Then:

```sh
curl -X POST localhost:8080/api/v1/auth/verify-otp -H "Content-Type: application/json" -d '{"phone": "+15551234567", "otp": "123456"}'
curl localhost:8080/api/v1/users/me -H "Authorization: Bearer <token from the previous response>"
```

## Tests

```sh
go test ./...
```

The two unit tests cover the code generator and the HMAC. The handlers, the service and the middleware have no automated tests; the whole flow was checked end to end with a script against Redis 7.4 and PostgreSQL 15, as described in the report.

## Limitations

- Verification attempts are not limited, so a code can be guessed by trying many values while it is valid; the report estimates how fast. Only code requests are rate-limited.
- Two simultaneous requests with the correct code can both succeed, because the code is read and deleted in separate steps.
- The request limit is keyed only by phone number, so anyone can block sign-in for a number for ten minutes by requesting three codes for it.
- `GenerateOTP` relies on a 64-bit `int`; built for a 32-bit target it produces malformed codes.
- Codes are logged, not delivered. Phone numbers are not validated or normalized.
- Any signed-in user can list every user. Tokens cannot be revoked before they expire.
- A malformed user ID returns 500 instead of 400, and an empty search returns `"items": null`.

## Author

Reza Barzegar, [github.com/iamrezabarzegar](https://github.com/iamrezabarzegar)
