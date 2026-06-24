# System Demo — Operations Runbook

Standard operating procedures (SOP) for building, starting, updating, verifying, and stopping the System Demo stack on a local machine.

**Audience:** developers and operators running the MVP locally.  
**Scope:** MongoDB, `user-svc`, `gateway`, and `web` SPA.  
**Not in scope:** production cloud deploy, HTTPS, CI/CD pipelines (guidance notes only).

Related docs: [`README.md`](../README.md) · [`roadmap.md`](roadmap.md) · [`db-users.md`](db-users.md)

---

## 1. System overview

```
Browser (http://localhost:5173)
  → Gateway (:8080)           public REST + JWT cookie
      → user-svc (:9001)      internal HTTP only
          → MongoDB (:27017)  persistent users
```

| Component | Container | Host port | Health endpoint |
|-----------|-----------|-----------|-----------------|
| MongoDB | `demo-mongo` | 27017 | `docker compose exec mongo mongosh --quiet --eval "db.adminCommand('ping').ok"` |
| user-svc | `demo-user-svc` | 9001 | `GET /health` |
| gateway | `demo-gateway` | 8080 | `GET /health` |
| web (dev) | *(host process)* | 5173 | Browser loads login page |

**Startup order (automatic via Compose):** mongo → user-svc → gateway.

**Demo credentials:** `admin@demo.com` / `demo123`

---

## 2. Prerequisites

Install and verify before any SOP:

| Tool | Minimum | Verify |
|------|---------|--------|
| Docker Desktop / Engine + Compose | Compose v2 | `docker compose version` |
| Go | 1.21+ | `go version` |
| Node.js | 18+ recommended (16+ may work with Vite 4) | `node --version` |
| npm | 8+ | `npm --version` |
| curl | any | `curl --version` |
| Git | any | `git --version` |

**Optional:** `mongosh` (included in MongoDB container).

**Ports that must be free:** `27017`, `8080`, `9001`, `5173`.

---

## 3. Environment reference

### 3.1 Docker Compose (backend)

Defined in [`docker-compose.yml`](../docker-compose.yml).

| Service | Variable | Default (compose) | Required |
|---------|----------|-------------------|----------|
| user-svc | `MONGO_URI` | `mongodb://mongo:27017/demo` | Yes |
| user-svc | `PORT` | `9001` | No |
| gateway | `JWT_SECRET` | `dev-jwt-secret-change-in-production` | Yes |
| gateway | `USER_SVC_URL` | `http://user-svc:9001` | No |
| gateway | `SESSION_LIFETIME` | `8h` | No |
| gateway | `CORS_ORIGIN` | `http://localhost:5173` | No |
| gateway | `PORT` | `8080` | No |

> **Security:** Change `JWT_SECRET` before any shared or non-local use. Never commit real secrets.

### 3.2 Web SPA (dev)

| Setting | Location | Value |
|---------|----------|-------|
| Dev server port | `web/vite.config.ts` | `5173` |
| API proxy | `web/vite.config.ts` | `/api` → `http://localhost:8080` |

The SPA talks to the gateway through the Vite dev proxy. Cookies work because the browser sees same-origin `/api` requests.

---

## 4. SOP — First-time setup

**When:** new clone, new machine, or after `docker compose down -v`.

### Steps

1. **Clone / open the repo**
   ```powershell
   cd "D:\workspace\System Demo"
   ```

2. **Validate API contracts (optional but recommended)**
   ```powershell
   powershell -File scripts/validate-openapi.ps1
   ```

3. **Build and start backend**
   ```powershell
   docker compose up -d --build
   ```

4. **Confirm all services are healthy**
   ```powershell
   docker compose ps
   ```
   All services should show `healthy` (may take ~30s on first run).

5. **Confirm seed user exists**
   ```powershell
   docker compose exec mongo mongosh demo --quiet --eval "db.users.findOne({ email: 'admin@demo.com' }, { email: 1, name: 1, role: 1 })"
   ```

6. **Install and start frontend**
   ```powershell
   cd web
   npm install
   npm run dev
   ```

7. **Smoke test in browser**
   - Open http://localhost:5173
   - Login → home page → logout → redirected to login

### Exit criteria

- [ ] `docker compose ps` shows mongo, user-svc, gateway healthy  
- [ ] Gateway login curl succeeds (see §8)  
- [ ] Browser login/logout works  

---

## 5. SOP — Build

Use this when building artifacts locally or after code changes.

### 5.1 Build all backend images (Docker)

```powershell
cd "D:\workspace\System Demo"
docker compose build
```

Rebuild a single service:

```powershell
docker compose build user-svc
docker compose build gateway
```

Force clean rebuild (no cache):

```powershell
docker compose build --no-cache user-svc
docker compose build --no-cache gateway
```

### 5.2 Build Go services (local, without Docker)

```powershell
cd user-svc
go mod tidy
go build -o user-svc.exe .

cd ..\gateway
go mod tidy
go build -o gateway.exe .
```

Local runs require env vars and a running MongoDB — prefer Docker Compose for integration testing.

### 5.3 Build web SPA (production static assets)

