#!/usr/bin/env bash
# regress_plan.sh - regression test of the Slice plan: numbering, matching and the memory maths
# Read-only: it only asks /api/plan with typed sizes (the typed sizes are never saved).
# Protects (decisions of 2026-11-20): the typed splits keep their order and the rest is always the last split, never an extra one (Box = typed position, Slice = number shown);
# a running model sits in the smallest free slice that holds it (by the model's own memory need);
# "Room left after reserving" = room before - (size + 1 GiB margin), counted in the order shown; both views give the same slice numbers.
# Needs: the window running (sudo /usr/local/bin/optiGPU gui), curl and python3. Environment: OPTIGPU_URL.
# Exit code: 0 all passed, 1 a check failed, 2 the window is not running.
set -u
# Folder of this script
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# Shared helpers live in the sibling folder
source "$HERE/../smokeAndLoadTesting/testlib.sh"

# plan_rules checks every rule that must hold for ANY machine state. usage: plan_rules FILE SIZES LAYOUT
plan_rules() {
  # Isolated Python reads the answer of /api/plan; it prints one problem per line and nothing when all is well
  python3 -I - "$1" "$2" "$3" <<'PY'
import json, sys, math
# The answer file, the typed sizes as text and the view (0 = now, 1 = whole layout)
path, sizes_text, layout = sys.argv[1], sys.argv[2], sys.argv[3]
# The typed sizes as numbers (empty text: none typed)
sizes = [float(x) for x in sizes_text.split(",") if x]
# The answer
d = json.load(open(path))
# A plan that has an error cannot be checked
if d.get("error"):
    print("the plan has an error: " + d["error"]); sys.exit(0)
# The budget and its rows
b = d["budget"]; rows = b["Plan"] or []
# Number of typed sizes and a small tolerance for decimals
n, EPS = len(sizes), 0.011
# Problems found
bad = []
# Rule 1: every typed position 1..n is used exactly once, either by a planned row or by a running workload
used = sorted(r["Box"] for r in rows if r["Kind"] in ("running", "planned") and r["Box"] > 0 and not r.get("Rest"))
# Only when sizes were typed
if n > 0 and used != list(range(1, n + 1)):
    bad.append("slice numbers %s are not exactly 1..%d" % (used, n))
# Rule 2: the remainder is the next number
rem = [r for r in rows if r["Kind"] == "remainder"]
# A running workload may sit in the rest slice: then the rest is that row and there is no free remainder row
rest_run = [r for r in rows if r["Kind"] == "running" and r.get("Rest")]
# With typed sizes the rest is exactly one row with the next number: a free remainder, or a running workload
if n > 0 and (len(rem) + len(rest_run) != 1 or (rem and rem[0]["Box"] != n + 1) or (rest_run and rest_run[0]["Box"] != n + 1)):
    bad.append("the rest is not exactly one row with slice number %d" % (n + 1))
# Rule 3: a row with a number shows the size that was typed at that position
for r in rows:
    # Planned rows and matched running rows
    if r["Kind"] in ("planned", "running") and r["Box"] > 0 and n > 0 and not r.get("Rest"):
        # The typed size of that position
        want = sizes[r["Box"] - 1]
        # Compare
        if abs(r["PlannedGiB"] - want) > EPS:
            bad.append("slice %d shows %.2f GiB but %.2f GiB was typed" % (r["Box"], r["PlannedGiB"], want))
# Rule 4: a running workload never sits in a slice smaller than the memory it holds
for r in rows:
    # Matched running rows
    if r["Kind"] == "running" and r["Box"] > 0 and r["PlannedGiB"] + EPS < r["MeasuredGiB"]:
        bad.append("%s holds %.2f GiB but sits in a %.2f GiB slice" % (r["Name"], r["MeasuredGiB"], r["PlannedGiB"]))
# Rule 5: a planned row needs its size plus the margin
for r in rows:
    # Planned rows only
    if r["Kind"] == "planned" and abs(r["NeedGiB"] - (r["PlannedGiB"] + r["MarginGiB"])) > EPS:
        bad.append("slice %d needs %.2f but size + margin is %.2f" % (r["Box"], r["NeedGiB"], r["PlannedGiB"] + r["MarginGiB"]))
# Rule 6: slices are numbered 1, 2, 3, ... in the order shown: the typed splits in their order, the rest always last
held = [r for r in rows if not (r["Kind"] == "running" and r["Box"] == 0)]
# The numbers of the rows that hold a slice, in the order shown
nums = [r["Slice"] for r in held]
# They must be exactly 1..m
if nums != list(range(1, len(held) + 1)):
    bad.append("slice numbers shown are %s, not 1..%d" % (nums, len(held)))
# The typed positions never go down along the list
boxes = [r["Box"] for r in held]
# Compare with the sorted list
if boxes != sorted(boxes):
    bad.append("slices are not in typed order: %s" % boxes)
# The rest, when there is one, is the last slice
if held and any(r["Kind"] == "remainder" or r.get("Rest") for r in held) and not (held[-1]["Kind"] == "remainder" or held[-1].get("Rest")):
    bad.append("the rest is not the last slice")
# A running workload without a slice must carry number 0
for r in rows:
    # Only those
    if r["Kind"] == "running" and r["Box"] == 0 and r["Slice"] != 0:
        bad.append("%s holds no slice but shows slice number %d" % (r["Name"], r["Slice"]))
# Those workloads come first when no sizes were typed, else last
free_idx = [i for i, r in enumerate(rows) if r["Kind"] == "running" and r["Box"] == 0]
# Where they should be
want_idx = list(range(len(free_idx))) if n == 0 else list(range(len(rows) - len(free_idx), len(rows)))
# Compare
if free_idx != want_idx:
    bad.append("workloads without a slice are not at the expected end of the list: rows %s" % free_idx)
# Rule 7: the memory left is counted row by row in the order shown
left = b["FreeGiB"] + (sum(r["MeasuredGiB"] for r in rows if r["Kind"] == "running") if layout == "1" else 0)
# Walk the rows
for r in rows:
    # Running rows and planned rows that fit take their memory
    if r["Kind"] == "running" or (r["Kind"] == "planned" and r["Fits"]):
        left -= r["NeedGiB"]
        # What is shown must be the running total
        if abs(r["LeftGiB"] - left) > EPS:
            bad.append("room left after %s is %.2f but the running total is %.2f" % (r["Name"] or "slice %d" % r["Box"], r["LeftGiB"], left))
    # A planned row that does not fit leaves the memory as it is
    elif r["Kind"] == "planned" and abs(r["LeftGiB"] - left) > EPS:
        bad.append("slice %d does not fit but changes the room left" % r["Box"])
# Rule 8: the remainder is what is left, minus one margin
if rem:
    # What reaches the remainder
    r = rem[0]
    # Its need is the room left (never negative)
    if abs(r["NeedGiB"] - max(left, 0)) > EPS:
        bad.append("remainder needs %.2f but the room left is %.2f" % (r["NeedGiB"], left))
    # When it is big enough it shows its size, and the budget names the same size
    if r["Fits"] and (abs(r["PlannedGiB"] - (r["NeedGiB"] - r["MarginGiB"])) > EPS or abs(b["RemainderGiB"] - r["PlannedGiB"]) > EPS):
        bad.append("remainder size %.2f does not match room left minus the margin" % r["PlannedGiB"])
    # When it is too small the budget must say 0
    if not r["Fits"] and b["RemainderGiB"] != 0:
        bad.append("remainder is too small but the budget shows %.2f GiB" % b["RemainderGiB"])
# Rule 9: the extra slots are the planned rows that fit, plus the remainder when it fits
if n > 0:
    # Count them
    extra = sum(1 for r in rows if r["Kind"] == "planned" and r["Fits"]) + (1 if rem and rem[0]["Fits"] else 0)
    # Compare
    if b["ExtraPods"] != extra:
        bad.append("ExtraPods is %d but %d slices fit" % (b["ExtraPods"], extra))
# Print every problem on its own line
for line in bad:
    print(line)
PY
}

