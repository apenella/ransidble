#!/usr/bin/env bash
# Human validation for Ransidble project-management flows.
#
# Starts the real server through the Makefile serve target in isolated
# container-local directories, drives the HTTP API as a user would, asserts
# status codes, headers and bodies, prints a greppable transcript, and
# always stops the server it started. This header is the single source for
# the step catalogue; the human-validation agent file only names the steps.
#
# Steps:
#   1  POST /projects/project-1 without a version segment -> 405
#   2  POST version v1.0.0 -> 201 + Location
#   3  POST version v1.1.0 -> 201 + Location
#   4  repeat POST v1.0.0 -> 409
#   5  traversal version segments -> 400/404, version list unchanged
#   6  GET project and GET /projects -> 200 with both version objects
#   7  GET versions -> ["v1.0.0","v1.1.0"]
#   8  GET version v1.0.0 -> 200 with its metadata object
#   9  GET unknown version v9.9.9 -> 404
#   10 upload v0.9.0 last (out of order), POST unversioned task creation -> 202 + Location, GET /tasks/{id} project_version == v0.9.0 (last uploaded, not lexicographic max); unknown project unversioned -> 404 TaskErrorResponse; v0.9.0 cleaned up
#   11 POST versioned task v1.0.0 -> 202 + Location /tasks/{id}, empty body
#   12 poll GET /tasks/{id} -> SUCCESS with pinned project_version v1.0.0
#   13 DELETE version v1.1.0 -> 204, then GET it -> 404, list -> ["v1.0.0"]
#   14 DELETE project -> 204, then GET project -> 404, list has no project-1
#
# Configuration is environment-only:
#   HUMANVAL_PORT               listen/publish port (default 18080, 1-65535)
#   HUMANVAL_READY_TIMEOUT_SECS readiness timeout in seconds (default 120)
#
# Exit codes:
#   0  server became ready and every step passed
#   1  at least one step failed or was skipped because a prerequisite failed
#   2  infrastructure failure: preflight, occupied port, server death,
#      readiness timeout, or interruption (INT/TERM)
#   3  usage error: unknown argument or invalid configuration value
#
# Output is plain text (no colour): START/READY lines, one
# [PASS]/[FAIL]/[SKIPPED] line per step, SUMMARY/RESULT lines, and CLEANUP.

set -uo pipefail

# --------------------------------------------------------------------------
# Globals (configuration is derived in validate_config / main)
# --------------------------------------------------------------------------

PORT=""
READY_TIMEOUT_SECS=""
BASE_URL=""
REPO_ROOT=""
FIXTURE=""
METADATA='{"format":"targz","storage":"local"}'

SCRATCH_DIR=""
SERVER_LOG=""
BODY_FILE=""
HEADERS_FILE=""

SERVER_PID=""
SERVER_PGID=""
SERVER_STARTED=0
CLEANUP_DONE=0

STATUS=""
BODY=""
HEADERS=""
CURL_RC=0
SERVER_DEAD=0

PASS_COUNT=0
FAIL_COUNT=0
SKIPPED_COUNT=0
STEP1_RESULT=""
STEP2_RESULT=""
STEP3_RESULT=""
STEP4_RESULT=""
STEP5_RESULT=""
STEP6_RESULT=""
STEP7_RESULT=""
STEP8_RESULT=""
STEP9_RESULT=""
STEP10_RESULT=""
STEP11_RESULT=""
STEP12_RESULT=""
STEP13_RESULT=""
STEP14_RESULT=""
TASK_ID=""

# --------------------------------------------------------------------------
# Usage
# --------------------------------------------------------------------------

usage() {
    local stream_fd
    stream_fd=1
    if [ "${1:-}" = "stderr" ]; then
        stream_fd=2
    fi
    {
        printf '%s\n' "Usage: bash scripts/human-validation.sh [-h|--help]"
        printf '\n'
        printf '%s\n' "Starts the Ransidble server via the Makefile serve target on a"
        printf '%s\n' "non-default port with isolated container-local repository and"
        printf '%s\n' "storage directories, runs the 14 project-management and task steps"
        printf '%s\n' "documented at the top of this script, then stops the server."
        printf '\n'
        printf '%s\n' "Environment configuration:"
        printf '%s\n' "  HUMANVAL_PORT               port to publish/listen on (default 18080)"
        printf '%s\n' "  HUMANVAL_READY_TIMEOUT_SECS readiness timeout in seconds (default 120)"
        printf '\n'
        printf '%s\n' "Exit codes: 0 pass, 1 step failure, 2 infrastructure failure, 3 usage."
    } >&${stream_fd}
}

# --------------------------------------------------------------------------
# Cleanup (EXIT trap; INT/TERM traps exit 2, which lands here)
# --------------------------------------------------------------------------

