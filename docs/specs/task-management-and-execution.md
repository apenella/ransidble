# Task Management and Execution

Status: living spec. This spec supersedes the pre-versioning draft of task
management supplied during design (see §12) and records current behaviour
verified against the code, with planned behaviour clearly separated in §11.
Sections 1–10 and §12 describe **current** behaviour unless a paragraph or
row is explicitly marked **[Planned]**; §11 describes planned behaviour only
and must not be read as current API contract.

Related specs:
[`project-management-and-versioning.md`](project-management-and-versioning.md)
(project/versioning contract, notably §4 and §6) and
[`project-persistence.md`](project-persistence.md) (stored project/version
records).

## 1. Purpose & status

Ransidble executes Ansible playbooks remotely as asynchronous **tasks**
against a stored **project**. A client creates a task, receives an
acceptance response, and polls the task by ID for its status and outcome.

Current surface (verified in code): exactly one task-creation route, the
versioned `POST /tasks/ansible-playbook/{project_id}/versions/{version}`
(pinning the concrete version at creation), one task-retrieval route
(`GET /tasks/{id}`), asynchronous execution only, and in-memory task storage.
The unversioned route `POST /tasks/ansible-playbook/{project_id}` is retired
(404) until a future `latest` capability lands. Task event streaming and a
task record retained across restarts are **not implemented today**; they are
specified as planned work in §11 and in the rows marked **[Planned]** below.

## 2. Resource model

A task pins exactly one `(project_id, version)` pair for its execution: the
concrete version from the creation path is stored on the task as
`project_version` (**Implemented**, §4).

Fields exposed today by `GET /tasks/{id}` (`TaskResponse`):

| Field | Today |
|---|---|
| `id` | Server-generated UUID, assigned at creation |
| `command` | Always `"ansible-playbook"` today |
| `status` | One of the five statuses in §6 |
| `project_id` | Project the task runs against |
| `project_version` | Concrete project version pinned at task creation (`omitempty`; present on tasks created via the versioned route) |
| `parameters` | The flat `AnsiblePlaybookParameters` request body (§5) |
| `created_at` / `executed_at` / `completed_at` | RFC3339 timestamp strings (see §6 setters) |
| `error_message` | Failure message; omitted (`omitempty`) while empty |

Planned-only fields (none exist today): an exit-code field is detailed only
in §11 and is not part of the current response. No output/log field exists
today; executor output goes to server logs only.

## 3. REST API

| Method | URI | Status | Purpose |
|---|---|---|---|
| `POST` | `/tasks/ansible-playbook/{project_id}/versions/{version}` | **[Current]** | Create a task pinned to the concrete version in the path |
| `POST` | `/tasks/ansible-playbook/{project_id}` | **Retired** (404 until a future `latest` capability; §4) | Former unversioned create route — no longer registered |
| `GET` | `/tasks/{id}` | **[Current]** | Retrieve one task (`TaskResponse`, §2) |

Absent today (no route, handler, or middleware implements any of these):
listing tasks (`GET /tasks` is only an unused `GetTasksPath` constant in
`internal/handler/http/routes.go` — **not** a working endpoint and must not
be relied on), cancelling a task, deleting a task, retrying a task, and any
logs/events endpoint. The planned events endpoint is specified only in
§11; no such endpoint exists today. There is likewise no authentication or
authorisation middleware today, and no synchronous execution mode: creation
is **async-only**.

### 3.1 Create a task (current contract)

`POST /tasks/ansible-playbook/{project_id}/versions/{version}` with a flat JSON parameters
body (§5) returns:

- **202 Accepted** with an **empty body** (`c.NoContent`) and a
  `Location: /tasks/{taskID}` header.
- The task ID in `Location` is a **server-generated UUID**; the client
  cannot supply or choose it.
- The project and version must exist **before acceptance**: creation
  resolves the exact version up front (service `FindVersion`, §4) and an
  unknown project or version is rejected with **404** rather than accepted
  into the queue. An invalid version label is rejected with **400** before
  the payload bind. §9 gives the full current error mapping, including the
  payload-bind failure quirk.

