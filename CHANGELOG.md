# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## Famous Football Player Names 🎖️

This project uses famous football player names (A-Z) as release codenames:

| Letter | Player Name | Country/Era | Tag Name |
| ------ | ----------- | ----------- | -------- |
| A | Ademir | Brazil | `ademir` |
| B | Bobby (Moore) | England | `bobby` |
| C | Cafu | Brazil | `cafu` |
| D | (Alfredo) Di Stéfano | Argentina/Spain | `distefano` |
| E | Eusébio | Portugal | `eusebio` |
| F | Franz (Beckenbauer) | Germany | `franz` |
| G | Garrincha | Brazil | `garrincha` |
| H | (Thierry) Henry | France | `henry` |
| I | (Filippo) Inzaghi | Italy | `inzaghi` |
| J | Jairzinho | Brazil | `jairzinho` |
| K | (Roy) Keane | Ireland | `keane` |
| L | (Frank) Lampard | England | `lampard` |
| M | (Diego) Maradona | Argentina | `maradona` |
| N | Nilton (Santos) | Brazil | `nilton` |
| O | (Jay-Jay) Okocha | Nigeria | `okocha` |
| P | Pelé | Brazil | `pele` |
| Q | (Fabio) Quagliarella | Italy | `quagliarella` |
| R | Romário | Brazil | `romario` |
| S | (Paul) Scholes | England | `scholes` |
| T | (Francesco) Totti | Italy | `totti` |
| U | Uwe (Seeler) | Germany | `uwe` |
| V | (Patrick) Vieira | France | `vieira` |
| W | (Ian) Wright | England | `wright` |
| X | Xabi (Alonso) | Spain | `xabi` |
| Y | (Lev) Yashin | USSR | `yashin` |
| Z | Zico | Brazil | `zico` |

---

## [Unreleased]

### Added

