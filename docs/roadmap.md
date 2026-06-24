# Build roadmap

Step-by-step plan to go from this folder to a working local demo.

---

## Step 1 — Contract & docs ✅

**Goal:** Everyone builds against the same API.

**Deliverables:**

- [x] `README.md`
- [x] `api/openapi.yaml`
- [x] `docs/db-users.md`
- [x] `docs/roadmap.md`

**Exit criteria:** You can explain login → protected page flow without writing code.

---

## Step 2 — MongoDB in Docker ✅

**Goal:** Database running locally with one seed user.

**Tasks:**

- [x] Add `docker-compose.yml` with MongoDB service
- [x] Add `scripts/seed-users.js`
- [x] Create unique index on `email`
- [x] Insert `admin@demo.com` with bcrypt password

**Verify:**

```bash
docker compose up -d mongo
docker compose exec mongo mongosh demo --quiet --eval "db.users.findOne({ email: 'admin@demo.com' }, { email: 1, name: 1, role: 1, hashedPassword: 1 })"
```

**Re-seed** (if volume already exists and user is missing):

```bash
docker compose exec mongo mongosh demo /scripts/seed-users.js
```

---

## Step 3 — user-svc (microservice) ✅

**Goal:** Service that talks to MongoDB only (not exposed to browser).

**Tasks:**

- [x] Initialize Go module under `user-svc/`
- [x] Internal HTTP API:
  - `POST /internal/login` — email + password → user or 401
  - `GET /internal/users/:id` — user by id
- [x] Read `MONGO_URI` from environment
- [x] Add Dockerfile; wire into `docker-compose.yml`

**Verify:**

```bash
docker compose up -d mongo user-svc
curl -s http://localhost:9001/health
curl -s -X POST http://localhost:9001/internal/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@demo.com","password":"demo123"}'
```

---

## Step 4 — gateway ✅

**Goal:** Public REST API matching `api/openapi.yaml`.

**Tasks:**

- [x] Initialize Go module under `gateway/`
- [x] Implement:
  - `GET /health`
  - `POST /api/v1/account/login` → call user-svc, set HttpOnly JWT cookie
  - `GET /api/v1/account/myself` → verify JWT, call user-svc
  - `POST /api/v1/account/logout` → clear cookie
- [x] CORS for `http://localhost:5173` (Vite dev server)
- [x] Env: `JWT_SECRET`, `USER_SVC_URL`, `SESSION_LIFETIME=8h`
- [x] Add Dockerfile; wire into `docker-compose.yml`

**Verify:**

```bash
docker compose up -d
curl -s http://localhost:8080/health
curl -s -c cookies.txt -X POST http://localhost:8080/api/v1/account/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@demo.com","password":"demo123"}'
curl -s -b cookies.txt http://localhost:8080/api/v1/account/myself
curl -s -b cookies.txt -X POST http://localhost:8080/api/v1/account/logout
```

---

## Step 5 — SPA (web) ✅

**Goal:** Browser UI for login + protected home.

**Tasks:**

- [x] `npm create vite@latest web -- --template react-ts` (scaffolded manually)
- [x] Add Ant Design
- [x] Pages: Login, Home (protected)
- [x] API client with `fetch` + `credentials: 'include'`
- [x] Redirect to login if `/myself` returns 401
- [x] Dev proxy: `/api` → `http://localhost:8080`

**Verify:**

```bash
docker compose up -d
cd web && npm install && npm run dev
# open http://localhost:5173 — login → home → logout → login
```

---

## Step 6 — Polish (optional)

- Session countdown in header (like iTMS AutoLogout)
- Simple RBAC: hide admin-only button unless `role === admin`
- `make up` / `make down` shortcuts
- README with screenshots

---

## Suggested timeline (evenings / weekends)

| Step | Effort (rough) |
|------|----------------|
| 1 | 1–2 hours ✅ |
| 2 | 2–3 hours ✅ |
| 3 | 4–6 hours ✅ |
| 4 | 4–6 hours ✅ |
| 5 | 4–6 hours ✅ |
| 6 | 2+ hours |

---

## What to skip until later

- gRPC / protobuf (use HTTP first)
- NATS message queue
- Traefik / HTTPS / Let's Encrypt
- Multiple microservices (order, inventory, …)
- Email notification
- Casbin RBAC (start with JWT `role` check in gateway)

Add these when the MVP flow works end-to-end.