The unversioned route `POST /tasks/ansible-playbook/{project_id}` is not
registered (**Retired**, 404) until a future `latest` capability lands (§4);
the versioned route above is the only way to create a task.

## 4. Version resolution & pinning

Version-label validity (charset, `..` rejection, arbitrary-label stance) is
defined **by reference** in the project spec §4
([`project-management-and-versioning.md`](project-management-and-versioning.md)
§4); this spec does not restate or alter it. Version labels are arbitrary
labels, not SemVer — see that section.

**Current behaviour (implemented pinning).** Both project resolution at
creation (`createTaskAnsiblePlaybookService.go`,
`FindVersion(projectID, task.ProjectVersion)`) and workspace preparation
(`workspace.go`, `FindVersion(projectID, task.ProjectVersion)`) resolve the
concrete version pinned at creation; an empty `project_version` is rejected
explicitly so the repository's `latest` fallback is unreachable from tasks.

- The version is taken from the URL path only (§10 decision D7), resolved to
  a concrete stored version **at POST acceptance time**, and stored on the
  task as `project_version`.
- The worker fetches exactly that pinned version via `FindVersion`,
  **never** re-resolving an alias at execution time. `GET /tasks/{id}`
  exposes `project_version` (§2).

**[Planned] meaning of the unversioned route.** The unversioned route is
retired (404) today. When the `latest` alias is fully supported,
`POST /tasks/ansible-playbook/{project_id}` will refer to
the **latest uploaded** version: the version whose stored version record
has the maximum `created_at`. That timestamp is a property of the stored
per-version persistence record
(`internal/infrastructure/persistence/project/repository/local/record.go`),
**not** a field of the domain `entity.Project` today. **Tie-break (binding
decision):** if several versions share the maximum record `created_at`, the
**lexicographically greatest version label** wins, making resolution
deterministic. (Project *listings* remain lexicographic per the project
spec §3; only this task-resolution alias uses upload time.)

**D5 supersession (explicit).** The project spec's decision D5 ("no
implicit `latest` / no `latest_version` pointer") is **superseded for task
resolution only** by the planned latest-uploaded semantics above: task
creation may resolve a `latest`-uploaded alias, while the project API still
exposes no `latest_version` pointer and creates no implicit `latest`
version (project spec §3.2, §4 unchanged).

**Legacy compatibility.** A project whose only version is literally
labelled `latest` keeps working by requesting it explicitly as
`/versions/latest`; it is also trivially the latest uploaded version under
the planned alias semantics.

**Deletion mid-queue.** Project/version deletion is **not** blocked by
active or queued tasks (project spec D3, §3.5). A task queued against a
version deleted before it runs fails at workspace preparation (§7); the
pinned version is not silently substituted with another version.

## 5. Request parameters

The create body today is the **flat** `AnsiblePlaybookParameters` object —
there is no wrapping envelope and no version field in the body (version
comes from the URL path only, §10). Two fields are
**required: `playbooks` and `inventory`**; all other fields are optional.

The full field-by-field schema is authoritative in
[`api/openapi.yaml`](../../api/openapi.yaml)
(`AnsiblePlaybookParameters`, referenced by the
`POST /tasks/ansible-playbook/{project_id}/versions/{version}` operation) and is **not
duplicated here**; if this spec and `api/openapi.yaml` disagree on a
parameter, `api/openapi.yaml` wins for the current contract.

## 6. Lifecycle & status

Statuses today are exactly five (`entity/task.go`): `PENDING`, `ACCEPTED`,
`RUNNING`, `SUCCESS`, `FAILED`. `SUCCESS` and `FAILED` are terminal. (Any
additional status is planned-only; see §11.)

Setter mapping (status setters are **unguarded** — they do not check the
current status, so any setter may be called from any state):

| Setter | Effect today |
|---|---|
| `NewTask` (constructor) | `Status = PENDING`, `CreatedAt = now` (RFC3339 string) |
| `Accepted()` | `Status = ACCEPTED`; **overwrites `CreatedAt = now`** (quirk, below) |
| `Running()` | `Status = RUNNING`, sets `ExecutedAt` |
| `Success()` | `Status = SUCCESS`, sets `CompletedAt` |
| `Failed(msg)` | `Status = FAILED`, sets `ErrorMessage`, sets `CompletedAt` |