cleanup() {
    local rc=$?
    local pgid_to_kill
    local waited
    local port_code
    if [ "$CLEANUP_DONE" = "1" ]; then
        return "${rc}"
    fi
    CLEANUP_DONE=1
    if [ "$SERVER_STARTED" = "1" ] && [ -n "$SERVER_PID" ]; then
        pgid_to_kill="${SERVER_PGID:-}"
        if kill -0 "$SERVER_PID" 2>/dev/null; then
            if [ -n "$pgid_to_kill" ]; then
                kill -TERM -- "-${pgid_to_kill}" 2>/dev/null || kill -TERM "$SERVER_PID" 2>/dev/null || true
            else
                kill -TERM "$SERVER_PID" 2>/dev/null || true
            fi
            waited=0
            while [ "${waited}" -lt 10 ] && kill -0 "$SERVER_PID" 2>/dev/null; do
                sleep 1
                waited=$((waited + 1))
            done
            if kill -0 "$SERVER_PID" 2>/dev/null; then
                if [ -n "$pgid_to_kill" ]; then
                    kill -KILL -- "-${pgid_to_kill}" 2>/dev/null || kill -KILL "$SERVER_PID" 2>/dev/null || true
                else
                    kill -KILL "$SERVER_PID" 2>/dev/null || true
                fi
            fi
            wait "$SERVER_PID" 2>/dev/null || true
        fi
        port_code=$(curl -s -o /dev/null -w '%{http_code}' --max-time 3 "${BASE_URL}/projects" 2>/dev/null || true)
        if [ -z "${port_code}" ] || [ "${port_code}" = "000" ]; then
            printf '%s\n' "CLEANUP: server stopped"
        else
            printf '%s\n' "CLEANUP: WARNING port still responding (GET /projects -> ${port_code})"
        fi
    else
        printf '%s\n' "CLEANUP: no server started"
    fi
    if [ -n "$SCRATCH_DIR" ] && [ -d "$SCRATCH_DIR" ]; then
        rm -rf "$SCRATCH_DIR"
    fi
    exit "${rc}"
}

# --------------------------------------------------------------------------
# Configuration validation
# --------------------------------------------------------------------------

