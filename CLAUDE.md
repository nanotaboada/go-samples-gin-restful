# CLAUDE.md

## Overview

REST API for managing football players built with Go and Gin Web Framework. Implements CRUD operations with SQLite + GORM, goose migrations, in-memory caching, and Swagger documentation.

## Structure

**Layer rule**: `Routes → Controllers → Services → Data`. Never skip a layer. Controllers must not contain business logic.

**Migrations**: `migrations/embed.go` embeds all `.sql` files into the binary (`//go:embed *.sql`) and `data.Connect` applies them at startup; no migration files are needed on the filesystem at runtime. Scripts in `tools/` use `//go:build ignore` and are excluded from normal builds.

## Coding Guidelines

- **Pointers**: Use pointers for structs in function signatures to avoid copying
- **Logging**: Standard `log` package (structured `slog` for new code)
- **Tests**: integration tests against real in-memory SQLite; mock only for unreachable error branches (conventions load from `.claude/rules/testing.md`)
- **Avoid**: ignoring errors, `panic` in library code, global mutable state, `interface{}` without type assertions, complex goroutines for simple CRUD

## Commands

```bash
go run .            # starts on port 9000 (STORAGE_PATH overrides ./storage/players-sqlite3.db)
go test -v ./... -coverpkg=github.com/nanotaboada/go-samples-gin-restful/service,github.com/nanotaboada/go-samples-gin-restful/controller,github.com/nanotaboada/go-samples-gin-restful/route -covermode=atomic -coverprofile=coverage.out
swag init           # regenerate Swagger docs in docs/
```

Docker Compose sets `STORAGE_PATH=/storage/players-sqlite3.db` (persistent volume) and `GIN_MODE=release`. Run `/pre-commit` for the full checklist before proposing a commit.

**Releases**: tags follow `v{SEMVER}-{PLAYER}` (e.g. `v2.0.0-bobby`). The CD workflow validates the player name against the 26-name list in `CHANGELOG.md` and rejects unknown names. Never suggest a release tag without confirming the player name is in that list.

## Agent Mode

### Proceed freely

- Route handlers and controllers
- Service layer logic and validation
- Unit and integration tests
- Refactoring within controller/service layers
- Documentation updates and bug fixes
- Utility functions and helpers

### Ask before changing

- Database schema (`Player` struct fields) and migrations
- Dependencies (`go.mod`) and the Go version
- CI/CD configuration (`.github/workflows/`)
- Docker setup
- Gin middleware or router configuration
- HTTP status codes or error response formats
- Package organization

### Never modify

- `.env` files
- `go.mod` module path
- Port configuration (9000)
- Database type (SQLite)
- Auto-generated Swagger docs in `/docs` (run `swag init` instead)

### Creating Issues

This project uses Spec-Driven Development (SDD): discuss in Plan mode first, create a GitHub Issue as the spec artifact, then implement. Always offer to draft an issue before writing code. See the `create-issue` skill.

### Key workflows

- **Add or change an endpoint**: `change-endpoint` skill
- **Change the schema or seed data**: `change-data` skill
- **Upgrade Go or a major dependency**: `upgrade-runtime` skill
- **Record an architectural decision**: `create-adr` skill

**After completing work**: Propose a branch name (e.g. `feat/123-add-player-stats`) and a commit message following Conventional Commits, ending with the `Co-Authored-By` line Claude Code provides for the model in use. Do not create a branch, commit, or push until the user explicitly approves.

## Invariants (never change without explicit discussion)

- **Port**: 9000
- **API contract**: endpoints, HTTP status codes, and response shapes are fixed; do not change them without explicit discussion
- **Commit format**: `type(scope): description (#issue)` — max 80 chars
- **Conventional Commits types**: `feat` `fix` `chore` `docs` `test` `refactor` `ci` `perf`
- **CHANGELOG.md** `[Unreleased]` section must be updated before every commit that has a backing GitHub issue; changes with no issue behind them don't need an entry

## Architecture Decision Records

Significant architectural decisions are documented in `docs/adr/` (ADR-0001–ADR-0015). Load these before proposing structural changes. When a proposal would change an accepted decision, create a new ADR rather than editing the existing one (see the `create-adr` skill).

## Claude Code

- Run `/pre-commit` to execute the full pre-commit checklist for this project.
- Run `/pre-release` to prepare and tag a release (user-invoked only).
