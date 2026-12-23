# Development Guide

Development technicalities for working on Ransidble: Go best
practices/naming, dependency injection, testing, frameworks, the
Makefile lifecycle, Docker image guidance, and references.

The project rules summary and agent workflow/verification gates live in
[`AGENTS.md`](../AGENTS.md); the Ransidble design (layer rules, layout,
lifecycles, API/port contracts, recipes) lives in
[`architecture.md`](architecture.md). This file holds the detail behind
the one-line rules in `AGENTS.md` → Rules.

## General Best Practices

- **Go Modules**: Always use Go modules (`go.mod`, `go.sum`).
- **Code Formatting**: Use `gofmt` and `goimports` to format code. Enforce linting with `golangci-lint` or similar.
- **Naming Conventions**: Follow Go naming conventions:
  - **Interfaces**: Use the `-er` suffix for interface names (e.g., `Reader`, `Writer`, `EventServicer`, `MetricsRecorder`). The name should describe what the implementer does.
  - **Packages**: Use short, lowercase, single-word names without underscores or mixedCaps.
  - **Exported Names**: Use MixedCaps (PascalCase) for exported names.
  - **Unexported Names**: Use mixedCaps (camelCase) for unexported names.
  - **Variable Declarations**: Always declare all variables (e.g., `var foo Bar`) at the top of each function or method, before any logic. This improves readability and maintainability.
- **Error Handling**: Handle errors explicitly. Use wrapped errors with context (`fmt.Errorf("...: %w", err)`).
- **Immutability**: Prefer immutable data structures where possible.
- **Documentation**: Document all exported types, functions, and packages with GoDoc comments.
- **Versioning**: Use semantic versioning for releases.

## Dependency Injection

- **Always use dependency injection**: All components (services, repositories, handlers, etc.) must receive their dependencies via constructor parameters or interfaces. Avoid global state and singletons.
- **Interface-Based Dependencies**: Components should depend on interfaces (ports) defined in `internal/domain/ports/...`, not on concrete implementations. This enables testing with mocks and allows swapping implementations.
- **Wiring**: Wiring lives in `internal/handler/cli/serve/serve.go` (see [`architecture.md`](architecture.md) → Layer Rules), which is responsible for creating concrete implementations and wiring dependencies together.
- **Facilitate testing**: Design code so that dependencies can be easily mocked or stubbed in tests.

## Testing