# same_boxes checks that both views give the same slice number to every running workload. usage: same_boxes FILE_NOW FILE_LAYOUT
same_boxes() {
  # Isolated Python compares the two answers
  python3 -I -c '
import json, sys
# The typed position and the slice number shown, for every running workload in one answer
def boxes(path):
    d = json.load(open(path))
    return {r["Name"]: (r["Box"], r["Slice"]) for r in (d["budget"]["Plan"] or []) if r["Kind"] == "running"}
# Equal means pass
sys.exit(0 if boxes(sys.argv[1]) == boxes(sys.argv[2]) else 1)
' "$1" "$2"
}

section "Slice plan rules (typed sizes, both views)"
# Stops with a clear message when the window is not running
need_window
# Sets of typed sizes: small, two in both orders, equal sizes, too big for the machine, many sizes
for SIZES in "5" "27,8" "8,27" "10,10,10" "9999" "1,2,3,4,5,6,7,8" "20,0.1" "40,0.1"; do
  # Both views
  for LAYOUT in 0 1; do
    # Ask for the plan
    CODE=$(http_get "/api/plan?sizes=$SIZES&layout=$LAYOUT" "$WORK/plan.$LAYOUT.json")
    # Must be answered
    if [ "$CODE" != "200" ]; then fail "sizes $SIZES layout $LAYOUT: HTTP $CODE"; continue; fi
    # Apply every rule
    PROBLEMS="$(plan_rules "$WORK/plan.$LAYOUT.json" "$SIZES" "$LAYOUT")"
    # No problem lines means pass
    if [ -z "$PROBLEMS" ]; then
      # Passed
      pass "sizes $SIZES, layout=$LAYOUT: numbering, matching and maths hold"
    else
      # Failed: show every problem
      fail "sizes $SIZES, layout=$LAYOUT"; printf '%s\n' "$PROBLEMS" | sed 's/^/        /'
    fi
  done
  # Both views must give the same slice number to every running workload
  if same_boxes "$WORK/plan.0.json" "$WORK/plan.1.json"; then pass "sizes $SIZES: both views number the running workloads the same"; else fail "sizes $SIZES: the two views number the running workloads differently"; fi
