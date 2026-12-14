# Secure Task Management System

A role-based task management application with a Go REST API, PostgreSQL storage, and an Angular web interface. It supports authenticated task workflows, ownership-based access, and administrator operations.

**Engineering approach:** The required workflows are supported by a layered backend, documented design trade-offs, backend-enforced security, API tests, and a measured index optimization.

**Stack:** Go 1.22+ (Gin), PostgreSQL, Angular 19 (SCSS, dark theme), JWT, bcrypt

## Structure
    backend/    Go API: Gin router, middleware, handler, service, repository, model, tests
    frontend/   Angular UI and SCSS styles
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
| Gin router, plain SQL | Clear routing and middleware with a lightweight handler layer | Adds a framework dependency |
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
- **Owner-based task queries:** The `(created_by, id)` index supports filtering a user's tasks and ordering them by ID. Task lists are paginated, with a maximum page size of 100.
- **Bounded resources:** The database pool is configured for up to 20 open and 10 idle connections, with a 30-minute connection lifetime. HTTP read, write, and idle timeouts help prevent requests from holding server resources indefinitely.
- **Local query-plan comparison:** In one local `EXPLAIN ANALYZE` run listing a user's tasks among 200,000 rows across 1,000 users, execution took **4.58 ms without the index and 0.19 ms with it**. This is an illustrative single-run result, not a production load-test guarantee.

## Security
- bcrypt (cost 12); password hashes are never returned.
- HS256 tokens with required expiry; secret must be 32+ characters.
- The role is read from the database on every request; registration always creates a normal user.
- Server-side ownership checks, parameterized queries, 1 MB body limit, unknown fields rejected.
- Rate limiting on register and login; same error for unknown email and wrong password.
- `nosniff`, `DENY` framing and `no-store` headers; internal errors are only logged.
- Not included: HTTPS (terminate TLS at a proxy) and token revocation.

## Screenshots

### Web UI

**`ui-1-login.png` — Login screen with the registration option for new users.**

![Login and registration screen](docs/screenshots/ui-1-login.png)

**`ui-6-updated.png` — User view showing a saved task and its current status.**

![Task updated](docs/screenshots/ui-6-updated.png)

**`ui-7-admin.png` — Administrator view with access to tasks across users.**

![Admin sees all tasks](docs/screenshots/ui-7-admin.png)

### Automated tests

**`test-run.png` — Integration script results for authentication, permissions, and task operations.**

![test.sh: required test cases](docs/screenshots/test-run.png)

**`go-test.png` — Go test suite completed with coverage output.**

![Go tests](docs/screenshots/go-test.png)

### API requests

**`01.png` — Successful registration returns the new user's details.**

![Register a new user](docs/screenshots/01.png)

**`02.png` — Duplicate registration is rejected with a clear error.**

![Register with an existing email](docs/screenshots/02.png)

**`03.png` — Successful login returns a token and user details.**

![Login with valid credentials](docs/screenshots/03.png)

**`04.png` — Invalid login credentials return an unauthorized response.**

![Login with wrong password](docs/screenshots/04.png)

**`05.png` — A protected request without a token is rejected.**

![No token](docs/screenshots/05.png)

**`06.png` — An invalid or expired token cannot access protected routes.**

![Invalid or expired token](docs/screenshots/06.png)

**`07.png` — A signed-in user creates a task successfully.**

![Create a task as a user](docs/screenshots/07.png)

**`08.png` — A user retrieves their own tasks.**

![Retrieve own tasks](docs/screenshots/08.png)

**`09a.png` — A user cannot update another user's task.**

![Update another user's task](docs/screenshots/09a.png)

**`09b.png` — A user cannot delete another user's task.**

![Delete another user's task](docs/screenshots/09b.png)

**`10.png` — A regular user is denied access to the administrator users endpoint.**

![Admin-only operation as a user](docs/screenshots/10.png)

**`11a.png` — An administrator updates a task owned by another user.**

![Admin updates another user's task](docs/screenshots/11a.png)

**`11b.png` — An administrator deletes a task owned by another user.**

![Admin deletes another user's task](docs/screenshots/11b.png)
