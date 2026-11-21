#!/usr/bin/env bash
# load_gpu.sh - puts real GPU load on one RUNNING vLLM model and watches KslotFit while it works
# It changes nothing in the cluster, but it makes the GPU busy: so it only runs with the option --go.
# Model-agnostic: it takes the first running model that KslotFit lists (or MODEL=name) and asks the model what it is called.
# Needs: the window running, a running vLLM model, curl and python3 (and kubectl to find the model's address).
# Environment: MODEL (namespace of the model), REQUESTS (default 8), CONCURRENCY (default 4), MAX_TOKENS (default 200),
#              MODEL_URL (skip kubectl and use this address, e.g. http://10.43.0.5:80), KSLOTFIT_URL,
#              MODEL_API_KEY (only when the model asks for a key and answers 401: sent as a Bearer key, never printed).
# Exit code: 0 all passed, 1 a check failed, 2 could not run (window or model missing, or --go not given).
set -u
# Folder of this script
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# Shared helpers
source "$HERE/testlib.sh"
# Without --go only explain what would happen
if [ "${1:-}" != "--go" ]; then
  # Explain
  echo "This test sends ${REQUESTS:-8} chat requests (${CONCURRENCY:-4} at a time) to one running vLLM model."
  echo "Nothing is changed in the cluster, but the GPU will be busy for a short time."
  echo "Run again with --go to start:  $0 --go"
  # Not an error, but nothing ran
  exit 2
fi
# How many requests, how many at a time, how long each answer may be
REQUESTS="${REQUESTS:-8}"; CONCURRENCY="${CONCURRENCY:-4}"; MAX_TOKENS="${MAX_TOKENS:-200}"

section "GPU load test through a running vLLM model"
# Stops with a clear message when the window is not running
need_window
# Read the state to find a running model and the settings of the cluster tools
CODE=$(http_get /api/state "$WORK/state.json")
# Must be answered
expect_code "state answers" "$CODE" 200
# The model to use: the wanted one, or the first running one
NAME="${MODEL:-$(jpy "$WORK/state.json" 'next((m["name"] for m in (d["models"] or []) if m["state"] == "running"), "")')}"
# Without a running model there is nothing to load
if [ -z "$NAME" ]; then
  # Explain and stop
  echo "  No running vLLM model found. Load one in the KslotFit window first."
  exit 2
fi
# Say which model is used
pass "using the running model: $NAME"

# The model's address: given, or read from its Kubernetes service
if [ -n "${MODEL_URL:-}" ]; then
  # Use the given address
  BASE="$MODEL_URL"
else
  # The kubectl program and the label selector come from the settings of KslotFit
  KUBECTL="$(jpy "$WORK/state.json" 'd["config"]["kubectlPath"]')"
  # The labels that mark a model server
  SELECTOR="$(jpy "$WORK/state.json" 'd["config"]["vllmSelector"]')"
  # The cluster address of the service of this model
  IP="$($KUBECTL get service -n "$NAME" -l "$SELECTOR" -o jsonpath='{.items[0].spec.clusterIP}' 2>/dev/null)"
  # Its port
  PORT="$($KUBECTL get service -n "$NAME" -l "$SELECTOR" -o jsonpath='{.items[0].spec.ports[0].port}' 2>/dev/null)"
  # Both are needed
  if [ -z "$IP" ] || [ -z "$PORT" ]; then
    # Explain and stop
    fail "cannot find the service of $NAME with kubectl (set MODEL_URL=http://IP:PORT to give it by hand)"
    finish
  fi
  # The address
  BASE="http://$IP:$PORT"
fi
# Optional login for a model that asks for an API key (vLLM --api-key): the header goes into a private file in the work folder, so the key does not show in the process list or on the screen
AUTH=()
if [ -n "${MODEL_API_KEY:-}" ]; then
  # Write the header file that only this user can read (the work folder is removed when the script ends)
  printf 'Authorization: Bearer %s\n' "$MODEL_API_KEY" > "$WORK/auth.hdr"; chmod 600 "$WORK/auth.hdr"
  # curl reads its extra header from that file
  AUTH=(-H "@$WORK/auth.hdr")
fi
# Ask the model what it is called (the name is needed in every request)
CODE=$(curl -s -o "$WORK/models.json" -w '%{http_code}' --max-time 30 ${AUTH[@]+"${AUTH[@]}"} "$BASE/v1/models" 2>/dev/null || true)
# A 401 means the model wants a key: say how to give it, instead of only failing
if [ "$CODE" = "401" ] || [ "$CODE" = "403" ]; then
  echo "  The model asks for an API key (HTTP $CODE). Give it with: read -rs MODEL_API_KEY; export MODEL_API_KEY   (then run this script again)"
fi
# Must be answered
expect_code "model lists itself at $BASE/v1/models" "$CODE" 200
# The served name of the first model
SERVED="$(jpy "$WORK/models.json" 'd["data"][0]["id"]' 2>/dev/null)"
# Without it no request can be built
if [ -z "$SERVED" ]; then
  # Explain and stop
  fail "the model did not give its name"
  finish
