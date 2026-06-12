# User API — Go + Fiber + SQLC + PostgreSQL

A RESTful API for managing users with a `name` and `dob` (date of birth).
The user's age is calculated dynamically (using Go's `time` package) whenever
user details are fetched, rather than being stored in the database.

## 🧱 Tech Stack

- [GoFiber](https://gofiber.io/) — HTTP web framework
- PostgreSQL + [SQLC](https://sqlc.dev/) — type-safe generated DB access layer
- [Uber Zap](https://github.com/uber-go/zap) — structured logging
- [go-playground/validator](https://github.com/go-playground/validator) — request validation

## 🗂️ Project Structure

```
/cmd/server/main.go       # application entrypoint, dependency wiring
/config/                   # environment-based configuration
/db/migrations/            # SQL migration files
/db/query/                  # SQLC source queries (users.sql)
/db/sqlc/                   # SQLC-generated DB access code
/internal/
├── handler/               # HTTP handlers (Fiber)
├── repository/            # data-access layer wrapping SQLC queries
├── service/                # business logic, age calculation
├── routes/                 # route registration
├── middleware/             # request ID + request logging middleware
├── models/                  # DTOs and age calculation logic (+ unit tests)
└── logger/                  # Zap logger setup
```

## ⚙️ Prerequisites

- Go 1.22+
- PostgreSQL 14+ (or Docker)
- [golang-migrate](https://github.com/golang-migrate/migrate) CLI (optional, for running migrations manually)
- [sqlc](https://docs.sqlc.dev/en/latest/overview/install.html) CLI (optional — only needed if you change `db/query/users.sql` and want to regenerate `db/sqlc`)

## 🚀 Running Locally (without Docker)

### 1. Start PostgreSQL

Create a database named `userdb` (adjust credentials as needed):

```bash
createdb userdb
```

### 2. Configure environment variables

Copy the example env file and adjust if necessary:

```bash
cp .env.example .env
```

| Variable      | Description                  | Default                                                            |
| -------------- | ----------------------------- | ------------------------------------------------------------------ |
| `APP_PORT`     | HTTP port the server listens on | `8080`                                                            |
| `DATABASE_URL` | PostgreSQL connection string  | `postgres://postgres:postgres@localhost:5432/userdb?sslmode=disable` |

### 3. Run database migrations

Using `golang-migrate`:

```bash
make migrate-up
```

Or apply the SQL files manually:

```bash
psql "$DATABASE_URL" -f db/migrations/000001_create_users_table.up.sql
```

### 4. Install dependencies

```bash
go mod tidy
```

### 5. Run the server

```bash
make run
# or
go run ./cmd/server
```

The API will be available at `http://localhost:8080`.

## 🐳 Running with Docker

This spins up PostgreSQL, runs migrations automatically, and starts the API:

```bash
make docker-up
```

The API will be available at `http://localhost:8080`.

To tear everything down (including the database volume):

```bash
make docker-down
```

## 🔄 API Endpoints

### Create User

```
POST /users
Content-Type: application/json

{
  "name": "Alice",
  "dob": "1990-05-10"
}
```

**201 Created**
```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10"
}
```

### Get User by ID

```
GET /users/:id
```

**200 OK**
```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10",
  "age": 36
}
```

**404 Not Found** if the user does not exist.

### Update User

```
PUT /users/:id
Content-Type: application/json

{
  "name": "Alice Updated",
  "dob": "1991-03-15"
}
```

**200 OK**
```json
{
  "id": 1,
  "name": "Alice Updated",
  "dob": "1991-03-15"
}
```

### Delete User

```
DELETE /users/:id
```

**204 No Content** on success, **404 Not Found** if the user does not exist.

### List All Users

```
GET /users?limit=10&offset=0
```

**200 OK**
```json
[
  {
    "id": 1,
    "name": "Alice",
    "dob": "1990-05-10",
    "age": 36
  }
]
```

- `limit` (optional, default `10`, max `100`)
- `offset` (optional, default `0`)
- The total number of users is returned in the `X-Total-Count` response header.

## ✅ Validation & Error Handling

- `name` is required (1–255 characters).
- `dob` is required and must be a valid date in `YYYY-MM-DD` format.
- Invalid input returns `400 Bad Request` with a JSON body: `{ "error": "..." }`.
- Missing resources return `404 Not Found`.
- Unexpected failures return `500 Internal Server Error`.

## 🧩 Middleware

- **Request ID**: every response includes an `X-Request-Id` header. If the
  client supplies one, it is echoed back; otherwise a UUID is generated.
- **Request Logger**: every request is logged via Zap with method, path,
  status code, request ID, and duration.

## 🧪 Testing

Run the unit tests, including the age-calculation tests:

```bash
make test
# or
go test ./... -v
```

## 🔧 Regenerating SQLC Code

If you modify `db/migrations` or `db/query/users.sql`, regenerate the
`db/sqlc` package:

```bash
make sqlc
```
