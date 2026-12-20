#!/bin/bash
# Step G-5.1 (updated in G-6.4, G-9.1 and G-10.1): launcher for the KslotFit window (written by the KslotFit install, which fills in the address, port and program path)
# Simple description: asks how to open KslotFit (administrator or normal user) in a GTK3 pop-up (zenity), starts the window in the background without a terminal,
# opens the page in the browser and shows a small status pop-up with Stop KslotFit and Hide.
# Without zenity (or without a screen) it asks the same questions in a terminal, as before.
URL="{{URL}}"                                              # address of the window (the listenAddress setting at install time)
BIN="{{BIN}}"                                              # the installed KslotFit program
LOGDIR="${XDG_CACHE_HOME:-$HOME/.cache}/kslotfit"          # where the window program writes what it prints (it has no terminal now)
LOG="$LOGDIR/window.log"                                   # that file
TITLE="KslotFit"                                           # title of every pop-up
GUI=0                                                      # 1 when GTK3 pop-ups can be used
if command -v zenity >/dev/null 2>&1 && { [ -n "$DISPLAY" ] || [ -n "$WAYLAND_DISPLAY" ]; }; then GUI=1; fi   # zenity is installed and there is a screen
if [ "$GUI" = 0 ] && [ ! -t 0 ]; then                      # no pop-ups and no terminal (started from the menu): open a terminal that runs this launcher again
  for T in x-terminal-emulator gnome-terminal xterm; do    # the usual terminal programs, the first that exists is used
    if command -v "$T" >/dev/null 2>&1; then               # this one exists
      if [ "$T" = gnome-terminal ]; then exec "$T" -- "$0"; fi   # gnome-terminal takes the program after two dashes
      exec "$T" -e "$0"                                    # the others take it after -e
    fi
  done
  exit 1                                                   # nothing to show a question with: stop
fi
key_url() {                                                # prints the address with the launch key after the # sign (the browser never sends that part to the server)
  local F BEST="" K                                        # candidate file, the newest readable key file, the key text
  for F in /run/kslotfit/window.key "${XDG_RUNTIME_DIR:-/run/user/$(id -u)}/kslotfit/window.key"; do   # the administrator window leaves its key in the first, a normal window in the second
    [ -r "$F" ] || continue                                # not there or not readable by this user: skip it
    if [ -z "$BEST" ] || [ "$F" -nt "$BEST" ]; then BEST="$F"; fi   # keep the newest one
  done
  K=""                                                     # no key yet
  [ -n "$BEST" ] && K="$(head -c 130 "$BEST" 2>/dev/null | tr -d '\n')"   # read it (at most 130 characters)
  if [[ "$K" =~ ^[0-9a-f]{16,128}$ ]]; then printf '%s/#k=%s' "${URL%/}" "$K"; else printf '%s' "$URL"; fi   # a key of the right shape goes in; otherwise the plain address
}
running() { ss -ltn 2>/dev/null | grep -q ":{{PORT}} "; }      # true when something listens on the window port: a window runs
ask_password() {                                           # asks for the administrator password and checks it; up to 3 tries; $1 says what the password is for (started, restarted or stopped); the password is kept only in the variable PW
  local TRY=1                                              # the number of the current try
  while [ "$TRY" -le 3 ]; do                               # at most three tries
    if [ "$GUI" = 1 ]; then                                # GTK3 pop-up
      PW="$(zenity --password --title="$TITLE: administrator password (try $TRY of 3)" 2>/dev/null)" || return 1   # cancelled: stop here, nothing is changed
    else                                                   # terminal
      read -r -s -p "Administrator password (try $TRY of 3): " PW; echo   # typed without showing the letters
    fi
    if printf '%s\n' "$PW" | sudo -S -k -p '' true 2>/dev/null; then return 0; fi   # -k ignores an old sudo session, so a wrong password is really noticed; a good one ends the loop
    PW=""                                                  # forget the wrong password
    if [ "$TRY" -lt 3 ]; then MSG="That password was not accepted. Please try again (try $((TRY + 1)) of 3)."; else MSG="The password was not accepted 3 times, so KslotFit was not $1. Open KslotFit again to try once more."; fi   # what to tell the user
    if [ "$GUI" = 1 ]; then zenity --error --title="$TITLE" --no-wrap --text="$MSG" 2>/dev/null; else echo "$MSG"; fi   # tell the user
    TRY=$((TRY + 1))                                       # next try
  done
  return 1                                                 # three wrong passwords: the caller stops
}
stop_window() { printf '%s\n' "$PW" | sudo -S -p '' pkill -x kslotfit 2>/dev/null; sleep 1; }   # stops the running window (it may run as root, so sudo)
wait_until_ready() {                                       # waits up to 30 s until the window listens
  for _ in $(seq 1 60); do                                 # 60 tries of half a second
    running && return 0                                    # the window is ready
    sleep 0.5                                              # try again in half a second
  done
  return 1                                                 # it did not start in time
}
if running; then                                           # a window already runs: four options
  if [ "$GUI" = 1 ]; then                                  # GTK3 list with one choice
    CHOICE="$(zenity --list --radiolist --title="$TITLE" --text="The window is already running. What do you want to do?" --width=900 --height=$((190 + 42 * 4)) --hide-header --column="" --column="key" --column="Choice" --hide-column=2 TRUE open "Open the page as it is" FALSE admin "Restart as administrator (sudo): can install, save settings, apply and undo changes" FALSE user "Restart as normal user: view only, no changes possible (asks for the password once, to stop the running window)" FALSE stop "Stop KslotFit" 2>/dev/null)" || exit 0   # cancelled: nothing happens
  else                                                     # terminal list
    echo "KslotFit"                                        # title
    echo "The window is already running. What do you want to do?"                                        # question
    echo "  1) Open the page as it is"                                                                   # option 1
    echo "  2) Restart as administrator (sudo): can install, save settings, apply and undo changes"      # option 2
    echo "  3) Restart as normal user: view only, no changes possible (asks for sudo once, to stop the running window)"   # option 3
    echo "  4) Stop KslotFit"                                                                            # option 4
    MAX=4                                                  # highest number
  fi