```powershell
cd web
npm install
npm run build
```

Output: `web/dist/` (static files for nginx/CDN hosting).

### 5.4 Validate OpenAPI specs

```powershell
powershell -File scripts/validate-openapi.ps1
```

Run after any change to `api/openapi.yaml` or `api/user-svc-internal.yaml`.

---

## 6. SOP — Start

### 6.1 Start full backend stack

```powershell
cd "D:\workspace\System Demo"
docker compose up -d
```

First run or after Dockerfile changes — include build:

```powershell
docker compose up -d --build
```

### 6.2 Start individual services

```powershell
docker compose up -d mongo
docker compose up -d user-svc
docker compose up -d gateway
```

### 6.3 Start frontend (development)

```powershell
cd web
npm run dev
```

Keep this terminal open. SPA available at http://localhost:5173.

### 6.4 Start checklist

| Step | Command | Expected |
|------|---------|----------|
| 1 | `docker compose ps` | 3 containers running |
| 2 | `curl -s http://localhost:8080/health` | `{"status":"ok"}` |
| 3 | `curl -s http://localhost:9001/health` | `{"status":"ok"}` |
| 4 | `npm run dev` in `web/` | Vite ready on :5173 |

---

## 7. SOP — Stop

### 7.1 Stop backend (keep data)

```powershell
docker compose stop
```

Or stop and remove containers (volume retained):

```powershell
docker compose down
```

### 7.2 Stop frontend

Press `Ctrl+C` in the terminal running `npm run dev`.

### 7.3 Full reset (delete database volume)

**Warning:** destroys all MongoDB data including seeded users.

```powershell
docker compose down -v
```

After reset, next `docker compose up -d` re-runs the seed script on first MongoDB init.

---

## 8. SOP — Deploy

This MVP targets **local Docker Compose + Vite dev server**. There is no production deploy manifest yet. Use the procedures below for local “deploy” and as a baseline for future environments.

### 8.1 Local deploy (default)

| Layer | Deploy method |
|-------|---------------|
| MongoDB + user-svc + gateway | `docker compose up -d --build` |
| Web UI (dev) | `cd web && npm run dev` |
| Web UI (static preview) | `cd web && npm run build && npm run preview` |

### 8.2 Local deploy — static web + Docker backend

1. Build SPA: `cd web && npm run build`
2. Serve `web/dist` with any static file server (nginx, `npm run preview`, etc.)
3. Ensure the static host can reach gateway at `:8080` **or** put nginx in front of both
4. Update gateway `CORS_ORIGIN` to match the web origin

> Cookies require the browser to send requests to the same site that set the cookie, or careful CORS + proxy configuration. For local dev, use the Vite proxy (already configured).

### 8.3 Future production deploy (guidance)

When moving beyond local demo:

1. **Secrets:** inject `JWT_SECRET` via secret manager; never use compose default
2. **Network:** do not expose `user-svc:9001` or MongoDB publicly
3. **TLS:** terminate HTTPS at reverse proxy (Traefik/nginx)
4. **Web:** serve `web/dist` from CDN or nginx; proxy `/api` to gateway
5. **Images:** push `user-svc` and `gateway` images to a registry; pin tags
6. **MongoDB:** use managed MongoDB or persistent volumes with backup policy
7. **Observability:** add structured logging, health check monitoring on `/health`

---

## 9. SOP — Update operations

Use the matching subsection when you change a specific layer.

### 9.1 Update backend code (user-svc or gateway)

1. Pull latest code / merge your branch
2. Rebuild and restart affected service:
   ```powershell
   docker compose up -d --build user-svc
   # or
   docker compose up -d --build gateway
   ```
3. Run smoke tests (§10)
4. If login fails after gateway update, clear browser cookies and retry

### 9.2 Update API contract

1. Edit `api/openapi.yaml` and/or `api/user-svc-internal.yaml`
2. Validate:
   ```powershell
   powershell -File scripts/validate-openapi.ps1
   ```
3. Update gateway and/or user-svc handlers to match
4. Update `web/src/api/client.ts` and types if response shapes changed
5. Rebuild affected services and web app
6. Re-run full smoke test (§10)

**Rule:** contract first → services → SPA.

### 9.3 Update database schema or seed data

1. Document changes in [`docs/db-users.md`](db-users.md)
2. Update [`scripts/seed-users.js`](../scripts/seed-users.js)
3. For **existing volumes**, init scripts do not re-run automatically. Re-seed manually:
   ```powershell
   docker compose exec mongo mongosh demo /scripts/seed-users.js
   ```
4. For **clean slate**:
   ```powershell
   docker compose down -v
   docker compose up -d
   ```
5. Verify seed:
   ```powershell
   docker compose exec mongo mongosh demo --quiet --eval "db.users.find().pretty()"
   ```

### 9.4 Update frontend only

```powershell
cd web
npm install
npm run dev
```

After dependency or config changes:

```powershell
npm run build
```

Hard refresh browser (`Ctrl+Shift+R`) if assets look stale.

### 9.5 Update Docker base images

```powershell
docker compose pull mongo
docker compose build --pull user-svc gateway
docker compose up -d
```

