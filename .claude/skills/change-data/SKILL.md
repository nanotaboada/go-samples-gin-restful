---
name: change-data
description: Change the database schema or seed data through a new goose migration, keeping the Player struct, GORM queries, handlers, and tests in sync. Use for any column, table, or seeded-player change.
---

# Change the schema or seed data

The schema is on the "ask before changing" list: confirm the change with the
user and make sure an issue exists first.

Run every command from the repository root. Migrations in `migrations/` are
SQL files embedded into the binary by `migrations/embed.go`
(`//go:embed *.sql`) and applied by `data.Connect` at startup; never edit a
merged migration — add a new one. Scripts in `tools/` are legacy seed tools
(`//go:build ignore`); do not extend them.

## Schema change

1. Update the `Player` struct in `model/player_model.go` (GORM and JSON tags).
2. Add `migrations/NNNNN_short_description.sql` (next 5-digit zero-padded
   number) with `-- +goose Up` and `-- +goose Down` sections.
3. Update GORM queries in `service/player_service.go` and the handlers in
   `controller/player_controller.go`; run `swag init` if the shape changes
   (an API contract change: see the `change-endpoint` skill).
4. Update `tests/player_fake.go` and test assertions.

## Seed data change

1. Add a new migration that inserts, updates, or deletes rows, following
   `migrations/00002_seed_starting11.sql`; seeded players use fixed UUIDs.
2. `-- +goose Down` reverses each operation, targeted by UUID: delete inserted
   rows, restore the previous values of updated rows, and re-insert deleted
   rows.
3. Update `tests/player_fake.go` and any test that references a seeded UUID
   or squad number.

## Breaking changes

A column type change or column removal also requires updating the seed
migrations. Flag it explicitly and warn that existing databases must be
recreated: `goose -dir migrations sqlite3 ./storage/players-sqlite3.db down`
then `up`, or `docker compose down -v`.

## Finish

1. Run `go test ./...`; tests apply every migration to in-memory SQLite.
2. Verify `down` and `up` on a throwaway database, without touching
   `storage/players-sqlite3.db`. Without a local `goose` binary, replace
   `goose` with `go run github.com/pressly/goose/v3/cmd/goose@<version>`,
   using the goose version in `go.mod`:

   ```bash
   DB=$(mktemp -d)/players-sqlite3.db
   goose -dir migrations sqlite3 "$DB" up
   goose -dir migrations sqlite3 "$DB" down
   goose -dir migrations sqlite3 "$DB" up
   ```

3. Run `/pre-commit`.