done
# No sizes typed: the saved or default plan
CODE=$(http_get "/api/plan" "$WORK/plan.def.json")
# Must be answered
expect_code "plan without typed sizes answers" "$CODE" 200
# The maths rules hold there too (no typed sizes: the size list is empty)
PROBLEMS="$(plan_rules "$WORK/plan.def.json" "" 0)"
# Judge
if [ -z "$PROBLEMS" ]; then pass "default plan: ordering and maths hold"; else fail "default plan"; printf '%s\n' "$PROBLEMS" | sed 's/^/        /'; fi

section "Typed sizes that must be refused"
# Each bad list must come back with the plain sentence, not a number
for BAD in "0" "-3" "abc" "100001" "5,0,3"; do
  # Ask
  CODE=$(http_get "/api/plan?sizes=$BAD" "$WORK/bad.json")
  # The window answers 200 with an error text
  expect_code "sizes '$BAD' answered" "$CODE" 200
  # The error names the rule
  check_py "sizes '$BAD' is refused with the plain sentence" "$WORK/bad.json" '"each size must be a number above 0" in d["error"]'
done
# More than 32 sizes
MANY="$(python3 -I -c 'print(",".join(["1"] * 33))')"
# Ask
CODE=$(http_get "/api/plan?sizes=$MANY" "$WORK/bad.json")
# Must be answered
expect_code "33 sizes answered" "$CODE" 200
# The same sentence names the limit
check_py "33 sizes are refused (at most 32)" "$WORK/bad.json" '"at most 32" in d["error"]'

