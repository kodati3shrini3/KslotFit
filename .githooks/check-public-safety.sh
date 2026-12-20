#!/usr/bin/env bash
# check-public-safety.sh: stops secrets, personal details, archives and private words from entering git history
# Modes: --staged (pre-commit), --range <git revision args> (pre-push), --all-history (audit), --selftest
# It prints only file:line and the rule name, never the matched text.
# A line that contains the marker  hook-allow  is skipped on purpose (use it for fake test values).
set -u                                                                  # treat unset variables as errors

TERMS_FILE="${KSLOTFIT_BLOCKED_TERMS:-$HOME/.config/kslotfit-hooks/blocked-terms.txt}"   # private word list, kept OUTSIDE the repo

LABELS=(                                                                # rule names, same order as PATTERNS and STRIP
  "AWS access key"                                                      # rule 0
  "private key block"                                                   # rule 1
  "GitHub token"                                                        # rule 2
  "Slack token"                                                         # rule 3
  "assigned secret value"                                               # rule 4
  "home folder path"                                                    # rule 5
  "email address"                                                       # rule 6
  "IP address"                                                          # rule 7
)
PATTERNS=(                                                              # one extended regular expression per rule
  'AKIA[0-9A-Z]{16}'                                                    # rule 0: Amazon key id
  '-----BEGIN [A-Z ]*PRIVATE KEY-----'                                  # rule 1: private key block
  'gh[pousr]_[A-Za-z0-9]{36}|github_pat_[A-Za-z0-9_]{20,}'              # rule 2: GitHub tokens
  'xox[baprs]-[A-Za-z0-9-]{10,}'                                        # rule 3: Slack tokens
  '(password|passwd|secret|token|api[_-]?key)[[:space:]]*[:=][[:space:]]*["'"'"'][^"'"'"']{6,}["'"'"']'   # rule 4: name = "value"
  '/home/[a-z0-9_-]+|/Users/[A-Za-z0-9_-]+'                             # rule 5: personal home folders
  '[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}'                      # rule 6: email addresses
  '([0-9]{1,3}\.){3}[0-9]{1,3}'                                         # rule 7: IPv4 addresses
)
STRIP=(                                                                 # text removed from a line before its rule is tested
  '' '' '' '' '' ''                                                     # rules 0 to 5: nothing removed
  's/[0-9]+\+[A-Za-z0-9-]+@users\.noreply\.github\.com//g; s/[A-Za-z0-9-]+@users\.noreply\.github\.com//g'   # rule 6: GitHub noreply addresses are allowed
  's/127\.0\.0\.1//g; s/0\.0\.0\.0//g'                                  # rule 7: loopback and wildcard addresses are allowed
)
NAME_PATTERN='\.(tar|tgz|gz|xz|bz2|zip|7z|rar|whl|deb|bak|backup|orig|pem|key)$|(^|/)\.env(\.|$)|(^|/)id_rsa|(^|/)[^/]*kubeconfig$'   # archive, backup and secret-file names

scan_diff() {                                                           # reads a -U0 diff on stdin; prints file:line and rule; returns 1 when something is found
  local tmp stripped hits terms i found=0                               # local variables
  tmp=$(mktemp)                                                         # work file: one added line per record (file, line number, text)
  awk '
    /^\+\+\+ / { f = substr($0, 7); next }
    /^@@ /     { s = $0; sub(/^[^+]*\+/, "", s); sub(/[^0-9].*$/, "", s); n = s + 0; next }
    /^\+/      { t = substr($0, 2); if (t !~ /hook-allow/) print f "\t" n "\t" t; n++; next }
  ' > "$tmp"                                                            # awk keeps only added lines, with file name and new line number
  for i in "${!LABELS[@]}"; do                                          # test every content rule
    stripped=$(mktemp)                                                  # second work file for the stripped copy
    if [ -n "${STRIP[$i]}" ]; then sed -E "${STRIP[$i]}" "$tmp" > "$stripped"; else cp "$tmp" "$stripped"; fi   # remove allowed text first
    hits=$(grep -i -E -e "${PATTERNS[$i]}" "$stripped" | cut -f1,2 | sed 's/\t/:/')   # file:line of every match, never the text
    rm -f "$stripped"                                                   # delete the stripped copy
    if [ -n "$hits" ]; then printf '%s\n' "$hits" | awk -v l="${LABELS[$i]}" '{print $0 "   <- " l}'; found=1; fi   # report file:line and rule
  done                                                                  # end of the rule loop
  if [ -f "$TERMS_FILE" ]; then                                         # private word list present?
    terms=$(mktemp)                                                     # work file for the cleaned word list
    grep -v -E '^[[:space:]]*(#|$)' "$TERMS_FILE" > "$terms"            # drop comments and empty lines
    if [ -s "$terms" ]; then                                            # any word left?
      hits=$(grep -i -E -f "$terms" "$tmp" | cut -f1,2 | sed 's/\t/:/') # file:line of every match
      if [ -n "$hits" ]; then printf '%s\n' "$hits" | awk '{print $0 "   <- private word from your blocked-terms file"}'; found=1; fi   # report it
    fi                                                                  # end of the word check
    rm -f "$terms"                                                      # delete the work file
  else echo "note: no blocked-terms file at $TERMS_FILE, private word check skipped" >&2; fi   # tell once per run
  rm -f "$tmp"                                                          # delete the work file
  [ "$found" -eq 0 ]                                                    # success only when nothing was found
}