validate_config() {
    local port_number
    local timeout_number
    PORT="${HUMANVAL_PORT-18080}"
    READY_TIMEOUT_SECS="${HUMANVAL_READY_TIMEOUT_SECS-120}"
    case "$PORT" in
        ''|*[!0-9]*)
            printf '%s\n' "ERROR: HUMANVAL_PORT must be an integer between 1 and 65535 (got: ${PORT})" >&2
            return 1
            ;;
    esac
    port_number=$((10#${PORT}))
    if [ "${port_number}" -lt 1 ] || [ "${port_number}" -gt 65535 ]; then
        printf '%s\n' "ERROR: HUMANVAL_PORT must be an integer between 1 and 65535 (got: ${PORT})" >&2
        return 1
    fi
    case "$READY_TIMEOUT_SECS" in
        ''|*[!0-9]*)
            printf '%s\n' "ERROR: HUMANVAL_READY_TIMEOUT_SECS must be a positive integer (got: ${READY_TIMEOUT_SECS})" >&2
            return 1
            ;;
    esac
    timeout_number=$((10#${READY_TIMEOUT_SECS}))
    if [ "${timeout_number}" -lt 1 ]; then
        printf '%s\n' "ERROR: HUMANVAL_READY_TIMEOUT_SECS must be a positive integer (got: ${READY_TIMEOUT_SECS})" >&2
        return 1
    fi
    PORT="${port_number}"
    READY_TIMEOUT_SECS="${timeout_number}"
    BASE_URL="http://127.0.0.1:${PORT}"
    return 0
}

# --------------------------------------------------------------------------
# Preflight: repo files, tools, and a free port (nothing started yet)
# --------------------------------------------------------------------------

preflight_files() {
    local ok
    ok=0
    if [ ! -f "$REPO_ROOT/Makefile" ]; then
        printf '%s\n' "[FAIL] PREFLIGHT: Makefile not found in ${REPO_ROOT}"
        ok=1
    fi
    if [ ! -f "$REPO_ROOT/docker-compose.yaml" ]; then
        printf '%s\n' "[FAIL] PREFLIGHT: docker-compose.yaml not found in ${REPO_ROOT}"
        ok=1
    fi
    if [ ! -f "$FIXTURE" ]; then
        printf '%s\n' "[FAIL] PREFLIGHT: fixture not found: ${FIXTURE}"
        ok=1
    fi
    if ! command -v curl >/dev/null 2>&1; then
        printf '%s\n' "[FAIL] PREFLIGHT: curl not found on PATH"
        ok=1
    fi
    if ! command -v make >/dev/null 2>&1; then
        printf '%s\n' "[FAIL] PREFLIGHT: make not found on PATH"
        ok=1
    fi
    return "${ok}"
}

preflight_port() {
    local code
    code=$(curl -s -o /dev/null -w '%{http_code}' --max-time 3 "${BASE_URL}/projects" 2>/dev/null || true)
    if [ -n "$code" ] && [ "$code" != "000" ]; then
        printf '%s\n' "[FAIL] PREFLIGHT: port ${PORT} already responding (GET /projects -> ${code}); refusing to start"
        return 1
    fi
    return 0
}

# --------------------------------------------------------------------------
# Server lifecycle
# --------------------------------------------------------------------------

start_server() {
    local script_pgid
    local detected_pgid
    script_pgid=$(ps -o pgid= -p $$ 2>/dev/null | tr -d ' ' || true)
    printf '%s\n' "START: SERVECONF_DOCKER_RUN_PUBLISH_PORT=${PORT} SERVECONF_RANSIDBLE_SERVER_HTTP_LISTEN_ADDRESS=:${PORT} SERVECONF_RANSIDBLE_SERVER_LOG_LEVEL=info SERVECONF_RANSIDBLE_SERVER_PROJECT_REPOSITORY_LOCAL_PATH=/tmp/humanval/repository SERVECONF_RANSIDBLE_SERVER_PROJECT_STORAGE_LOCAL_PATH=/tmp/humanval/storage make serve"
    if command -v setsid >/dev/null 2>&1; then
        setsid env \
            SERVECONF_DOCKER_RUN_PUBLISH_PORT="${PORT}" \
            SERVECONF_RANSIDBLE_SERVER_HTTP_LISTEN_ADDRESS=":${PORT}" \
            SERVECONF_RANSIDBLE_SERVER_LOG_LEVEL=info \
            SERVECONF_RANSIDBLE_SERVER_PROJECT_REPOSITORY_LOCAL_PATH=/tmp/humanval/repository \
            SERVECONF_RANSIDBLE_SERVER_PROJECT_STORAGE_LOCAL_PATH=/tmp/humanval/storage \
            make serve >"$SERVER_LOG" 2>&1 &
        SERVER_PID=$!
        SERVER_STARTED=1
        detected_pgid=$(ps -o pgid= -p "$SERVER_PID" 2>/dev/null | tr -d ' ' || true)
        SERVER_PGID=""
        if [ -n "$detected_pgid" ] && [ "$detected_pgid" != "$script_pgid" ]; then
            SERVER_PGID="${detected_pgid}"
        else
            printf '%s\n' "START: WARNING could not isolate server process group; cleanup will signal only the leader PID"
        fi
    else
        # Fallback when setsid is absent: plain background launch. Cleanup
        # then signals only SERVER_PID (never a process group), because the
        # server would share this script's process group.
        printf '%s\n' "START: WARNING setsid not found; falling back to plain background launch (cleanup signals leader PID only)"
        env \
            SERVECONF_DOCKER_RUN_PUBLISH_PORT="${PORT}" \
            SERVECONF_RANSIDBLE_SERVER_HTTP_LISTEN_ADDRESS=":${PORT}" \
            SERVECONF_RANSIDBLE_SERVER_LOG_LEVEL=info \
            SERVECONF_RANSIDBLE_SERVER_PROJECT_REPOSITORY_LOCAL_PATH=/tmp/humanval/repository \
            SERVECONF_RANSIDBLE_SERVER_PROJECT_STORAGE_LOCAL_PATH=/tmp/humanval/storage \
            make serve >"$SERVER_LOG" 2>&1 &
        SERVER_PID=$!
        SERVER_PGID=""
        SERVER_STARTED=1
    fi
    return 0
}

wait_ready() {
    local started_at
    local elapsed
    local code
    started_at=$SECONDS
    elapsed=0
    code=""
    while [ "${elapsed}" -lt "${READY_TIMEOUT_SECS}" ]; do
        if ! kill -0 "$SERVER_PID" 2>/dev/null; then
            printf '%s\n' "[FAIL] READY: server process ${SERVER_PID} exited before becoming ready"
            printf '%s\n' "--- server log (last 100 lines) ---"
            tail -n 100 "$SERVER_LOG"
            printf '%s\n' "--- end server log ---"
            return 1
        fi
        code=$(curl -s -o /dev/null -w '%{http_code}' --max-time 5 "${BASE_URL}/projects" 2>/dev/null || true)
        if [ "$code" = "200" ]; then
            printf '%s\n' "READY: GET /projects -> 200 (after ${elapsed}s)"
            return 0
        fi
        sleep 2
        elapsed=$((SECONDS - started_at))
    done
    printf '%s\n' "[FAIL] READY: server not ready within ${READY_TIMEOUT_SECS}s (last GET /projects -> ${code})"
    printf '%s\n' "--- server log (last 100 lines) ---"
    tail -n 100 "$SERVER_LOG"
    printf '%s\n' "--- end server log ---"
    return 1
}

# --------------------------------------------------------------------------
# HTTP helper and assertions (assertions return 0/1, never exit)
# --------------------------------------------------------------------------

http_request() {
    local method
    local path
    method="$1"
    path="$2"
    shift 2
    STATUS=$(curl -s -D "$HEADERS_FILE" -o "$BODY_FILE" -w '%{http_code}' --max-time 15 "$@" -X "$method" "${BASE_URL}${path}")
    CURL_RC=$?
    BODY=$(cat "$BODY_FILE" 2>/dev/null || true)
    HEADERS=$(cat "$HEADERS_FILE" 2>/dev/null || true)
    if [ "$CURL_RC" -ne 0 ] || [ -z "$STATUS" ] || [ "$STATUS" = "000" ]; then
        SERVER_DEAD=1
        printf '%s\n' "ERROR: ${method} ${path} request failed (curl_rc=${CURL_RC} status=${STATUS:-none}); treating server as unreachable"
    fi
    return 0
}

assert_status() {
    local expected
    expected="$1"
    printf '%s\n' "  expected status=${expected} actual status=${STATUS}"
    if [ "$STATUS" = "$expected" ]; then
        return 0
    fi
    printf '%s\n' "  assertion failed: status expected=${expected} actual=${STATUS} body=${BODY}"
    return 1
}

assert_status_one_of() {
    local expected_list
    local candidate
    expected_list=""
    for candidate in "$@"; do
        if [ -z "$expected_list" ]; then
            expected_list="${candidate}"
        else
            expected_list="${expected_list}|${candidate}"
        fi
    done
    printf '%s\n' "  expected status one of {${expected_list}} actual status=${STATUS}"
    for candidate in "$@"; do
        if [ "$STATUS" = "$candidate" ]; then
            return 0
        fi
    done
    printf '%s\n' "  assertion failed: status expected one of {${expected_list}} actual=${STATUS} body=${BODY}"
    return 1
}

assert_body_exact() {
    local expected
    expected="$1"
    printf '%s\n' "  expected body=${expected}"
    printf '%s\n' "  actual body=${BODY}"
    if [ "$BODY" = "$expected" ]; then
        return 0
    fi
    printf '%s\n' "  assertion failed: body expected=${expected} actual=${BODY}"
    return 1
}

assert_body_one_of() {
    local candidate
    printf '%s\n' "  expected body one of: $*"
    printf '%s\n' "  actual body=${BODY}"
    for candidate in "$@"; do
        if [ "$BODY" = "$candidate" ]; then
            return 0
        fi
    done
    printf '%s\n' "  assertion failed: body expected one of [$*] actual=${BODY}"
    return 1
}

assert_body_not_contains() {
    local needle
    needle="$1"
    printf '%s\n' "  expected body without '${needle}' actual body=${BODY}"
    case "$BODY" in
        *"${needle}"*)
            printf '%s\n' "  assertion failed: body must not contain '${needle}' actual=${BODY}"
            return 1
            ;;
    esac
    return 0
}

assert_body_contains() {
    local needle
    needle="$1"
    printf '%s\n' "  expected body containing '${needle}' actual body=${BODY}"
    case "$BODY" in
        *"${needle}"*)
            return 0
            ;;
    esac
    printf '%s\n' "  assertion failed: body must contain '${needle}' actual=${BODY}"
    return 1
}

