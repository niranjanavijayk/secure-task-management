# Secure Task Management System

A task management API and web UI with authentication and role-based access control.

**Stack:** Go 1.22+ (net/http), PostgreSQL, Angular 19 (dark theme), JWT, bcrypt

## Structure
    backend/    Go API: router, middleware, handler, service, repository, model, tests
    frontend/   Angular UI
    database/   schema.sql
    docs/       Postman collection, screenshots
    test.sh     automated run of the required test cases

## Setup
Needs Go 1.22+, PostgreSQL, Node 22.

```bash
createdb tasks
psql -d tasks -f database/schema.sql

export DATABASE_URL='postgres://USER:PASSWORD@localhost/tasks?sslmode=disable'
export JWT_SECRET='replace-with-a-random-string-of-32-plus-characters'
export ADMIN_EMAIL='admin@test.com' ADMIN_PASSWORD='Admin@12345'   # seeds the admin
export AUTH_RATE_LIMIT=100   # optional, default 20 register/login calls per minute per IP

cd backend && go mod tidy && go run .      # http://localhost:8080
cd frontend && npm install && npm start    # http://localhost:4200 (second terminal)
./test.sh                                  # third terminal, same exports
```

## Roles
| Action | User | Admin |
|---|---|---|
| Create task | Yes | Yes |
| View, update, delete own task | Yes | Yes |
| View, update, delete others' tasks | No | Yes |
| List users | No | Yes |

## API
Protected routes need `Authorization: Bearer <token>`. Tokens expire after 1 hour.

| Method | Endpoint | Body | Success |
|---|---|---|---|
| POST | /api/auth/register | name, email, password (8-72) | 201 |
| POST | /api/auth/login | email, password | 200 |
| POST | /api/tasks | title, description, status (optional) | 201 |
| GET | /api/tasks?status=&limit=&offset= | none (limit 1-100, default 50) | 200 |
| GET | /api/tasks/{id} | none | 200 |
| PUT | /api/tasks/{id} | title, description, status (all replaced) | 200 |
| DELETE | /api/tasks/{id} | none | 200 |
| GET | /api/admin/users | none (admin only) | 200 |

### Examples
```json
POST /api/auth/register
{"name":"Asha","email":"asha@test.com","password":"Passw0rd!"}
201 {"id":2,"name":"Asha","email":"asha@test.com","role":"user"}

POST /api/auth/login
{"email":"asha@test.com","password":"Passw0rd!"}
200 {"token":"<jwt>","user":{"id":2,"name":"Asha","email":"asha@test.com","role":"user"}}

POST /api/tasks
{"title":"Write README","description":"Project docs"}
201 {"id":1,"title":"Write README","description":"Project docs","status":"Pending","createdBy":2,"createdAt":"2026-12-14T10:00:00+05:30"}
```
GET returns the same task object (a list for /api/tasks); PUT returns the updated object; DELETE returns `{"message":"task deleted"}`.

### Errors
All errors look like `{"error":"message"}`: 400 invalid data or duplicate email, 401 missing/invalid/expired token or wrong credentials, 403 not permitted, 404 not found, 429 too many auth attempts, 500 server error.

## Architecture
    Client -> Router + middleware -> Handler -> Service -> Repository -> Database

| Layer | File | Responsibility |
|---|---|---|
| Router, middleware | main.go, middleware.go | Routes, security headers, rate limit (token check is in handler.go) |
| Handler | handler.go | HTTP: read requests, write responses and status codes |
| Service | service.go | Business rules: validation, tokens, access control |
| Repository | repository.go | SQL only, behind the `Store` interface |

## Design decisions
| Decision | Reason | Trade-off |
|---|---|---|
| Standard library router, plain SQL | Few dependencies, easy to review | More hand-written code |
| One package, one file per layer | Right size for this project | Split into packages if it grows |
| Role read from the database per request | Role changes and deleted users apply at once | One extra query |
| 1 hour JWT, no refresh or revocation | Stateless and simple | Logout does not invalidate a copied token |
| In-memory rate limit | No extra service | Single server only; behind a proxy all clients share an IP |
| Offset pagination | Simple for the UI | Slows on very deep pages |

## Testing
```bash
cd backend && TEST_DATABASE_URL="$DATABASE_URL" go test -v -cover ./...
```
Use a test database: the tests add rows. Coverage in the last run: 79.1%.

## Performance
Index on `(created_by, id)`, connection pool (20 open), paginated lists, server timeouts.
Listing one user's tasks among 200,000 rows (1,000 users), one local `EXPLAIN ANALYZE` run:
**4.58 ms without the index, 0.19 ms with it.**

## Security
- bcrypt (cost 12); password hashes are never returned.
- HS256 tokens with required expiry; secret must be 32+ characters.
- The role is read from the database on every request; registration always creates a normal user.
- Server-side ownership checks, parameterized queries, 1 MB body limit, unknown fields rejected.
- Rate limiting on register and login; same error for unknown email and wrong password.
- `nosniff`, `DENY` framing and `no-store` headers; internal errors are only logged.
- Not included: HTTPS (terminate TLS at a proxy) and token revocation.

## Screenshots
Save each capture in `docs/screenshots/` with the file name shown; it then appears here.

### Web UI

**Task updated** (`ui-6-updated.png`)

![Task updated](docs/screenshots/ui-6-updated.png)

**Admin sees all tasks** (`ui-7-admin.png`)

![Admin sees all tasks](docs/screenshots/ui-7-admin.png)

### Automated tests

**test.sh: required test cases** (`test-run.png`)

![test.sh: required test cases](docs/screenshots/test-run.png)

**Go tests** (`go-test.png`)

![Go tests](docs/screenshots/go-test.png)

### Postman

**Register a new user** (`01.png`)

![Register a new user](docs/screenshots/01.png)

**Register with an existing email** (`02.png`)

![Register with an existing email](docs/screenshots/02.png)

**Login with valid credentials** (`03.png`)

![Login with valid credentials](docs/screenshots/03.png)

**Login with wrong password** (`04.png`)

![Login with wrong password](docs/screenshots/04.png)

**No token** (`05.png`)

![No token](docs/screenshots/05.png)

**Invalid or expired token** (`06.png`)

![Invalid or expired token](docs/screenshots/06.png)

**Create a task as a user** (`07.png`)

![Create a task as a user](docs/screenshots/07.png)

**Retrieve own tasks** (`08.png`)

![Retrieve own tasks](docs/screenshots/08.png)

**Update another user's task** (`09a.png`)

![Update another user's task](docs/screenshots/09a.png)

**Delete another user's task** (`09b.png`)

![Delete another user's task](docs/screenshots/09b.png)

**Admin-only operation as a user** (`10.png`)

![Admin-only operation as a user](docs/screenshots/10.png)

**Admin updates another user's task** (`11a.png`)

![Admin updates another user's task](docs/screenshots/11a.png)

**Admin deletes another user's task** (`11b.png`)

![Admin deletes another user's task](docs/screenshots/11b.png)
