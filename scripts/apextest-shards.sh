#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
artifact_root="${1:-${TMPDIR:-/tmp}/glade-apextest-local}"
history_path="${CI_APEXTEST_HISTORY_PATH:-${artifact_root}/duration-history.json}"
mkdir -p "${artifact_root}"

timeout_seconds="${GLADE_APEXTEST_SHARD_TIMEOUT_SECONDS:-2100}"
if [[ ! "${timeout_seconds}" =~ ^[0-9]+$ ]] || [[ "${timeout_seconds}" -lt 1 ]]; then
	echo "GLADE_APEXTEST_SHARD_TIMEOUT_SECONDS must be a positive integer" >&2
	exit 2
fi
timeout_cmd=()
if command -v gtimeout >/dev/null 2>&1; then
	timeout_cmd=(gtimeout --kill-after=1s "${timeout_seconds}")
elif command -v timeout >/dev/null 2>&1; then
	timeout_cmd=(timeout --kill-after=1s "${timeout_seconds}")
else
	echo "warning: no timeout command found; ci-go-test's 30m Go test timeout remains active" >&2
fi

pids=()
shard_dirs=()
drain_pids=()
drain_cleanup_pids=()
drain_within() {
    local drain_pid="$1" deadline=$((SECONDS + $2))
    while kill -0 "${drain_pid}" 2>/dev/null; do
        if (( SECONDS >= deadline )); then return 1; fi
        sleep 0.05
    done
}

enforce_drain_deadline() {
    local drain_pid="$1" groups_dir="$2" group_file
    set +m
    # Give this wrapper's detached cleanup time to finish. If it was killed
    # before cleanup could start, kill only the groups recorded for this shard.
    if ! drain_within "${drain_pid}" 15; then
        for group_file in "${groups_dir}/"*; do
            if [[ -f "${group_file}" ]]; then
                kill -KILL -- "-${group_file##*/}" 2>/dev/null || true
            fi
        done
        if ! drain_within "${drain_pid}" 5; then
            kill "${drain_pid}" 2>/dev/null || true
            echo "apextest shard cleanup did not finish; per-shard logs and evidence remain under ${artifact_root}" >&2
            return 1
        fi
    fi
}

shard_count="${CI_APEXTEST_SHARDS:-2}"
case "${shard_count}" in 2|6|12|16|24) ;; *) echo "CI_APEXTEST_SHARDS must be 2, 6, 12, 16, or 24" >&2; exit 2;; esac
jobs="${GLADE_APEXTEST_SHARD_JOBS:-2}"
if [[ ! "${jobs}" =~ ^[0-9]+$ ]] || [[ "${jobs}" -lt 1 ]]; then
    echo "GLADE_APEXTEST_SHARD_JOBS must be positive" >&2
    exit 2
fi
drain_dir="$(mktemp -d "${TMPDIR:-/tmp}/glade-apextest-drain.XXXXXX")"
trap 'rm -rf -- "${drain_dir}"' EXIT

status=0
wait_batch() {
    if [[ -z "${drain_pids[0]:-}" ]]; then return 0; fi
    local cancelling="${1:-0}" pid rc slot pending drain_status=0 signal_rc=0
    # Start each shard's drain clock when its wrapper exits, even if an
    # earlier shard is still running. Keep the batch slots until all drain.
    while :; do
        pending=0
        for slot in "${!pids[@]}"; do
            pid="${pids[slot]}"
            if [[ -z "${pid}" ]]; then continue; fi
            if kill -0 "${pid}" 2>/dev/null; then
                pending=1
                continue
            fi
            if (( !cancelling )); then defer_signals; fi
            if wait "${pid}"; then rc=0; else rc=$?; status=1; fi
            # timeout can exit after its leader dies while descendants survive.
            if [[ "${rc}" -eq 124 || "${rc}" -eq 137 ]]; then
                kill -KILL -- "-${pid}" 2>/dev/null || true
            fi
            pids[slot]=""
            if kill -0 "${drain_pids[slot]}" 2>/dev/null; then
                # Keep cleanup alive when the runner signals the dispatcher's group.
                set -m
                enforce_drain_deadline "${drain_pids[slot]}" "${drain_dir}/${shard_dirs[slot]##*/}/groups" &
                drain_cleanup_pids+=("$!")
                set +m
            fi
            printf '%s\n' "${rc}" >"${shard_dirs[slot]}/exit-status.txt"
            if (( !cancelling )); then resume_signals; fi
        done
        if (( !pending )); then break; fi
        sleep 0.05
    done
    for pid in "${drain_pids[@]}" ${drain_cleanup_pids[@]+"${drain_cleanup_pids[@]}"}; do
        wait "${pid}" || drain_status=1
    done
    pids=()
    shard_dirs=()
    drain_pids=()
    drain_cleanup_pids=()
    return "${drain_status}"
}

