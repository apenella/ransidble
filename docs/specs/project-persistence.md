# Project Persistence Specification

How projects and their versions are stored by the local persistence layer.
Companion to `project-management-and-versioning.md` (API/contract level);
this document is the storage-level contract. The port is
`repository.ProjectRepository` (`internal/domain/ports/repository/project.go`);
the implementation described here is the local driver in
`internal/infrastructure/persistence/project/repository/local/`
(`DatabaseDriver`), with source packages in the local storage adapter
(`internal/infrastructure/persistence/project/store/`).

## 1. Layout

```
<repository_path>/<project_id>          one file per project
<storage_path>/<project_id>-<version>[.<ext>]   one file per version source package
```

- The repository file is named by the raw project ID (client-supplied URI
  segment). The storage file is the project's **reference**:
  `{project_id}-{version}` plus `.{extension}` when the format has an
  extension (`targz` → `tar.gz`; `plain` → no suffix, no trailing dot).
- Reference naming is what guarantees two versions never overwrite each
  other's source. **Legacy caveat:** records created before versioned
  references may store reference `{project_id}.{ext}` for several versions;
  a new version created at the same reference would overwrite that shared
  file. New creates always use versioned references.

## 2. Repository file format (RecordSet)

One JSON document per project — a *record set* of version records:

```json
{
  "hash": "<recordset-hash>",
  "created_at": "2026-01-01T00:00:00Z",
  "updated_at": "2026-01-01T00:00:00Z",
  "records": {
    "1.0.0": {
      "hash": "<record-hash>",
      "created_at": "2026-01-01T00:00:00Z",
      "updated_at": "2026-01-01T00:00:00Z",
      "data": {"format":"targz","name":"myproject","reference":"myproject-1.0.0.tar.gz","storage":"local","version":"1.0.0"}
    }
  }
}
```

### 2.1 Hashing (canonical compact JSON)

- **Record hash**: `sha256(compact(data))`, where `compact` is the
  canonical compact JSON form (`json.Compact`). `CreateRecord` stores the
  compacted bytes; `Verify` re-compacts before hashing, so integrity does
  not depend on whitespace/formatting.
- **Record-set hash**: `sha256(concat(sortedVersion + recordHash))` over
  versions sorted lexicographically. It binds the version keys to their
  record hashes (timestamps are not covered).
- Reads verify the record-set hash; a mismatch is an error
  (`ErrVerifyingRecordSet…`), never silently served.

### 2.2 Reading

`readV2(projectID)` loads and verifies the whole record set. Conversion to
entities stamps `Project.Version` **from the map key** (authoritative on
read — legacy records stored without a `version` field still report one)
and `Project.Name` from the stored data.

## 3. Repository operations and semantics

Port: `Find`, `FindV2`, `FindVersion`, `FindLatestUploadedVersion`, `FindAll`,
`Delete`, `DeleteVersion`, `Store`, `SafeStore` (all on `DatabaseDriver`).