### 9.6 Rollback procedure

| Scenario | Action |
|----------|--------|
| Bad backend deploy | `git checkout <last-good-commit>` then `docker compose up -d --build` |
| Bad web deploy | `git checkout <last-good-commit>` → `cd web && npm install && npm run dev` |
| Corrupt DB / bad seed | `docker compose down -v` → `docker compose up -d` (re-seeds) |
| Invalid JWT after secret change | Users must log in again (old cookies invalid) |

---

## 10. SOP — Verify / smoke test

Run after every start, build, or update.

### 10.1 Infrastructure health

```powershell
docker compose ps
curl -s http://localhost:9001/health
curl -s http://localhost:8080/health
```

### 10.2 user-svc (internal)

```powershell
curl -s -X POST http://localhost:9001/internal/login `
  -H "Content-Type: application/json" `
  -d '{\"email\":\"admin@demo.com\",\"password\":\"demo123\"}'
```

Expect: JSON with `"data"` containing `"email":"admin@demo.com"`.

### 10.3 Gateway (public API + session cookie)

**PowerShell:**

```powershell
curl -s -c cookies.txt -X POST http://localhost:8080/api/v1/account/login `
  -H "Content-Type: application/json" `
  -d '{\"email\":\"admin@demo.com\",\"password\":\"demo123\"}'

curl -s -b cookies.txt http://localhost:8080/api/v1/account/myself

curl -s -b cookies.txt -X POST http://localhost:8080/api/v1/account/logout
```

**bash:**

```bash
curl -s -c cookies.txt -X POST http://localhost:8080/api/v1/account/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@demo.com","password":"demo123"}'

curl -s -b cookies.txt http://localhost:8080/api/v1/account/myself
curl -s -b cookies.txt -X POST http://localhost:8080/api/v1/account/logout
```

### 10.4 End-to-end (browser)

1. Start backend: `docker compose up -d`
2. Start web: `cd web && npm run dev`
3. Open http://localhost:5173
4. Login with `admin@demo.com` / `demo123`
5. Confirm home page shows user name, email, role
6. Logout → confirm redirect to login
7. Navigate to http://localhost:5173/home → confirm redirect to login

### 10.5 Smoke test checklist

- [ ] All Docker services healthy  
- [ ] Internal login returns user JSON  
- [ ] Gateway login sets cookie; `/myself` returns user  
- [ ] Logout clears session  
- [ ] Browser login → home → logout works  

---

## 11. Troubleshooting

| Symptom | Likely cause | Fix |
|---------|--------------|-----|
| `docker` not found | Docker not installed or not in PATH | Install Docker Desktop; restart shell |
| Port already in use | Another process on 8080/9001/27017/5173 | Stop conflicting service or change port mapping |
| user-svc unhealthy | MongoDB not ready | `docker compose logs user-svc`; wait for mongo healthy |
| gateway unhealthy | user-svc not ready | `docker compose logs gateway` |
| Login 401 | Wrong password or missing seed user | Re-run seed script (§9.3) |
| Login 502 / network error from SPA | Gateway not running | `docker compose up -d gateway` |
| SPA API calls fail | Gateway down or proxy misconfigured | Confirm gateway on :8080; check `web/vite.config.ts` |
| CORS error in browser | `CORS_ORIGIN` mismatch | Set gateway `CORS_ORIGIN` to exact SPA origin |
| Cookie not sent | Cross-origin without credentials | Use Vite proxy; ensure `credentials: 'include'` |
| Seed user missing after first run | Volume existed before seed script added | `docker compose exec mongo mongosh demo /scripts/seed-users.js` |
| `npm run build` fails (Node) | Node too old for Vite 5 | Use Node 18+ or current project uses Vite 4 |
| OpenAPI lint fails | Spec syntax or Redocly rules | Read lint output; fix yaml; see `api/redocly.yaml` |

### Useful diagnostic commands

```powershell
docker compose logs -f mongo
docker compose logs -f user-svc
docker compose logs -f gateway
docker compose exec mongo mongosh demo --eval "db.users.find().pretty()"
```

---

## 12. Quick reference commands

| Action | Command |
|--------|---------|
| Start all backend | `docker compose up -d --build` |
| Stop backend | `docker compose down` |
| Reset DB | `docker compose down -v` |
| Rebuild one service | `docker compose up -d --build gateway` |
| Start SPA dev | `cd web && npm run dev` |
| Build SPA | `cd web && npm run build` |
| Validate OpenAPI | `powershell -File scripts/validate-openapi.ps1` |
| Re-seed users | `docker compose exec mongo mongosh demo /scripts/seed-users.js` |
| View status | `docker compose ps` |

---

## 13. Change log (runbook)

| Date | Change |
|------|--------|
| 2026-06-24 | Initial runbook — build / start / deploy / update SOPs for MVP stack |

---

## 14. Document ownership

Update this runbook when:

- Ports, env vars, or compose services change
- New services are added to the stack
- Deploy target changes (e.g. staging/production)
- Smoke test steps change

Keep [`README.md`](../README.md) as the project overview; keep this file as the operator playbook.