section "Running models: a model goes into the smallest free slice that holds its own need"
# The live state: which models run and what they need
CODE=$(http_get /api/state "$WORK/state.json")
# Must be answered
expect_code "state answers" "$CODE" 200
# The running models that have a known need, as "name need"
python3 -I -c '
import json, sys
d = json.load(open(sys.argv[1]))
for m in d["models"] or []:
    # Only running models with a known memory need
    if m["state"] == "running" and m["needGiB"] > 0:
        print(m["name"], m["needGiB"])
' "$WORK/state.json" > "$WORK/running.txt"
# How many running models
NMODELS=$(wc -l < "$WORK/running.txt")
# The running workloads as the plan sees them (sizes=1 is only a way to ask)
http_get "/api/plan?sizes=1&layout=1" "$WORK/plan.run.json" > /dev/null
# Their number and the biggest measured memory
NROWS=$(jpy "$WORK/plan.run.json" 'sum(1 for r in d["budget"]["Plan"] if r["Kind"] == "running")')
# Biggest measured memory of any running workload
MAXMEAS=$(jpy "$WORK/plan.run.json" 'max([r["MeasuredGiB"] for r in d["budget"]["Plan"] if r["Kind"] == "running"] or [0])')
# The test only makes sense when every running workload is a model with a known need
if [ "$NMODELS" -eq 0 ] || [ "$NMODELS" -ne "$NROWS" ]; then
  # Say why
  skip "needs running vLLM models only (models running: $NMODELS, running workloads: $NROWS); load a model and run again"
else
  # Case A: one slice per running model, each as big as the biggest need or measurement plus 1 GiB: every workload must get its own slice
  SIZES_A="$(python3 -I -c '
import math, sys
# Biggest memory any workload holds, from the measurement and from the needs
big = max([float(sys.argv[1])] + [float(l.split()[1]) for l in open(sys.argv[2])])
# One slice per running model
print(",".join([str(math.ceil(big) + 1)] * len(open(sys.argv[2]).readlines())))
' "$MAXMEAS" "$WORK/running.txt")"
  # Ask for that plan
  http_get "/api/plan?sizes=$SIZES_A&layout=1" "$WORK/plan.a.json" > /dev/null
  # Every running workload has a slice, and no slice is used twice
  check_py "sizes $SIZES_A: every running workload gets its own slice" "$WORK/plan.a.json" 'all(r["Box"] > 0 for r in d["budget"]["Plan"] if r["Kind"] == "running") and len({r["Box"] for r in d["budget"]["Plan"] if r["Kind"] == "running"}) == sum(1 for r in d["budget"]["Plan"] if r["Kind"] == "running")'
  # Case B: only with one running model: three slices, the smallest one that holds it must be taken
  if [ "$NMODELS" -eq 1 ]; then
    # The need of that model and its measured memory
    NEED=$(awk '{print $2}' "$WORK/running.txt")
    # The measured memory must not be above the need, else the key is the measurement and the test would guess wrong
    if python3 -I -c 'import sys; sys.exit(0 if float(sys.argv[1]) <= float(sys.argv[2]) else 1)' "$MAXMEAS" "$NEED"; then
      # Three slices: a big one, one just big enough (need rounded up to 0.1), and a middle one
      SIZES_B="$(python3 -I -c '
import math, sys
# Need rounded up to one decimal
n = math.ceil(float(sys.argv[1]) * 10) / 10
# Big, just enough, middle: the second one is the smallest that holds the model
print("%.1f,%.1f,%.1f" % (n + 20, n, n + 10))
' "$NEED")"
      # Ask for that plan
      http_get "/api/plan?sizes=$SIZES_B&layout=1" "$WORK/plan.b.json" > /dev/null
      # The model must sit in slice 2
      check_py "sizes $SIZES_B: the model takes slice 2, the smallest slice that holds it" "$WORK/plan.b.json" 'any(r["Kind"] == "running" and r["Box"] == 2 for r in d["budget"]["Plan"])'
    else
      # Say why
      skip "measured memory is above the model's need ($MAXMEAS > $NEED GiB); smallest-slice case not tested"
    fi
  else
    # Say why
    skip "smallest-slice case needs exactly one running model (found $NMODELS)"
  fi
fi

# Totals and exit code
finish
