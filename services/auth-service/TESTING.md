# Testing Strategy

## 1. Testing by layers

Keep tests close to the layer they validate:

- `internal/security`: pure unit tests for JWT and bcrypt helpers.
- `internal/services`: use-case tests with in-memory fakes for repositories.
- `internal/config`: small tests for env parsing and validation.
- `internal/handlers` and `internal/repositories/postgres`: leave for later as integration-style tests.

Rule of thumb: test business rules in the service layer, not in HTTP or database code.

## 2. Current unit-test base

Already covered in this service:

- JWT generation, parsing, refresh token hashing.
- Password hashing and comparison with bcrypt.
- Basic auth input validation and email normalization.

This is the right starting point for clean architecture because the core rules stay independent from Gin and PostgreSQL.

## 3. Recommended Go test structure

Prefer table-driven tests with subtests:

```go
tests := []struct {
    name string
    ...
}{...}

for _, tt := range tests {
    tt := tt
    t.Run(tt.name, func(t *testing.T) {
        t.Parallel()
        ...
    })
}
```

Use `package x` for white-box unit tests when you need access to unexported helpers. Use `package x_test` when you want to validate the public API only.

## 4. How to organize `*_test.go`

Keep tests colocated with the code they validate:

- `internal/security/jwt_test.go`
- `internal/security/password_test.go`
- `internal/services/validation_test.go`
- `internal/services/auth_service_test.go`

Suggested grouping:

- one file per production file or behavior cluster.
- one test file per package if the package is small.
- fakes in the same package as the tests when they are only used there.

Avoid a separate `tests/` folder for unit tests; it usually adds indirection without value.

## 5. Coverage

Run all tests with coverage:

```bash
go test ./... -coverprofile=coverage.out
go tool cover -func=coverage.out
go tool cover -html=coverage.out -o coverage.html
```

Use `coverage.html` only when you need to inspect gaps locally.

## 6. CI/CD preparation

For CI, keep it simple:

1. Run `go test ./...`.
2. Run `go test ./... -coverprofile=coverage.out -covermode=atomic`.
3. Fail the pipeline if tests fail.
4. Optionally enforce a minimum coverage threshold later.

For future integration tests:

- keep unit tests fast and hermetic.
- use in-memory fakes for service tests.
- isolate Postgres tests behind a separate job or build tag.
- avoid network and time dependencies unless they are explicitly under test.

## 7. Practical rule set

- Test behavior, not implementation details.
- Prefer deterministic inputs.
- Keep assertions narrow and readable.
- Use helpers/fakes instead of mocks unless the interaction is complex.
- Add tests when a bug is fixed, not only when a feature is added.