check_names() {                                                         # reads file names on stdin; prints the bad ones; returns 1 when any
  local hits                                                            # local variable
  hits=$(grep -i -E -e "$NAME_PATTERN" | sort -u)                       # names that look like archives, backups or secret files
  if [ -n "$hits" ]; then printf '%s\n' "$hits" | awk '{print $0 "   <- archive, backup or secret-file name"}'; return 1; fi   # report them
  return 0                                                              # nothing found
}

cd "$(git rev-parse --show-toplevel)" || exit 1                         # always work from the repo root
DIFF_OPTS=(-U0 --no-color --no-ext-diff --src-prefix=a/ --dst-prefix=b/ --diff-filter=ACMR)   # diff settings the scanner expects

run_staged() {                                                          # pre-commit: check what is staged
  local status=0                                                        # result
  git diff --cached "${DIFF_OPTS[@]}" | scan_diff || status=1           # added lines
  git diff --cached --name-only --diff-filter=ACMR | check_names || status=1   # file names
  return $status                                                        # 0 = clean
}

run_range() {                                                           # pre-push and audit: check a set of commits
  local status=0 out                                                    # result and diff text
  out=$(git log -p "${DIFF_OPTS[@]}" --format= "$@") || { echo "cannot read the commits to check: $*" >&2; return 1; }   # unreadable range blocks the push
  printf '%s\n' "$out" | scan_diff || status=1                          # added lines
  git log --name-only --format= --diff-filter=ACMR "$@" | check_names || status=1   # file names
  return $status                                                        # 0 = clean
}

selftest() {                                                            # proves the rules work, using made-up values built at run time
  local fake out flagged names bad=0                                    # local variables
  TERMS_FILE=/dev/null                                                  # ignore your private word list during the test
  fake=$(                                                               # build a fake diff of 9 added lines
    printf '%s\n' '+++ b/demo.go' '@@ -0,0 +1,9 @@'                     # diff header
    printf '+k = "AKIA%s"\n' ABCDEFGHIJKLMNOP                           # line 1: fake AWS key
    printf '+-----BEGIN %s PRIVATE %s-----\n' RSA KEY                   # line 2: fake private key header
    printf '+p = /%s/someone/x\n' home                                  # line 3: home folder path
    printf '+m = %s@%s\n' someone example.org                           # line 4: email address
    printf '+h = %s.%s.%s.%s\n' 10 1 2 3                                # line 5: IP address
    printf '+ok = %s\n' 127.0.0.1                                       # line 6: loopback, allowed
    printf '+ok = 1234+me@%s\n' users.noreply.github.com                # line 7: GitHub noreply address, allowed
    printf '+password = "%s" # hook-allow\n' abcdefgh                   # line 8: marked as allowed
    printf '+password = "%s"\n' abcdefgh                                # line 9: assigned secret
  )
  out=$(printf '%s\n' "$fake" | scan_diff)                              # run the scanner on it
  flagged=$(printf '%s\n' "$out" | sed -E 's/^[^:]*:([0-9]+) .*/\1/' | sort -un | tr '\n' ' ')   # line numbers it flagged
  if [ "$flagged" = "1 2 3 4 5 9 " ]; then echo "PASS content rules (flagged lines: $flagged)"; else echo "FAIL content rules (flagged: $flagged, expected: 1 2 3 4 5 9 )"; bad=1; fi   # compare
  names=$(printf '%s\n' a.go backup.tar.gz conf/.env docs/readme.md view.kubeconfig | check_names)   # name test
  if [ "$(printf '%s\n' "$names" | grep -c '<-')" -eq 3 ]; then echo "PASS file-name rules (3 of 5 flagged)"; else echo "FAIL file-name rules"; bad=1; fi   # compare
  return $bad                                                           # 0 = all passed
}

case "${1:-}" in                                                        # choose the mode
  --staged)      run_staged ;;                                          # pre-commit
  --range)       shift; run_range "$@" ;;                               # pre-push: rest of the arguments is the revision range
  --all-history) run_range --all ;;                                     # audit of every commit on every branch
  --selftest)    selftest ;;                                            # rule test
  *) echo "usage: $0 --staged | --range <revisions> | --all-history | --selftest" >&2; exit 2 ;;   # wrong use
esac                                                                    # the exit code is the result of the chosen mode