assert_header_prefix() {
    local header_name
    local prefix
    local actual
    header_name="$1"
    prefix="$2"
    actual=$(printf '%s\n' "$HEADERS" | tr -d '\r' | grep -i "^${header_name}:" | head -n 1 | sed 's/^[^:]*:[[:space:]]*//' | sed 's/[[:space:]]*$//' || true)
    printf '%s\n' "  expected header ${header_name} with prefix=${prefix} actual=${actual}"
    case "$actual" in
        "${prefix}"?*)
            return 0
            ;;
    esac
    printf '%s\n' "  assertion failed: header ${header_name} expected prefix=${prefix} plus non-empty remainder actual=${actual}"
    return 1
}

assert_header() {
    local header_name
    local expected
    local actual
    header_name="$1"
    expected="$2"
    actual=$(printf '%s\n' "$HEADERS" | tr -d '\r' | grep -i "^${header_name}:" | head -n 1 | sed 's/^[^:]*:[[:space:]]*//' | sed 's/[[:space:]]*$//' || true)
    printf '%s\n' "  expected header ${header_name}=${expected} actual=${actual}"
    if [ "$actual" = "$expected" ]; then
        return 0
    fi
    printf '%s\n' "  assertion failed: header ${header_name} expected=${expected} actual=${actual}"
    return 1
}

# --------------------------------------------------------------------------
# Result recording
# --------------------------------------------------------------------------

record_result() {
    local step_number
    local label
    local result
    local reason
    step_number="$1"
    label="$2"
    result="$3"
    reason="${4:-}"
    case "$result" in
        PASS)
            PASS_COUNT=$((PASS_COUNT + 1))
            printf '%s\n' "[PASS] STEP ${step_number} ${label}"
            ;;
        FAIL)
            FAIL_COUNT=$((FAIL_COUNT + 1))
            if [ -n "$reason" ]; then
                printf '%s\n' "[FAIL] STEP ${step_number} ${label}: ${reason}"
            else
                printf '%s\n' "[FAIL] STEP ${step_number} ${label}"
            fi
            ;;
        SKIPPED)
            SKIPPED_COUNT=$((SKIPPED_COUNT + 1))
            if [ -n "$reason" ]; then
                printf '%s\n' "[SKIPPED] STEP ${step_number} ${label}: ${reason}"
            else
                printf '%s\n' "[SKIPPED] STEP ${step_number} ${label}"
            fi
            ;;
    esac
    case "$step_number" in
        1) STEP1_RESULT="$result" ;;
        2) STEP2_RESULT="$result" ;;
        3) STEP3_RESULT="$result" ;;
        4) STEP4_RESULT="$result" ;;
        5) STEP5_RESULT="$result" ;;
        6) STEP6_RESULT="$result" ;;
        7) STEP7_RESULT="$result" ;;
        8) STEP8_RESULT="$result" ;;
        9) STEP9_RESULT="$result" ;;
        10) STEP10_RESULT="$result" ;;
        11) STEP11_RESULT="$result" ;;
        12) STEP12_RESULT="$result" ;;
        13) STEP13_RESULT="$result" ;;
        14) STEP14_RESULT="$result" ;;
    esac
}

print_summary() {
    local overall
    overall="FAIL"
    if [ "$FAIL_COUNT" -eq 0 ] && [ "$SKIPPED_COUNT" -eq 0 ]; then
        overall="PASS"
    fi
    printf '%s\n' "SUMMARY: PASS=${PASS_COUNT} FAIL=${FAIL_COUNT} SKIPPED=${SKIPPED_COUNT}"
    printf '%s\n' "RESULT: ${overall}"
}

# --------------------------------------------------------------------------
# Steps 1-14 (each returns 0 on pass, 1 on failure; none of them exits)
# --------------------------------------------------------------------------

