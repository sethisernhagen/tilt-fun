#!/bin/bash
# Measures edit-to-restart time for the leaf, shared and broad edits.
#
# Starts its own `tilt up`, waits until everything is ready, runs each edit
# RUNS times, and prints a markdown table. A run's time is from the edit to the
# last expected "starting service=" log line. After each edit it waits 3s more
# to catch unexpected restarts. Exits 1 if any edit restarted a different set of
# services than expected. Resets the edit markers when done.
#
#   make measure                    # 3 runs, max_parallel_updates=4
#   RUNS=5 PARALLEL=2 make measure  # see the broad edit throttled into two waves
set -u
cd "$(dirname "$0")/.."
RUNS=${RUNS:-3}
PARALLEL=${PARALLEL:-4}
LEAF=cmd/inventory/main.go
SHARED=internal/pricing/pricing.go
BROAD=internal/config/config.go
LOG=$(mktemp)

now_ms() { perl -MTime::HiRes=time -e 'printf "%d\n", time * 1000'; }
starts() { grep -c 'starting service=' "$LOG"; }

if lsof -nP -iTCP:10350 -sTCP:LISTEN >/dev/null 2>&1; then
  echo "Tilt is already running (port 10350). Stop it first." >&2
  exit 1
fi

cleanup() {
  kill -INT "$TILT" 2>/dev/null
  wait "$TILT" 2>/dev/null
  for f in $LEAF $SHARED $BROAD; do scripts/touch.sh --reset "$f"; done
  rm -f "$LOG"
}
tilt up --stream -- --parallel "$PARALLEL" >"$LOG" 2>&1 &
TILT=$!
trap cleanup EXIT

# Ready = every resource is built and every server passes its readiness probe.
not_ready() {
  tilt get uiresources -o jsonpath='{range .items[*]}{.status.updateStatus} {.status.runtimeStatus}{"\n"}{end}' 2>/dev/null |
    grep -vE '^(ok|not_applicable) (ok|not_applicable)$' | grep -c .
}
echo "Starting Tilt (max_parallel_updates=$PARALLEL)..." >&2
t0=$(now_ms)
sleep 2
until [ "$(not_ready)" = "0" ]; do
  kill -0 "$TILT" 2>/dev/null || { echo "tilt exited early:" >&2; tail -20 "$LOG" >&2; exit 1; }
  [ $(( $(now_ms) - t0 )) -lt 180000 ] || { echo "timed out waiting for resources" >&2; exit 1; }
  sleep 0.2
done
COLD=$(( $(now_ms) - t0 ))
sleep 2

# run_step "expected services" FILE: sets GOT (restarted services) and MS (time).
run_step() {
  local want before t0 t n deadline settle=""
  want=$(echo "$1" | wc -w)
  before=$(starts)
  t0=$(now_ms)
  scripts/touch.sh "$2"
  deadline=$(( t0 + 30000 ))
  MS=""
  while :; do
    t=$(now_ms)
    n=$(( $(starts) - before ))
    if [ "$n" -ge "$want" ] && [ -z "$MS" ]; then MS=$(( t - t0 )); settle=$(( t + 3000 )); fi
    [ -n "$settle" ] && [ "$t" -ge "$settle" ] && break
    [ "$t" -ge "$deadline" ] && break
    sleep 0.05
  done
  GOT=$(grep 'starting service=' "$LOG" | tail -n +$(( before + 1 )) |
    sed -E 's/.*service=([a-z]+).*/\1/' | sort | tr '\n' ' ' | sed 's/ $//')
}

row() { # label expected file
  local times="" status="pass" bad=""
  for r in $(seq 1 "$RUNS"); do
    echo "  $1 run $r/$RUNS" >&2
    run_step "$2" "$3"
    if [ "$GOT" != "$2" ]; then status="FAIL"; bad="$GOT"; fi
    times="$times | $(awk -v ms="${MS:-0}" 'BEGIN { printf "%.2fs", ms / 1000 }')"
  done
  [ "$status" = "pass" ] || status="FAIL (got: ${bad:-none})"
  echo "| $1 | $2 | $status$times |"
}

header="| edit | expected restarts | result"
sep="|------|-------------------|--------"
for r in $(seq 1 "$RUNS"); do header="$header | run $r"; sep="$sep|-------"; done
# Collect rows first so progress messages (stderr) don't interleave with the table.
ROWS="$(row leaf "inventory" $LEAF)
$(row shared "orders payments" $SHARED)
$(row broad "gateway inventory orders payments" $BROAD)"
echo
echo "Ready after cold start (warm Go cache): $(awk -v ms="$COLD" 'BEGIN { printf "%.1fs", ms / 1000 }')"
echo "max_parallel_updates=$PARALLEL"
echo
echo "$header |"
echo "$sep|"
echo "$ROWS"
# row runs in a subshell above, so derive the exit status from its output.
case "$ROWS" in *FAIL*) exit 1 ;; esac