All timestamps are RFC3339 strings. `error_message` carries `omitempty`:
it is absent from `GET /tasks/{id}` output while empty and appears once
`Failed()` records a message.

**Quirk — `created_at` overwrite.** `Accepted()` resets `CreatedAt` to the
acceptance time, overwriting the creation time set by `NewTask`. Callers
must not read `created_at` on an accepted task as the original submission
time; this documents current behaviour, not desired behaviour.

Lifecycle today: `NewTask` (`PENDING`) → queued → worker calls
`Accepted()` → `Running()` → `Success()` or `Failed(msg)`. Execution is
asynchronous (§7); creation never waits for completion.

## 7. Execution & workspace

A bounded dispatcher feeds a worker pool. The dispatcher queue capacity
equals the worker count (`RANSIDBLE_SERVER_WORKER_POOL_SIZE`, default 1) and
`Execute` is a channel send — **it blocks the creating handler when the
queue is full**. There is no rejection/backpressure response today; §11
lists bounded acceptance under planned work.

Worker flow today, per task:

1. `Accepted()`, then fetch and unpack a workspace snapshot of the pinned
   project version (`FindVersion`, §4).
2. `Running()`.
3. Run `ansible-playbook` (Galaxy installs run first, as part of execution).
4. `Success()` or `Failed(msg)`; workspace cleanup afterwards.

Because deletion is not blocked by active tasks (§4), a queued task whose
project/version was deleted fails at step 1 (workspace preparation) and is
marked `FAILED`. The executor returns only an error; Ansible output goes to
server logs and is not retrievable through the API today.

## 8. Persistence

**Current:** tasks are stored only in `MemoryTaskRepository`, an in-memory
map. Task records are **volatile**: they are lost on restart, and the
repository hands out shared pointers to the stored entities (callers observe
live mutation). The port's `FindAll`/`Remove`/`Store`/`Update` operations
exist but are unused by any task endpoint today. Acceptance (202) therefore
carries **no durability guarantee today**.

**[Planned]** durable task records — committed before acceptance, restart
semantics, and related requirements — are specified in §11 only; nothing in
this section should be read as claiming durability today.

## 9. Error mapping

Current mapping for
`POST /tasks/ansible-playbook/{project_id}/versions/{version}` and
`GET /tasks/{id}`:

| Condition | HTTP | Notes |
|---|---|---|
| Missing project ID (create) | 400 | Current |
| Missing or invalid project version label (create) | 400 | Current; judged by the project spec §4 rules (referenced from §4), before payload binding |
| Invalid request payload (validation of required fields, §5) | 400 | Current |
| Project or version not found (create, before acceptance) | 404 | Current; project and exact version must exist (§3.1) |
| Task not found (`GET /tasks/{id}`) | 404 | Current |
| Payload bind failure | **500** | **Quirk (current):** a JSON bind error is mapped to 500, not 400 |
| Empty generated task ID | 500 | Current |
| Store/executor failure during acceptance | 500 | Current |

The payload-bind failure quirk (500) is retained verbatim: with a valid
version label, a bind failure still maps to 500, while an invalid version
label maps to 400 before binding.

## 10. Design decisions (explicit)

Numbered in the style of the project spec §7; must not contradict its
D1–D4/D6.

