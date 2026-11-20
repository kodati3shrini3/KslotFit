#!/usr/bin/env bash
# regress_safety.sh - regression test of the safety rules: who may ask, typed words, and settings that must be refused
# Safe by design: every request below is one that MUST be refused, so nothing is applied, saved, loaded or unloaded.
# (It never sends a correct typed word together with real values: the only "right word" requests name a model that does not exist.)
# Protects: local-only access, page secret, typed words (apply, rollback, load, unload), plain "Not saved: ..." messages,
# and that refused settings leave the saved settings and the slots exactly as they were.
# Needs: the window running (sudo /usr/local/bin/optiGPU gui), curl and python3. Environment: OPTIGPU_URL.
# Exit code: 0 all passed, 1 a check failed, 2 the window is not running.
set -u
# Folder of this script
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# Shared helpers live in the sibling folder
source "$HERE/../smokeAndLoadTesting/testlib.sh"

# snapshot gives the saved settings and the slots as one comparable text
snapshot() {
  # Read the state
  http_get /api/state "$WORK/snap.json" > /dev/null
  # Settings and slots in one line
  python3 -I -c 'import json,sys; d=json.load(open(sys.argv[1])); print(d["state"]["Replicas"], json.dumps(d["config"], sort_keys=True))' "$WORK/snap.json"
  # The audit log too: a refused request must leave no AUDIT line behind
  http_get /api/log "$WORK/snaplog.json" > /dev/null
  # Only the AUDIT lines count
  python3 -I -c 'import json,sys; print("\n".join(l for l in json.load(open(sys.argv[1])).get("log","").splitlines() if " AUDIT " in l))' "$WORK/snaplog.json"
}

section "Access rules"
# Stops with a clear message when the window is not running
need_window
# The page must carry a real secret
if [ "${#TOKEN}" -ge 16 ]; then pass "the page carries a secret"; else fail "the page has no secret"; fi
# A request that names another host must be refused (protects against other web sites talking to the window)
CODE=$(http_req GET /api/state "$WORK/o.json" -H 'Host: evil.example')
# Must be "forbidden"
expect_code "a request for another host name is refused" "$CODE" 403
# Every address that changes something
for PATHNAME in /api/settings /api/apply /api/rollback /api/model-load /api/model-unload /api/model-stop /api/quit /api/install; do
  # Without the secret
  CODE=$(http_post "$PATHNAME" '{}' "$WORK/o.json" "")
  # Must be "forbidden"
  expect_code "POST $PATHNAME without the secret is refused" "$CODE" 403
  # With a wrong secret
  CODE=$(http_post "$PATHNAME" '{}' "$WORK/o.json" "wrong-secret")
  # Must be "forbidden"
  expect_code "POST $PATHNAME with a wrong secret is refused" "$CODE" 403
  # With the right secret but the wrong method
  CODE=$(http_req GET "$PATHNAME" "$WORK/o.json" -H "X-OptiGPU-Token: $TOKEN")
  # Must be "forbidden"
  expect_code "GET $PATHNAME is refused (changes need POST)" "$CODE" 403
done

