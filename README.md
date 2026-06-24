# System Demo

A minimal local MVP that demonstrates the same architectural ideas as iTMS:

**SPA → API Gateway → Microservice → Database**, with login and basic authorization.

This is a from-scratch build. Steps 1–5 are complete; run the stack and test in the browser.

---

## What this demo includes (MVP scope)

| # | User action | System behavior |
|---|-------------|-----------------|
| 1 | Open the web app | Show login page |
| 2 | Enter email + password | Validate credentials, create session |
| 3 | Land on home page | Protected page; unauthenticated users are redirected to login |

**Out of scope for step 1:** orders, inventory, email, NATS, Traefik, multiple microservices, protobuf.

---

## Architecture

```
Browser (SPA)
  → Gateway (:8080)          ← single public entry point
      → user-svc (:9001)     ← business logic + DB access
          → MongoDB (:27017) ← persistent storage
```

| Component | Responsibility |
|-----------|----------------|
| **SPA** | UI, login form, protected home page, session countdown (optional later) |
| **Gateway** | REST API, JWT cookie, block unauthenticated requests |
| **user-svc** | Verify password, read/write users in MongoDB |
| **MongoDB** | Store users (email, hashed password, role) |

Inspired by iTMS:

| This demo | iTMS equivalent |
|-----------|-----------------|
| `api/openapi.yaml` | `itms-proto` + gateway swagger |
| `gateway/` | `itms-srv-gateway` |
| `user-svc/` | `itms-srv-user` |
| `web/` | `itms-fe-cms` |
| `docker-compose.yml` | `itms-services` deploy |

---

## API contract

See [`api/openapi.yaml`](api/openapi.yaml) (public gateway API).

Internal user-svc endpoints (gateway-only): [`api/user-svc-internal.yaml`](api/user-svc-internal.yaml).

Validate specs: `powershell -File scripts/validate-openapi.ps1`

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/health` | No | Health check |
| POST | `/api/v1/account/login` | No | Login |
| GET | `/api/v1/account/myself` | Yes | Current user |
| POST | `/api/v1/account/logout` | Yes | Logout |

---

## Database

See [`docs/db-users.md`](docs/db-users.md).

- Database: `demo`
- Collection: `users`
- Seed user: `admin@demo.com` / `demo123` (see `scripts/seed-users.js`)

---

## Repo layout

```
System Demo/
├── README.md
├── api/
│   ├── openapi.yaml              ← public gateway API
│   ├── user-svc-internal.yaml    ← internal user-svc API
│   └── redocly.yaml              ← OpenAPI lint config
├── docs/
│   ├── db-users.md
│   ├── roadmap.md
│   └── runbook.md              ← build / start / deploy SOP
├── scripts/
│   ├── seed-users.js
│   └── validate-openapi.ps1
├── docker-compose.yml            ← mongo + user-svc + gateway ✅
├── user-svc/                     ← Go microservice ✅
├── gateway/                      ← Go API gateway ✅
└── web/                          ← React SPA ✅
```

---

## Suggested tech stack

| Layer | Choice | Notes |
|-------|--------|-------|
| Frontend | React + Vite + Ant Design | Similar spirit to itms-fe-cms |
| Gateway | Go (Gin or Echo) | Similar spirit to itms-srv-gateway |
| Microservice | Go HTTP | gRPC optional later |
| Database | MongoDB (Docker) | Single node for local demo |
| Auth | JWT in HttpOnly cookie | Same concept as iTMS session |
| Orchestration | Docker Compose | 32 GB RAM is more than enough |

---

## Local requirements

- Docker Desktop (or Docker Engine + Compose)
- Node.js 18+ and Yarn (for SPA, step 4)
- Go 1.21+ (for gateway + user-svc, step 3)
- 32 GB RAM recommended (this MVP uses a fraction of it)

---

## Build order

1. **Step 1:** API contract + docs ✅
2. **Step 2:** `docker-compose.yml` with MongoDB + seed script ✅
3. **Step 3:** `user-svc` microservice ✅
4. **Step 4:** `gateway` implementing the OpenAPI ✅
5. **Step 5:** `web` SPA (login + protected home) ✅
6. **Step 6:** End-to-end test in browser

Details: [`docs/roadmap.md`](docs/roadmap.md)  
**Operations (build / start / deploy / update):** [`docs/runbook.md`](docs/runbook.md)

### Verify user-svc (step 3)

```bash
docker compose up -d mongo user-svc
curl -s http://localhost:9001/health
curl -s -X POST http://localhost:9001/internal/login \
  -H "Content-Type: application/json" \
  -d "{\"email\":\"admin@demo.com\",\"password\":\"demo123\"}"
```

### Verify gateway (step 4)

```bash
docker compose up -d
curl -s http://localhost:8080/health
curl -s -c cookies.txt -X POST http://localhost:8080/api/v1/account/login \
  -H "Content-Type: application/json" \
  -d "{\"email\":\"admin@demo.com\",\"password\":\"demo123\"}"
curl -s -b cookies.txt http://localhost:8080/api/v1/account/myself
curl -s -b cookies.txt -X POST http://localhost:8080/api/v1/account/logout
```

### Run SPA (step 5)

```bash
cd web
npm install
npm run dev
```

Open http://localhost:5173 — sign in with `admin@demo.com` / `demo123`, confirm home page, then logout.

---

## Quick reference — login flow

```mermaid
sequenceDiagram
    participant Browser
    participant Gateway
    participant UserSvc
    participant MongoDB

    Browser->>Gateway: POST /api/v1/account/login
    Gateway->>UserSvc: validate credentials
    UserSvc->>MongoDB: find user by email
    MongoDB-->>UserSvc: user document
    UserSvc-->>Gateway: user + ok
    Gateway-->>Browser: Set-Cookie (JWT) + user JSON

    Browser->>Gateway: GET /api/v1/account/myself (Cookie)
    Gateway->>Gateway: verify JWT
    Gateway->>UserSvc: get user by id
    UserSvc->>MongoDB: find by id
    MongoDB-->>UserSvc: user
    UserSvc-->>Gateway: user
    Gateway-->>Browser: user JSON
```

---

## License

Private demo / learning project.