step_1() {
    local ok
    ok=0
    http_request POST "/projects/project-1" -F "metadata=${METADATA};type=application/json" -F "file=@${FIXTURE}"
    assert_status "405" || ok=1
    return "${ok}"
}

step_2() {
    local ok
    ok=0
    http_request POST "/projects/project-1/versions/v1.0.0" -F "metadata=${METADATA};type=application/json" -F "file=@${FIXTURE}"
    assert_status "201" || ok=1
    assert_header "Location" "/projects/project-1/versions/v1.0.0" || ok=1
    return "${ok}"
}

step_3() {
    local ok
    ok=0
    http_request POST "/projects/project-1/versions/v1.1.0" -F "metadata=${METADATA};type=application/json" -F "file=@${FIXTURE}"
    assert_status "201" || ok=1
    assert_header "Location" "/projects/project-1/versions/v1.1.0" || ok=1
    return "${ok}"
}

step_4() {
    local ok
    ok=0
    http_request POST "/projects/project-1/versions/v1.0.0" -F "metadata=${METADATA};type=application/json" -F "file=@${FIXTURE}"
    assert_status "409" || ok=1
    return "${ok}"
}

step_5() {
    local ok
    ok=0
    http_request POST "/projects/project-1/versions/..%2F..%2Fevil" -F "metadata=${METADATA};type=application/json" -F "file=@${FIXTURE}"
    printf '%s\n' "  step 5 encoded-traversal attempt actual status=${STATUS} body=${BODY}"
    assert_status_one_of "400" "404" || ok=1
    http_request GET "/projects/project-1/versions"
    assert_status "200" || ok=1
    assert_body_exact '["v1.0.0","v1.1.0"]' || ok=1
    http_request POST "/projects/project-1/versions/../../../tmp/evil" --path-as-is -F "metadata=${METADATA};type=application/json" -F "file=@${FIXTURE}"
    printf '%s\n' "  step 5 raw-traversal attempt actual status=${STATUS} body=${BODY}"
    assert_status_one_of "400" "404" || ok=1
    http_request GET "/projects/project-1/versions"
    assert_status "200" || ok=1
    assert_body_exact '["v1.0.0","v1.1.0"]' || ok=1
    return "${ok}"
}

step_6() {
    local ok
    local expected_project
    local expected_all
    ok=0
    expected_project='[{"format":"targz","name":"project-1","reference":"project-1-v1.0.0.tar.gz","storage":"local","version":"v1.0.0"},{"format":"targz","name":"project-1","reference":"project-1-v1.1.0.tar.gz","storage":"local","version":"v1.1.0"}]'
    expected_all='[{"format":"targz","name":"project-1","reference":"project-1-v1.0.0.tar.gz","storage":"local","version":"v1.0.0"},{"format":"targz","name":"project-1","reference":"project-1-v1.1.0.tar.gz","storage":"local","version":"v1.1.0"}]'
    http_request GET "/projects/project-1"
    printf '%s\n' "  step 6 GET /projects/project-1 actual status=${STATUS}"
    assert_status "200" || ok=1
    assert_body_exact "${expected_project}" || ok=1
    http_request GET "/projects"
    printf '%s\n' "  step 6 GET /projects actual status=${STATUS} actual body=${BODY}"
    assert_status "200" || ok=1
    assert_body_exact "${expected_all}" || ok=1
    return "${ok}"
}

step_7() {
    local ok
    ok=0
    http_request GET "/projects/project-1/versions"
    assert_status "200" || ok=1
    assert_body_exact '["v1.0.0","v1.1.0"]' || ok=1
    return "${ok}"
}

step_8() {
    local ok
    local expected
    ok=0
    expected='{"format":"targz","name":"project-1","reference":"project-1-v1.0.0.tar.gz","storage":"local","version":"v1.0.0"}'
    http_request GET "/projects/project-1/versions/v1.0.0"
    assert_status "200" || ok=1
    assert_body_exact "${expected}" || ok=1
    return "${ok}"
}

step_9() {
    local ok
    ok=0
    http_request GET "/projects/project-1/versions/v9.9.9"
    assert_status "404" || ok=1
    return "${ok}"
}