section "Typed words (every request here must be refused)"
# Remember the picture before
BEFORE="$(snapshot)"
# Apply with a wrong word
CODE=$(http_post /api/apply '{"word":"yes","replicas":3}' "$WORK/o.json")
# Must be "bad request"
expect_code "apply with the wrong word" "$CODE" 400
# The message names the word
check_py "apply asks for the word apply" "$WORK/o.json" '"type the word apply" in d["error"]'
# Apply with the right word but no number of slots: still refused before anything happens
CODE=$(http_post /api/apply '{"word":"apply","replicas":0}' "$WORK/o.json")
# Must be "bad request"
expect_code "apply with replicas 0" "$CODE" 400
# Apply with an empty body
CODE=$(http_post /api/apply '' "$WORK/o.json")
# Must be "bad request"
expect_code "apply with an empty body" "$CODE" 400
# Rollback with a wrong word
CODE=$(http_post /api/rollback '{"word":"yes"}' "$WORK/o.json")
# Must be "bad request"
expect_code "rollback with the wrong word" "$CODE" 400
# The message names the word
check_py "rollback asks for the word rollback" "$WORK/o.json" '"type the word rollback" in d["error"]'
# Load with a wrong word
CODE=$(http_post /api/model-load '{"word":"yes","name":"x"}' "$WORK/o.json")
# Must be "bad request"
expect_code "load with the wrong word" "$CODE" 400
# Unload with a wrong word
CODE=$(http_post /api/model-unload '{"word":"yes","name":"x"}' "$WORK/o.json")
# Must be "bad request"
expect_code "unload with the wrong word" "$CODE" 400
# Load and unload with the right word but a model that does not exist: refused, nothing is scaled
CODE=$(http_post /api/model-load '{"word":"load","name":"no-such-model-xyz"}' "$WORK/o.json")
# Must be "conflict"
expect_code "load of an unknown model" "$CODE" 409
# Unload of an unknown model
CODE=$(http_post /api/model-unload '{"word":"unload","name":"no-such-model-xyz"}' "$WORK/o.json")
# Must be "conflict"
expect_code "unload of an unknown model" "$CODE" 409
# Stop vLLM with a wrong word, with no model chosen, and with a model that does not exist: all refused, nothing is stopped
CODE=$(http_post /api/model-stop '{"word":"yes","names":["x"],"close":false}' "$WORK/o.json")
# Must be "bad request"
expect_code "stop vLLM with the wrong word" "$CODE" 400
# No model chosen
CODE=$(http_post /api/model-stop '{"word":"unload","names":[],"close":true}' "$WORK/o.json")
# Must be "bad request"
expect_code "stop vLLM with no model chosen" "$CODE" 400
# An unknown model (close is asked for: the window must stay open)
CODE=$(http_post /api/model-stop '{"word":"unload","names":["no-such-model-xyz"],"close":true}' "$WORK/o.json")
# Must be "conflict"
expect_code "stop vLLM of an unknown model" "$CODE" 409
# The window is still there after the refused stop with close asked for
CODE=$(http_get /api/state "$WORK/o.json")
# Still answering
expect_code "the window is still open after a refused stop" "$CODE" 200
# The check for an unknown model says so in words
CODE=$(http_get "/api/model-check?action=load&name=no-such-model-xyz" "$WORK/o.json")
# The window answers 200 with an error text
expect_code "check of an unknown model answers" "$CODE" 200
# There is an error text
check_py "check of an unknown model gives an error text" "$WORK/o.json" 'len(d["error"]) > 0'

section "Settings that must be refused with a plain message"
# Empty body
CODE=$(http_post /api/settings '' "$WORK/o.json")
# Must be "bad request"
expect_code "settings: empty body" "$CODE" 400
# Plain sentence with the prefix
check_py "settings: empty body says Not saved and explains" "$WORK/o.json" 'd["error"].startswith("Not saved: ") and "no settings" in d["error"]'
# A setting name that does not exist
CODE=$(http_post /api/settings '{"undefined": 1}' "$WORK/o.json")
# Must be "bad request"
expect_code "settings: unknown setting name" "$CODE" 400
# Plain sentence naming the problem
check_py "settings: unknown name is explained as a fault of the window" "$WORK/o.json" 'd["error"].startswith("Not saved: ") and "unknown setting" in d["error"]'
# A value of the wrong kind
CODE=$(http_post /api/settings '{"reserveGiB": "abc"}' "$WORK/o.json")
# Must be "bad request"
expect_code "settings: text where a number is wanted" "$CODE" 400
# Plain sentence naming the setting
check_py "settings: wrong kind names the setting and the kind" "$WORK/o.json" '"reserveGiB" in d["error"] and "a number" in d["error"]'
# A value that is not allowed (negative reserve)
CODE=$(http_post /api/settings '{"reserveGiB": -5}' "$WORK/o.json")
# Must be "conflict" (the check of the values refuses it)
expect_code "settings: negative reserve" "$CODE" 409
# Plain sentence
check_py "settings: negative reserve is explained" "$WORK/o.json" 'd["error"].startswith("Not saved: ")'
# A slice size of zero
CODE=$(http_post /api/settings '{"plannedGiB": [27, 0]}' "$WORK/o.json")
# Must be "conflict"
expect_code "settings: a slice of 0 GiB" "$CODE" 409
# Plain sentence names the rule
check_py "settings: a slice of 0 GiB is explained" "$WORK/o.json" '"greater than 0" in d["error"]'
# More than 32 slices
CODE=$(http_post /api/settings "{\"plannedGiB\": [$(python3 -I -c 'print(",".join(["1"] * 33))')]}" "$WORK/o.json")
# Must be "conflict"
expect_code "settings: 33 slices" "$CODE" 409

section "Nothing changed"
# The picture after all the refused requests
AFTER="$(snapshot)"
# Slots and saved settings must be exactly as before
if [ "$BEFORE" = "$AFTER" ]; then pass "slots, saved settings and the audit log are exactly as before"; else fail "slots, saved settings or the audit log changed during the safety test"; fi

# Totals and exit code
finish
