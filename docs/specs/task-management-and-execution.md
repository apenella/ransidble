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

Current surface (verified in code): two task-creation routes — the versioned
`POST /tasks/ansible-playbook/{project_id}/versions/{version}` (pinning the
concrete version from the path) and the unversioned
`POST /tasks/ansible-playbook/{project_id}` (resolving the latest uploaded
version at acceptance and pinning it, §4) — one task-retrieval route
(`GET /tasks/{id}`), asynchronous execution only, and in-memory task storage.
Task event streaming and a task record retained across restarts are **not
implemented today**; they are specified as planned work in §11 and in the
rows marked **[Planned]** below.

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
| `project_version` | Concrete project version pinned at task creation (`omitempty`; for unversioned tasks this is the latest-uploaded version resolved at acceptance, §4) |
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
| `POST` | `/tasks/ansible-playbook/{project_id}` | **[Current]** (§4) | Create a task on the latest uploaded version, resolved and pinned at acceptance; unknown project or no uploaded versions → 404 |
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

The unversioned route accepts the same flat JSON parameters body and returns
the same **202** empty body + `Location` (§3.1). It carries no version label
to validate: the service resolves the latest uploaded version at acceptance
(§4) and pins it on the task before storing/executing it, so
`GET /tasks/{id}` shows the concrete `project_version`. An unknown project,
or a project with no uploaded versions, is rejected with **404**
`TaskErrorResponse` before acceptance; an invalid payload is still **400**,
and a payload bind failure still maps to **500** (§9).

## 4. Version resolution & pinning

Version-label validity (charset, `..` rejection, arbitrary-label stance) is
defined **by reference** in the project spec §4
([`project-management-and-versioning.md`](project-management-and-versioning.md)
§4); this spec does not restate or alter it. Version labels are arbitrary
labels, not SemVer — see that section.

**Current behaviour (implemented pinning).** Both project resolution at
creation (`createTaskAnsiblePlaybookService.go`) and workspace preparation
(`workspace.go`, `FindVersion(projectID, task.ProjectVersion)`) resolve the
concrete version pinned at creation. For the versioned route the pinned
version is the path label, checked with `FindVersion`. For the unversioned
route the service first resolves the latest uploaded version via
`FindLatestUploadedVersion` (below), stamps it onto `task.ProjectVersion`
**before** storing (`SafeStore`) and executing the task, and then applies the
same `FindVersion` existence check. A getter failure, a nil result or an
empty resolved version is flattened to the same **404** project-not-found
error as an unknown explicit version. The repository's literal `latest`
fallback stays unreachable from the unversioned route: passing no version
never means the version literally labelled `latest` (that remains
`Find`/`FindVersion(id, "latest")`); workspace preparation still rejects an
empty pinned version.

- The version is taken from the URL path only (§10 decision D7), resolved to
  a concrete stored version **at POST acceptance time**, and stored on the
  task as `project_version`.
- The worker fetches exactly that pinned version via `FindVersion`,
  **never** re-resolving an alias at execution time. `GET /tasks/{id}`
  exposes `project_version` (§2).

**Current behaviour — latest-uploaded resolution (implemented).** The
unversioned route `POST /tasks/ansible-playbook/{project_id}` refers to the
**latest uploaded** version: the version whose stored version record has the
maximum `created_at`, computed on read by the repository's
`FindLatestUploadedVersion`
(`internal/infrastructure/persistence/project/repository/local/databaseDriver.go`,
scanning the records behind the existing verified `readV2`). That timestamp
is a property of the stored per-version persistence record
(`internal/infrastructure/persistence/project/repository/local/record.go`),
**not** a field of the domain `entity.Project`, and no stored latest pointer
exists. **Tie-break (binding decision):** if several versions share the
maximum record `created_at` (including all-zero timestamps), the
**lexicographically greatest version label** wins, making resolution
deterministic. (Project *listings* remain lexicographic per the project
spec §3; only this task-resolution alias uses upload time.) Deleting the
latest uploaded version therefore makes the previous one the latest, an
overwrite (`Store`) makes the overwritten version the latest, and failed
uploads are excluded: the upload service compensates a failed source-store
by deleting the just-claimed record (`DeleteVersion`) and any partial source
on a best-effort basis, so a failed upload never becomes visible as the
latest uploaded version.