step_10() {
    local ok
    local location
    local task_id
    ok=0
    # Upload v0.9.0 AFTER v1.0.0/v1.1.0 (steps 2/3): it is lexicographically
    # smallest but most recently uploaded, so an unversioned task must pin
    # v0.9.0 -- proving resolution by upload time, not by label ordering
    # and not via the literal "latest" label.
    # NOTE: failed-upload exclusion (a failed upload must not become the
    # latest uploaded version) is not exercised here; this script performs
    # no fault injection and makes no E2E claim about it.
    http_request POST "/projects/project-1/versions/v0.9.0" -F "metadata=${METADATA};type=application/json" -F "file=@${FIXTURE}"
    assert_status "201" || ok=1
    assert_header "Location" "/projects/project-1/versions/v0.9.0" || ok=1
    # Unversioned task creation resolves the latest uploaded version and
    # pins it on the task: 202 Accepted + Location /tasks/{id}, empty body.
    http_request POST "/tasks/ansible-playbook/project-1" -H "Content-Type: application/json" -d '{"playbooks":["site.yml"],"inventory":"127.0.0.1,","connection":"local"}'
    assert_status "202" || ok=1
    assert_body_exact "" || ok=1
    assert_header_prefix "Location" "/tasks/" || ok=1
    location=$(printf '%s\n' "$HEADERS" | tr -d '\r' | grep -i "^Location:" | head -n 1 | sed 's/^[^:]*:[[:space:]]*//' | sed 's/[[:space:]]*$//' || true)
    task_id="${location#/tasks/}"
    printf '%s\n' "  step 10 unversioned Location=${location} task_id=${task_id}"
    if [ -z "$task_id" ]; then
        printf '%s\n' "  assertion failed: task_id is empty after stripping /tasks/ from Location"
        ok=1
    else
        # GET /tasks/{id}: the pinned project_version must be the last
        # uploaded concrete label (v0.9.0), not v1.1.0 (lexicographic max).
        http_request GET "/tasks/${task_id}"
        assert_status "200" || ok=1
        assert_body_contains '"project_id":"project-1"' || ok=1
        assert_body_contains '"project_version":"v0.9.0"' || ok=1
    fi
    # Unknown project unversioned -> 404 TaskErrorResponse before acceptance.
    http_request POST "/tasks/ansible-playbook/project-unknown" -H "Content-Type: application/json" -d '{"playbooks":["site.yml"],"inventory":"127.0.0.1,","connection":"local"}'
    assert_status "404" || ok=1
    assert_body_contains '"error"' || ok=1
    assert_body_contains '"status":404' || ok=1
    # Clean up the out-of-order version so steps 11-14 see the original
    # v1.0.0/v1.1.0 record-set (step 13 expects ["v1.0.0"] after deleting
    # v1.1.0).
    http_request DELETE "/projects/project-1/versions/v0.9.0"
    assert_status "204" || ok=1
    http_request GET "/projects/project-1/versions"
    assert_status "200" || ok=1
    assert_body_exact '["v1.0.0","v1.1.0"]' || ok=1
    return "${ok}"
}

step_11() {
    local ok
    local location
    ok=0
    http_request POST "/tasks/ansible-playbook/project-1/versions/v1.0.0" -H "Content-Type: application/json" -d '{"playbooks":["site.yml"],"inventory":"127.0.0.1,","connection":"local"}'
    assert_status "202" || ok=1
    assert_body_exact "" || ok=1
    assert_header_prefix "Location" "/tasks/" || ok=1
    location=$(printf '%s\n' "$HEADERS" | tr -d '\r' | grep -i "^Location:" | head -n 1 | sed 's/^[^:]*:[[:space:]]*//' | sed 's/[[:space:]]*$//' || true)
    TASK_ID="${location#/tasks/}"
    printf '%s\n' "  step 11 Location=${location} TASK_ID=${TASK_ID}"
    if [ -z "$TASK_ID" ]; then
        printf '%s\n' "  assertion failed: TASK_ID is empty after stripping /tasks/ from Location"
        ok=1
    fi
    return "${ok}"
}

step_12() {
    local ok
    local started_at
    local elapsed
    local succeeded
    ok=0
    started_at=$SECONDS
    elapsed=0
    succeeded=0
    while [ "${elapsed}" -lt 90 ]; do
        if [ "$SERVER_DEAD" = "1" ]; then
            printf '%s\n' "  assertion failed: server unreachable while polling task ${TASK_ID}"
            return 1
        fi
        http_request GET "/tasks/${TASK_ID}"
        if [ "$SERVER_DEAD" = "1" ]; then
            printf '%s\n' "  assertion failed: server unreachable while polling task ${TASK_ID}"
            return 1
        fi
        assert_status "200" || ok=1
        printf '%s\n' "  step 12 poll elapsed=${elapsed}s status=${STATUS} body=${BODY}"
        case "$BODY" in
            *'"status":"SUCCESS"'*)
                succeeded=1
                break
                ;;
            *'"status":"FAILED"'*)
                printf '%s\n' "  assertion failed: task FAILED body=${BODY}"
                return 1
                ;;
        esac
        sleep 2
        elapsed=$((SECONDS - started_at))
    done
    if [ "$succeeded" != "1" ]; then
        printf '%s\n' "  assertion failed: task did not reach SUCCESS within 90s body=${BODY}"
        return 1
    fi
    assert_status "200" || ok=1
    assert_body_contains '"project_id":"project-1"' || ok=1
    assert_body_contains '"project_version":"v1.0.0"' || ok=1
    return "${ok}"
}

step_13() {
    local ok
    ok=0
    http_request DELETE "/projects/project-1/versions/v1.1.0"
    assert_status "204" || ok=1
    http_request GET "/projects/project-1/versions/v1.1.0"
    assert_status "404" || ok=1
    http_request GET "/projects/project-1/versions"
    assert_status "200" || ok=1
    assert_body_exact '["v1.0.0"]' || ok=1
    return "${ok}"
}

step_14() {
    local ok
    ok=0
    http_request DELETE "/projects/project-1"
    assert_status "204" || ok=1
    http_request GET "/projects/project-1"
    assert_status "404" || ok=1
    http_request GET "/projects"
    assert_status "200" || ok=1
    assert_body_one_of '[]' 'null' || ok=1
    assert_body_not_contains 'project-1' || ok=1
    printf '%s\n' "NOTE: filesystem (repository/storage) check not performed from host — container-local dirs are not visible on the host; deletion verified via API only."
    return "${ok}"
}

# --------------------------------------------------------------------------
# Step orchestration: continue-on-failure with prerequisite SKIPPED handling
# --------------------------------------------------------------------------

