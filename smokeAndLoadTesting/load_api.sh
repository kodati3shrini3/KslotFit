#!/usr/bin/env bash
# load_api.sh - many quick calls to the KslotFit window itself: does it stay responsive and unchanged?
# Read-only: it only reads /api/state, /api/plan and /api/compute (the same calls the page makes while it is open).
# Needs: the window running (sudo /usr/local/bin/kslotfit gui), curl and python3.
# Environment: CLIENTS (parallel readers, default 4), ROUNDS (rounds per reader, default 10),
#              MAX_AVG_MS (average answer time that still passes, default 5000), KSLOTFIT_URL.
# Exit code: 0 all passed, 1 a check failed, 2 the window is not running.
set -u
# Folder of this script
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# Shared helpers
source "$HERE/testlib.sh"
# Number of parallel readers
CLIENTS="${CLIENTS:-4}"
# Rounds per reader (each round calls every address once)
ROUNDS="${ROUNDS:-10}"
# Average answer time in milliseconds that still passes
MAX_AVG_MS="${MAX_AVG_MS:-5000}"
# The addresses that are called
ENDPOINTS=("/api/state" "/api/plan?sizes=27,8" "/api/compute")

section "Load test of the window: $CLIENTS readers x $ROUNDS rounds x ${#ENDPOINTS[@]} addresses"
# Stops with a clear message when the window is not running
need_window

# snapshot writes what must not change during the test: the slots and the saved settings
snapshot() {
  # Read the state
  http_get /api/state "$WORK/snap.json" > /dev/null
  # The slots and the settings in one comparable line
  python3 -I -c 'import json,sys; d=json.load(open(sys.argv[1])); print(d["state"]["Replicas"], json.dumps(d["config"], sort_keys=True))' "$WORK/snap.json"
}
# Remember the picture before the test
BEFORE="$(snapshot)"

# client is one reader: it calls every address ROUNDS times and writes "address code seconds" lines
client() {
  # The number of this reader names its result file, so that parallel readers never share a file
  local id="$1" r ep res
  # One round after the other
  for ((r = 1; r <= ROUNDS; r++)); do
    # Every address once per round
    for ep in "${ENDPOINTS[@]}"; do
      # Status code and total time; a failed call shows as 000
      res=$(curl -s -o /dev/null -w '%{http_code} %{time_total}' --max-time "$CURL_MAX" "$KSLOTFIT_URL$ep" 2>/dev/null || true)
      # Keep the line
      echo "$ep $res" >> "$WORK/times.$id"
    done
  done
}

# Start time in seconds
T0=$(date +%s)
# Start all readers in parallel
for ((c = 1; c <= CLIENTS; c++)); do
  # In the background
  client "$c" &
done
# Wait for all of them
wait
# Elapsed seconds
ELAPSED=$(( $(date +%s) - T0 ))
# Total calls
TOTAL=$(cat "$WORK"/times.* | wc -l)
# Show the size of the test
echo "  $TOTAL calls in ${ELAPSED}s"

# Judge the numbers per address and write a small table; each verdict line starts with PASS, FAIL or INFO
python3 -I - "$MAX_AVG_MS" "$WORK" > "$WORK/table.txt" <<'PY'
import glob, sys, collections
# Limit of the average answer time (milliseconds) and the folder of the result files
limit, work = float(sys.argv[1]), sys.argv[2]
# Collect the times per address: failures count separately
times, errors = collections.defaultdict(list), collections.Counter()
# Read every line of every reader
for path in glob.glob(work + "/times.*"):
    for line in open(path):
        # Three words: address, status code, seconds
        ep, code, sec = line.split()
        # Anything but 200 is an error
        if code != "200":
            errors[ep] += 1
        # The time counts in any case
        times[ep].append(float(sec) * 1000)
# Header of the table
print("  INFO  %-26s %6s %6s %8s %8s %8s %8s" % ("address", "calls", "errors", "min ms", "avg ms", "p95 ms", "max ms"))
# One row and one verdict per address
for ep in sorted(times):
    # Sorted times give the percentile
    t = sorted(times[ep])
    # 95th percentile by position
    p95 = t[min(len(t) - 1, int(0.95 * len(t)))]
    # The average
    avg = sum(t) / len(t)
    # The row
    print("  INFO  %-26s %6d %6d %8.0f %8.0f %8.0f %8.0f" % (ep, len(t), errors[ep], t[0], avg, p95, t[-1]))
    # No call may fail
    print(("  PASS" if errors[ep] == 0 else "  FAIL") + "  " + ep + ": " + str(errors[ep]) + " failed call(s)")
    # The average must stay under the limit
    print(("  PASS" if avg <= limit else "  FAIL") + "  " + ep + ": average %.0f ms (limit %.0f ms)" % (avg, limit))
PY
# Show the table
cat "$WORK/table.txt"
# Count the verdict lines into the totals of the testlib
PASS=$((PASS + $(grep -c '^  PASS' "$WORK/table.txt")))
# Failures count the same way
FAIL=$((FAIL + $(grep -c '^  FAIL' "$WORK/table.txt")))

# After the load the window must still answer and nothing may have changed
AFTER="$(snapshot)"
# Compare the picture before and after
if [ "$BEFORE" = "$AFTER" ]; then
  # Passed
  pass "slots and saved settings are unchanged after the load"
else
  # Failed
  fail "slots or settings changed during the load test"
fi

# Totals and exit code
finish
