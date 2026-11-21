#!/bin/bash
# Step G-5.1 (updated in G-6.4 and G-9.1): launcher for the KslotFit window (written by the KslotFit install, which fills in the address, port and program path)
# Simple description: asks how to open KslotFit (administrator or normal user), starts the window that way and opens the page in the browser;
# when the window already runs, it also offers to only open the page
URL="{{URL}}"                                              # address of the window (the listenAddress setting at install time)
BIN="{{BIN}}"                                              # the installed KslotFit program
RUNNING=0                                                  # 1 when a window already runs
if ss -ltn 2>/dev/null | grep -q ":{{PORT}} "; then RUNNING=1; fi   # something listens on the window port: a window runs
echo "KslotFit"                                            # title
if [ "$RUNNING" = 1 ]; then                                # a window already runs: three options
  echo "The window is already running. What do you want to do?"                                        # question
  echo "  1) Open the page as it is"                                                                   # option 1
  echo "  2) Restart as administrator (sudo): can install, save settings, apply and undo changes"      # option 2
  echo "  3) Restart as normal user: view only, no changes possible (asks for sudo once, to stop the running window)"   # option 3
  MAX=3                                                    # highest number
else                                                       # no window yet: two options
  echo "How do you want to open it?"                                                                  # question
  echo "  1) Administrator (sudo): can install, save settings, apply and undo changes (asks for your password)"   # option 1
  echo "  2) Normal user: view only, no changes possible (no password)"                                # option 2
  MAX=2                                                    # highest number
fi
while true; do                                             # ask until the answer is valid
  read -r -p "Choose a number [1]: " ANS                   # read the answer; an empty answer means 1
  ANS="${ANS:-1}"                                          # the default is option 1
  case "$ANS" in [1-9]) [ "$ANS" -le "$MAX" ] && break ;; esac   # a number from 1 to the highest option is valid
  echo "Please type a number from 1 to $MAX."              # otherwise ask again
done
if [ "$RUNNING" = 1 ]; then                                # translate the number into an action
  case "$ANS" in 1) ACTION=open ;; 2) ACTION=admin ;; 3) ACTION=user ;; esac   # running: open, admin or user
else
  case "$ANS" in 1) ACTION=admin ;; 2) ACTION=user ;; esac                     # not running: admin or user
fi
if [ "$ACTION" = open ]; then                              # only open the page
  xdg-open "$URL" >/dev/null 2>&1                          # open the page in the browser
  sleep 1                                                  # give the browser a moment before this terminal closes
  exit 0                                                   # nothing else to do
fi
if [ "$RUNNING" = 1 ]; then                                # restart: stop the running window first
  echo "Stopping the running window (asks for your password)..."   # tell the user why a password may be asked
  sudo pkill -x kslotfit; sleep 1                           # stop it (it may run as root, so sudo)
fi
if [ "$ACTION" = admin ]; then                             # administrator: ask for the password now, before anything else starts
  sudo -v || { echo "Password not accepted: KslotFit was not started."; sleep 3; exit 1; }   # stop here when the password is wrong or cancelled
fi
( for _ in $(seq 1 60); do                                 # wait up to 30 s until the window listens, then open the page
    ss -ltn 2>/dev/null | grep -q ":{{PORT}} " && break    # the window is ready
    sleep 0.5                                              # try again in half a second
  done
  xdg-open "$URL" >/dev/null 2>&1 ) &                      # open the page in the browser, in the background
if [ "$ACTION" = admin ]; then                             # administrator: the window can change things
  sudo "$BIN" gui                                          # run the window as root; it stays until this terminal is closed or Ctrl+C is pressed
else                                                       # normal user: the window can only show
  "$BIN" gui                                               # run the window without sudo; it stays until this terminal is closed or Ctrl+C is pressed
fi
