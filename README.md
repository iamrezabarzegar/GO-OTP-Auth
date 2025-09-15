OTP Auth & User Management Backend (Golang)
A production-ready backend service built with Go for OTP-based authentication and user management. The entire application, including a Postgres database and Redis cache, is containerized with Docker for easy setup and deployment.

## Core Features

- **OTP Authentication:** Secure, time-limited (2-minute) OTP generation and verification.
- **Automatic User Registration:** Users are automatically created on their first successful OTP verification.
- **JWT-based Security:** Protected endpoints use JSON Web Tokens (JWT) for stateless, secure access.
- **User Management API:** Endpoints to retrieve the current user, a specific user by ID, and a paginated list of all users.
- **Layered Architecture:** Clean separation of concerns between API handlers, business logic (services), and data access (repositories).
- **Containerized Environment:** Fully configured with Docker and Docker Compose for a one-command setup.
- **Database Migrations:** Schema changes are managed professionally with `golang-migrate`.

## Prerequisites

- [Docker](https://www.docker.com/products/docker-desktop/)
- [Go](https://go.dev/doc/install) (for installing the migration tool)
- `golang-migrate` CLI tool

To install the migration tool, run:
```sh
go install -tags 'postgres' [github.com/golang-migrate/migrate/v4/cmd/migrate@latest](https://github.com/golang-migrate/migrate/v4/cmd/migrate@latest)
```

## Project Setup

1.  **Clone the repository:**
    ```sh
    git clone <your-repo-url>
    cd go-otp-auth
    ```

2.  **Environment File:** Create a `.env` file in the project root. The default values in the provided code are already configured for the Docker environment.

3.  **Build and Run Services:**
    ```sh
    docker-compose up --build
    ```
    The application will be available at `http://localhost:8080`.

4.  **Run Database Migrations:** While the services are running in one terminal, open a **new terminal** and run the migration command to create the `users` table.
    ```sh
    # Use 127.0.0.1 if localhost causes issues on Windows
    migrate -path migrations -database "postgres://postgres:mysecretpassword@127.0.0.1:5432/auth_db?sslmode=disable" up
    ```

## API Usage Example (PowerShell)

#### 1. Request an OTP
```powershell
curl -Method POST -ContentType "application/json" -Body '{"phone": "+15551234567"}' -Uri http://localhost:8080/api/v1/auth/request-otp
```
Check your Docker logs (the first terminal) to see the generated 6-digit OTP.

#### 2. Verify the OTP to get a JWT Token
This command verifies the OTP and copies the full JSON response to your clipboard.
```powershell
# Replace "123456" with the OTP from the logs
curl -Method POST -ContentType "application/json" -Body '{"phone": "+15551234567", "otp": "123456"}' -Uri http://localhost:8080/api/v1/auth/verify-otp | ConvertTo-Json -Depth 5 | Set-Clipboard
```
Paste the result into a text editor and copy the full `token` string.

#### 3. Access a Protected Endpoint
```powershell
# 1. Store your full, single-line token
$TOKEN = "paste_your_jwt_token_here"

# 2. Create the authorization header
$HEADERS = @{"Authorization" = "Bearer $TOKEN"}

# 3. Make the authenticated request
curl -Method GET -Headers $HEADERS -Uri http://localhost:8080/api/v1/users/me
```
