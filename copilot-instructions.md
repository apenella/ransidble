---
applyTo: "cmd/**/*.go,internal/**/*.go,pkg/**/*.go,domain/**/*.go,application/**/*.go,infrastructure/**/*.go,interfaces/**/*.go,test/**/*.go"
---

# Go Application Standards

> **Role of this file:** always-on, project-wide Go standards (loaded via
> `instructions` in `.opencode/opencode.json` and via the `applyTo` frontmatter
> above). It is *not* task-specific knowledge. Division of responsibilities:
> - **This file** — generic Go standards that apply to every change.
> - **Skills** (`~/.config/opencode/skills/*`, global) — reusable expertise
>   loaded on demand for a task (see the agent's "Skills" section). Do not copy
>   skill content into this file or into agents.
> - **Agent** (`.opencode/agents/ransidble-developer.md`) — the Ransidble
>   developer role: project layout, domain specifics, permissions, and which
>   skills to load. It is the single definition of that agent; do not duplicate
>   it in `opencode.json`.

## Architecture & Project Structure

- **Use Case Folders**: For each domain service, use case, HTTP handler, or CLI command, create a dedicated folder named after the use case or command. For example, domain services for events go in `core/services/event`, HTTP handlers for events go in `handlers/http/event`, and CLI commands go in `handlers/cli/serve` (or similar). This ensures modularity, clarity, and maintainability.

- **Hexagonal (Ports-and-Adapters) / Clean Architecture**: Follow the principles of hexagonal architecture ([Wikipedia](https://en.wikipedia.org/wiki/Hexagonal_architecture_(software))) to separate core business logic from external concerns using ports and adapters.
  - **Dependency Direction**: Dependencies must flow inward: `Handlers → Core/Ports ← Infrastructure`. Driver adapters (handlers) and driven adapters (infrastructure) should never depend on each other directly; both depend on core ports (interfaces).
  - **Ports as Contracts**: Define all external interactions as interfaces (ports) in `core/ports`. Both handlers and infrastructure implement or consume these interfaces.
  - **No Framework in Core**: The core domain and services must remain framework-agnostic. Echo, Prometheus, or any other framework-specific code belongs only in handlers or infrastructure layers.
- **Project Layout**: Use a structure inspired by both [golang-standards/project-layout](https://github.com/golang-standards/project-layout) and hexagonal architecture:

```
├── cmd
├── pkg
└── internal
    ├── configuration
    ├── core
    │   ├── domain
    │   │   ├── game.go
    │   │   └── board.go
    │   ├── ports
    │   │   ├── repositories.go
    │   │   └── services.go
    │   └── services
    │       └── event
    │           └── service.go
    ├── handlers
    │   ├── cli
    │   │   ├── serve
    │   │   └── application.go
    │   └── http
    │       └── event
    │           └── event.go
    │       └── server.go
    └── infrastructure
```
- **configuration**: Configuration loading and management code is placed in `./internal/configuration`.
- **core**: All core components (services, domain, and ports) are placed in `./internal/core`.
  - **domain**: Domain models (Go structs for each entity) are in `./internal/core/domain` and can be used across the application.
  - **ports**: Interfaces for communication with actors are in `./internal/core/ports`. This includes both inbound ports (implemented by services) and outbound ports (implemented by infrastructure).
  - **services**: Entry points to the core, each implementing the corresponding port, are in packages under `./internal/core/services`.
- **driver adapters**: All driver adapters (e.g., HTTP handlers, CLI commands) are in packages under `./internal/handlers`. These depend on core ports, never on infrastructure directly.
- **driven adapters**: All driven adapters (e.g., DB, external APIs, instrumentation) are in packages under `./internal/infrastructure`. These implement outbound ports defined in core.
  - **services**: Entry points to the core, each implementing the corresponding port, are in packages under `./internal/core/services`.
- **driver adapters**: All driver adapters (e.g., HTTP handlers) are in packages under `./internal/handlers`.
- **driven adapters**: All driven adapters (e.g., DB, external APIs) are in packages under `./internal/infrastructure`. 

### Application Entrypoints & CLI Structure

- **Separate Entrypoints**: The server and client applications must each have their own main entrypoint files (e.g., `cmd/server/main.go` and `cmd/client/main.go`). This ensures clear separation of concerns and allows independent development and deployment of server and client logic.
- **Modular CLI**: The CLI for each application should be implemented using the Cobra framework, with the root command and subcommands defined in dedicated packages (e.g., `internal/handlers/cli/server/root.go` and `internal/handlers/cli/server/serve.go`). The main entrypoint should import and assemble these commands, keeping CLI logic modular and maintainable.

### Example Hexagonal Structure

```
myapp/
  api/                # API definitions (OpenAPI/Swagger files, gRPC proto files)
  cmd/                # Main application entrypoint (main.go)
  pkg/                # Public libraries (if any, for external use)
  internal/
    configuration/    # Configuration loading and management
    core/             # Core business logic
      domain/         # Domain models (entities, value objects)
      ports/          # Interfaces (ports) for communication with actors
      services/       # Application services implementing ports
    handlers/         # Driver adapters (HTTP handlers, CLI, etc.)
    infrastructure/   # Driven adapters (DB, external APIs, repository implementations)
    mocks/            # Generated mocks (by mockery)
  test/               # Additional test data, helpers, integration tests
  go.mod              # Go modules definition
  go.sum              # Go modules checksums
```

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
- **Interface-Based Dependencies**: Components should depend on interfaces (ports) defined in `core/ports`, not on concrete implementations. This enables testing with mocks and allows swapping implementations.
- **Wiring in Main/Server**: The application entrypoint (e.g., `cmd/server/main.go` or `handlers/http/server.go`) is responsible for creating concrete implementations and wiring dependencies together.
- **Facilitate testing**: Design code so that dependencies can be easily mocked or stubbed in tests.

## Testing

- **Test Format**: All tests must follow the Arrange-Act-Assert (AAA) pattern for clarity and maintainability.
- **Testify**: Use the [testify](https://github.com/stretchr/testify) library for assertions and mocking.
- **Table-Driven Tests**: Prefer table-driven tests for functions with multiple input/output scenarios.
- **Mocks**: This project uses hand-written `testify` mocks co-located with the port interfaces (e.g., `internal/domain/ports/repository/*_mock.go`). Follow that pattern; do not introduce mockery-generated mocks without prior discussion.
- **Test Coverage**: Ensure tests cover all business logic, edge cases, and error handling paths.

### Example Test (AAA, Table-Driven, Testify)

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
      repo := new(mocks.UserRepository)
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
Echo framework is used for building RESTful APIs ([Echo framework](https://github.com/labstack/echo)). Place HTTP handlers and related adapters in the `internal/handlers` directory.

### CLI
Cobra framework is used for building CLI applications ([Cobra framework](https://github.com/spf13/cobra)). Place CLI adapters and commands in the appropriate package under `internal/handlers` or a dedicated CLI directory if needed.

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
lifecycle (build tooling image, tests, static analysis, server). **Use the
Makefile targets for local development** instead of raw `go`/`docker`
commands, so environment and versions stay consistent (`.env` provides e.g.
`GOLANG_VERSION`). Direct `go test ./internal/...` is only for quick targeted
iteration; always confirm with `make unit-tests` before handing work back.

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

## Ransidble Project Context

Shared project facts for all Ransidble agents (single source; do not copy
into agent files). Ransidble is a lightweight REST API wrapping Ansible for
remote playbook execution, hexagonal architecture in Go:

```
cmd/main.go
  -> handler/cli/            (Cobra root + serve — wiring/DI)
    -> handler/http/         (Echo handlers — driver adapters)
      -> domain/core/service/   (application services)
        -> domain/ports/repository/  (outbound ports)
        -> domain/ports/service/     (inbound ports)
          -> infrastructure/ (driven adapters: persistence, executor, logger, filesystem, tar, unpack)
```

- **Layer rules**: handlers depend only on `ports/service`; services only on
  `ports/repository`; infrastructure implements `ports/repository`. Core
  imports no frameworks (no echo/cobra/logrus/viper/afero). All wiring in
  `internal/handler/cli/serve/serve.go`.
- **Layout**: `internal/configuration`, `internal/domain/core/{entity,error,mapper,model,service}`,
  `internal/domain/ports/{repository,service}` (interfaces + hand-written
  testify mocks), `internal/handler/{cli,cli/serve,http,http/project,http/task}`,
  `internal/infrastructure/{executor,filesystem,logger,persistence,tar,unpack}`,
  `test/{fixtures,functional}`, `api/openapi.yaml`.
- **Project lifecycle**: upload source via `POST /projects/:id/versions/:version` (multipart
  `metadata` JSON + `file`); source stored in local storage, metadata in the
  project repository. Projects are **versioned**: the local repository keeps
  one record-set per project id keyed by version (`latest` =
  `entity.FallbackVersion`, plus explicit versions like `v1.0.0`); `Version`
  is stamped from the record-set key on read. Task execution fetches,
  unpacks into a temp workspace, installs Galaxy deps, runs ansible-playbook.
- **Task lifecycle**: `PENDING -> ACCEPTED -> RUNNING -> SUCCESS/FAILED`,
  dispatcher + worker pool (`RANSIDBLE_SERVER_WORKER_POOL_SIZE`).
- **API**: `GET /projects`, `GET /projects/:id`, `POST /projects/:id/versions/:version`,
  `DELETE /projects/:id`, `POST /tasks/ansible-playbook/:project_id`,
  `GET /tasks/:id` (see `api/openapi.yaml`).
- **ProjectRepository port**: `Find` (latest), `FindV2` (all versions),
  `FindVersion(id, version)`, `FindAll`, `Delete(id)` (whole record-set),
  `Store(id, version, project)`, `SafeStore(id, version, project)`
  (per-version uniqueness; explicit version authoritative and synced onto
  `project.Version`; empty version defaults to `latest`).
- **Key deps**: echo, cobra, viper, logrus, afero, testify,
  go-playground/validator, go-ansible, google/uuid.
- **Config**: `RANSIDBLE_*` env vars (precedence) or `ransidble.yaml` in CWD;
  default listen `:8080` (Makefile `serve` publishes host 8080).
- **Adding an endpoint**: route constant in `internal/handler/http/routes.go`,
  handler in `internal/handler/http/<resource>/`, service interface in
  `internal/domain/ports/service/`, implementation in
  `internal/domain/core/service/<resource>/`, wiring in
  `internal/handler/cli/serve/serve.go`.
- **Adding a project format**: format constant in
  `internal/domain/core/entity/project.go`, unpacker in
  `internal/infrastructure/unpack/`, register factory in `serve.go`.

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