**D5 supersession (explicit).** The project spec's decision D5 ("no
implicit `latest` / no `latest_version` pointer") is **superseded for task
resolution only** by the latest-uploaded semantics above: unversioned task
creation resolves the latest-uploaded version, while the project API still
exposes no `latest_version` pointer and creates no implicit `latest`
version (project spec §3.2, §4 unchanged).

**Legacy compatibility.** A project whose only version is literally
labelled `latest` keeps working by requesting it explicitly as
`/versions/latest`; it is also trivially the latest uploaded version under
the alias semantics above. Explicit `/versions/{version}` requests always
pin the literal label — including a literal `latest`, and including a
version that is not the latest uploaded one — and never consult the
latest-uploaded lookup.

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
(`AnsiblePlaybookParameters`, referenced by both the versioned
`POST /tasks/ansible-playbook/{project_id}/versions/{version}` and the
unversioned `POST /tasks/ansible-playbook/{project_id}` operations) and is **not
duplicated here**; if this spec and `api/openapi.yaml` disagree on a
parameter, `api/openapi.yaml` wins for the current contract.

## 6. Lifecycle & status

Statuses today are exactly five (`entity/task.go`): `PENDING`, `ACCEPTED`,
`RUNNING`, `SUCCESS`, `FAILED`. `SUCCESS` and `FAILED` are terminal. (Any
additional status is planned-only; see §11.) `PENDING` and `ACCEPTED` are
both non-terminal (received/not-running; see §11.1.1); additional statuses
are planned-only.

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
server logs and is not retrievable through the API today. [Planned] retrieval
of playbook-step events is specified in §11.1; Galaxy installs produce no
events, and no events are retrievable today.

## 8. Persistence

**Current:** tasks are stored only in `MemoryTaskRepository`, an in-memory
map. Task records are **volatile**: they are lost on restart, and the
repository hands out shared pointers to the stored entities (callers observe
live mutation). The port's `FindAll`/`Remove`/`Store`/`Update` operations
exist but are unused by any task endpoint today. Acceptance (202) therefore
carries **no durability guarantee today**.

**[Planned]** durable task records — committed before acceptance, restart
semantics, and related requirements — are specified in §11 only; nothing in
this section should be read as claiming durability today. [Planned] task
events are retained with the task record (§11.2); nothing is durable today,
and event retention follows the same volatile-today / planned-durability
rules as the task record itself.

## 9. Error mapping

Current mapping for both create routes
(`POST /tasks/ansible-playbook/{project_id}` and
`POST /tasks/ansible-playbook/{project_id}/versions/{version}`) and
`GET /tasks/{id}`. The unversioned route shares this mapping except that
there is no version label to reject as missing/invalid, and its **404**
(already §3.1) additionally covers an unknown project **or a project with
no uploaded versions**, returned as `TaskErrorResponse`:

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
| D3 | Meaning of `latest` for unversioned task creation | **Implemented:** latest uploaded = max stored version-record `created_at`, computed on read (no stored pointer); **supersedes project-spec D5 for task resolution only** (§4) |
| D4 | Tie-break among equally recent versions | **Lexicographically greatest version label** (deterministic) |
| D5 | Deletion vs queued tasks | **Not blocked** (project spec D3): queued task fails at workspace prep; no silent substitution |
| D6 | Execution mode | **Async-only**; no synchronous mode is offered |
| D7 | Where the version comes from | **URL path only** (implemented versioned route); flat parameters body, no wrapped `{project_version, parameters}` envelope, params not in body version field |
| D8 | URL version prefix | **None** — routes carry no API-version prefix (§12 records a superseded draft item that had one) |
| D9 | Task events | Task events — Planned-only (§11.1–§11.2): `GET /tasks/{id}/events` long-polling design; no route, store, or `CANCELLED` status exists today; terminal today is `SUCCESS`/`FAILED` (§6) |
| D10 | Acceptance durability | **[Planned]** target: durable record committed before 202; today acceptance is in-memory only (§8) |

## 11. Planned — not yet implemented