run_steps() {
    local rc
    rc=0

    if [ "$SERVER_DEAD" = "1" ]; then
        record_result 1 "POST /projects/project-1 (no version) -> 405" SKIPPED "server unreachable"
    else
        step_1; rc=$?
        if [ "$rc" -eq 0 ]; then
            record_result 1 "POST /projects/project-1 (no version) -> 405" PASS
        else
            record_result 1 "POST /projects/project-1 (no version) -> 405" FAIL "see assertion detail above"
        fi
    fi

    if [ "$SERVER_DEAD" = "1" ]; then
        record_result 2 "create version v1.0.0 -> 201 + Location" SKIPPED "server unreachable"
    else
        step_2; rc=$?
        if [ "$rc" -eq 0 ]; then
            record_result 2 "create version v1.0.0 -> 201 + Location" PASS
        else
            record_result 2 "create version v1.0.0 -> 201 + Location" FAIL "see assertion detail above"
        fi
    fi

    if [ "$SERVER_DEAD" = "1" ]; then
        record_result 3 "create version v1.1.0 -> 201 + Location" SKIPPED "server unreachable"
    else
        step_3; rc=$?
        if [ "$rc" -eq 0 ]; then
            record_result 3 "create version v1.1.0 -> 201 + Location" PASS
        else
            record_result 3 "create version v1.1.0 -> 201 + Location" FAIL "see assertion detail above"
        fi
    fi

    if [ "$SERVER_DEAD" = "1" ]; then
        record_result 4 "repeat create v1.0.0 -> 409" SKIPPED "server unreachable"
    elif [ "$STEP2_RESULT" != "PASS" ]; then
        record_result 4 "repeat create v1.0.0 -> 409" SKIPPED "prerequisite STEP 2 did not PASS"
    else
        step_4; rc=$?
        if [ "$rc" -eq 0 ]; then
            record_result 4 "repeat create v1.0.0 -> 409" PASS
        else
            record_result 4 "repeat create v1.0.0 -> 409" FAIL "see assertion detail above"
        fi
    fi

    if [ "$SERVER_DEAD" = "1" ]; then
        record_result 5 "traversal version segments rejected, list unchanged" SKIPPED "server unreachable"
    elif [ "$STEP2_RESULT" != "PASS" ] || [ "$STEP3_RESULT" != "PASS" ]; then
        record_result 5 "traversal version segments rejected, list unchanged" SKIPPED "prerequisite STEP 2/3 did not PASS"
    else
        step_5; rc=$?
        if [ "$rc" -eq 0 ]; then
            record_result 5 "traversal version segments rejected, list unchanged" PASS
        else
            record_result 5 "traversal version segments rejected, list unchanged" FAIL "see assertion detail above"
        fi
    fi

    if [ "$SERVER_DEAD" = "1" ]; then
        record_result 6 "GET project and GET /projects list both versions" SKIPPED "server unreachable"
    elif [ "$STEP2_RESULT" != "PASS" ] || [ "$STEP3_RESULT" != "PASS" ]; then
        record_result 6 "GET project and GET /projects list both versions" SKIPPED "prerequisite STEP 2/3 did not PASS"
    else
        step_6; rc=$?
        if [ "$rc" -eq 0 ]; then
            record_result 6 "GET project and GET /projects list both versions" PASS
        else
            record_result 6 "GET project and GET /projects list both versions" FAIL "see assertion detail above"
        fi
    fi

    if [ "$SERVER_DEAD" = "1" ]; then
        record_result 7 "GET versions -> [v1.0.0, v1.1.0]" SKIPPED "server unreachable"
    elif [ "$STEP2_RESULT" != "PASS" ] || [ "$STEP3_RESULT" != "PASS" ]; then
        record_result 7 "GET versions -> [v1.0.0, v1.1.0]" SKIPPED "prerequisite STEP 2/3 did not PASS"
    else
        step_7; rc=$?
        if [ "$rc" -eq 0 ]; then
            record_result 7 "GET versions -> [v1.0.0, v1.1.0]" PASS
        else
            record_result 7 "GET versions -> [v1.0.0, v1.1.0]" FAIL "see assertion detail above"
        fi
    fi

    if [ "$SERVER_DEAD" = "1" ]; then
        record_result 8 "GET version v1.0.0 metadata" SKIPPED "server unreachable"
    elif [ "$STEP2_RESULT" != "PASS" ]; then
        record_result 8 "GET version v1.0.0 metadata" SKIPPED "prerequisite STEP 2 did not PASS"
    else
        step_8; rc=$?
        if [ "$rc" -eq 0 ]; then
            record_result 8 "GET version v1.0.0 metadata" PASS
        else
            record_result 8 "GET version v1.0.0 metadata" FAIL "see assertion detail above"
        fi
    fi

    if [ "$SERVER_DEAD" = "1" ]; then
        record_result 9 "GET unknown version v9.9.9 -> 404" SKIPPED "server unreachable"
    else
        step_9; rc=$?
        if [ "$rc" -eq 0 ]; then
            record_result 9 "GET unknown version v9.9.9 -> 404" PASS
        else
            record_result 9 "GET unknown version v9.9.9 -> 404" FAIL "see assertion detail above"
        fi
    fi

    if [ "$SERVER_DEAD" = "1" ]; then
        record_result 10 "POST unversioned task creation -> 202 + Location, pinned last-uploaded v0.9.0; unknown project -> 404" SKIPPED "server unreachable"
    else
        step_10; rc=$?
        if [ "$rc" -eq 0 ]; then
            record_result 10 "POST unversioned task creation -> 202 + Location, pinned last-uploaded v0.9.0; unknown project -> 404" PASS
        else
            record_result 10 "POST unversioned task creation -> 202 + Location, pinned last-uploaded v0.9.0; unknown project -> 404" FAIL "see assertion detail above"
        fi
    fi

    if [ "$SERVER_DEAD" = "1" ]; then
        record_result 11 "POST versioned task v1.0.0 -> 202 + Location" SKIPPED "server unreachable"
    elif [ "$STEP2_RESULT" != "PASS" ]; then
        record_result 11 "POST versioned task v1.0.0 -> 202 + Location" SKIPPED "prerequisite STEP 2 did not PASS"
    else
        step_11; rc=$?
        if [ "$rc" -eq 0 ]; then
            record_result 11 "POST versioned task v1.0.0 -> 202 + Location" PASS
        else
            record_result 11 "POST versioned task v1.0.0 -> 202 + Location" FAIL "see assertion detail above"
        fi
    fi

    if [ "$SERVER_DEAD" = "1" ]; then
        record_result 12 "poll task -> SUCCESS with pinned project_version" SKIPPED "server unreachable"
    elif [ "$STEP11_RESULT" != "PASS" ]; then
        record_result 12 "poll task -> SUCCESS with pinned project_version" SKIPPED "prerequisite STEP 11 did not PASS"
    else
        step_12; rc=$?
        if [ "$rc" -eq 0 ]; then
            record_result 12 "poll task -> SUCCESS with pinned project_version" PASS
        else
            record_result 12 "poll task -> SUCCESS with pinned project_version" FAIL "see assertion detail above"
        fi
    fi

    if [ "$SERVER_DEAD" = "1" ]; then
        record_result 13 "DELETE version v1.1.0 -> 204, then 404, list updated" SKIPPED "server unreachable"
    elif [ "$STEP3_RESULT" != "PASS" ]; then
        record_result 13 "DELETE version v1.1.0 -> 204, then 404, list updated" SKIPPED "prerequisite STEP 3 did not PASS"
    else
        step_13; rc=$?
        if [ "$rc" -eq 0 ]; then
            record_result 13 "DELETE version v1.1.0 -> 204, then 404, list updated" PASS
        else
            record_result 13 "DELETE version v1.1.0 -> 204, then 404, list updated" FAIL "see assertion detail above"
        fi
    fi

    if [ "$SERVER_DEAD" = "1" ]; then
        record_result 14 "DELETE project -> 204, then 404, list empty" SKIPPED "server unreachable"
    elif [ "$STEP2_RESULT" != "PASS" ]; then
        record_result 14 "DELETE project -> 204, then 404, list empty" SKIPPED "prerequisite STEP 2 did not PASS"
    else
        step_14; rc=$?
        if [ "$rc" -eq 0 ]; then
            record_result 14 "DELETE project -> 204, then 404, list empty" PASS
        else
            record_result 14 "DELETE project -> 204, then 404, list empty" FAIL "see assertion detail above"
        fi
    fi
}

