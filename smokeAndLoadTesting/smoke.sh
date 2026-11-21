#!/usr/bin/env bash
# smoke.sh - quick "is KslotFit alive and sane" check on the DGX
# Read-only by default: it only runs read-only commands and reads the answers of the window.
# Option --allow-model-change also loads and unloads the smallest stopped vLLM model (a REAL change, asks first).
# Needs: the window running (sudo /usr/local/bin/kslotfit gui), curl and python3.
# Environment: KSLOTFIT_URL, KSLOTFIT_BIN, KSLOTFIT_SKIP_CLI=1 (skip the command-line checks), POLL_SECONDS (default 5).
# Exit code: 0 all passed, 1 a check failed, 2 the window is not running.
set -u
# Folder of this script, so that it works from any current folder
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# Shared helpers
source "$HERE/testlib.sh"

# Read the options
ALLOW_CHANGE=0
# Look at every option
for arg in "$@"; do
  # Pick by the option
  case "$arg" in
    # The real-change switch
    --allow-model-change) ALLOW_CHANGE=1 ;;
    # Help text
    -h|--help) sed -n '2,8p' "$0"; exit 0 ;;
    # Anything else is a typing mistake
    *) echo "unknown option: $arg (try --help)"; exit 2 ;;
  esac
done

# ---------- 1. the program on the command line ----------
section "1. Program on the command line"
# Skipped when asked, for example on a machine without the installed program
if [ "${KSLOTFIT_SKIP_CLI:-0}" = "1" ]; then
  # Say so
  skip "command-line checks (KSLOTFIT_SKIP_CLI=1)"
# The program must be there
elif [ ! -x "$KSLOTFIT_BIN" ]; then
  # Without it nothing else of this section can run
  fail "program not found or not executable: $KSLOTFIT_BIN"
else
  # Ask for the version
  VER_TEXT="$("$KSLOTFIT_BIN" version 2>&1)"
  # The text must look like: KslotFit 0.1.0-dev
  if printf '%s' "$VER_TEXT" | grep -Eq '^KslotFit [0-9]+\.[0-9]+'; then
    # Passed
    pass "version prints: $VER_TEXT"
  else
    # Failed
    fail "version text looks wrong: $VER_TEXT"
  fi
  # The read-only checklist; exit code 0 means every check passed
  "$KSLOTFIT_BIN" preflight > "$WORK/preflight.txt" 2>&1
  # Remember the exit code
  PF=$?
  # The window itself holds the GUI port, so that one line may fail while the window runs: count the other failed lines
  OTHER_FAILS=$(grep '✖' "$WORK/preflight.txt" | grep -vc 'GUI port')
  # Judge it
  if [ "$PF" -eq 0 ]; then
    # Passed
    pass "preflight passed (exit 0)"
  elif [ "$PF" -eq 2 ] && [ "$OTHER_FAILS" -eq 0 ]; then
    # Only the port line failed: the running window explains it
    pass "preflight passed (only the GUI port is taken, by the running window itself)"
  else
    # Failed: show the checklist so that the reason is visible
    fail "preflight exit $PF (2 = a check refused)"; sed 's/^/        /' "$WORK/preflight.txt"
  fi
  # The read-only report: 0 fine, 2 = the budget refuses (for example over-committed), other = error
  "$KSLOTFIT_BIN" report > "$WORK/report.txt" 2>&1
  # Remember the exit code
  RP=$?
  # Judge it
  if [ "$RP" -eq 0 ]; then
    # Passed
    pass "report ran (exit 0)"
  elif [ "$RP" -eq 2 ]; then
    # Not a fault of the program, but worth a look
    warn "report exit 2: the budget refuses a change right now (read the report)"
  else
    # A real error
    fail "report exit $RP"; sed 's/^/        /' "$WORK/report.txt"
  fi
fi

# ---------- 2. the window ----------
section "2. Window"
# Stops with a clear message when the window is not running
need_window
# The page names the product
if grep -q 'KslotFit' "$WORK/index.html"; then
  # Passed
  pass "start page loads and names KslotFit"
else
  # Failed
  fail "start page does not contain KslotFit"
fi
# The secret must be a real value, not the unfilled placeholder
if [ "${#TOKEN}" -ge 16 ] && [ "$TOKEN" != "{{TOKEN}}" ]; then
  # Passed
  pass "page secret is present (${#TOKEN} characters)"
else
  # Failed
  fail "page secret missing or not filled in"
fi

# ---------- 3. the picture of the machine ----------
section "3. State (/api/state)"
# Read the state
CODE=$(http_get /api/state "$WORK/state.json")
# Must be answered
expect_code "state answers" "$CODE" 200
# The answer has no error text
check_py "state has no error" "$WORK/state.json" 'd["error"] == ""'
# The window and the program must be the same version
if [ "${KSLOTFIT_SKIP_CLI:-0}" != "1" ] && [ -x "$KSLOTFIT_BIN" ]; then
  # Compare with the installed program (the window may be an older run if they differ)
  check_py "window version equals the installed program ($VER_TEXT)" "$WORK/state.json" '"KslotFit " + d["version"] == "'"$VER_TEXT"'"'
