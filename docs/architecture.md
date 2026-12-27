# Ransidble Architecture

Standalone architecture/design document for Ransidble: system structure,
layer rules, lifecycles, API and port contracts, and extension recipes.
Project-wide rules (Go standards, lifecycle commands, agent
workflow/verification gates) live in [`AGENTS.md`](../AGENTS.md); setup
and usage examples live in [`README.md`](../README.md).

Related specs (indexed here and in `AGENTS.md` → Context sources):

- [`docs/specs/project-management-and-versioning.md`](specs/project-management-and-versioning.md)
  — project/versioning API contract.
- [`docs/specs/project-persistence.md`](specs/project-persistence.md) —
  storage-level contract for persisted projects/versions.
- [`docs/specs/task-management-and-execution.md`](specs/task-management-and-execution.md)
  — task lifecycle/execution contract (current behaviour vs planned).
- [`docs/specs/workspace.md`](specs/workspace.md)
  — per-task workspace contract (pinned resolve, materialise, hand-off, cleanup).
- [`docs/specs/executor.md`](specs/executor.md)
  — dispatcher/worker and Ansible runner contract.

## Overview

Ransidble is a lightweight REST API wrapping Ansible for remote playbook
execution, hexagonal architecture in Go:

```
cmd/main.go
  -> handler/cli/            (Cobra root + serve — wiring/DI)
    -> handler/http/         (Echo handlers — driver adapters)
      -> domain/core/service/   (application services)
        -> domain/ports/repository/  (outbound ports)
        -> domain/ports/service/     (inbound ports)
          -> infrastructure/ (driven adapters: persistence, executor, logger, filesystem, tar, unpack)
```

Primary paths (relative to repo root):

- `cmd/main.go` — entrypoint; delegates to the CLI.
- `internal/handler/cli/` — Cobra root + `serve` command; all wiring/DI
  lives in `internal/handler/cli/serve/serve.go`.
- `internal/handler/http/` — Echo handlers (driver adapters).
- `internal/domain/core/service/` — application services implementing the
  inbound ports.
- `internal/domain/ports/{repository,service}/` — outbound/inbound port
  interfaces (plus hand-written testify mocks co-located with them).
- `internal/infrastructure/` — driven adapters implementing the outbound
  ports: persistence, executor, logger, filesystem, tar, unpack.

## Layer Rules

- Handlers depend only on `ports/service`; services only on
  `ports/repository`; infrastructure implements `ports/repository`.
  Driver and driven adapters never depend on each other directly.
- Core (`internal/domain/...`) imports no frameworks (no
  echo/cobra/logrus/viper/afero).
- All wiring happens in `internal/handler/cli/serve/serve.go`.

## Layout

- `internal/configuration` — configuration loading/management.
- `internal/domain/core/{entity,error,mapper,model,service}` — domain
  models, errors, mappers, models, application services.
- `internal/domain/ports/{repository,service}` — port interfaces +
  hand-written testify mocks.
- `internal/handler/{cli,cli/serve,http,http/project,http/task}` —
  driver adapters (CLI + HTTP handlers).
- `internal/infrastructure/{executor,filesystem,logger,persistence,tar,unpack}`
  — driven adapters.
- `test/{fixtures,functional}` — test fixtures and functional tests.
- `api/openapi.yaml` — REST API contract.

## Architectural Principles (generic)

The material in this section is generic hexagonal-architecture guidance
(relocated from the former `AGENTS.md` "Architecture & Project
Structure" section). The examples are illustrative only: where they
differ from the Ransidble-specific sections above and below (Overview,
Layer Rules, Layout, lifecycles, API, ports, recipes), the
Ransidble-specific sections are authoritative for this codebase.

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
    mocks/            # Generated mocks (by mockery) — illustrative; this project uses hand-written mocks co-located with ports, see docs/development.md
  test/               # Additional test data, helpers, integration tests
  go.mod              # Go modules definition
  go.sum              # Go modules checksums
```

## Project Lifecycle

Upload source via `POST /projects/:id/versions/:version` (multipart
`metadata` JSON + `file`); source stored in local storage, metadata in
the project repository. Projects are **versioned**: the local repository
keeps one record-set per project id keyed by version (`latest` =
`entity.FallbackVersion`, plus explicit versions like `v1.0.0`);
`Version` is stamped from the record-set key on read. Task execution
fetches, unpacks into a temp workspace, installs Galaxy deps, runs
ansible-playbook.

See [`docs/specs/project-management-and-versioning.md`](specs/project-management-and-versioning.md)
for the API/contract-level specification and
[`docs/specs/project-persistence.md`](specs/project-persistence.md) for
the storage-level contract.

## Task Lifecycle

`PENDING -> ACCEPTED -> RUNNING -> SUCCESS/FAILED`, dispatcher + worker
pool (`RANSIDBLE_SERVER_WORKER_POOL_SIZE`).

## API

The authoritative REST API contract is
[`api/openapi.yaml`](../api/openapi.yaml); no endpoint list is maintained
here.

## ProjectRepository Port

`Find` (literal version labelled `latest`), `FindV2` (all versions),
`FindVersion(id, version)`,
`FindLatestUploadedVersion(id)` (most recently uploaded: max record
`created_at`, tie-break lexicographically greatest version label; computed
on read and distinct from `Find`, which returns the version literally
labelled `latest`), `FindAll`, `Delete(id)` (whole record-set),
`Store(id, version, project)`,
`SafeStore(id, version, project)` (per-version uniqueness; explicit
version authoritative and synced onto `project.Version`; empty version
defaults to `latest`).

## Key Dependencies

See [`go.mod`](../go.mod) for the authoritative dependency list (and
[`development.md`](development.md) → Frameworks for how the main ones
are used).

## Configuration

Server configuration (variables, defaults, `ransidble.yaml`, precedence)
is documented in
[`README.md`](../README.md#configuring-the-ransidble-server) →
"Configuring The Ransidble Server"; no table is duplicated here.

## Recipes

### Adding an endpoint

Route constant in `internal/handler/http/routes.go`, handler in
`internal/handler/http/<resource>/`, service interface in
`internal/domain/ports/service/`, implementation in
`internal/domain/core/service/<resource>/`, wiring in
`internal/handler/cli/serve/serve.go`.

### Adding a project format

Format constant in `internal/domain/core/entity/project.go`, unpacker in
`internal/infrastructure/unpack/`, register factory in `serve.go`.
