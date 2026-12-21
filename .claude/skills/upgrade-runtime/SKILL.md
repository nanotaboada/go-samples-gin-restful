---
name: upgrade-runtime
description: Upgrade the Go version or a major dependency, updating every place the version is pinned (go.mod, Dockerfile, CI/CD, docs). Use for Go minor-version upgrades or major module bumps.
---

# Upgrade the runtime

The Go version, dependencies, CI/CD, and Docker are on the "ask before
changing" list: confirm the target version with the user and make sure an
issue exists first.

Go has no LTS line: target the latest stable release still in support (Go
supports the two most recent minor releases). Patch and minor dependency
bumps are handled by Dependabot and do not need this skill. Never change the
`go.mod` module path, and keep the pure-Go SQLite driver (ADR-0012).

## Where the version lives

| File | What to change |
| ---- | -------------- |
| `go.mod` | `go` directive, and every major dependency that needs a new release |
| `go.sum` | regenerate with `go mod tidy` |
| `Dockerfile` | `golang:<version>-alpine<distro>` builder image |
| `.github/workflows/go-ci.yml`, `go-cd.yml` | `GO_VERSION` env value |
| `.coderabbit.yaml` | version mentions in review instructions |
| `README.md` | version mentions in the intro, Tech Stack, and Prerequisites |

## Steps

1. Install the target Go version locally and confirm it with `go version`.
2. Update every file in the table; search for the old version (for example
   `1.26`) to catch anything missed. Do not edit accepted ADRs.
3. For a dependency that moves to a new major module path (`/v2`, `/v3`,
   ...), update every import and the affected APIs before `go mod tidy`, then
   confirm the resolved version with `go list -m <module>`.
4. Read the official release notes for breaking changes; fix
   `go vet ./...`, `go build -v ./...`, and `golangci-lint run` findings.
5. Run the test command from `CLAUDE.md` (Commands).
6. Run `docker compose build` and `docker compose up` to confirm the image
   starts and `GET /health` returns `200`.
7. If the upgrade changes an architectural decision, add an ADR (see the
   `create-adr` skill).
8. Run `/pre-commit`.