else
  # Only look that a version is there
  check_py "window reports a version" "$WORK/state.json" 'len(d["version"]) > 0'
fi
# Kubernetes must be reachable, otherwise only the GPU side is shown
check_py "Kubernetes is reachable (not monitor-only)" "$WORK/state.json" 'd["monitor"] is False'
# The memory pool is a real number
check_py "memory pool is known and above 0 GiB" "$WORK/state.json" 'd["state"]["PoolGiB"] > 0'
# The ConfigMap holds at least one replica
check_py "slots (replicas) is 1 or more" "$WORK/state.json" 'd["state"]["Replicas"] >= 1'
# The zone is one of the three words
check_py "memory zone is green, amber or red" "$WORK/state.json" 'd["budget"]["Zone"] in ("green", "amber", "red")'
# The saved plan sizes are a list
check_py "plannedGiB is a list of numbers" "$WORK/state.json" 'isinstance(d["config"]["plannedGiB"], list) and all(isinstance(x, (int, float)) for x in d["config"]["plannedGiB"])'
# The model list can be read
check_py "model list has no error" "$WORK/state.json" 'd["modelsErr"] == ""'
# Every model has a known state and a number for its memory setting
check_py "every model has a state and a memory setting" "$WORK/state.json" 'all(m["state"] in ("running", "starting", "stopped") and isinstance(m["setting"], (int, float)) for m in (d["models"] or []))'
# No model at all is not a failure, but the model checks below cannot run then
if [ "$(jpy "$WORK/state.json" 'len(d["models"] or [])')" = "0" ]; then
  # Warn
  warn "no vLLM models found (the selector in the settings may not match any Deployment)"
fi

# ---------- 4. the plan ----------
section "4. Plan (/api/plan)"
# The saved sizes (no sizes typed)
CODE=$(http_get "/api/plan" "$WORK/plan0.json")
# Must be answered
expect_code "plan with the saved sizes answers" "$CODE" 200
# No error and at least one row
check_py "plan with the saved sizes has rows" "$WORK/plan0.json" 'd["error"] == "" and len(d["budget"]["Plan"] or []) >= 1'
# Typed sizes, both views
for LAYOUT in 0 1; do
  # Ask for the two typed sizes 27 and 8
  CODE=$(http_get "/api/plan?sizes=27,8&layout=$LAYOUT" "$WORK/plan$LAYOUT.json")
  # Must be answered
  expect_code "plan for sizes 27,8 answers (layout=$LAYOUT)" "$CODE" 200
  # No error and a remainder row after the two sizes
  check_py "plan for sizes 27,8 has a remainder box 3 (layout=$LAYOUT)" "$WORK/plan$LAYOUT.json" 'd["error"] == "" and any(r["Kind"] == "remainder" and r["Box"] == 3 for r in d["budget"]["Plan"])'
done

# ---------- 5. other read-only addresses ----------
section "5. Other read-only addresses"
# The machine check
CODE=$(http_get /api/install-info "$WORK/install.json")
# Must be answered
expect_code "install-info answers" "$CODE" 200
# A list of checks and an overall verdict
check_py "install-info has checks and a verdict" "$WORK/install.json" 'len(d["checks"]) > 0 and "pass" in d'
# The verdict itself is not a fault of the test
if [ "$(jpy "$WORK/install.json" 'd["pass"]')" != "True" ]; then
  # Warn
  warn "install-info says the machine check does not pass"
fi
# The log
CODE=$(http_get /api/log "$WORK/log.json")
# Must be answered
expect_code "log answers" "$CODE" 200
# The answer has the log text
check_py "log has a text field" "$WORK/log.json" '"log" in d'
# The compute shares
CODE=$(http_get /api/compute "$WORK/compute.json")
# Must be answered
expect_code "compute answers" "$CODE" 200
# The answer says whether the readings are fresh
check_py "compute has the ok flag" "$WORK/compute.json" '"ok" in d'

# ---------- 6. the checks before Load / Unload (nothing is changed) ----------
section "6. Model checks (read-only)"
# One line per model: name and the action that makes sense for it
python3 -I -c '
import json,sys
d=json.load(open(sys.argv[1]))
for m in d["models"] or []:
    # Stopped models can be loaded, the others unloaded
    print(m["name"], "load" if m["state"] == "stopped" else "unload")
' "$WORK/state.json" > "$WORK/models.txt"
# Without models there is nothing to check
if [ ! -s "$WORK/models.txt" ]; then
  # Say so
  skip "no models listed"
