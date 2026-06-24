# Database — Users

MongoDB schema for the System Demo MVP.

---

## Connection (docker-compose)

Start MongoDB:

```bash
docker compose up -d mongo
```

| Setting | Value |
|---------|-------|
| Host | `localhost` (from host) or `mongo` (from other containers) |
| Port | `27017` |
| Database | `demo` |
| Collection | `users` |
| URI (host) | `mongodb://localhost:27017/demo` |
| URI (compose network) | `mongodb://mongo:27017/demo` |

Seed runs automatically on first startup via `scripts/seed-users.js`.

---

## Document schema

Collection: `demo.users`

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `_id` | ObjectId | auto | Primary key |
| `email` | string | yes | Unique login email (lowercase recommended) |
| `name` | string | no | Display name |
| `hashedPassword` | string | yes | bcrypt hash; never store plain text |
| `role` | string | yes | `admin` or `operator` (extend later for RBAC) |
| `createdAt` | ISODate | yes | Created timestamp |
| `updatedAt` | ISODate | yes | Last update timestamp |

### Example document (after seed)

```json
{
  "_id": { "$oid": "..." },
  "email": "admin@demo.com",
  "name": "Demo Admin",
  "hashedPassword": "$2a$10$...(bcrypt hash of demo123)",
  "role": "admin",
  "createdAt": { "$date": "2026-01-01T00:00:00.000Z" },
  "updatedAt": { "$date": "2026-01-01T00:00:00.000Z" }
}
```

---

## Indexes

| Index | Fields | Purpose |
|-------|--------|---------|
| unique | `{ email: 1 }` | One account per email |

---

## Seed data

| Email | Password (plain, for demo only) | Role |
|-------|----------------------------------|------|
| `admin@demo.com` | `demo123` | `admin` |

Seeded by `scripts/seed-users.js` (bcrypt cost 10). The plain password is only for local demo documentation.

---

## Which service owns this data?

| Service | Access |
|---------|--------|
| **user-svc** | Read/write `users` |
| **gateway** | No direct DB access; calls user-svc |
| **web (SPA)** | No DB access; calls gateway REST API |

This mirrors iTMS: each microservice owns its database; the gateway aggregates and secures HTTP.

---

## JWT payload (gateway)

After login, the gateway issues an HttpOnly `session` cookie (JWT, HS256). Claims:

| Claim | Example | Purpose |
|-------|---------|---------|
| `sub` | user id | Subject |
| `email` | admin@demo.com | Display / audit |
| `role` | admin | Authorization |
| `exp` | unix timestamp | Expiry (default 8 hours via `SESSION_LIFETIME`) |

Gateway validates JWT on `/api/v1/account/myself` and `/logout`, then fetches fresh user data from user-svc for `/myself`.
