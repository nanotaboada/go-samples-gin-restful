---
paths:
  - "**/*_test.go"
  - "tests/**"
---

# Testing

- **Strategy** (ADR-0010): integration tests through the full
  route → controller → service → data stack against real in-memory SQLite
  (`file::memory:?cache=shared`, migrated by goose in `TestMain`) for all
  happy paths and expected branches. Use `MockPlayerService` only for error
  branches a healthy database cannot trigger (e.g. simulated connection
  failures). If a scenario can run against the real database, it must.
- **Mock pattern**: `MockPlayerService` (`tests/mock_service.go`) uses opt-in
  function fields — set only the `Func` relevant to the scenario; unset
  methods return safe zero-value defaults. Never create a new mock type per
  test.
- **Table-driven** tests for multiple cases; target 80%+ coverage for the
  `service`, `controller`, and `route` packages.
- **Naming**: `TestRequest{METHOD}{Resource}{Condition}Response{Outcome}`
  - Resource: `Players`, `PlayerByID`, `PlayerBySquadNumber`
  - Condition: `Existing`, `NonExisting`, `Unknown`, `InvalidParam`,
    `Mismatch`, `EmptyBody`, `TrailingSlash`, `Validation`, `RetrieveError`,
    `CreateError`, `UpdateError`, `DeleteError`
  - Outcome: `StatusOK`, `StatusCreated`, `StatusNoContent`,
    `StatusBadRequest`, `StatusNotFound`, `StatusConflict`,
    `StatusUnprocessableEntity`, `StatusInternalServerError`, or `Players` /
    `Player` for body assertions
  - Examples: `TestRequestGETPlayerByIDExistingResponseStatusOK`,
    `TestRequestPOSTPlayersEmptyBodyResponseStatusBadRequest`,
    `TestRequestDELETEPlayerByIDDeleteErrorResponseStatusInternalServerError`
- **Godoc**: each `Test*` function opens with:

  ```go
  // TestFuncName tests that a
  // {METHOD} request to {/path} {condition}
  // returns a {outcome}.
  ```

- Test data lives in `tests/player_fake.go`.