fi
# Look at every model
while read -r NAME ACTION; do
  # Ask for the checks of this model
  CODE=$(http_get "/api/model-check?action=$ACTION&name=$NAME" "$WORK/check.json")
  # Must be answered
  expect_code "$ACTION check for $NAME answers" "$CODE" 200
  # No error and at least one check line
  check_py "$ACTION check for $NAME has checks and no error" "$WORK/check.json" 'd["error"] == "" and len(d["checks"]) > 0'
  # The verdict is information only
  echo "        (allowed: $(jpy "$WORK/check.json" 'd["allowed"]'))"
done < "$WORK/models.txt"
# An action that does not exist must be refused
CODE=$(http_get "/api/model-check?action=nonsense&name=x" "$WORK/check.json")
# Must be "bad request"
expect_code "an unknown action is refused" "$CODE" 400

# ---------- 7. optional real change ----------
section "7. Load and unload of one model (only with --allow-model-change)"
# wait_job waits until the newest job is no longer running; prints its final state
wait_job() {
  # The longest wait comes from the settings (start time plus one minute)
  local limit i st
  # Read the limit
  limit=$(( $(jpy "$WORK/state.json" 'd["config"]["modelStartSeconds"]') + 60 ))
  # Seconds between looks
  local step="${POLL_SECONDS:-5}"
  # Look until the limit is over
  for ((i = 0; i <= limit; i += step)); do
    # Read the state again
    http_get /api/state "$WORK/state.json" > /dev/null
    # The job state, or "none" before the first job
    st=$(jpy "$WORK/state.json" '(d["job"] or {}).get("state", "none")')
    # Finished (done or failed)
    if [ "$st" != "running" ] && [ "$st" != "none" ]; then
      # Report it
      printf '%s' "$st"
      # Stop waiting
      return 0
    fi
    # Wait before the next look
    sleep "$step"
  done
  # Too long
  printf 'timeout'
}
# Without the option nothing is changed
if [ "$ALLOW_CHANGE" -ne 1 ]; then
  # Say so
  skip "no real change (add --allow-model-change to load and unload the smallest stopped model)"
else
  # The smallest stopped model that the load check allows
  CANDIDATE=""
  # Look at the stopped models, smallest need first
  for NAME in $(python3 -I -c '
import json,sys
d=json.load(open(sys.argv[1]))
for m in sorted([m for m in d["models"] or [] if m["state"] == "stopped"], key=lambda m: m["needGiB"]):
    print(m["name"])
' "$WORK/state.json"); do
    # Ask the load check
    http_get "/api/model-check?action=load&name=$NAME" "$WORK/check.json" > /dev/null
    # Take the first one that is allowed
    if [ "$(jpy "$WORK/check.json" 'd["allowed"]')" = "True" ]; then
      # Found
      CANDIDATE="$NAME"
      # Stop looking
      break
    fi
  done
  # Nothing allowed means nothing to do
  if [ -z "$CANDIDATE" ]; then
    # Say so
    skip "no stopped model passes its load check"
  else
    # This changes the machine: ask first (KSLOTFIT_CONFIRM=load-test answers for an unattended run)
    echo "  This will LOAD and then UNLOAD the vLLM model '$CANDIDATE' on this machine."
    # Read the answer
    ANSWER="${KSLOTFIT_CONFIRM:-}"
    # Ask only when no answer was given in advance
    if [ -z "$ANSWER" ]; then
      # Prompt
      read -r -p "  Type load-test to continue: " ANSWER
    fi
    # Only the exact word continues
    if [ "$ANSWER" != "load-test" ]; then
      # Say so
      skip "not confirmed, nothing was changed"
    else
      # Start the load
      CODE=$(http_post /api/model-load "{\"word\":\"load\",\"name\":\"$CANDIDATE\"}" "$WORK/job.json")
      # Must be accepted
      expect_code "load of $CANDIDATE is accepted" "$CODE" 200
      # The job ends well
      RES=$(wait_job)
      # Judge
      if [ "$RES" = "done" ]; then pass "load job of $CANDIDATE finished (done)"; else fail "load job of $CANDIDATE ended as: $RES"; fi
      # The model must be running now
      check_py "$CANDIDATE shows as running" "$WORK/state.json" 'any(m["name"] == "'"$CANDIDATE"'" and m["state"] == "running" for m in d["models"])'
      # Now take it down again
      CODE=$(http_post /api/model-unload "{\"word\":\"unload\",\"name\":\"$CANDIDATE\"}" "$WORK/job.json")
      # Must be accepted
      expect_code "unload of $CANDIDATE is accepted" "$CODE" 200
      # The job ends well
      RES=$(wait_job)
      # Judge
      if [ "$RES" = "done" ]; then pass "unload job of $CANDIDATE finished (done)"; else fail "unload job of $CANDIDATE ended as: $RES"; fi
      # The model must be stopped again
      check_py "$CANDIDATE shows as stopped again" "$WORK/state.json" 'any(m["name"] == "'"$CANDIDATE"'" and m["state"] == "stopped" for m in d["models"])'
    fi
  fi
fi

# Totals and exit code
finish