| # | Decision | Choice |
|---|---|---|
| D1 | When is the version resolved? | **At creation (POST acceptance)**, pinned on the task; never re-resolved at execution time |
| D2 | Field name for the pinned version | `project_version` (implemented task field and response field) |
| D3 | Meaning of `latest` for unversioned task creation | **[Planned]** latest uploaded = max stored version-record `created_at`; **supersedes project-spec D5 for task resolution only** (§4) |
| D4 | Tie-break among equally recent versions | **Lexicographically greatest version label** (deterministic) |
| D5 | Deletion vs queued tasks | **Not blocked** (project spec D3): queued task fails at workspace prep; no silent substitution |
| D6 | Execution mode | **Async-only**; no synchronous mode is offered |
| D7 | Where the version comes from | **URL path only** (implemented versioned route); flat parameters body, no wrapped `{project_version, parameters}` envelope, params not in body version field |
| D8 | URL version prefix | **None** — routes carry no API-version prefix (§12 records a superseded draft item that had one) |
| D9 | Task events | **Planned-only** (§11); no events behaviour is current |
| D10 | Acceptance durability | **[Planned]** target: durable record committed before 202; today acceptance is in-memory only (§8) |

## 11. Planned — not yet implemented

Everything in this section is **planned / future work**. None of it is
implemented today: there is no route, field, status, or storage behind any
item below, and no client should depend on it yet.

### 11.1 Task events (planned endpoint)

Planned endpoint:
`GET /tasks/{task_id}/events?offset=0&limit=100&wait=true&timeout=30`.

Query parameters (planned semantics):

| Parameter | Default | Bounds / meaning |
|---|---|---|
| `offset` | `0` | Zero-based **logical index** into the task's event sequence (not a byte range) |
| `limit` | `100` | Page size, bounded 1–1000 |
| `wait` | `false` | When `true`, long-poll: hold the request until a new event exists, the task reaches a terminal status, or the timeout expires (server-side maximum wait applies) |
| `timeout` | `30` | Seconds, bounded 1–300; only applies when `wait=true` |

Response: **200 OK** (not 206) with
`{task_id, status, offset, next_offset, available, events[]}`:

- `available` = total events currently stored for the task;
  `next_offset = offset + (number of events returned)`. Clients must treat
  the **returned** `next_offset` as authoritative for the next request
  (servers may return fewer events than `limit`).
- An **empty `events` array does not mean complete**: with `wait=true` a
  timeout expiry also returns 200 with empty events and the current
  `status`/`offset`/`next_offset`.
- The task is **finished** only when `status` is terminal **and**
  `offset == available` (i.e. the client has consumed every event).
- `offset > available` → **400**; the server must not clamp silently.
  Unknown task → **404**; other failures → **500**. Invalid parameter
  values (out-of-bounds `limit`/`timeout`, negative `offset`) → **400**.

Long polling (planned): with `wait=true`, the server waits until a new
event is appended, **or** the task reaches a terminal status, **or** the
timeout expires, whichever comes first, subject to a bounded server maximum
wait. Timeout expiry yields 200 with empty events (above), not an error.

Example planned response (illustrative only, not current behaviour):

```json
{
  "task_id": "4589842e-d9b3-4914-8856-e813ff3f74bc",
  "status": "RUNNING",
  "offset": 0,
  "next_offset": 2,
  "available": 2,
  "events": [
    {"event": "runner_on_start", "uuid": "..."},
    {"event": "runner_on_ok", "uuid": "..."}
  ]
}
```

Event payloads (planned): events are the **raw Ansible JSONL callback
objects**, preserved as produced initially — **not** normalised into a
Ransidble schema. A future normalisation, if any, must not change the
endpoint contract above.

Client consumption algorithm (planned):

1. Start with `offset=0`, `limit=100`, `wait=true`, `timeout=30`.
2. Process each returned event in order; record `next_offset` from the
   response.
3. If `events` is empty and the task is not finished (see above), repeat
   with `offset=next_offset` (a timeout is not completion).
4. If fewer events than `limit` were returned but `available >
   next_offset`, immediately re-request from `next_offset`.
5. Stop only when the returned `status` is terminal **and**
   `next_offset == available`.
6. On 400/404/500, surface the error; do not retry with a clamped offset.

### 11.2 Event storage (planned)

- Append-only **JSONL file per task** initially; storage must be replaceable
  later without API change.
- One complete JSON object per line; **no partial records** are ever
  exposed (an incomplete final line left by a crash is not returned).
- Stable ordering: appends happen in production order, and logical indexes
  index the append sequence, independent of byte offsets.