- **Test Format**: All tests must follow the Arrange-Act-Assert (AAA) pattern for clarity and maintainability.
- **Testify**: Use the [testify](https://github.com/stretchr/testify) library for assertions and mocking.
- **Table-Driven Tests**: Prefer table-driven tests for functions with multiple input/output scenarios.
- **Mocks**: This project uses hand-written `testify` mocks co-located with the port interfaces (e.g., `internal/domain/ports/repository/*_mock.go`). Follow that pattern; do not introduce mockery-generated mocks without prior discussion.
- **Test Coverage**: Ensure tests cover all business logic, edge cases, and error handling paths.

### Example Test (AAA, Table-Driven, Testify)

Illustrative only. The mock below follows this project's hand-written
pattern: a testify mock co-located with the port interface in its
package (e.g. `MockProjectRepository` in
`internal/domain/ports/repository/projectRepository_mock.go`) — there is
no generated `mocks` package.

```go
func TestAddUser(t *testing.T) {
  type testCase struct {
    name    string
    input   User
    wantErr bool
  }
  cases := []testCase{
    {name: "valid user", input: User{Name: "Alice"}, wantErr: false},
    {name: "empty name", input: User{Name: ""}, wantErr: true},
  }
  for _, tc := range cases {
    t.Run(tc.name, func(t *testing.T) {
      // Arrange
      // Hand-written testify mock co-located with the port interface
      // (package repository), per the Mocks rule above.
      repo := repository.NewMockUserRepository()
      svc := NewUserService(repo)
      // Act
      err := svc.AddUser(tc.input)
      // Assert
      if tc.wantErr {
        assert.Error(t, err)
      } else {
        assert.NoError(t, err)
      }
    })
  }
}
```

## Frameworks

### RESTful API
Echo framework is used for building RESTful APIs ([Echo framework](https://github.com/labstack/echo)). Place HTTP handlers and related adapters in `internal/handler/...` (HTTP handlers under `internal/handler/http/...`).

### CLI
Cobra framework is used for building CLI applications ([Cobra framework](https://github.com/spf13/cobra)). Place CLI adapters and commands in the appropriate package under `internal/handler/...` (Cobra commands under `internal/handler/cli/...`).

### Configuration
Viper is used for configuration management ([Viper](https://github.com/spf13/viper)).

### Instrumentation
Prometheus Go client library is used for server instrumentation ([Prometheus Go client](https://prometheus.io/docs/guides/go-application/)).

### Testing
Testify library is used for testing ([testify](https://github.com/stretchr/testify)).

### Logger
Logrus is used for logging ([logrus](https://github.com/sirupsen/logrus)).


## Managing life cycle of the solution

There is a Makefile at the root of the project that manages the development
lifecycle (build tooling image, tests, static analysis, server). **All
lifecycle execution happens inside Docker via Make** — every
development-lifecycle action (build, unit/functional tests,
vet/lint/static analysis, OpenAPI validation, serving) MUST run inside
Docker through a Makefile target, so environment and versions stay
consistent (`.env` provides e.g. `GOLANG_VERSION`). In particular:
`unit-tests`/`functional-test` run `go test` inside a
`golang:${GOLANG_VERSION}-alpine` container via `docker run`; `vet`/`golint`
run via the `ci` Docker Compose service (`docker compose run ci …`);
`validate-openapi` runs in a `swagger-cli` container; and `serve` runs via
Docker Compose. Do not run raw `go …` or `docker …` commands on the host,
even for quick iteration; use the corresponding Make target (or add a
narrowly-scoped Make target only if a genuinely new need arises, with a
`##` help comment). Always confirm with `make unit-tests` before handing
work back.

Real targets (run `make help` for the authoritative list):

- `make help`: Lists available targets (default goal).
- `make unit-tests`: Unit tests, `go test -count=1 -cover ./internal/...` in a `golang:${GOLANG_VERSION}-alpine` container.
- `make functional-test`: Functional/end-to-end tests in `./test/functional/...`.
- `make validate-openapi`: Validates `api/openapi.yaml`.
- `make tests`: `unit-tests` + `functional-test` + `validate-openapi`.
- `make static-analysis`: `vet` + `golint` (via the `ci` Docker Compose service).
- `make vet`: `go vet ./internal/...`.
- `make golint`: `golint ./internal/...`.
- `make serve`: Starts the dev server via Docker Compose (published on `0.0.0.0:8080` by default).
- Project/task convenience targets: `create-projects`, `create-project-<n>_<m>`, `delete-project-<n>`, `list-projects`, `run-task-<n>`, `get-task` (requires `TASK_ID`).

Do not reference targets that do not exist (there is no `make build`,
`make test`, `make lint` or `make staticheck` in this project).

To ensure `make help` is always up to date, add `##` comments to each target
in the Makefile. The Makefile always configures commands to not show the
command being executed, using `@` before each command.

## Defining Docker Images

When you need to define a Docker image for your Go application, follow these best practices:

- **Use Multi-Stage Builds**: Use multi-stage builds to separate the build environment from the runtime environment. This keeps the final image small and secure.
- **Use Official Go Image for Building**: Use the official Go Docker image for the build stage to ensure a consistent and reliable build environment.
- **Use a Minimal Base Image for Runtime**: Use a minimal base image like `scratch` or a `distroless` image for the runtime stage to reduce the attack surface.
- **Use Arguments for the Components**: On the Docker image use build arguments to specify the Golang version.
- **Health Checks**: Define health checks to monitor the application's health.

```Dockerfile
# Build stage
ARG golang_version=1.25
FROM golang:${golang_version}-alpine AS builder
WORKDIR /usr/src/app
RUN apk add --no-cache make build-base
COPY go.mod ./
COPY go.sum ./
RUN go mod download && go mod verify

COPY . .
RUN go vet -v
RUN go test -v ./internal/...

RUN go build -ldflags "-s -w" -trimpath -v -o /usr/local/bin/app ./cmd/app.go

# Runtime stage
FROM gcr.io/distroless/base-debian12
WORKDIR /
COPY --from=builder /usr/local/bin/app /
USER nonroot:nonroot
HEALTHCHECK --interval=30s --timeout=3s CMD wget -qO- http://localhost:8080/health || exit 1
CMD ["/app"]
EXPOSE 8080
```

## References

- [golang-standards/project-layout](https://github.com/golang-standards/project-layout)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments)
- [Domain-Driven Design Reference](https://domainlanguage.com/ddd/reference/)
- [mockery](https://github.com/vektra/mockery)
- [testify](https://github.com/stretchr/testify)
