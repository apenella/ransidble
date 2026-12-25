# Project Management and Versioning

Status: living spec. Decisions below were taken during the `project_versioning`
milestone and supersede earlier drafts where they differ (notably §3.1: the
version moved from the JSON payload to the URI).

## 1. Purpose

Ransidble manages Ansible source code as **projects**. A project is a logical
resource identified by a client-provided project ID. Each uploaded
source-code package is stored as a **project version** — an immutable
snapshot. To publish changed source code, create a new version; existing
versions are never silently replaced.

## 2. Resource model

```
Project
└── Versions
    ├── 1.0.0
    ├── 1.1.0
    └── 2.0.0
```

- **Project**: logical container with a stable `project_id`, supplied
  explicitly in the request URI, never inferred from the uploaded filename.
- **Project version**: immutable snapshot identified by a version string.
- **Project source package**: the uploaded archive stored for that version.

## 3. REST API

| Method | URI | Purpose |
|---|---|---|
| `GET` | `/projects` | List every stored project version of every project (flattened array of version objects, sorted by name and version) |
| `POST` | `/projects/{project_id}/versions/{version}` | Create the project if needed and upload that version |
| `GET` | `/projects/{project_id}` | Retrieve all versions of the project (array of version objects) |
| `DELETE` | `/projects/{project_id}` | Delete the project and **all** its versions (repository + storage) |
| `GET` | `/projects/{project_id}/versions` | List versions (lexicographic ascending — documented ordering) |
| `GET` | `/projects/{project_id}/versions/{version}` | Retrieve one version's metadata |
| `DELETE` | `/projects/{project_id}/versions/{version}` | Delete only that version (repository + storage) |

There is intentionally **no `PUT`** version replacement (§5).

### 3.1 Create a project and upload a version

`POST /projects/{project_id}/versions/{version}`, multipart:

- `metadata`: JSON `{"format":"targz","storage":"local"}` (format/storage only)
- `file`: the source package (e.g. `.tar.gz`)

```bash
curl -i -X POST http://localhost:8080/projects/myproject/versions/1.2.3 \
  -F 'metadata={"format":"targz","storage":"local"};type=application/json' \
  -F 'file=@project-1.tar.gz'
```

Responses: **201** (`Location: /projects/myproject/versions/1.2.3`),
**400** (malformed metadata/file, missing or invalid version),
**409** (that version already exists), **500** (unexpected).
`POST` never overwrites an existing version.

**Version is required.** There is no silent default: the version is a URI
path segment, so a request without one does not match the route. (The
repository layer still resolves an empty version to `latest` for internal
callers such as legacy `Find`, but no project is ever created under an
implicit version through the API.)

### 3.2 Retrieve a project's versions

`GET /projects/myproject` returns all versions of the project as an array
of version objects (one per-version snapshot), sorted lexicographically
ascending by `version`:

```json
[
  {
    "format": "targz",
    "name": "myproject",
    "reference": "myproject-1.0.0.tar.gz",
    "storage": "local",
    "version": "1.0.0"
  },
  {
    "format": "targz",
    "name": "myproject",
    "reference": "myproject-1.2.3.tar.gz",
    "storage": "local",
    "version": "1.2.3"
  }
]
```

Representation rationale: a project is represented by its list of version
snapshots; there is no separate logical-project aggregate (no `{id,
versions[]}` summary object). Each element is a full per-version snapshot
(`name` is the project id; `format`, `reference` and `version` are
per-version). Likewise, `GET /projects` returns every version of every
project as one flattened array of the same objects. 404 if the project
does not exist. No `latest_version` pointer is exposed (decision D5
below); version lists are lexicographic, not creation-ordered.

### 3.3 List project versions

`GET /projects/myproject/versions` → `["1.0.0","1.2.3"]`, lexicographic
ascending (documented; not SemVer-aware ordering, not creation time). 404 if
the project does not exist.

### 3.4 Retrieve version information

`GET /projects/myproject/versions/1.2.3` → that version's metadata
(`format`, `name`, `reference`, `storage`, `version`). It does not return
the archive. 404 if project or version does not exist.

### 3.5 Delete

- `DELETE /projects/{id}` → **204**, deletes the project, all versions, in
  both repository and storage. Missing project → **404** (deletion is *not*
  idempotent; this is the documented choice).
- `DELETE /projects/{id}/versions/{version}` → **204**, deletes only that
  version (repository + storage file); 404 if project/version missing.
- Deletion is **not** blocked by active tasks (decision D3): tasks fetch and
  unpack a snapshot into a workspace before executing, but a queued task
  whose project/version is deleted will fail when it runs.

## 4. Version identity, labels, immutability

A version string is part of the resource URI and is **immutable once
created**: duplicate upload → 409, no `PUT`, no `force=true`.

Version identifiers are **arbitrary labels** (decision D2), not strict
SemVer. Allowed charset is strict: `^[A-Za-z0-9][A-Za-z0-9._-]*$`, and the
substring `..` is rejected — no slashes, backslashes, whitespace, or leading
dot/dash. This also guarantees a version is always a safe single path
segment and storage filename component. Examples: `1.2.3`, `v1.0.0`,
`release-2026-01`, `main`. A label literally named `latest` is just a label
if a client chooses it; the system creates no implicit `latest` version.

Storage object naming: `{project_id}-{version}` plus `.{extension}` when
the format has one (e.g. `myproject-1.2.3.tar.gz`).

## 5. Replacing a version

Prohibited (decision D6). Publish changed code under a new version. No
`PUT`, no conditional-request machinery.

## 6. Tasks and project versions

Task execution pins a concrete version (implemented): task requests carry
an explicit version in the path
(`POST /tasks/ansible-playbook/{project_id}/versions/{version}`), resolved
to a concrete stored version at creation time via `FindVersion` and retained
on the task record as `project_version` — never a moving alias resolved at
execution time. See
[`task-management-and-execution.md`](task-management-and-execution.md)
(version resolution and pinning in its §4), including the supersession of D5
for task resolution recorded there.

## 7. Design decisions (explicit)

| # | Decision | Choice |
|---|---|---|
| D1 | Version mandatory on upload? | **Yes** — required URI segment; no silent default |
| D2 | SemVer or arbitrary labels? | **Arbitrary labels**, strict charset above; documented here, not SemVer-validated |
| D3 | Block delete while tasks active? | **No** (snapshot fetch mitigates running tasks; queued tasks may fail) |
| D4 | Retention on delete? | **Immediate** — repository record and storage files removed for the deleted scope |
| D5 | `latest_version` pointer? | **Not exposed**, and there is no logical-project aggregate: a project is represented by its list of version objects (`GET /projects/{id}` returns every version snapshot) |
| D6 | Version replacement? | **Prohibited** — 409 on duplicate, no `PUT` |

## 8. Error mapping (API)

| Condition | HTTP | Mechanism |
|---|---|---|
| Version already exists | 409 | typed `ProjectAlreadyExistsError` |
| Project/version not found | 404 | sentinel `ErrProjectNotFound` (domain/core/error) |
| ID or version not provided | 400 | typed `ProjectNotProvidedError` / `ProjectVersionNotProvidedError` |
| Invalid version label / metadata / format / storage | 400 | validators (`ValidateProjectVersion`, request validation) |
| Unexpected repository/storage failure | 500 | wrapped service errors |

Layering of errors: semantic domain conditions are **typed errors in
`internal/domain/core/error`**; service packages keep only internal
operational message prefixes; HTTP handlers keep only transport-level
messages (multipart parsing, service-not-initialized). See
`project-persistence.md` for repository-level semantics.
