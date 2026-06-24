// Seed demo.users on first MongoDB startup (docker-entrypoint-initdb.d).
// Re-run manually: docker compose exec mongo mongosh demo /scripts/seed-users.js

db = db.getSiblingDB("demo");

db.users.createIndex({ email: 1 }, { unique: true });

const now = new Date();
// bcrypt hash of "demo123" (cost 10)
const hashedPassword =
  "$2b$10$sGrPAJRqfvRXXEInCGBC5uBAUfLXtIfCof9qRfTUkuoI0zsu/lxwC";

const result = db.users.updateOne(
  { email: "admin@demo.com" },
  {
    $setOnInsert: {
      email: "admin@demo.com",
      name: "Demo Admin",
      hashedPassword,
      role: "admin",
      createdAt: now,
      updatedAt: now,
    },
  },
  { upsert: true }
);

if (result.upsertedCount > 0) {
  print("Seeded admin@demo.com");
} else {
  print("admin@demo.com already exists; skipped insert");
}
