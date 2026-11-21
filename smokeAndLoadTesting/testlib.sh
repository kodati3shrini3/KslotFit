#!/usr/bin/env bash
# testlib.sh - shared helpers of the KslotFit shell tests (it is sourced by the other scripts, never run alone)
# Simple description: counts PASS / FAIL / WARN / SKIP and talks to the local KslotFit window.

# Address of the KslotFit window (the same default as listenAddress in the settings)
KSLOTFIT_URL="${KSLOTFIT_URL:-http://127.0.0.1:8762}"
# The installed program, used by the command-line checks
KSLOTFIT_BIN="${KSLOTFIT_BIN:-/usr/local/bin/kslotfit}"
# Longest wait for one request in seconds
CURL_MAX="${CURL_MAX:-60}"
# Private work folder for the answers; it is removed when the script ends
WORK="$(mktemp -d)"
# Remove the work folder at the end, whatever the outcome
trap 'rm -rf "$WORK"' EXIT
# Counters of the results
PASS=0; FAIL=0; WARN=0; SKIP=0

# section prints a heading
section() {
  # Empty line, then the heading
  printf '\n== %s ==\n' "$1"
}
# pass records a passed check
pass() {
  # One more pass
  PASS=$((PASS + 1))
  # Show it
  printf '  PASS  %s\n' "$1"
}
# fail records a failed check
fail() {
  # One more failure
  FAIL=$((FAIL + 1))
  # Show it
  printf '  FAIL  %s\n' "$1"
}
# warn records something to look at that does not fail the run
warn() {
  # One more warning
  WARN=$((WARN + 1))
  # Show it
  printf '  WARN  %s\n' "$1"
}
# skip records a check that could not be made here
skip() {
  # One more skip
  SKIP=$((SKIP + 1))
  # Show it
  printf '  SKIP  %s\n' "$1"
}

# http_req sends one request and prints only the status code (000 when the window does not answer)
# usage: http_req METHOD PATH OUTFILE [extra curl options]
http_req() {
  # Take the three fixed arguments, the rest goes to curl
  local method="$1" path="$2" out="$3"
  # Remove the three from the list
  shift 3
  # Send the request, keep the body in OUTFILE and print the code; errors are silent because 000 says it
  curl -sS -X "$method" -o "$out" -w '%{http_code}' --max-time "$CURL_MAX" "$@" "$KSLOTFIT_URL$path" 2>/dev/null || true
}
# http_get is a plain GET: usage http_get PATH OUTFILE
http_get() {
  # A GET without extra options
  http_req GET "$1" "$2"
}
# http_post sends JSON with the page secret: usage http_post PATH JSON OUTFILE [TOKEN] (default TOKEN is the real one)
http_post() {
  # The secret to send; an empty word sends no secret at all
  local tok="${4-$TOKEN}"
  # With a secret
  if [ -n "$tok" ]; then
    # Send the JSON and the secret header
    http_req POST "$1" "$3" -H 'Content-Type: application/json' -H "X-KslotFit-Token: $tok" --data-binary "$2"
  else
    # Send the JSON without the secret
    http_req POST "$1" "$3" -H 'Content-Type: application/json' --data-binary "$2"
  fi
}

# jpy evaluates a Python expression on a JSON file; the data is called d. usage: jpy FILE 'EXPR'
jpy() {
  # Isolated Python, so that no stray file of the current folder is loaded
  python3 -I -c 'import json,sys; d=json.load(open(sys.argv[1])); print(eval(sys.argv[2]))' "$1" "$2"
}
# check_py passes when the Python expression on the JSON file is true. usage: check_py "label" FILE 'EXPR'
check_py() {
  # Take the arguments
  local label="$1" file="$2" expr="$3" msg rc
  # Run the expression; exit 0 = true, 1 = false, anything else = the expression itself failed
  msg=$(python3 -I -c 'import json,sys
d=json.load(open(sys.argv[1]))
sys.exit(0 if eval(sys.argv[2]) else 1)' "$file" "$expr" 2>&1)
  # Remember the exit code
  rc=$?
  # True
  if [ "$rc" -eq 0 ]; then
    # Passed
    pass "$label"
  # False
  elif [ "$rc" -eq 1 ]; then
    # Failed
    fail "$label  [$expr]"
  else
    # The answer did not have the expected shape: show the last line of the Python message
    fail "$label  (cannot check: $(printf '%s' "$msg" | tail -n 1))"
  fi
}
# expect_code passes when the status code is the wanted one. usage: expect_code "label" GOT WANTED
expect_code() {
  # Same number
  if [ "$2" = "$3" ]; then
    # Passed
    pass "$1 (HTTP $2)"
  else
    # Failed: show both
    fail "$1 (HTTP $2, wanted $3)"
  fi
}

# fetch_token reads the secret that the window puts into its own page
fetch_token() {
  # The page holds a line: const TOKEN = "...";
  curl -s --max-time "$CURL_MAX" "$KSLOTFIT_URL/" 2>/dev/null | sed -n 's/.*const TOKEN = "\([^"]*\)".*/\1/p' | head -n 1
}
# need_window stops the script with a clear message when the window does not answer
need_window() {
  # Ask for the start page
  local code
  # Take the status code
  code=$(http_get / "$WORK/index.html")
  # Anything but 200 means the window is not running here
  if [ "$code" != "200" ]; then
    # Explain what to do
    echo "The KslotFit window does not answer at $KSLOTFIT_URL (HTTP $code)."
    echo "Start it in another terminal first:  sudo /usr/local/bin/kslotfit gui"
    echo "(or set KSLOTFIT_URL if it listens somewhere else)"
    # Exit code 2 = could not run the tests
    exit 2
  fi
  # Keep the secret for the tests that need it
  TOKEN="$(fetch_token)"
}

# finish prints the summary and ends the script with the right exit code
finish() {
  # Empty line, then the totals
  printf '\n== Result: %d passed, %d failed, %d warnings, %d skipped ==\n' "$PASS" "$FAIL" "$WARN" "$SKIP"
  # Any failure makes the whole run fail
  if [ "$FAIL" -gt 0 ]; then
    # Exit code 1 = at least one check failed
    exit 1
  fi
  # Everything passed (warnings and skips do not fail a run)
  exit 0
}