Everything in this section is **planned / future work**. None of it is
implemented today: there is no route, field, status, or storage behind any
item below, and no client should depend on it yet. In particular, the
endpoint, fields, and statuses in §11.1 below are a planned contract
sketch, not implemented and not yet in `api/openapi.yaml`.

### 11.1 Task events (planned endpoint)

#### 11.1.1 Status snapshot and terminal set

The planned events response carries a status snapshot using the same five
statuses as §6: `PENDING`, `ACCEPTED`, `RUNNING`, `SUCCESS`, `FAILED`.
This subsection is subordinate to §6, which remains authoritative for the
current status set.

- Terminal today: `SUCCESS` and `FAILED` only.
- `PENDING` and `ACCEPTED` are similar in nature — both mean
  received/not-running — and both are non-terminal.
- `CANCELLED` is [Planned]-only: it is not a current status and has no
  setter today. It joins the enum and the terminal set (and therefore the
  finished predicate in §11.1.4) only when cancellation lands.

#### 11.1.2 Endpoint, authentication, and parameters

Planned endpoint:
`GET /tasks/{id}/events?offset=0&limit=100&wait=true&timeout=30`
(the path parameter is `{id}`, unifying with `GET /tasks/{id}`, §11.1.3).

Authentication/authorisation for this endpoint is the same as for
`GET /tasks/{id}`: there is none today, and this endpoint would inherit
any future scheme applied there unchanged.

| Parameter | Default | Bounds / meaning |
|---|---|---|
| `offset` | `0` | Zero-based **logical index** into the task's event sequence (not a byte range); negative → 400 |
| `limit` | `100` | Page size, bounded 1–1000; out-of-bounds → 400 |
| `wait` | `false` | When `true`, long-poll (§11.1.6) |
| `timeout` | `30` | Seconds, bounded 1–300 |

Timeout bounds are validated on every request, even when `wait=false`
(400 if out of bounds); the holding behaviour applies only when
`wait=true`. An over-maximum timeout is rejected (400), never silently
accepted at a reduced value. See §11.1.7.

#### 11.1.3 Response

A successful planned response is **200 OK** (not 206) with the shape
`{id, status, offset, next_offset, available, events[]}`. The response
carries `Cache-Control: no-store`.

| Field | Meaning (planned) |
|---|---|
| `id` | Task ID, taken from the path (same `{id}` naming as `GET /tasks/{id}`) |
| `status` | Task status snapshot, one of the §11.1.1 enum values |
| `offset` | Echoed request offset |
| `next_offset` | `offset + len(events)`; server-authoritative — clients must use the returned value for the next request (the server may return fewer events than `limit`) |
| `available` | Total events currently stored for the task; monotonically non-decreasing over the task's life |
| `events[]` | Raw JSONL event objects (§11.1.9) in append order |

Errors for this endpoint are by reference to the existing
`TaskErrorResponse` schema in `api/openapi.yaml` (`{id, error, status}`);
this section does not redefine that shape. A future `api/openapi.yaml`
operation for this endpoint is planned with the implementation; none
exists today, and no OpenAPI fragment is specified here.

Illustrative planned response (illustrative only, not a promised
contract, and carrying no promised callback fields beyond the raw events
themselves):