fi
# Show the name
pass "served model name: $SERVED"

# The request every call sends (a task that takes a while to answer, so that the GPU is busy)
python3 -I -c '
import json, sys
# Chat request with a long answer wanted
print(json.dumps({"model": sys.argv[1], "max_tokens": int(sys.argv[2]), "temperature": 0,
                  "messages": [{"role": "user", "content": "Count from one to one hundred in words, one number per line."}]}))
' "$SERVED" "$MAX_TOKENS" > "$WORK/payload.json"

# sample writes one line per second: GPU compute, requests running in the model, pods with GPU time
sample() {
  # Run until the stop file appears
  while [ ! -e "$WORK/stop" ]; do
    # Read the state of KslotFit
    http_get /api/state "$WORK/s.json" > /dev/null
    # The highest GPU compute percentage of all GPUs (-1 when none is reported)
    UTIL=$(jpy "$WORK/s.json" 'max([g["UtilPercent"] for g in (d["state"]["Gpus"] or [])] or [-1])' 2>/dev/null || echo -1)
    # The shares of GPU time per pod
    http_get /api/compute "$WORK/c.json" > /dev/null
    # How many pods got GPU time in this reading
    PODS=$(jpy "$WORK/c.json" 'sum(1 for v in d["shares"].values() if v > 0) if d["ok"] else 0' 2>/dev/null || echo 0)
    # The model's own count of requests it works on now
    RUN=$(curl -s --max-time 5 "$BASE/metrics" 2>/dev/null | awk '/^vllm:num_requests_running/ {v=$NF} END {print (v == "" ? 0 : v)}')
    # One line per second
    echo "$UTIL $RUN $PODS" >> "$WORK/samples.txt"
    # One second pause
    sleep 1
  done
}
# The watcher's result file must exist even when it never writes
: > "$WORK/samples.txt"
# Start watching in the background
sample &
# Remember its process
SAMPLER=$!
# Start time
T0=$(date +%s)
# Send all requests, CONCURRENCY at a time; each prints "status seconds"
seq 1 "$REQUESTS" | xargs -P "$CONCURRENCY" -I{} curl -s -o /dev/null -w '%{http_code} %{time_total}\n' --max-time 300 \
  ${AUTH[@]+"${AUTH[@]}"} -H 'Content-Type: application/json' --data-binary @"$WORK/payload.json" "$BASE/v1/chat/completions" > "$WORK/results.txt"
# Elapsed seconds
ELAPSED=$(( $(date +%s) - T0 ))
# One more second of watching after the last answer, then stop the watcher
sleep 1; touch "$WORK/stop"; wait "$SAMPLER" 2>/dev/null
# Show the size of the test
echo "  $REQUESTS requests, $CONCURRENCY at a time, answered in ${ELAPSED}s"

section "Results"
# All requests answered with 200
OKCOUNT=$(grep -c '^200 ' "$WORK/results.txt")
# Judge
if [ "$OKCOUNT" -eq "$REQUESTS" ]; then pass "all $REQUESTS requests answered with HTTP 200"; else fail "only $OKCOUNT of $REQUESTS requests answered with HTTP 200"; fi
# The time per request
python3 -I -c '
import sys
# Seconds of every request
t = sorted(float(l.split()[1]) for l in open(sys.argv[1]) if l.strip())
# Show min, average and max
print("        answer time: min %.1fs  avg %.1fs  max %.1fs" % (t[0], sum(t) / len(t), t[-1]))
' "$WORK/results.txt"
# The peak numbers of the watcher (the file may be empty when everything was very fast)
read -r PEAK_UTIL PEAK_RUN PEAK_PODS < <(awk 'BEGIN {u=-1; r=0; p=0} {if ($1>u) u=$1; if ($2>r) r=$2; if ($3>p) p=$3} END {print u, r, p}' "$WORK/samples.txt")
# GPU compute must have risen above zero
if [ "${PEAK_UTIL%.*}" -gt 0 ] 2>/dev/null; then pass "GPU compute rose to ${PEAK_UTIL}% (seen by KslotFit)"; else warn "KslotFit saw no GPU compute (the answers may be too short: raise MAX_TOKENS)"; fi
# The model must have worked on requests
if [ "${PEAK_RUN%.*}" -gt 0 ] 2>/dev/null; then pass "the model reported up to ${PEAK_RUN} requests running at once"; else warn "no running requests seen in the model's metrics (answers too short, or no /metrics)"; fi
# At least one pod must have shown GPU time
if [ "${PEAK_PODS}" -gt 0 ] 2>/dev/null; then pass "up to ${PEAK_PODS} pod(s) showed GPU time in KslotFit (ACTIVE badge source)"; else warn "KslotFit showed no pod with GPU time"; fi
# KslotFit must still work after the load
CODE=$(http_get /api/state "$WORK/state.json")
# Must be answered with no error
expect_code "state still answers after the load" "$CODE" 200
# No error text
check_py "state has no error after the load" "$WORK/state.json" 'd["error"] == ""'

# Totals and exit code
finish