# --------------------------------------------------------------------------
# Main
# --------------------------------------------------------------------------

main() {
    local script_dir
    local arg_count
    script_dir=""
    arg_count=$#

    if [ "$arg_count" -eq 1 ] && { [ "$1" = "-h" ] || [ "$1" = "--help" ]; }; then
        usage stdout
        exit 0
    fi
    if [ "$arg_count" -ne 0 ]; then
        printf '%s\n' "ERROR: unknown argument(s): $*" >&2
        usage stderr
        exit 3
    fi

    if ! validate_config; then
        usage stderr
        exit 3
    fi

    trap cleanup EXIT
    trap 'exit 2' INT TERM

    script_dir=$(CDPATH= cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)
    if [ -z "$script_dir" ]; then
        printf '%s\n' "[FAIL] PREFLIGHT: cannot resolve script directory"
        exit 2
    fi
    REPO_ROOT=$(dirname -- "$script_dir")
    FIXTURE="${REPO_ROOT}/test/fixtures/projects/project-1.tar.gz"
    if ! CDPATH= cd -- "$REPO_ROOT" 2>/dev/null; then
        printf '%s\n' "[FAIL] PREFLIGHT: cannot cd to repo root ${REPO_ROOT}"
        exit 2
    fi

    if ! preflight_files; then
        exit 2
    fi
    if ! preflight_port; then
        exit 2
    fi

    SCRATCH_DIR=$(mktemp -d)
    if [ -z "$SCRATCH_DIR" ] || [ ! -d "$SCRATCH_DIR" ]; then
        printf '%s\n' "[FAIL] PREFLIGHT: cannot create scratch directory"
        exit 2
    fi
    SERVER_LOG="${SCRATCH_DIR}/server.log"
    BODY_FILE="${SCRATCH_DIR}/body.txt"
    HEADERS_FILE="${SCRATCH_DIR}/headers.txt"
    : >"$SERVER_LOG"
    : >"$BODY_FILE"
    : >"$HEADERS_FILE"

    start_server

    if ! wait_ready; then
        exit 2
    fi

    run_steps
    print_summary

    if [ "$SERVER_DEAD" = "1" ]; then
        exit 2
    fi
    if [ "$FAIL_COUNT" -ne 0 ] || [ "$SKIPPED_COUNT" -ne 0 ]; then
        exit 1
    fi
    exit 0
}

main "$@"