- Concurrent reader/writer access must be safe (single writer per task,
  readers see only complete lines).

### 11.3 Planned lifecycle and responses

- A `CANCELLED` terminal status (planned-only; not a current status, §6).
- An `exit_code` field when available (planned-only; absent today, §2).
- `executed_at`/`completed_at` remain `null` (absent) until applicable.
- A 202 JSON acceptance body was proposed in the superseded pre-versioning
  draft (§12). **It is not current**: today's contract is the empty body +
  `Location` (§3.1) and remains current unless a future spec revision says
  so explicitly.
- A durable task record (including the pinned version) must be **committed
  before 202** is returned (planned target; today §8 is in-memory only and
  this is an acknowledged gap).
- Restart handling (planned): queued tasks resume, interrupted running
  tasks fail explicitly — a task must never be silently lost or falsely
  reported successful across a restart.
- Secrets in parameters/output must be redacted before storage/exposure;
  failures should carry a safe summary, distinguishing Ansible failures
  from infrastructure failures where possible.

### 11.4 Other future work

List tasks with pagination; a cancellation endpoint (backing §11.3);
retry and execution timeouts; execution output/log retrieval (covered by
§11.1 events); authentication/authorisation; durable task persistence
(§8 planned requirements). None of these exist today (§3).

### 11.5 Planned creation-time validation

Planned: validate project, version (§4), and parameters **before
acceptance** (unknown project/version → 404 before queueing, as today for
the project check in §3.1). Validating that named playbook paths exist
**inside the fetched project contents** is **planned-only**: no such
check exists today — creation validates the parameter payload, not the
project's file contents.

## 12. Alignment notes

This spec was written fresh from the code, the project spec (§6 direction),
and a user-supplied pre-versioning draft given in conversation; **no
pre-versioning draft existed in this repository** (the draft discussed
below is that supplied text, not a file). Every use of the word `latest` in
this spec is one of: **(i)** the current literal-label fallback
(`FallbackVersion="latest"`, §4), **(ii)** the planned latest-uploaded
alias (§4, D3/D4), or **(iii)** the D5-supersession/legacy discussion (§4,
D3) — there is no other `latest` usage.

| Item | State |
|---|---|
| Versioned create (`POST …/ansible-playbook/{project_id}/versions/{version}`), 202 + `Location`, empty body, server-generated UUID | **Implemented** (current, §3.1) |
| Unversioned create (`POST …/ansible-playbook/{project_id}`) | **Retired** — 404 until a future `latest` capability (§3, §4) |
| `GET /tasks/{id}` with today's `TaskResponse` fields | **Implemented** (current, §2) |
| Five statuses, setters, terminal `SUCCESS`/`FAILED` | **Implemented** (current, §6) |
| `CreatedAt` overwritten by `Accepted()` | **Implemented quirk** — documented, current (§6) |
| Payload bind failure → 500 | **Implemented quirk** — documented, current (§9) |
| Versioned create route, `project_version` pinning via `FindVersion` at create and workspace prep | **Implemented** (current, §3, §4) |
| Latest-uploaded alias for the unversioned route | **Not implemented** — planned (§4) |
| `GET /tasks` list endpoint | **Not implemented** — dead `GetTasksPath` constant only (§3) |
| Cancel/retry/delete/list tasks, logs/events endpoint, external `exit_code`, `CANCELLED` | **Not implemented** — planned/future (§3, §11) |
| Durable task persistence | **Not implemented** — in-memory only today (§8); planned (§11) |
| Playbook-path-against-fetched-contents validation | **Not implemented** — planned-only (§11.5) |
| Draft items: `/api/v1` URL prefix, wrapped `{project_version, parameters}` body carrying the version in JSON, 202 JSON `TaskAccepted` acceptance body | **Superseded** by this spec: no `/api/v1` prefix anywhere, version (planned) from URL path only with flat parameters body (D7/D8), empty-body 202 + `Location` remains the contract (§3.1, §10) |
| `README.md` execution example | **Implemented/current** — the example now uses the versioned route (`…/versions/v1.0.0`) matching the uploaded version (§3.1, §4) |