```json
{
  "id": "4589842e-d9b3-4914-8856-e813ff3f74bc",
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

#### 11.1.4 Offset semantics and the finished predicate

Offsets are zero-based logical positions in the task's append-ordered
event sequence (see §11.2). A task's events are **finished** for a client
if and only if the returned `status` is terminal (§11.1.1) **and** the
returned `next_offset` equals `available` — i.e. the client has consumed
every stored event. This corrects the earlier draft wording that made
the *request* offset the predicate: the request offset is not the
finished predicate; the returned `next_offset` is.

#### 11.1.5 Empty responses

An empty `events` array does **not** mean complete. Empty responses arise
in these planned cases:

| Case | Meaning | Client action |
|---|---|---|
| Non-terminal, `wait=false`, nothing new | No new events at the requested offset yet | Re-poll |
| `wait=true`, timeout expired | Long poll elapsed with nothing appended; empty ≠ complete | Re-poll from the returned `next_offset` |
| Terminal and `next_offset` equals `available` | Finished (§11.1.4) | Stop |

A related non-empty draining case: a terminal task with
`next_offset < available` is still draining — keep requesting from
`next_offset` until the finished predicate holds.

#### 11.1.6 Long polling

With `wait=true` and no events available at `offset`, the server holds
the request until the first of: a new event is appended, the task reaches
a terminal status, or the timeout expires. The hold is bounded by the
server maximum (300 seconds, §11.1.2). Timeout expiry returns 200 with
empty `events` and the current `status`/`offset`/`next_offset`/
`available` fields — expiry is not an error.

If events are already available (`available > offset`), the server
returns immediately, even with `wait=true` — long polling never delays
already-available events.

Timeout values outside 1–300 (including over-maximum values) are rejected
with 400 and are not accepted at a reduced value; this validation runs
even when `wait=false`, although the holding behaviour itself applies
only when `wait=true` (§11.1.2, §11.1.7).

If the client disconnects while a long poll is held, the wait is
abandoned: no events are lost and no server-side state changes. The
client resumes by re-requesting from its last returned `next_offset`.

#### 11.1.7 Errors

Planned error mapping for this endpoint only (this section does not
change §9):

- `offset > available` → **400**. The offset is never silently adjusted
  to fit.
- Negative `offset` → 400.
- `limit` outside 1–1000 → 400.
- `timeout` outside 1–300 → 400, regardless of `wait`.
- Unknown task ID → 404 with `TaskErrorResponse` (§11.1.3).
- Other failures → 500 with `TaskErrorResponse`.
- Long-poll timeout expiry is **not** an error: it returns 200 with
  empty `events` (§11.1.5, §11.1.6).

#### 11.1.8 Client consumption algorithm

Planned client algorithm:

1. Start with `offset=0`, `limit=100`, `wait=true`, `timeout=30`.
2. Process each returned event in order; record the returned
   `next_offset` as the offset for the next request.
3. If `events` is empty and the task is not finished (§11.1.4), repeat
   from the returned `next_offset` (a timeout is not completion).
4. If fewer events than `limit` were returned but `available >
   next_offset`, immediately re-request from `next_offset`.
5. Stop only when the returned `status` is terminal **and**
   `next_offset` equals `available`.
6. On 400/404/500, surface the error; never retry with an adjusted
   offset.
7. Clients may also poll with `wait=false` (immediate responses only).

#### 11.1.9 Payload scope, raw form, and redaction

Planned payload scope is playbook-step output only: events are the **raw
Ansible JSONL callback objects** from the `ansible-playbook` step,
preserved as produced and **not** normalised into a Ransidble schema. A
future normalisation, if any, must not change the endpoint contract
above.

Galaxy installs are not events: they produce no events in this planned
contract (exclusion only — Galaxy output is not part of the event
sequence).

If a task fails before the playbook step runs (workspace preparation, or
the parameter/command checks before `Running()` — executor spec §6),
the planned result is `available = 0` with status `FAILED` and no
synthetic events.

**Redaction — postponed.** A future redaction obligation for secrets in
parameters/output is acknowledged, but its mechanism is postponed and
unspecified: redaction is a future obligation, **not** current
behaviour, and no mechanism is specified here. This obligation must be
resolved by a future spec revision before any implementation. The
tension between this obligation and the raw-as-produced rule above is
acknowledged; resolving it is deferred to that future revision rather
than invented here.

### 11.2 Event storage (planned)

- Append-only **JSONL file per task** initially; storage must be replaceable
  later without API change.
- One complete JSON object per line; **no partial records** are ever
  exposed. An incomplete (torn) final line left by a crash is excluded —
  never half-parsed and never returned.
- Stable ordering: appends happen in production order, and logical indexes
  index the append sequence, independent of byte offsets.
- Concurrent reader/writer access must be safe (single writer per task,
  readers see only complete lines).
- Retention: events are retained with the task record. Today task records
  are volatile (§8): nothing survives a restart and no durability is
  promised. Durable event retention follows the planned durable task
  record (§11.3); "read long after completion" applies only once that
  planned durability exists. TTL/deletion policy is deferred and
  unspecified.

### 11.3 Planned lifecycle and responses

- A `CANCELLED` terminal status (planned-only; not a current status, §6):
  when cancellation lands it joins the status enum, the terminal set, and
  the finished predicate (§11.1.1, §11.1.4).
- An `exit_code` field when available (planned-only; absent today, §2).
- `executed_at`/`completed_at` remain `null` (absent) until applicable.
- A 202 JSON acceptance body was proposed in the superseded pre-versioning
  draft (§12). **It is not current**: today's contract is the empty body +
  `Location` (§3.1) and remains current unless a future spec revision says
  so explicitly.
- A durable task record (including the pinned version) must be **committed
  before 202** is returned (planned target; today §8 is in-memory only and
  this is an acknowledged gap). Planned durable retention extends to task
  events retained with the task record (§11.2).
- Restart handling (planned): queued tasks resume, interrupted running
  tasks fail explicitly — a task must never be silently lost or falsely
  reported successful across a restart.
- Secrets/redaction: postponed — see §11.1.9 (future obligation; mechanism
  unspecified; not current behaviour). Failures should carry a safe
  summary, distinguishing Ansible failures from infrastructure failures
  where possible.

### 11.4 Other future work

List tasks with pagination; a cancellation endpoint (backing §11.3);
retry and execution timeouts; execution output/log retrieval (covered by
§11.1–§11.2 events); authentication/authorisation (the planned events
endpoint inherits the same scheme as `GET /tasks/{id}`, §11.1.2); durable
task persistence (§8 planned requirements). None of these exist today
(§3).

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
this spec is one of: **(i)** the literal-label fallback
(`FallbackVersion="latest"`, §4), **(ii)** the implemented latest-uploaded
resolution (§4, D3/D4), or **(iii)** the D5-supersession/legacy discussion (§4,
D3) — there is no other `latest` usage.

| Item | State |
|---|---|
| Versioned create (`POST …/ansible-playbook/{project_id}/versions/{version}`), 202 + `Location`, empty body, server-generated UUID | **Implemented** (current, §3.1) |
| Unversioned create (`POST …/ansible-playbook/{project_id}`), latest-uploaded resolution pinned at acceptance, 202 + `Location`, empty body | **Implemented** (current, §3, §4) |
| `GET /tasks/{id}` with today's `TaskResponse` fields | **Implemented** (current, §2) |
| Five statuses, setters, terminal `SUCCESS`/`FAILED` | **Implemented** (current, §6) |
| `CreatedAt` overwritten by `Accepted()` | **Implemented quirk** — documented, current (§6) |
| Payload bind failure → 500 | **Implemented quirk** — documented, current (§9) |
| Versioned create route, `project_version` pinning via `FindVersion` at create and workspace prep | **Implemented** (current, §3, §4) |
| Latest-uploaded alias for the unversioned route | **Not implemented** — planned (§4) |
| `GET /tasks` list endpoint | **Not implemented** — dead `GetTasksPath` constant only (§3) |
| Cancel/retry/delete/list tasks, external `exit_code`, `CANCELLED` | **Not implemented** — planned/future (§3, §11) |
| Task events endpoint (`GET /tasks/{id}/events`, offset/limit/wait/timeout, raw playbook JSONL) | Not implemented — planned (§11.1–§11.2); no route/store today |
| Supplied draft naming (alternate project spelling, alternate task-identifier path/response spelling, enum without `ACCEPTED`) | Not adopted: Ransidble, `{id}`/`id` unified with `GET /tasks/{id}` (§11.1.2, §11.1.3), five-status enum kept (`PENDING`+`ACCEPTED`, §6, §11.1.1); `CANCELLED` planned-only |
| Durable task persistence | **Not implemented** — in-memory only today (§8); planned (§11) |
| Playbook-path-against-fetched-contents validation | **Not implemented** — planned-only (§11.5) |
| Draft items: `/api/v1` URL prefix, wrapped `{project_version, parameters}` body carrying the version in JSON, 202 JSON `TaskAccepted` acceptance body | **Superseded** by this spec: no `/api/v1` prefix anywhere, version (planned) from URL path only with flat parameters body (D7/D8), empty-body 202 + `Location` remains the contract (§3.1, §10) |
| `README.md` execution example | **Implemented/current** — the example now uses the versioned route (`…/versions/v1.0.0`) matching the uploaded version (§3.1, §4) |
