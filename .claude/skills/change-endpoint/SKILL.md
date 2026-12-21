---
name: change-endpoint
description: Add a new endpoint or change an existing one (route, HTTP status codes, request/response shape) end to end across model, service, controller, route, caching, Swagger, tests, and docs. Use for any API behavior change in this project.
---

# Change an endpoint

The API contract (endpoints, status codes, response shapes) is an invariant:
confirm the change with the user and make sure an issue exists before editing.

Paths below are repository-root paths.

1. **Model** — update `model/player_model.go` only if the shape changes; a
   schema change also needs the `change-data` skill.
2. **Service** — add the method to the `PlayerService` interface and
   `playerService` in `service/player_service.go` (GORM), and to
   `MockPlayerService` in `tests/mock_service.go` as an opt-in `Func` field.
3. **Controller** — add the handler to `controller/player_controller.go`:
   bind and validate the request, call one service method, map errors to
   status codes. Add the Swagger comment block (`@Summary`, `@Param`,
   `@Success`, `@Failure` for every status, `@Router`).
4. **Route** — add the path constant to `route/path.go` and register it in
   `route/player_route.go`: GET handlers are wrapped with `cache.CachePage`,
   mutating handlers with `ClearCache`. `ClearCache` only deletes the
   collection and squad-number keys: a new cached GET path needs its key added
   there, plus a test that caches the response, mutates, and checks the next
   GET is fresh. Mutations use the squad number, never the UUID.
5. **Swagger** — run `swag init` to regenerate `docs/` (never edit it by
   hand).
6. **Tests** — add cases to `tests/main_test.go` (conventions load from
   `.claude/rules/testing.md`).
7. **Docs** — update `rest/players.rest` and the endpoint table in
   `README.md`; add an ADR (see the `create-adr` skill) if the change alters
   an accepted decision such as status codes, PUT semantics, or the mutation
   key.
8. Run `/pre-commit`.