- Claude Code skills `change-endpoint`, `change-data`, `upgrade-runtime` (latest
  stable Go in support), and `create-adr` in `.claude/skills/` (#330)
- Path-scoped Claude Code rule `.claude/rules/testing.md`, loaded only when a
  test file is read (#330)
- `permissions.deny` for reading or editing `.env` in `.claude/settings.json`
  (#330)
- `.github/workflows/dependabot-auto-merge.yml`: enables GitHub auto-merge
  (squash) on Dependabot pull requests that are not semver-major updates; the
  required `test` check still gates every merge (#331)
- ADR-0013: Use Player-Themed Semantic Versioning
- ADR-0014: Adopt AI-Assisted Development Workflow
- ADR-0015: Adopt Spec-Driven Development (SDD)

### Changed

- `CLAUDE.md` reordered (Overview, Structure, Coding Guidelines, Commands,
  Agent Mode, Invariants, ADRs, Claude Code) and trimmed to 89 lines; test
  guidance moved to `.claude/rules/testing.md`, Key workflows reduced to skill
  pointers (#330)
- `pre-commit` and `pre-release` moved from `.claude/commands/` to
  `.claude/skills/`; `pre-release` sets `disable-model-invocation: true` and
  runs its checks before the release commit (#330)
- `create-issue` skill points to `.github/ISSUE_TEMPLATE/` and requires
  approval before creating the issue (#330)
- `.github/workflows/dependabot-auto-merge.yml`: auto-merge every Dependabot
  pull request, majors included, once the required `test` check passes;
  drop the `dependabot/fetch-metadata` step (#333)
- `.github/dependabot.yml`: add a release cooldown to every ecosystem, 3 days
  for patch and minor versions and 14 days for majors (#333)
- `.github/dependabot.yml`: weekly schedule; one `gomod-minor-patch` group and
  one `github-actions` group, replacing daily per-package pull requests
  (#331)
- Updated `CLAUDE.md`: added missing directories (`/migrations`, `/swagger`, `/tools`, `/rest`) to the structure map, corrected `/storage` entry, expanded test naming condition/outcome lists, and documented the `embed.FS` migration pattern and `//go:build ignore` seed tools
- Added `go mod tidy` as a sequential pre-build gate in the `/pre-commit` checklist to catch dependency drift before push
- Upgraded Go from `1.25.0` to `1.26.2` in `go.mod`, CI/CD workflows, `Dockerfile`, and all documentation references (#266)
- Consolidated project documentation into `CLAUDE.md` as the single source of truth; deleted `.github/copilot-instructions.md`; updated `README.md` Contributing section to reference `CLAUDE.md` (#272)
- Updated `.coderabbit.yaml`: added pure-Go SQLite constraint to `go.mod` path instruction (ADR-0012), strengthened mock policy in `tests/**/*.go` instruction (ADR-0010), corrected controller HTTP status code list to include 400 and 500, and updated `knowledge_base` file reference to `CLAUDE.md` (#272)

### Fixed

- CodeRabbit steps in `/pre-commit` and `/pre-release` use `coderabbit review
  --uncommitted --agent`; the previous flags are no longer accepted (#330)
- `CLAUDE.md` and `/pre-commit` no longer hardcode a model in the
  `Co-Authored-By` line (#330)

### Removed

- `Commands > Commits` section of `CLAUDE.md`, duplicated by Invariants and
  enforced by commitlint (#330)
- CLAUDE.md Management plugin reference from `CLAUDE.md` (#330)

---

## [2.1.2 - Eusébio] - 2026-04-27

### Added

- `model/player_model.go`: added `binding` struct tags to `Player` for field-level validation via Gin's built-in validator (`go-playground/validator`) — required fields: `firstName`, `lastName`, `dateOfBirth`, `position`, `abbrPosition`, `team`, `league`; range constraint on `squadNumber` (`min=1,max=99`); `omitempty` on `middleName`; `binding:"-"` on `ID` (#257)
- `controller/player_controller.go`: POST and PUT handlers now return `422 Unprocessable Entity` for validation failures and `400 Bad Request` for malformed JSON, distinguished via `errors.As(err, &validator.ValidationErrors{})` (#257)
- `tests/main_test.go`: added `TestRequestPOSTPlayersValidationResponseStatusUnprocessableEntity` and `TestRequestPUTPlayerBySquadNumberValidationResponseStatusUnprocessableEntity` table-driven tests covering missing required fields and out-of-range `squadNumber` (#257)
- `docs/adr/0012-pure-go-sqlite-driver.md`: ADR documenting the migration from the CGO-based `mattn/go-sqlite3` driver to the pure-Go `github.com/glebarez/sqlite` wrapper backed by `modernc.org/sqlite` (#237)

### Changed

- `tests/player_fake.go`: `MakeUnknownPlayer()` now returns a fully populated player so PUT 404-by-lookup tests pass binding validation before reaching the service layer (#257)
- `controller/player_controller.go`: replaced `BindJSON` with `ShouldBindJSON` in Post and Put handlers to take full control over error responses (#257)
- `docs/`: regenerated Swagger docs (`swag init`) to include `@Failure 422 "Unprocessable Entity"` on POST and PUT endpoints (#257)
- `data/player_data.go`: replaced `gorm.io/driver/sqlite` import with `github.com/glebarez/sqlite`; driver swap is a one-line change — `gorm.Open(sqlite.Open(...))` call and DSN formats are unchanged (#237)
- `Dockerfile`: removed `gcc`, `musl-dev`, `sqlite-dev` from the builder stage; set `CGO_ENABLED=0` — builder no longer requires a C toolchain (#237)
- `docs/adr/0011-docker-and-compose-strategy.md`: marked the CGO revisit trigger as resolved, cross-referencing ADR-0012 (#237)

### Removed

- `gorm.io/driver/sqlite` and `github.com/mattn/go-sqlite3` removed from the dependency graph (`go mod tidy`) (#237)
- `CHANGELOG.md`: removed `## How to Release` prose section — release procedure belongs in `RELEASES.md`, not the changelog (#252)

---

## [2.1.1 - Di Stéfano] - 2026-04-12

### Added

- `tests/player_fake.go`: added `MakeUnknownPlayer()` factory — valid UUID absent from the database, for 404-by-lookup scenarios (#244)
- `tests/player_fake.go`: added package-level doc comment defining the three-term data-state vocabulary (`existing`, `nonexistent`, `unknown`) (#244)
- `migrations/00001_create_players_table.sql`: schema migration — creates `players` table with `id TEXT PRIMARY KEY` (UUID string) and unique index on `squadNumber` (#194)
- `migrations/00002_seed_starting11.sql`: seed migration — inserts 11 Starting XI players with deterministic UUID v5 values (#194)
- `migrations/00003_seed_substitutes.sql`: seed migration — inserts 14 Substitute players with deterministic UUID v5 values (#194)
- `migrations/embed.go`: embeds SQL migration files into the binary via `embed.FS` for path-independent deployment (#194)

### Changed

- `tests/player_fake.go`: renamed `MakeNonExistingPlayer` → `MakeNonexistentPlayer` to align with canonical cross-repo spelling (#244)
- `tests/main_test.go`: updated all `MakeNonExistingPlayer()` call sites to `MakeNonexistentPlayer()` (#244)
- `tests/main_test.go`: renamed `TestRequestGETPlayerByIDNonExistingResponseStatusNotFound` → `TestRequestGETPlayerByIDUnknownResponseStatusNotFound`; now uses `MakeUnknownPlayer()` (#244)
- `tests/main_test.go`: renamed `TestRequestPUTPlayerBySquadNumberNonExistingResponseStatusNotFound` → `TestRequestPUTPlayerBySquadNumberUnknownResponseStatusNotFound`; now uses `MakeUnknownPlayer()` (#244)
- `tests/main_test.go`: updated `NonExisting` table sub-cases to `Unknown` for GET/DELETE by squad number, driven by `MakeUnknownPlayer().SquadNumber` (#244)
- `data/player_data.go`: replaced `AutoMigrate` with `goose.SetBaseFS` + `goose.Up` for versioned, reproducible schema and seed management (#194)
- `data/player_data.go`: set `SetMaxOpenConns(1)` and `SetMaxIdleConns(1)` to prevent SQLite write contention under concurrent load (#194)
- `migrations/00001_create_players_table.sql`: changed `dateOfBirth` from `VARCHAR(20)` to `TEXT` (values are 24 chars; PostgreSQL enforces length) and `starting11` from `INTEGER` to `BOOLEAN` for cross-dialect correctness (#194)
- `migrations/00003_seed_substitutes.sql`: corrected team name typos — `Villareal` → `Villarreal`, `Nottingham Forrest` → `Nottingham Forest` (#194)
- `migrations/00002_seed_starting11.sql`, `migrations/00003_seed_substitutes.sql`: tightened Down migrations to delete by explicit UUID instead of broad `WHERE starting11 = 0/1` (#194)
- `tests/main_test.go`: removed `AutoMigrate` + JSON seeding from `TestMain`; the in-memory SQLite DB is now initialized via goose migrations, consistent with production (#194)
- `scripts/entrypoint.sh`: removed pre-seeded DB copy logic; migrations run automatically at app startup (#194)
- `Dockerfile`: removed `storage/hold/` copy; added `migrations/` to builder stage for embed compilation (#194)
- `README.md`: replaced pre-seeded database notes with goose migration commands and updated tech stack table (#194)
- `.gitignore`: added `storage/*.db` and SQLite sidecar patterns (`*.db-wal`, `*.db-shm`, `*.db-journal`) to exclude runtime-generated files (#194)

### Removed

- `storage/players-sqlite3.db`: removed pre-seeded binary database file; replaced by versioned SQL migrations (#194)
- `tests/player_fake.go`: removed `MakePlayersFromJSON()` — superseded by goose migrations as the seeding mechanism (#194)
- `tests/players.json`: removed JSON fixture file — superseded by SQL seed migrations as the authoritative source of player data (#194)

### Fixed

---

## [2.1.0 - Cafu] - 2026-04-04

### Added

- `.sonarcloud.properties`: SonarCloud Automatic Analysis configuration —
  sources, tests, coverage exclusions aligned with `codecov.yml` (#239)
- `.dockerignore`: added `.claude/`, `CLAUDE.md`, `.coderabbit.yaml`,
  `.sonarcloud.properties`, `.sonarlint/`, `CHANGELOG.md`, `README.md`
  (#239)
- `docs/adr/`: 10 Architecture Decision Records documenting key design choices — layered architecture, Gin, GORM, SQLite, UUID v4 primary key, squad number as mutation identifier, single domain struct with dedicated request binding type, full update semantics (PUT / PATCH deferred to #172), in-memory cache strategy, and mixed test strategy (closes #162)
- CD workflow (`go-cd.yml`): added "Verify tag commit is reachable from master" step to `deploy` job — fails early with a descriptive error if the tag's commit is not an ancestor of `origin/master` (closes #231)
- `.claude/commands/prerelease.md`: `/prerelease` slash command implementing a three-phase pre-release checklist — determine next version and player codename, prepare release branch and CHANGELOG, tag and push (closes #233)
- `.claude/commands/precommit.md`: step 1 marked as skippable when CHANGELOG has already been updated as part of release branch preparation (closes #233)

### Changed

- Player dataset normalised to November 2022 World Cup snapshot: Di María `abbrPosition` → `RW`, Mac Allister `team` → Brighton & Hove Albion, Fernández team/league → SL Benfica / Liga Portugal, Messi team/league → Paris Saint-Germain / Ligue 1 (closes #227)
- All player UUIDs migrated to canonical UUID v5 (namespace `f201b13e-c670-473d-885d-e2be219f74c8`, formula `{firstName}-{lastName}`) (closes #227)
- Test fixture for Create/Delete replaced: Paredes (squad 5) → Lo Celso (squad 27) (closes #227)
- `MakeUpdatePlayer()` added to `player_fake.go`: Emiliano Martínez (squad 23) (closes #227)
- DELETE test restructured: Armani (squad 1) → Lo Celso (squad 27) via POST+DELETE pattern (closes #227)
- GET by squad number body assertion retargeted to Messi (squad 10) (closes #227)
- `rest/players.rest` updated: `@newSquadNumber = 27`, `@existingSquadNumber = 23` (closes #227)

### Removed

- `sonar-project.properties`: replaced by `.sonarcloud.properties` for
  SonarCloud Automatic Analysis compatibility (#239)

---

## [2.0.0 - Bobby] - 2026-03-19

### Added

- `GET /players/{id}` now accepts a UUID string (surrogate key) instead of an integer ID
- `tools/seed_001_starting_eleven.go`, `tools/seed_002_substitutes.go`: `//go:build ignore` standalone Go programs to drop, recreate, and reseed the SQLite database using GORM; numbered to mirror the future Goose migration sequence
- `rest/players.rest`: HTTP request file covering health check, POST, GET all, GET by ID, GET by squad number, PUT, and DELETE — compatible with VS Code REST Client (`humao.rest-client`) and JetBrains built-in HTTP Client
- `humao.rest-client` listed in `.vscode/extensions.json` recommended extensions

### Changed

- **BREAKING** `Player.ID` field changed from `int` to `string` to hold a UUID v4; the server always generates the ID on POST — any client-provided value is overwritten
- **BREAKING** `PUT /players/:squadnumber` and `DELETE /players/:squadnumber` now identify players by `squadNumber` (user-facing unique identifier) instead of internal ID; clients must update URLs from `/players/:id` to `/players/:squadnumber`
- **BREAKING** `GET /players/{id}` parameter type changed from integer to UUID string
- `uniqueIndex` GORM tag added to `Player.SquadNumber` — uniqueness is now enforced at DB level, not only in application logic
- Test fixtures (`tests/players.json`) migrated from integer IDs to deterministic UUID v5 strings derived from `squadNumber` using a project-specific namespace
- SQLite database (`storage/players-sqlite3.db`) re-seeded with UUID v4 primary keys to match the new schema
- Updated `codecov.yml` ignore list: replaced `postman-collections/**/*` with `rest/**/*`
- Updated `README.md`: replaced Postman Collection section with HTTP Requests section referencing `rest/players.rest`

### Removed

- Integer auto-increment `id` — the `id` field is now a server-assigned opaque UUID v4 string
- `postman-collections/` directory and Postman collection JSON file

### Fixed

- Eliminated variable shadowing in `Put` and `Delete` handlers: inner `err :=` assignments replaced with `err =` to reuse the outer declaration

### Migration Notes

This release changes the database schema in a **backwards-incompatible** way.
An existing `players-sqlite3.db` with integer primary keys will fail at startup because `AutoMigrate` cannot alter a column type in SQLite.
Re-create the database from scratch using the provided seed scripts:

```bash
# Drop and reseed with starting-eleven players (squad numbers 1–11)
go run tools/seed_001_starting_eleven.go

# Append substitute players (squad numbers 12–23)
go run tools/seed_002_substitutes.go
```

Both scripts use `//go:build ignore` so they are excluded from normal `go build ./...` and `go test ./...` runs.
Run them only when you need to recreate the local SQLite database.

---

## [1.0.0 - Ademir] - 2026-02-06

Initial release. See [README.md](README.md) for complete feature list and documentation.

---

<!-- Template for new releases:

## [X.Y.Z - PLAYER_NAME] - YYYY-MM-DD

### Added
- New features

### Changed
- Changes in existing functionality

### Deprecated
- Soon-to-be removed features

### Removed
- Removed features

### Fixed
- Bug fixes

### Security
- Security vulnerability fixes

-->

---

[unreleased]: https://github.com/nanotaboada/go-samples-gin-restful/compare/v2.1.2-eusebio...HEAD
[2.1.2 - Eusébio]: https://github.com/nanotaboada/go-samples-gin-restful/compare/v2.1.1-distefano...v2.1.2-eusebio
[2.1.1 - Di Stéfano]: https://github.com/nanotaboada/go-samples-gin-restful/compare/v2.1.0-cafu...v2.1.1-distefano
[2.1.0 - Cafu]: https://github.com/nanotaboada/go-samples-gin-restful/compare/v2.0.0-bobby...v2.1.0-cafu
[2.0.0 - Bobby]: https://github.com/nanotaboada/go-samples-gin-restful/compare/v1.0.0-ademir...v2.0.0-bobby
[1.0.0 - Ademir]: https://github.com/nanotaboada/go-samples-gin-restful/releases/tag/v1.0.0-ademir