# Go Application Standards

> **Role of this file:** project-wide rules always loaded by OpenCode (via
> `instructions` in `.opencode/opencode.json`). It is a lean entrypoint —
> rules summary, how to work, and a documentation map — *not* task-specific
> knowledge and not the home of technical detail. Division of
> responsibilities:
> - **This file (`AGENTS.md`)** — concise non-negotiables, agent
>   workflow/verification gates, and pointers to the detail.
> - **Project design/specs** — `docs/` (see Context sources below):
>   [`docs/architecture.md`](docs/architecture.md) for the system design
>   (incl. generic architectural principles and the Ransidble-specific
>   layer rules/layout/recipes),
>   [`docs/development.md`](docs/development.md) for development
>   technicalities (Go best practices, dependency injection, testing,
>   frameworks, Makefile lifecycle, Docker images, references), and
>   `docs/specs/*.md` for feature specs. Project facts live in `docs/`;
>   do not duplicate them into agent files.
> - **Skills** (`~/.config/opencode/skills/*`, global) — reusable expertise
>   loaded on demand for a task (see the agent's "Skills" section). Do not
>   copy skill content into this file or into agents.
> - **Agents** (`~/.config/opencode/agents/*`, global) — generic,
>   project-agnostic roles (`default_*` / `golang_*`). They instruct the
>   model to read project facts/commands from this file and `docs/`; they
>   do not carry project-specific content and are not duplicated in this
>   repo.

## Agent Workflow & Verification

Work is orchestrated by the global `default_lead` agent through five
phases; small well-understood fixes may use lightweight mode
(developer → reviewer, with a one-line justification):

1. **Understand** — inspect repo/dependencies/architecture/implementation
   (`default_analyst` / explore): goal, current behaviour, domain rules,
   testable acceptance criteria, open questions, out-of-scope.
2. **Plan** — files to modify, ordered steps, risks, tests
   (`golang_architect` design, then `default_qa` test plan).
3. **Execute** — one logical piece at a time (`golang_developer`), keeping
   the build green between steps and implementing the QA test plan.
4. **Verify** — tests/lint/typecheck/integration via the Docker-backed
   Makefile targets documented in [`docs/development.md`](docs/development.md)
   (Makefile lifecycle section; run `make help` for the authoritative
   target list) (`default_qa` pass 2, per-criterion verdict).
5. **Review** — diff inspection, regressions, limitations
   (`golang_reviewer`): approve / request-changes.

**Hard gate — mandatory verification evidence.** Developer, QA, and
reviewer outputs and the lead's final report MUST include: **Files
changed** · **Tests executed (exact commands)** · **Test results** ·
**Known limitations** · **Important design decisions**. "It works"
without evidence is rejected / request-changes. State explicitly what
was not run and why; never claim a command passed that was not run
(e.g. docs/config-only changes: `make unit-tests` / static analysis are
not applicable — say so instead of claiming they passed).

**Model fallback.** Primary model = agent's pinned `model:` if defined
(e.g. `ransidble-human-validation`: `openrouter/openrouter/free`), else the
session model — don't assume generic agents pin one. If the primary is
unavailable/rate-limited (e.g. OpenRouter `free-models-per-day`, quota), retry
that run with an available OpenRouter free model instead of failing/blocking.
Discover, don't hardcode a list: `opencode models` filtered to
`openrouter/...:free` plus `openrouter/openrouter/free` (prefer it first; if
exhausted, another available `:free` model fit for tool-calling subagents).
Fallback is a per-run override only — never edit pins/definitions for a
temporary quota; if used, the report MUST name the actual model as a fallback.

Final reports use: **What was built** / **Changes explained** (every
struct/method/function, or for non-code every file/section, with
rationale) / **Verification** / **Deviations & open items**.

## Context Sources

Harness context map — where to look for what (read in this order):

- `AGENTS.md` (this file) — rules summary, workflow/verification gates,
  and this documentation map.
- [`docs/architecture.md`](docs/architecture.md) + `docs/specs/*.md` —
  design: system structure, layer rules, lifecycles, API/port contracts
  ([`docs/specs/project-management-and-versioning.md`](docs/specs/project-management-and-versioning.md),
  [`docs/specs/project-persistence.md`](docs/specs/project-persistence.md)).
  Its "Architectural Principles (generic)" section holds the generic
  hexagonal/layout/entrypoint material; Ransidble-specific rules are the
  surrounding sections.
- [`docs/development.md`](docs/development.md) — development
  technicalities: Go best practices/naming, dependency injection,
  testing (incl. AAA example), frameworks, the full Makefile lifecycle
  target list, Docker image guidance (incl. example), references.
- `README.md` — setup/usage: configuration, starting the server, REST
  examples (documented user flows).
- Tests (`internal/**/*_test.go`, `test/functional/...`) — expected
  behaviour, executable form.
- Git history (`git log` / `git blame`) — past decisions and rationale.
- Global skills (`~/.config/opencode/skills/`) — reusable expertise loaded
  on demand (software analysis, Go architecture/code/developer/Docker,
  QA).
- Global agents (`~/.config/opencode/agents/`) — generic roles:
  `default_lead`, `default_analyst`, `default_qa`,
  `default_human_validation`, `golang_architect`, `golang_developer`,
  `golang_reviewer` — per-machine, not versioned in this repo; a fresh
  clone must recreate/copy them. Plus the project-specific
  `ransidble-human-validation` agent in `.opencode/agents/` for Ransidble
  user flows. The instructions in
  `.opencode/agents/ransidble-human-validation.md` MUST be kept updated
  and aligned with the project as it progresses — whenever documented
  user flows, API endpoints, server configuration/startup, fixtures, or
  expected outputs change, update that agent file in the same change.

## Rules

Concise non-negotiables only; details live in the linked docs.

- **Architecture:** hexagonal, dependencies inward
  (`Handlers → Core/Ports ← Infrastructure`), no framework in core,
  use-case folders → [`docs/architecture.md`](docs/architecture.md)
  (incl. Ransidble layer rules/layout/recipes).
- **Code:** `gofmt`/`goimports`, MixedCaps exported / mixedCaps
  unexported, variables declared at the top of the function, wrapped
  errors (`fmt.Errorf("...: %w", err)`), GoDoc on exported names,
  semantic versioning → [`docs/development.md`](docs/development.md).
- **Dependency injection:** constructor/interface injection, wiring in
  the entrypoint/serve command, no globals/singletons →
  [`docs/development.md`](docs/development.md).
- **Testing:** AAA (Arrange-Act-Assert), testify, table-driven tests,
  hand-written mocks co-located with the ports →
  [`docs/development.md`](docs/development.md).
- **Lifecycle (Docker via Make only):** every development-lifecycle
  action (build, unit/functional tests, vet/lint/static analysis,
  OpenAPI validation, serving) MUST run inside Docker through a Makefile
  target — never raw `go …` or `docker …` commands on the host (run
  `make help` for the target list; never invent targets), confirm with
  `make unit-tests` before handback →
  [`docs/development.md`](docs/development.md).
- **Docker:** multi-stage builds, official Go builder image, minimal
  runtime image, `golang_version` build argument, healthcheck →
  [`docs/development.md`](docs/development.md).

## Observability (phase 2, deferred)

No observability database is implemented now. Phase 1 is the mandatory
verification evidence per task (above) plus OpenCode's own session store.
Revisit a JSONL/SQLite store only if cross-run queries over past tasks
are needed — until then, evidence reports are the record.

## Ransidble Project Context (summary)

Ransidble is a lightweight REST API wrapping Ansible for remote playbook
execution, hexagonal architecture in Go
(`cmd/main.go` → CLI wiring → HTTP handlers → application services →
ports → infrastructure adapters).

The full project facts that used to live here — flow diagram, layer
rules, layout, project lifecycle/versioning, task lifecycle, API
endpoints, the `ProjectRepository` port, key dependencies, config,
"adding an endpoint" and "adding a project format" recipes — now live
in [docs/architecture.md](docs/architecture.md) (single source; do not
copy into agent files), which in turn points to `api/openapi.yaml`
(API), `go.mod` (dependencies), and the `README.md` configuration
section (config). Related specs:
[docs/specs/project-management-and-versioning.md](docs/specs/project-management-and-versioning.md) and
[docs/specs/project-persistence.md](docs/specs/project-persistence.md).
Development technicalities (standards, DI, testing, frameworks,
lifecycle, Docker) live in
[docs/development.md](docs/development.md); the rules summary is above.