else                                                       # no window yet: two options
  if [ "$GUI" = 1 ]; then                                  # GTK3 list with one choice
    CHOICE="$(zenity --list --radiolist --title="$TITLE" --text="How do you want to open it?" --width=900 --height=$((190 + 42 * 2)) --hide-header --column="" --column="key" --column="Choice" --hide-column=2 TRUE admin "Administrator (sudo): can install, save settings, apply and undo changes (asks for your password)" FALSE user "Normal user: view only, no changes possible (no password)" 2>/dev/null)" || exit 0   # cancelled: nothing happens
  else                                                     # terminal list
    echo "KslotFit"                                        # title
    echo "How do you want to open it?"                                                                  # question
    echo "  1) Administrator (sudo): can install, save settings, apply and undo changes (asks for your password)"   # option 1
    echo "  2) Normal user: view only, no changes possible (no password)"                                # option 2
    MAX=2                                                  # highest number
  fi
fi
if [ "$GUI" = 0 ]; then                                    # terminal: ask until the answer is valid
  while true; do                                           # repeat
    read -r -p "Choose a number [1]: " ANS                 # read the answer; an empty answer means 1
    ANS="${ANS:-1}"                                        # the default is option 1
    case "$ANS" in [1-9]) [ "$ANS" -le "$MAX" ] && break ;; esac   # a number from 1 to the highest option is valid
    echo "Please type a number from 1 to $MAX."            # otherwise ask again
  done
  if running; then                                         # translate the number into an action
    case "$ANS" in 1) CHOICE=open ;; 2) CHOICE=admin ;; 3) CHOICE=user ;; 4) CHOICE=stop ;; esac   # running: open, admin, user or stop
  else
    case "$ANS" in 1) CHOICE=admin ;; 2) CHOICE=user ;; esac                                       # not running: admin or user
  fi
fi
if [ "$CHOICE" = open ]; then                              # only open the page
  xdg-open "$(key_url)" >/dev/null 2>&1                    # open the page in the browser, with the key
  sleep 1                                                  # give the browser a moment before this launcher ends
  exit 0                                                   # nothing else to do
fi
PW=""                                                      # the password, only when it is needed
if [ "$CHOICE" = admin ] || { running; }; then             # an administrator start needs the password, and so does stopping a running window
  WHAT=started; running && WHAT=restarted; [ "$CHOICE" = stop ] && WHAT=stopped   # the word for the message when the password fails
  ask_password "$WHAT" || exit 1                           # stop here when the password is wrong three times or cancelled
fi
if running; then stop_window; fi                           # restart or stop: stop the running window first
if [ "$CHOICE" = stop ]; then PW=""; exit 0; fi            # stop only: done
mkdir -p "$LOGDIR" && : > "$LOG"                           # an empty log file for this start
if [ "$CHOICE" = admin ]; then                             # administrator: the window can change things
  printf '%s\n' "$PW" | setsid sudo -S -p '' "$BIN" gui >>"$LOG" 2>&1 &   # run the window as root in the background; the password goes in through a pipe, never on the command line
else                                                       # normal user: the window can only show
  setsid "$BIN" gui >>"$LOG" 2>&1 </dev/null &             # run the window without sudo in the background
fi
PW=""                                                      # the password is no longer needed here
if ! wait_until_ready; then                                # the window did not start
  MSG="The window did not start. Details are in $LOG"      # what to tell the user
  if [ "$GUI" = 1 ]; then zenity --error --title="$TITLE" --text="$MSG" 2>/dev/null; else echo "$MSG"; sleep 3; fi   # tell the user
  exit 1                                                   # stop here
fi
xdg-open "$(key_url)" >/dev/null 2>&1                      # open the page in the browser, with the key
if [ "$GUI" = 0 ]; then exit 0; fi                         # terminal: the window runs in the background, nothing more to show
if [ "$CHOICE" = admin ]; then WHO="as administrator"; else WHO="as normal user (view only)"; fi   # words for the status pop-up
OUT="$(mktemp)"                                            # a small file that holds the answer of the status pop-up
zenity --info --title="$TITLE" --window-icon=kslotfit --no-wrap --text="KslotFit is running $WHO.\n$URL\n\nHide leaves it running." --ok-label="Hide" --extra-button="Stop KslotFit" >"$OUT" 2>/dev/null &   # the status pop-up, in the background so that this script can watch the window
ZP=$!                                                      # its process number
while kill -0 "$ZP" 2>/dev/null; do                        # while the pop-up is on the screen
  if ! running; then kill "$ZP" 2>/dev/null; rm -f "$OUT"; exit 0; fi   # the window program ended (for example from the red button in the page): close the pop-up and stop
  sleep 1                                                  # look again in a second
done
wait "$ZP"                                                 # collect the pop-up
if grep -q "Stop KslotFit" "$OUT"; then                    # Stop KslotFit was clicked
  if [ "$CHOICE" = admin ]; then ask_password stopped && stop_window; else pkill -x kslotfit; fi   # stop as the user that started it (the administrator one needs the password again)
fi
rm -f "$OUT"; PW=""                                        # tidy up; Hide, closing the pop-up or a stop: this launcher ends (a running window keeps running)