handle_signal() {
    local rc="$1" pid
    trap - INT TERM
    for pid in ${pids[@]+"${pids[@]}"}; do
        if [[ -n "${pid}" ]]; then kill -TERM -- "-${pid}" 2>/dev/null || true; fi
    done
    # A leader may exit on TERM while a member ignores it.
    sleep 1
    for pid in ${pids[@]+"${pids[@]}"}; do
        if [[ -n "${pid}" ]]; then kill -KILL -- "-${pid}" 2>/dev/null || true; fi
    done
    wait_batch 1 || true
    exit "${rc}"
}

trap_signals() {
    trap 'handle_signal 130' INT
    trap 'handle_signal 143' TERM
}
defer_signals() {
    trap 'signal_rc=130' INT
    trap 'signal_rc=143' TERM
}

resume_signals() {
    trap_signals
    if (( signal_rc != 0 )); then handle_signal "${signal_rc}"; fi
}
trap_signals

for ((index=0; index<shard_count; index++)); do
    shard_artifact_dir="${artifact_root}/shard-${index}"
    shard_log="${artifact_root}/shard-${index}.log"
    shard_home="${CI_APEXTEST_GLADE_HOME_ROOT:-${artifact_root}}/shard-${index}/glade-home"
    shard_drain_dir="${drain_dir}/shard-${index}"
    worker_groups_dir="${shard_drain_dir}/groups"
    drain_fifo="${shard_drain_dir}/workers"
    mkdir -p "${shard_artifact_dir}" "${worker_groups_dir}"
    mkfifo "${drain_fifo}"

    # Only this shard and its descendants inherit the writer.
    signal_rc=0
    defer_signals
    # Give each shard its own process group. Keep the dispatcher in the
    # foreground during polling so terminal interrupts reach its trap.
    set -m
    cat <"${drain_fifo}" >/dev/null &
    drain_pids+=("$!")
    exec 9>"${drain_fifo}"
    (
        set +m
        if [[ "${shard_count}" -ne 2 ]]; then export GLADE_HOME="${shard_home}"; fi
        CI_APEXTEST_ARTIFACT_DIR="${shard_artifact_dir}" \
        CI_APEXTEST_HISTORY_PATH="${history_path}" \
        CI_APEXTEST_WORKER_GROUPS_DIR="${worker_groups_dir}" \
            exec ${timeout_cmd[@]+"${timeout_cmd[@]}"} "${repo_root}/scripts/ci-go-test.sh" apex-shard "${index}"
    ) >"${shard_log}" 2>&1 &
    pids+=("$!")
    shard_dirs+=("${shard_artifact_dir}")
    exec 9>&-
    set +m
    resume_signals
    if [[ "${#pids[@]}" -ge "${jobs}" ]]; then wait_batch; fi
done
wait_batch
if [[ "${status}" -ne 0 ]]; then
    echo "apextest shards failed; per-shard logs and evidence remain under ${artifact_root}" >&2
    exit "${status}"
fi
shards=()
for ((index=0; index<shard_count; index++)); do shards+=("${artifact_root}/shard-${index}"); done
if [[ "${shard_count}" -eq 2 ]]; then
    "${repo_root}/scripts/ci-go-test.sh" apex-history-refresh "${shards[@]}" "${history_path}"
else
    "${repo_root}/scripts/ci-go-test.sh" apex-history-refresh "${history_path}" "${shards[@]}"
fi
echo "apextest shards passed; evidence and duration history are under ${artifact_root}"