| Operation | Semantics |
|---|---|
| `Find(id)` | Legacy convenience: the version labelled `latest` (`entity.FallbackVersion`). Errors if the project or that label is absent. Exists for not-yet-migrated internal callers; tasks/workspace now use `FindVersion` with the pinned version (see the task spec §4) and the API does not use it. |
| `FindV2(id)` | All versions of a project, sorted lexicographically by version. Missing project → wraps sentinel `ErrProjectNotFound` (domain/core/error). |
| `FindVersion(id, version)` | One version; empty version → `latest` (internal fallback only). Missing project **or** version → `ErrProjectNotFound` (matchable with `errors.Is`). |
| `FindLatestUploadedVersion(id)` | Most recently uploaded version: scans every record in the record-set loaded via `readV2`, picks the record with the maximum `created_at`, tie-broken by the lexicographically greatest version label (zero timestamps are treated as the oldest value, no special-casing). Missing project or empty/all-nil record-set → wraps `domainerror.ErrProjectNotFound` (version-miss shape); empty id → `ErrReadingRecord: ErrProjectIDIsNotProvided`. Does **not** consult or alter the literal `"latest"` label used by `Find`/`FindVersion(id, "latest")`. Declared in `internal/domain/ports/repository/project.go`; implemented by `DatabaseDriver` only. No schema or hash change. |
| `FindAll()` | Every version of every project (flattened), sorted by name then version. Unreadable record-sets are skipped (logged), not fatal. |
| `Store(id, version, project)` | Upsert: creates or **overwrites** that version. Internal capability — the API/service layer never uses it for uploads (immutability is enforced via `SafeStore`), so accident­al overwrite through the API is impossible. |
| `SafeStore(id, version, project)` | Creates only if that exact `(id, version)` is absent; otherwise `ErrProjectExists`. Other versions of the same project are unaffected. This is what backs the API's 409. |
| `Delete(id)` | Removes the whole record-set file (all versions). Dependent storage cleanup is the service's job (it enumerates `FindV2` first). |
| `DeleteVersion(id, version)` | Removes one version: missing project/version → `ErrProjectNotFound`; empty version → not-provided error; if it was the last version the file is removed, otherwise the record-set is rewritten with a recomputed hash. |

Version parameter handling (`Store`/`SafeStore`/`FindVersion`): the explicit
parameter is authoritative. Empty falls back to `project.Version`, then to
`latest`. If a non-empty `project.Version` disagrees with the parameter,
the operation fails (`ErrVersionMismatch`). On write, `project.Version` is
synced to the version used, so stored JSON always carries it.

Writes are whole-file read-modify-write (`readV2` → mutate → recompute hash
→ truncate+write). There is **no locking**: concurrent writes to the same
project may lose updates. Acceptable for the current single-process,
low-concurrency deployment; revisit before scaling workers/processes.

## 4. Version label validation

`entity.ValidateProjectVersion`: `^[A-Za-z0-9][A-Za-z0-9._-]*$` and no `..`
substring; empty rejected at entity level. Enforced at the API boundary
(request validation / URI segment) **and** in the create service
(defense in depth), because a version becomes both a record-set key and a
storage filename component — this validation is what makes that safe
(no `/`, `\`, leading dot/dash, whitespace, or traversal).

## 5. Error model

| Layer | Mechanism |
|---|---|
| Domain conditions | Typed errors + sentinel in `internal/domain/core/error` (`ErrProjectNotFound`, `ProjectAlreadyExistsError`, `ProjectNotProvidedError`, `ProjectIDNotProvidedError`, `ProjectVersionNotProvidedError`). Infrastructure wraps the sentinel so upper layers match with `errors.Is`/`errors.As` — importing core from infrastructure is the allowed direction. |
| Driver-internal | String constants in the driver package for log/error prefixes (`ErrReadingRecord`, `ErrVerifyingRecordSet`, …). A typed `RecordSetNotFoundError` marks missing files internally and is translated to the domain sentinel at the port boundary (`FindVersion`/`FindV2`/`DeleteVersion`). |
| Services | String prefixes for internal operational failures (`ErrFindingProject`, `ErrStoringProject`, …) in the service package; semantic outcomes are returned as the typed domain errors above. |
| HTTP handlers | Transport-level strings only (multipart parsing, not-initialized); status mapping is by typed error (404 not-found, 400 not-provided/invalid, 409 already-exists, 500 otherwise). |

## 6. Compatibility notes

- Records written before canonical-compact hashing used already-compact
  `json.Marshal(entity)` output, so their hashes are unchanged by the
  canonicalisation. Hand-written fixtures were rehashed.
- Files created before versioned references (`{id}.{ext}` shared across
  versions) remain readable; see the legacy caveat in §1.
- Deleting the last version removes the repository file, so a subsequent
  `FindV2`/`FindVersion` reports not-found (not an empty project).
