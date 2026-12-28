// The last picture received from KslotFit
let last = null;
// True once the settings form was built, so typing is not overwritten by the refresh
let formBuilt = false;
// True once the wanted-slots field was filled the first time
let wantFilled = false;
// True while a change or an undo is running: both buttons stay off
let working = false;
// True after the rehearsal box was set to off once, following the proof
let rehDefaultDone = false;
// True once the install dialog was offered in this visit
let dialogOffered = false;

// Short explanations shown next to each setting

// Tooltip and change-dialog texts: what the setting is, what changes when it is changed, a simple example
const TIPS = {
  reserveGiB: ["Memory that must always stay free for the system itself.", "Higher: fewer slots fit. Lower: more slots fit but the machine can run short of memory.", "Pool 121.7 GiB, reserve 20: at most 101.7 GiB can ever be used by workloads."],
  slotCeiling: ["Your own cap on the number of slots. 0 = automatic: KslotFit calculates the ceiling from the free memory (never above hardMaxSlots).", "Above 0: KslotFit never proposes more than this. 0: it follows what memory allows.", "Cap 2: even if 4 workloads fit, the proposal is 2. Cap 0: the proposal is 4."],
  hardMaxSlots: ["Upper limit for the calculated ceiling (more slots do not give more compute).", "Lower: the ceiling is capped sooner. Higher: it can grow with free memory.", "Memory for 9 slots, hard max 6: the ceiling is 6."],
  plannedGiB: ["Planned size of each workload in GiB, one slot box per size. The last slot is always the rest of the free memory. No sizes: every workload uses perPodGiB.", "Each workload also keeps a margin (setting marginGiB). Sizes are saved largest first. The last slot is always the rest of the free memory: calculated, never typed, never an extra one. Running workloads take the smallest size that holds them; the others are tried in that order.", "27, 8: one 27 GiB model, one 8 GiB model, and the remainder as a third slot."],
  marginGiB: ["Safety space in GiB kept free around every planned workload (and taken off the rest), so that memory is never pushed to its limit.", "Higher: more safety, less room for the rest and for new workloads. Lower: more room, less space if a model grows. 0 to 4.", "0.5: a 20 GiB slot reserves 20.5 GiB; with 2 it would reserve 22."],
  perPodGiB: ["Planned memory for each new GPU workload when plannedGiB is empty (the margin, marginGiB, is added to each).", "Higher: fewer extra workloads fit. Lower: more fit. Ignored while plannedGiB holds sizes.", "A workload needs 7 GiB (+1 margin), 32 GiB free: 4 extra workloads fit; at 15 GiB only 2."],
  heldBackGiB: ["Memory kept free for models that are stopped now but will start again.", "Higher: fewer slots proposed today, no surprise when the model returns.", "A 23 GiB model is stopped but will return: set 23."],
  minPoolGiB: ["Smallest memory pool on which KslotFit may be installed and used.", "Higher: small machines are refused. Lower: small machines are allowed.", "Minimum 32 and the machine has 24: preflight fails."],
  greenPercent: ["A split may fill memory only up to this share of the pool (the green zone).", "Lower: safer, fewer slots. Higher: more slots, less headroom.", "Pool 100 GiB, green 70: workloads may use up to 70 GiB in total."],
  redPercent: ["From this share of the pool the machine is in the red zone (warnings).", "Lower: warnings come earlier. Higher: warnings come later.", "Red 80 on 100 GiB: 80 GiB in use shows red."],
  requireRollbackProof: ["A real change is refused until one rollback rehearsal has passed on this machine.", "On: the first change must be a rehearsal (change, check, restore, check). Off: real changes are allowed without that proof.", "On, nothing proven yet: the first Apply is a rehearsal and ends at the old slot number; after it passes, real changes work."],
  verifyLabel: ["After a change, write a note to the log when the node's replicas label still shows the old number.", "On or off, the change itself is never failed because of the label: gpu-feature-discovery refreshes it later, not the device plugin.", "Node offers 3 slots but the label says 2: the log notes it and the change still succeeds."],
  settleSeconds: ["Wait after the device plugin restart before workloads are checked.", "Longer: slow workloads get time to settle. Shorter: faster, but may report false failures.", "20: workloads are checked 20 seconds after the restart."],
  memorySource: ["Where the memory figure comes from: auto, unified or gpu.", "A wrong choice gives wrong free-memory numbers and wrong slot counts.", "Machines with unified memory share it between the CPU and the GPU: auto picks unified."],
  namespace: ["Kubernetes namespace of the NVIDIA GPU Operator.", "A wrong name: KslotFit cannot find the ConfigMap or the device plugin.", "Default gpu-operator."],
  configMapName: ["Name of the time-slicing ConfigMap that holds the replica count.", "A wrong name: reading fails, and a change would not be possible.", "Default time-slicing-config."],
  configMapKey: ["Data key inside the ConfigMap that contains the replicas line.", "A wrong key: KslotFit finds no replicas line and refuses.", "Default any."],
  daemonSetName: ["Name of the device plugin DaemonSet that is restarted after a change.", "A wrong name: the restart fails and the change is rolled back.", "Default nvidia-device-plugin-daemonset."],
  resourceName: ["Kubernetes resource name of one GPU slot.", "A wrong name: slots in use are counted as zero.", "Default nvidia.com/gpu."],
  aliases: ["Your own readable names for workloads, shown in the window. The real names are never changed.", "Format: key=Name pairs separated by semicolons. The key is a namespace, or namespace/workload (the pod name without its random ending). A workload key wins over a namespace key. Letters, digits, spaces and - _ . ( ) only, up to 40 characters.", "my-namespace/my-cache=Cache service; other-namespace=Other app: the window shows Cache service and Other app instead of the long pod names. Empty: automatic short names."],
  allowForceLoad: ["Allow the red Force load button for a model that only the green limit refuses. The red limit and the reserve still hold.", "On: the button appears when the model fits under the ceiling. Off: it never appears.", "A model needs 73 GiB, green allows 64 GiB, the ceiling allows 97 GiB in use: the button appears."],
  forceOverheadPercent: ["Share of a model's need that Force load adds when it checks the ceiling. A real load used about 5 to 7 percent more than its memory setting says (measured with a 27B model).", "Higher: safer, fewer models can be forced. Lower: more models can be forced, with less room for the real overhead. 0 trusts the setting.", "Need 73 GiB and overhead 7: the check counts 78.1 GiB."],
  alarmSound: ["The memory alarm beeps while a model loads or unloads and free memory is under the floor. The red band always shows.", "Off: red band only, no sound.", "On: beeps once a second until memory recovers or you press Acknowledge."],
  alarmFloorGiB: ["The alarm starts when less than this much memory is free while a model loads or unloads (also in the red zone). 0 switches the alarm off.", "Higher: it warns earlier, with more false alarms. Lower: it warns later.", "Floor 15: below 15 GiB free the band and the beeps start."],
  listenAddress: ["Address and port of this window.", "Used at the next start only. Keep a local-only address so only this machine can open the window.", "Typed in the address bar of the browser on this machine, it opens this window."],
  commandTimeoutSeconds: ["Longest wait for one kubectl or nvidia-smi call.", "Shorter: a slow cluster looks broken. Longer: a hanging call blocks longer.", "30: a call that takes 31 seconds is stopped."],
  rolloutTimeoutSeconds: ["Longest wait for the device plugin restart to finish.", "Shorter: a slow restart counts as failed and rolls back. Longer: more patience.", "300: waits up to 5 minutes."],
  refreshSeconds: ["How often this window reads the machine again.", "Shorter: fresher numbers, more load. Longer: calmer. Used at the next start.", "5: numbers refresh every 5 seconds."],
  backupDir: ["Root-only folder where ConfigMap backups are written before a change.", "A new folder starts a new backup history; rollback only finds backups there.", "/var/backups/kslotfit."],
  logFile: ["File with the timestamped log of every change.", "A new path starts a new log; the old one stays where it is.", "/var/log/kslotfit/kslotfit.log."],
  kubectlPath: ["The kubectl program KslotFit calls.", "A wrong path: every cluster call fails.", "kubectl, or /usr/local/bin/kubectl."],
  nvidiaSmiPath: ["The nvidia-smi program KslotFit calls.", "A wrong path: no GPU memory or compute figures.", "nvidia-smi, or /usr/bin/nvidia-smi."],
  viewKubeconfig: ["The kubeconfig file of the read-only account that a normal user reads the cluster with. A leading ~ is the home folder of that user. Empty: no read-only account.", "A wrong path: a normal user sees only the GPU figures, and the banner says so. The administrator is not affected.", "~/.config/kslotfit/view.kubeconfig is read from the home folder of whoever opens the window."],
  logGroup: ["The group that may read the log file. The log folder and file are given to it at install and at every change. Empty: only root can read the log.", "A group that does not exist: the log stays readable by root only, and the install says so. Users must be members of the group (and sign in again) to read the log.", "kslotfit: members of the group kslotfit can open the Log in this window."]
};
TIPS.want = ["The number of GPU slots (replicas) you want after the change.", "Higher: more workloads can share the GPU, less memory headroom. Lower: fewer workloads fit. Never below the slots in use.", "2 now, 3 wanted: the device plugin restarts and offers 3 slots."];
TIPS.rehearse = ["Apply the change, check it, then undo it on purpose to prove rollback works.", "On: the change is not kept, but the rollback is proven (two restarts). Off: the change stays.", "On with 3: slots go 2, 3, back to 2 and the log shows rollback worked."];
TIPS.minFreeDiskMiB = ["A change is refused when the disk that holds the backups has less free space than this.", "Higher: stricter, refuses earlier. Lower: allows a change on a nearly full disk, where the backup could fail.", "100: with 80 MiB free, a change is refused."];
TIPS.acceptload = ["Confirms that you could not cut the load and accept that the running GPU work may be interrupted.", "Without it, Apply and Rollback stay blocked while the GPU has load. The acceptance is written to the log.", "Two models are loaded and you tick it: the change may interrupt requests they are serving."];
TIPS.idleUtilPercent = ["GPU compute below this percentage counts as idle.", "Higher: a busier GPU still counts as idle. Lower: stricter. Workloads that hold slots always count as load.", "10: a GPU at 6% is idle, one at 30% has load."];
TIPS.loadSampleSeconds = ["How many seconds the compute is sampled (one sample per second) before a change.", "Longer: catches short bursts of work but delays the change. Shorter: faster, may miss a burst.", "5: the highest of 5 readings counts."];
TIPS.applyword = ["The word that confirms the change.", "Without the exact word the Confirm button stays disabled. The box appears only after you press Apply for a real change.", "Press Apply, type apply, press Confirm and apply."];
TIPS.rbword = ["The word that confirms a rollback.", "Without the exact word the Confirm button stays disabled. The box appears only after you press Rollback and only if a backup exists.", "Press Rollback, type rollback, press Confirm and roll back."];
const HELP = {
  minFreeDiskMiB: "Smallest free disk space for the backups, below it a change is refused (MiB)",
  idleUtilPercent: "GPU compute below this share counts as idle (%)",
  loadSampleSeconds: "Seconds of compute sampling before a change (seconds)",
  reserveGiB: "Memory that must always stay free (GiB)",
  slotCeiling: "Your own cap on slots (0 = automatic, calculated from memory)",
  hardMaxSlots: "Upper limit for the calculated ceiling",
  plannedGiB: "Planned size of each workload in GiB; saved largest first (no sizes: perPodGiB for each)",
  marginGiB: "Safety space kept free around every planned workload (GiB, 0 to 4)",
  perPodGiB: "Planned memory per workload when no sizes are typed (GiB)",
  heldBackGiB: "Memory held back for models that are stopped but will start again (GiB)",
  minPoolGiB: "Smallest memory pool on which KslotFit may be used (GiB)",
  greenPercent: "A split may fill memory only up to this share of the pool (%)",
  redPercent: "From this share of the pool on the machine is in the red zone (%)",
  requireRollbackProof: "Require a passed rollback rehearsal before a real change",
  verifyLabel: "After a change, note in the log when the node's replicas label lags (never fails the change)",
  settleSeconds: "Wait after the restart before the workloads are checked (seconds)",
  memorySource: "auto, unified (shared CPU and GPU pool) or gpu (GPU's own memory)",
  namespace: "Namespace of the NVIDIA GPU Operator",
  configMapName: "Name of the time-slicing ConfigMap",
  configMapKey: "Data key inside the ConfigMap",
  daemonSetName: "Name of the device plugin DaemonSet",
  resourceName: "Kubernetes resource name of a GPU slot",
  aliases: "Own readable names for workloads (key=Name; key=Name)",
  allowForceLoad: "Offer the red Force load button when only the green limit refuses a model",
  forceOverheadPercent: "Overhead (%) that Force load adds to a model's need when it checks the ceiling",
  alarmSound: "Beep with the memory alarm (the red band always shows)",
  alarmFloorGiB: "Memory alarm: less than this much free (GiB) while a model loads or unloads",
  listenAddress: "Address of this window (used at the next start)",
  commandTimeoutSeconds: "Longest wait for one kubectl or nvidia-smi call (seconds)",
  rolloutTimeoutSeconds: "Longest wait for the device plugin restart (seconds)",
  refreshSeconds: "How often this window refreshes (seconds)",
  backupDir: "Root-only folder for ConfigMap backups",
  logFile: "Log file with timestamps",
  kubectlPath: "kubectl program to call",
  nvidiaSmiPath: "nvidia-smi program to call",
  viewKubeconfig: "Kubeconfig file of the read-only account for normal users (~ = their home folder; empty = none)",
  logGroup: "Group that may read the log (empty = root only)"
};

// Find one element by its id
const $ = id => document.getElementById(id);
// Create one element with optional class and text (text is never treated as HTML)
// Colour the backup file name inside the lines of a box (the text stays the same)
function markFile(root, name) {
  // Nothing to do without a name
  if (!name) return;
  // Look at every message line of the box
  root.querySelectorAll(".msg").forEach(d => {
    // Only plain text lines that contain the name
    const t = d.textContent, i = t.indexOf(name); if (d.children.length || i < 0) return;
    // Rebuild the line as: before, coloured name, after
    const sp = el("span", "fname", name); d.replaceChildren(document.createTextNode(t.slice(0, i)), sp, document.createTextNode(t.slice(i + name.length)));
  });
}
// The info icon of the advice box: the steps of the calculation with today's figures
function advIcon(a) {
  // Icon and tooltip
  const icon = el("span", "tipicon", "i"), tip = el("span", "tip"); icon.tabIndex = 0;
  // The steps that lead to the advice: 1 to 6 and 9 of the calculation table
  const rows = calcRows(a), pick = [0, 1, 2, 3, 4, 5, 8];
  // Heading, then two lines per step: name with formula, numbers with result
  tip.innerHTML = "<b>How KslotFit worked out its advice (live figures)</b><br>" + pick.map((i, n) => { const r = rows[i]; return "<br><b>" + (n + 1) + ". " + esc(r[0].replace(/^\d+\.\s*/, "")) + "</b>: " + esc(r[1]) + "<br>" + esc(r[2]) + " \u2192 <b>" + esc(r[3]) + "</b>"; }).join("");
  // Put the tooltip into the icon and return it
  icon.append(tip); return icon;
}
// The three boxes at the top of the Apply tab: NOW, what KslotFit ADVISES and what APPLY WOULD do with your number, each in its own colour
function slotBoxes(a) {
  // Figures: slots now, in use, empty, proposed, what memory allows and your ceiling
  const cur = a.state.Replicas, used = a.state.SlotsInUse, empty = Math.max(0, cur - used), prop = a.budget.Proposed, fit = a.budget.FitTotal, ceil = a.config.slotCeiling > 0 ? a.config.slotCeiling : a.config.hardMaxSlots;
  // "slot" or "slots" by the number
  const sl = n => n + " slot" + (n === 1 ? "" : "s");
  // Why the proposal is what it is: the smaller of memory and ceiling
  const why = prop === fit && fit < ceil ? "memory allows only " + fit : prop === ceil && ceil < fit ? (a.config.slotCeiling > 0 ? "your slot ceiling is " + ceil : "the hard maximum is " + ceil) : "memory allows " + fit + ", the ceiling is " + ceil;
  // The number you want: the field if it holds a number, else the advice
  const raw = $("want").value, w = raw === "" ? prop : Number(raw), rehearse = $("rehearse").checked;
  // What Apply would do with YOUR number: the headline and one small line
  let act, actSmall;
  if (!(w >= 1)) { act = "Enter 1 or more"; actSmall = "wanted slots must be a number"; }
  else if (w < used) { act = "Refused: below " + used; actSmall = sl(used) + " in use"; }
  else if (w > cur && w > ceil) { act = "Refused: above " + ceil; actSmall = a.config.slotCeiling > 0 ? "your slot ceiling (Settings)" : "the hard maximum (Settings)"; }
  else if (w > cur && w > fit) { act = "Refused: above " + fit; actSmall = "memory fits only " + sl(fit); }
  else if (w < cur) { act = "Remove " + (cur - w) + " empty slot" + (cur - w === 1 ? "" : "s"); actSmall = cur + " \u2192 " + sl(w) + ", the " + used + " in use stay" + (used === 1 ? "s" : ""); }
  else if (w > cur) { act = "Add " + sl(w - cur); actSmall = cur + " \u2192 " + sl(w); }
  else { act = "Change nothing"; actSmall = "wanted equals the slots now"; }
  // A rehearsal undoes the change afterwards: say so
  if (rehearse && act.indexOf("Refused") !== 0 && act !== "Change nothing" && w >= 1) actSmall += ", then undone (rehearsal)";
  // The row with three boxes
  const row = el("div", "slotboxes");
  // One box: label, big text, small text, colour
  [["NOW", sl(cur), used + " in use, " + empty + " empty", "var(--c-now)"], ["KslotFit ADVISES", sl(prop), why, "var(--c-adv)"], ["APPLY WOULD (your number)", act, actSmall, "var(--amber)"]].forEach(([k, big, small, col]) => {
    // The box takes its colour from one variable
    const b = el("div", "sbox"); b.style.setProperty("--c", col); const h = el("h4", "", k); b.append(h, el("b", "", big), el("small", "", small)); row.append(b);
    // The advice box gets an info icon: hover shows how the advice was calculated, with the live figures
    if (k === "KslotFit ADVISES") h.append(advIcon(a));
  });
  // Return the row
  return row;
}
// Show a time as 2026-11-19 10:57:20 (local time), the same style as the log
function stamp(v) {
  // Keep the original text when it is not a date
  const d = new Date(v); if (isNaN(d)) return v;
  // Two digits for month, day, hour, minute and second
  const p = n => String(n).padStart(2, "0");
  // Date, space, time
  return d.getFullYear() + "-" + p(d.getMonth() + 1) + "-" + p(d.getDate()) + " " + p(d.getHours()) + ":" + p(d.getMinutes()) + ":" + p(d.getSeconds());
}
function el(tag, cls, text) { const e = document.createElement(tag); if (cls) e.className = cls; if (text !== undefined) e.textContent = text; return e; }
// Show a number with one decimal place
const gib = n => (Math.round(n * 10) / 10).toFixed(1) + " GiB";

// The launch key of this window: it comes after the # sign of the address (the browser never sends that part to the server), is kept for this tab only
// and is taken out of the address bar. Without it the page cannot ask anything.
let KEY = "";
try {
  // Look for k=... in the part after the # sign
  const m = /(?:^|[#&])k=([0-9a-f]{16,128})(?:&|$)/.exec(location.hash);
  // A key in the address: keep it and clean the address bar
  if (m) {
    // Use it now, even if the browser refuses to store it
    KEY = m[1];
    // Keep it for a reload of this tab
    try { sessionStorage.setItem("kslotfit.key", KEY); } catch (e) { }
    // Remove it from the address bar and from the history entry (window.history: this page has a variable called history of its own further down)
    try { window.history.replaceState(null, "", location.pathname + location.search); } catch (e) { }
  } else {
    // A reload of the same tab: the key kept earlier
    try { KEY = sessionStorage.getItem("kslotfit.key") || ""; } catch (e) { KEY = ""; }
  }
} catch (e) { KEY = ""; }
// Tell the person what to do when the window has no key or the key is not accepted (a bookmark of the plain address, an old tab after a restart)
function showNoKey(refused) {
  // Say which of the two cases it is
  $("nokeywhy").textContent = refused ? "This window did not accept the key of this tab. KslotFit was probably restarted." : "This address has no launch key.";
  // Show the notice
  $("nokey").hidden = false;
}
// Ask KslotFit a question (GET) or send a change (POST); every call carries the launch key
async function api(path, body) {
  // The key goes in a header; a body means a change
  const opt = { headers: { "X-KslotFit-Token": KEY } };
  // A change is a POST with a JSON body
  if (body !== undefined) { opt.method = "POST"; opt.headers["Content-Type"] = "application/json"; opt.body = JSON.stringify(body); }
  // Send it and wait for the answer
  const r = await fetch(path, opt);
  // A refused key: tell the person once, then go on as before
  if (r.status === 403 && KEY) showNoKey(true);
  // Return the answer as data
  return r.json();
}

// Remember a choice in the browser; a browser that forbids it simply forgets
function remember(key, value) { try { localStorage.setItem(key, value); } catch (e) { } }
// Read a remembered choice; a browser that forbids it gives nothing
function recall(key) { try { return localStorage.getItem(key); } catch (e) { return null; } }
// Set the text size: "L" is 24 percent larger than "M"
function setSize(size) {
  // Switch the large style on or off for the whole page
  document.documentElement.classList.toggle("large", size === "L");
  // Mark the chosen button
  $("sizeM").classList.toggle("on", size !== "L"); $("sizeL").classList.toggle("on", size === "L");
  // Remember the choice for the next visit
  remember("kslotfit.size", size);
}
// The two size buttons
$("sizeM").onclick = () => setSize("M"); $("sizeL").onclick = () => setSize("L");
// Start with the remembered size (M when nothing is remembered)
setSize(recall("kslotfit.size") === "L" ? "L" : "M");
// Set the colour theme: "light" or "dark". The first script in the head has already chosen it before the page was painted; this wires the two halves of the switch
function setTheme(theme) {
  // Only two values exist
  const t = theme === "dark" ? "dark" : "light";
  // The style block reads this attribute (the dark colour set)
  document.documentElement.dataset.theme = t;
  // The chosen half is filled in, and tells screen readers which one is on
  $("themeLight").classList.toggle("on", t === "light"); $("themeDark").classList.toggle("on", t === "dark");
  $("themeLight").setAttribute("aria-pressed", String(t === "light")); $("themeDark").setAttribute("aria-pressed", String(t === "dark"));
}
// A click remembers the choice in this browser and applies it
$("themeLight").onclick = () => { remember("kslotfit.theme", "light"); setTheme("light"); };
$("themeDark").onclick = () => { remember("kslotfit.theme", "dark"); setTheme("dark"); };
// Show the theme that the head script chose
setTheme(document.documentElement.dataset.theme);
// Make every headed part of Performance and Apply a section that folds, except the ones marked data-always, which always stay open: the heading becomes the line to click, everything up to the next heading its content (the steps of Apply start open)
document.querySelectorAll("#perf h2:not([data-always]), #apply h2:not([data-always])").forEach(h => {
  // The section, open at the start; the block below closes the details of Performance
  const d = el("details", "fold"), s = el("summary"); d.open = true;
  // Everything after the heading up to the next heading, the next folding part or the next group of parts
  const parts = []; for (let n = h.nextElementSibling; n && !n.matches("h2, details, .k8s, .monitoronly"); n = n.nextElementSibling) parts.push(n);
  // Put the section in the place of the heading and move heading and content into it
  h.before(d); s.append(h); d.append(s, ...parts); if (h.dataset.key) d.dataset.key = h.dataset.key;
});
// Performance shows the gauges and slots first: the other sections start closed, except the warnings and, without a cluster, the list of GPU processes
const OPEN_AT_START = ["warnings", "procs"];
// What this person opened or closed on Performance, by section (true is open); remembered in this browser
let foldState = {};
// Read it back; anything unreadable means nothing was chosen yet
try { foldState = JSON.parse(recall("kslotfit.folds") || "{}") || {}; } catch (e) { foldState = {}; }
// Set every section the way it was left, or the way it starts
document.querySelectorAll("#perf details[data-key]").forEach(d => {
  // Open or closed for this section
  const k = d.dataset.key, wanted = () => k in foldState ? foldState[k] === true : OPEN_AT_START.includes(k); d.open = wanted();
  // Remember a change made by the person; a section that the page opened by itself is not a choice
  d.addEventListener("toggle", () => { if (d.dataset.auto) { delete d.dataset.auto; return; } if (d.open !== wanted()) { foldState[k] = d.open; remember("kslotfit.folds", JSON.stringify(foldState)); } });
});
// Open a section for now, without remembering it as a choice of the person
function openForNow(d) { if (!d.open) { d.dataset.auto = "1"; d.open = true; } }
// Expand all and Collapse all work on every section of their own page
document.querySelectorAll("[data-fold]").forEach(b => b.onclick = () => b.closest("section").querySelectorAll("details").forEach(d => { d.open = b.dataset.fold === "open"; }));

// Switch between the three tabs
document.querySelectorAll("nav button").forEach(b => b.onclick = () => {
  // Mark the clicked tab button
  document.querySelectorAll("nav button").forEach(x => x.classList.toggle("on", x === b));
  // Show the matching section
  document.querySelectorAll("section").forEach(s => s.classList.toggle("on", s.id === b.dataset.tab));
  // The change history is only read while the Performance tab is in view, so read it as soon as the tab comes back
  if (b.dataset.tab === "perf" && KEY) loadLog();
});

// Compute readings of each GPU over time (kept only while the page is open)
const history = {};
// Create one SVG element with attributes
function svg(tag, attrs) { const e = document.createElementNS("http://www.w3.org/2000/svg", tag); Object.keys(attrs || {}).forEach(k => e.setAttribute(k, attrs[k])); return e; }
// Describe a half-circle arc from one percent value to another (0 = left end, 100 = right end)
function arc(from, to, r) {
  // Turn a percent value into a point on the half circle
  const pt = p => { const ang = Math.PI * (1 - p / 100); return (80 + r * Math.cos(ang)).toFixed(1) + " " + (78 - r * Math.sin(ang)).toFixed(1); };
  // Build the path text
  return "M " + pt(from) + " A " + r + " " + r + " 0 0 1 " + pt(to);
}
// Pick the zone colour of a percent value
const zoneColour = (p, green, red) => p >= red ? "var(--red)" : p > green ? "var(--amber)" : "var(--green)";
// Build one gauge: title, value in percent (null = no value), big text, small text, zone limits (null = no zones)
function gauge(title, percent, big, small, green, red, kind) {
  // The box with its title
  const box = el("div", "gauge"); const hue = kind === "cpu" ? "var(--cpu)" : kind === "mem" ? "var(--mem)" : "var(--grey)"; box.dataset.hue = hue; box.style.borderTop = "2px solid " + hue;
  // The title with a small chip that names the kind of figure
  const h3 = el("h3", title ? "" : "chiponly", title); if (kind) h3.append(el("span", "chip " + kind, kind === "cpu" ? "COMPUTE" : "MEMORY")); box.append(h3);
  // The drawing area
  const g = svg("svg", { viewBox: "0 0 160 92" });
  // The grey track of the gauge
  g.append(svg("path", { d: arc(0, 100, 58), fill: "none", stroke: "var(--track)", "stroke-width": 14 }));
  // With zones: a thin outer ring in green, amber and red
  if (green !== null) [[0, green, "var(--green)"], [green, red, "var(--amber)"], [red, 100, "var(--red)"]].forEach(([f, t, col]) => g.append(svg("path", { d: arc(f, t, 70), fill: "none", stroke: col, "stroke-width": 3 })));
  // The value itself as a thick arc (at least a sliver so that small values stay visible)
  if (percent !== null) g.append(svg("path", { d: arc(0, Math.max(1, Math.min(100, percent)), 58), fill: "none", stroke: hue, "stroke-width": 14 }));
  // The big text in the middle
  const t = svg("text", { x: 80, y: 74, "text-anchor": "middle", "font-size": 20, "font-weight": 700, fill: (percent !== null && green !== null && percent >= green) ? zoneColour(percent, green, red) : "currentColor" }); t.textContent = big; g.append(t);
  // Put drawing and small text into the box
  box.append(g, el("small", "", small)); box.title = small;
  // Return the finished gauge
  return box;
}
// Build the small history line of one GPU's compute readings
function sparkline(values, red) {
  // The drawing area
  const g = svg("svg", { viewBox: "0 0 200 80" });
  // Light lines at 0, 50 and 100 percent
  [4, 40, 76].forEach(y => g.append(svg("line", { x1: 0, x2: 200, y1: y, y2: y, stroke: "var(--track)" })));
  // A red line at the red limit
  g.append(svg("line", { x1: 0, x2: 200, y1: 76 - 0.72 * red, y2: 76 - 0.72 * red, stroke: "var(--red)", "stroke-dasharray": "3 3" }));
  // The readings as one line from left to right
  g.append(svg("polyline", { points: values.map((v, i) => (200 * i / Math.max(1, values.length - 1)).toFixed(1) + "," + (76 - 0.72 * v).toFixed(1)).join(" "), fill: "none", stroke: "var(--cpu)", "stroke-width": 2 }));
  // Return the finished line
  return g;
}
// The readable name of a model: its alias or its name (the name stays the key for every action)
const mname = m => (m && (m.label || m.name)) || "";
// The readable name of a pod from its full "namespace/pod" name (an alias, or the short name without the random ending); the full name when the pod is unknown
function podName(a, full) { const p = ((a.state && a.state.Pods) || []).find(q => q.Namespace + "/" + q.Name === full); return p && p.Label ? p.Label : full; }
// Draw the GPU gauges and the slot gauges
function drawGauges(a) {
  // Take the parts of the picture
  const s = a.state, b = a.budget, c = a.config;
  // Start the GPU row empty
  const gg = $("gpugauges"); gg.replaceChildren();
  // One compute gauge with history per physical GPU
  (s.Gpus || []).forEach(g => {
    // Remember the reading (only when the GPU reports one) and keep the last 40
    const h = history[g.Index] = history[g.Index] || []; if (g.UtilPercent >= 0) { h.push(g.UtilPercent); if (h.length > 40) h.shift(); }
    // A wide box holds the gauge and its history line
    const wide = el("div", "gauge wide");
    // The compute gauge with the zone ring
    const cg = gauge("GPU " + g.Index + " compute", g.UtilPercent >= 0 ? g.UtilPercent : null, g.UtilPercent >= 0 ? Math.round(g.UtilPercent) + " %" : "n/a", g.Name, c.greenPercent, c.redPercent, "cpu");
    // Remove the inner border because the wide box already has one
    cg.style.border = "none"; cg.style.padding = "0"; wide.style.borderTop = "2px solid var(--cpu)";
    // Put gauge and history side by side
    wide.append(cg, sparkline(h, c.redPercent)); gg.append(wide);
  });
  // One memory gauge with the zone ring (this is the figure that decides the split)
  gg.append(gauge("Memory in use", b.UsedPercent, Math.round(b.UsedPercent) + " %", gib(b.UsedGiB) + " of " + gib(s.PoolGiB) + " (" + s.MemSource + ")", c.greenPercent, c.redPercent, "mem"));
  // The notice right next to the memory gauge: what KslotFit does, how the GPU time is shared, and who else uses the memory
  const note = el("div", "notice plain"), part = (label, text) => { const p = el("p"); p.append(el("b", "", label), " ", el("span", "", text)); return p; };
  // Shared memory: every program counts. A GPU with its own memory: only programs on the GPU count
  const others = s.MemSource === "unified" ? "other programs, such as Docker containers, use the same memory. The more they use, the less room there is for models. KslotFit counts this memory but does not control it." : "other programs that use the GPU take GPU memory too. The more they use, the less room there is for models. KslotFit counts this memory but does not control it.";
  // Three short parts
  const what = el("p"); what.append(el("b", "", "KslotFit plans and sets GPU slots for Kubernetes."));
  // Put them into the notice
  note.append(what, part("GPU time:", "shared equally between all GPU processes. A slot has no fixed share, and more slots do not give more compute."), part("Memory:", others)); gg.append(note);
  // Build the list of slots from the boxes, in box order, so that a box keeps its place and number whatever runs
  const sinfo = slotInfo(a), pods = (s.Pods || []).filter(p => p.Phase === "Running" || p.Phase === "Pending"), used = new Set();
  // One entry per box; a running box takes its pod
  const slotList = sinfo.map(x => { let p = null; if (x.row.Kind === "running") { p = pods.find(q => q.Namespace + "/" + q.Name === x.row.Name) || null; if (p) used.add(p); } return { si: x, p }; });
  // Pods that no box holds (not a vLLM model, or not measured yet) still hold their slots
  pods.filter(p => !used.has(p)).forEach(p => { for (let k = 0; k < p.Slots; k++) slotList.push({ si: null, p }); });
  // Without a plan the slots are plain free slots
  while (slotList.length < s.Replicas) slotList.push({ si: null, p: null });
  // Start the slot row empty
  const sg = $("slicegauges"); sg.replaceChildren();
  // One gauge group per slot
  slotList.forEach(({ si, p }, i) => {
    // The gauges of this slot (a used slot shows compute and memory; a free one shows one grey gauge)
    let inner;
    // A slot with a pod: compute first, then the pod's memory as a share of the pool
    if (p) {
      // Compute gauge of this workload (its own share when it can be read, else the whole GPU); it carries the pod id so that it can be updated every second
      const cg = podComputeGauge(p, s, c); cg.dataset.cuid = p.UID;
      // Memory gauge of the pod: its GPU memory as a share of the pool
      const share = 100 * p.MemGiB / (s.PoolGiB || 1);
      // Build both gauges
      inner = [cg, gauge("", share, gib(p.MemGiB), n1(share) + " % of pool, " + (p.Label || p.Namespace) + " (" + p.Phase + ")", null, null, "mem")];
    }
    // A box that does not fit the free memory now
    else if (si && !si.isSlot) inner = [gauge("", null, "no room", "not enough free memory now", null, null)];
    // A free slot
    else inner = [gauge("", null, "free", "available for a new workload", null, null)];
    // Put the gauges into one box named after its fixed number
    const box = el("div", "gauge slicebox"); const sh = el("h3", "", si ? boxName(si) : "Slot \u2013"); sh.append(el("span", "act", "ACTIVE")); box.append(sh); if (p) box.dataset.suid = p.UID;
    // The row of gauges; each keeps only its coloured top bar
    const row = el("div", "slicerow"); inner.forEach(x => { x.style.borderTop = "2px solid " + x.dataset.hue; row.append(x); }); box.append(row);
    // The foot of the box: who uses it (bold), memory held and box size, and the Load / Unload button
    if (si) {
      if (boxKind(si)) box.classList.add("box" + boxKind(si)); if (!si.isSlot) box.classList.add("boxdim");
      const foot = el("div"); foot.style.cssText = "padding:6px 10px 8px;text-align:center";
      // Used: the model in bold; free: a quiet chip
      const who = si.model ? mname(si.model) : p ? (p.Label || p.Namespace) : "", top = who ? el("div", "", "IN USE: " + who) : el("span", "chip", si.isSlot ? "free" : "does not fit now");
      if (who) top.style.cssText = "font-weight:700;color:var(--good-text);margin-bottom:3px"; else top.style.cssText = "margin:0 0 3px;padding:1px 9px;font-size:0.75rem;letter-spacing:0;background:var(--chip-bg);color:var(--muted)";
      const small = el("div", "", p ? n1(p.MemGiB) + " GiB held, size " + n1(si.box) + " GiB" : "size " + n1(si.box) + " GiB" + (!si.isSlot ? (si.anyFit ? ": not enough free memory now" : ": no installed model fits") : si.best.length ? ": closest match for " + mname(si.best[0]) : si.fits.length ? ": " + mname(si.fits[0]) + " fits, slot is larger" : ": no installed model fits")); small.style.cssText = "font-size:0.8rem;color:var(--muted);margin-bottom:4px";
      foot.append(top, small); const bt = slotButton(a, si); if (bt) foot.append(bt); box.append(foot);
    }
    sg.append(box);
  });
  // The notice right next to the slots (same look as the one next to the GPU gauges): what the compute gauge of a workload means
  const sn = el("div", "notice plain"), p1 = el("p", ""), p2 = el("p", "", "It is a share per second, not the millisecond rotation of the time slice. If the shares cannot be read, the gauge shows the whole GPU instead.");
  // First paragraph: the word COMPUTE is the same badge as on the gauge, and the reading method is bold
  p1.append("Each workload's ", el("span", "chip cpu", "COMPUTE"), " gauge is its share of the GPU time in the last second (", el("b", "", "read with nvidia-smi pmon, updated every second"), "). A workload that is not computing shows \"idle\"."); sn.append(p1, p2); sg.append(sn);
  // Mark the working slots at once (the second-by-second update does the same later)
  markActive();
}

// Latest share of GPU time per pod id; null while unknown or when it cannot be read
let shares = null;
// Build the compute gauge of one slot that holds a pod
function podComputeGauge(p, s, c) {
  // With a reading per workload: its share of the GPU time, or "idle" when it does not compute
  if (shares !== null) {
    // The share of this pod (a pod without a reading is idle)
    const v = shares[p.UID] || 0;
    // A working pod shows its share; the zone ring is left out because a share is not a load limit
    if (v > 0) return gauge("", v, v + " %", "its share of GPU time (last second)", null, null, "cpu");
    // An idle pod shows an empty gauge
    return gauge("", null, "idle", "not using the GPU right now", null, null, "cpu");
  }
  // Fallback: the whole-GPU reading
  const gpu = (s.Gpus || []).find(x => x.UtilPercent >= 0), util = gpu ? gpu.UtilPercent : null;
  // Count the pods that really run (a waiting pod does not compute)
  const running = (s.Pods || []).filter(x => x.Phase === "Running").length;
  // Say whether the reading belongs to this pod alone or is shared
  const note = util === null ? "not reported by NVIDIA" : (running <= 1 ? "whole GPU, one workload" : "whole GPU, shared by " + running);
  // Build the gauge
  return gauge("", util, util === null ? "n/a" : Math.round(util) + " %", note, c.greenPercent, c.redPercent, "cpu");
}
// Show the ACTIVE mark on every slot whose pod has a share above 0
function markActive() {
  // Look at every slot that holds a pod
  document.querySelectorAll("#slicegauges .slicebox[data-suid]").forEach(b => b.classList.toggle("on", shares !== null && (shares[b.dataset.suid] || 0) > 0));
}
// Replace the compute gauges with the newest shares (only these gauges are redrawn, so nothing else flickers)
function updateShares() {
  // Nothing to update before the first picture
  if (!last || !last.state) return;
  // Redraw each compute gauge
  document.querySelectorAll("#slicegauges .gauge[data-cuid]").forEach(old => {
    // Find the pod of this gauge
    const p = (last.state.Pods || []).find(x => x.UID === old.dataset.cuid); if (!p) return;
    // Build the new gauge with the same marks
    const g = podComputeGauge(p, last.state, last.config); g.dataset.cuid = p.UID; g.style.borderTop = "2px solid " + g.dataset.hue;
    // Swap it in
    old.replaceWith(g);
  });
  // Update the ACTIVE marks
  markActive();
}
// Ask for the shares every second, only while the Performance tab is in view
async function pollShares() {
  // Closed from the page: nothing to poll
  if (closedByUser) return;
  // The tab that is open now
  const on = document.querySelector("nav button.on");
  // Skip when the page is hidden or another tab is open
  if (document.hidden || !on || on.dataset.tab !== "perf") return;
  // Ask; an answer that is not ok means "cannot be read right now"
  try { const r = await api("/api/compute"); shares = r.ok ? r.shares : null; } catch (e) { shares = null; }
  // Show the result
  updateShares();
}

// Show one decimal place without a unit
const n1 = v => (Math.round(v * 10) / 10).toFixed(1);
// The calculation steps with the live values filled in (used by the table and by the advice tooltip)
function calcRows(a) {
  // Take the parts of the picture
  const s = a.state, b = a.budget, c = a.config, uni = s.MemSource === "unified";
  // The green limit in GiB
  const greenGiB = c.greenPercent / 100 * s.PoolGiB;
  // Each row: step, formula, numbers, result, reason
  const rows = [
    ["1. Memory in use", uni ? "pool \u2212 available" : "memory of GPU processes", uni ? n1(s.PoolGiB) + " \u2212 " + n1(s.AvailGiB) : n1(s.RunningGiB), gib(b.UsedGiB) + " = " + Math.round(b.UsedPercent) + "% (" + b.Zone + ")", uni ? "CPU and GPU share one pool here, so everything the system does not report as available is in use by something." : "This GPU has its own memory, so only GPU processes use it."],
    ["2. Room A (reserve)", uni ? "available \u2212 reserve \u2212 held back" : "pool \u2212 reserve \u2212 GPU processes \u2212 held back", uni ? n1(s.AvailGiB) + " \u2212 " + n1(c.reserveGiB) + " \u2212 " + n1(c.heldBackGiB) : n1(s.PoolGiB) + " \u2212 " + n1(c.reserveGiB) + " \u2212 " + n1(s.RunningGiB) + " \u2212 " + n1(c.heldBackGiB), gib(b.RoomReserveGiB), "The reserve (" + c.reserveGiB + " GiB) must always stay free for the system and other programs. Held back is memory promised to models that are stopped now."],
    ["3. Room B (green zone)", "green limit \u00d7 pool \u2212 in use \u2212 held back", c.greenPercent + "% \u00d7 " + n1(s.PoolGiB) + " = " + n1(greenGiB) + ";  " + n1(greenGiB) + " \u2212 " + n1(b.UsedGiB) + " \u2212 " + n1(c.heldBackGiB), gib(b.RoomGreenGiB), "A split must leave the machine in the green zone (up to " + c.greenPercent + "%). Red starts at " + c.redPercent + "%."],
    ["4. Free for new workloads", "smaller of Room A and Room B", "smaller of " + n1(b.RoomReserveGiB) + " and " + n1(b.RoomGreenGiB), gib(b.FreeGiB), "Both rules must hold at the same time, so the stricter one decides. Today that is Room " + (b.RoomGreenGiB <= b.RoomReserveGiB ? "B (green zone)" : "A (reserve)") + "."],
    ["5. Extra workloads", "fill the free memory with the planned sizes, each plus a " + n1(c.marginGiB) + " GiB margin", n1(Math.max(0, b.FreeGiB)) + " GiB; " + ((c.plannedGiB || []).length ? "sizes " + c.plannedGiB.join(", ") + " GiB, then the rest" : "default " + c.perPodGiB + " GiB each"), String(b.ExtraPods) + (b.RemainderGiB > 0 ? " (last slot: " + n1(b.RemainderGiB) + " GiB)" : ""), "Running workloads keep their growth room (planned \u2212 measured + margin) free first. See the slot plan below." + (b.FreeGiB < 0 ? " Free is below zero, so nothing fits." : "")],
    ["6. Slots that fit", "slots in use + extra workloads", s.SlotsInUse + " + " + b.ExtraPods, String(b.FitTotal), "Slots that are already used stay; the extra ones are what memory still allows."],
    ["7. Suggested ceiling", "smaller of slots that fit and maximum", "smaller of " + b.FitTotal + " and " + c.hardMaxSlots, String(b.Suggested), "More slots do not give more compute, so the suggestion never goes above the maximum (" + c.hardMaxSlots + ") and never below the slots in use."],
    ["8. Ceiling in use", "your cap, or automatic = the calculated ceiling", c.slotCeiling > 0 ? "your cap " + c.slotCeiling : "automatic: hard maximum " + c.hardMaxSlots, String(c.slotCeiling > 0 ? c.slotCeiling : c.hardMaxSlots), c.slotCeiling > 0 ? "You typed a cap, so the proposal never goes above it." : "No cap typed: the ceiling follows what memory allows, up to the hard maximum."],
    ["9. Proposed slots", "smaller of slots that fit and the ceiling in use", "smaller of " + b.FitTotal + " and " + (c.slotCeiling > 0 ? c.slotCeiling : c.hardMaxSlots), String(b.Proposed), "Apply changes nothing when this equals the current value (" + s.Replicas + ")."]
  ];
  // Hand the rows back
  return rows;
}
// Show how every number on the cards is calculated, with the live values filled in
function drawCalc(a) {
  // Take the parts of the picture
  const s = a.state, b = a.budget, c = a.config, uni = s.MemSource === "unified", greenGiB = c.greenPercent / 100 * s.PoolGiB;
  // The rows of the calculation
  const rows = calcRows(a);
  // Fill the table
  const body = $("calcrows"); body.replaceChildren();
  // One table row per step
  rows.forEach(r => { const tr = el("tr"); r.forEach(v => tr.append(el("td", "", v))); body.append(tr); });
  // Sum the calculation up in one sentence
  const v = $("verdict");
  // No room: say so plainly
  if (b.ExtraPods === 0) { v.className = "msg warn"; v.textContent = "Result: no room for another workload. Memory is at " + Math.round(b.UsedPercent) + "% and only " + n1(Math.max(0, b.FreeGiB)) + " GiB are left before a rule is broken."; }
  // Room: say how many pods and how many slots
  else { v.className = "msg pass"; v.textContent = "Result: " + b.ExtraPods + " more workload" + (b.ExtraPods === 1 ? "" : "s") + " fit. Slots memory allows: " + b.Suggested + (b.RemainderGiB > 0 ? " (the last slot takes the rest: " + n1(b.RemainderGiB) + " GiB)." : "."); }
}

// Draw the slot plan table: one line per running workload, planned workload and the remainder
function drawPlan(a) {
  // Take the plan rows (empty when nothing is planned)
  const rows = a.budget.Plan || [], body = $("planrows"); body.replaceChildren();
  // The heading names the margin of the settings
  $("plansum").textContent = "Slot plan (live): the memory each workload gets, plus a " + n1(a.config.marginGiB) + " GiB safety margin on top";
  // Plain advice under the table
  drawPlanNotes(a);
  // One table line per row
  rows.forEach(r => {
    // The slot number is its place in the size order (largest first, the rest included); a workload that no slot holds is "extra"
    const slot = r.Slice > 0 ? "Slot " + r.Slice + (r.Rest ? " (the rest)" : "") : "Extra";
    // The name by kind
    const who = r.Kind === "running" ? podName(a, r.Name) + " (running)" : r.Kind === "planned" ? "planned workload" : "the rest (remainder)";
    // Planned size and measured memory, with dashes when not known
    const plan = r.PlannedGiB > 0 ? n1(r.PlannedGiB) + " GiB" : "\u2013", meas = r.Kind === "running" ? n1(r.MeasuredGiB) + " GiB" : "\u2013";
    // Memory kept: running = growth room + margin; planned = size + margin
    const need = r.Kind === "running" ? n1(r.NeedGiB) + " GiB growth room + margin" : n1(r.NeedGiB) + " GiB (incl. " + n1(r.MarginGiB) + " margin)";
    // Result by kind
    const res = r.Note ? r.Note : r.Kind === "running" ? "in use" : r.Fits ? "fits" : "does not fit";
    // Add the line
    const tr = el("tr"); [slot, who, plan, meas, need, res].forEach(v => tr.append(el("td", "", v)));
    // The fit text and the one action button of this slot (rows that are not slots have none)
    const si = slotInfo(a).find(x => x.row === r), fit = el("td"), act = el("td"); if (si && boxKind(si)) tr.className = "box" + boxKind(si); if (si) { const ft = fitText(si); fit.append(ft); const bt = slotButton(a, si); if (bt) act.append(bt); } else fit.textContent = "\u2013";
    tr.append(fit, act); body.append(tr);
  });
  // One "No slot" line per stopped model that no slot can hold: what it means, and what to do
  const tooBig = noSlotModels(a); tooBig.forEach(m => body.append(noSlotRow(a, m)));
  // No rows at all: say why the table is empty
  if (!rows.length && !tooBig.length) { const tr = el("tr"); tr.append(el("td", "", "No workload fits and nothing is running.")); tr.firstChild.colSpan = 8; body.append(tr); }
}
// The stopped models that no slot of the plan can hold (their size is above every slot)
function noSlotModels(a) {
  // A slot holds a model when it is a numbered slot that no workload runs in and its size is at least the model's need
  const slots = (a.budget.Plan || []).filter(r => r.Kind !== "running" && r.Slice > 0);
  return (a.models || []).filter(m => m.state === "stopped" && m.needGiB > 0 && !slots.some(r => r.PlannedGiB >= m.needGiB - 1e-9));
}
// The button that opens Settings at the slot sizes (the red pen there unlocks the boxes)
function openSlotSizes() {
  // Switch to the Settings tab, then bring the slot-size boxes into view
  document.querySelector('nav button[data-tab="settings"]').click();
  setTimeout(() => { const inp = document.querySelector('#setform input[data-key="plannedGiB"]'), row = inp && inp.closest(".setrow"); if (row) row.scrollIntoView({ block: "center" }); }, 50);
}
// One "No slot" table line for a model that no slot holds: what it means first, then what to do
function noSlotRow(a, m) {
  // The numbers used in the text: the biggest slot, the free memory, the margin and what the model asks from the free memory
  const c = a.config, b = a.budget, big = (b.Plan || []).filter(r => r.Kind !== "running" && r.Slice > 0).reduce((x, r) => Math.max(x, r.PlannedGiB), 0), margin = c.marginGiB || 0, ask = m.needGiB + margin, free = Math.max(0, b.FreeGiB), canRun = ask <= free + 1e-9;
  // The explanation cell
  const why = el("td"), line = (label, text) => { const d = el("div"); d.append(el("b", "", label + " "), text); d.style.marginBottom = "3px"; return d; };
  // What is going on (the same for both cases)
  why.append(line("What this means:", mname(m) + " needs " + n1(m.needGiB) + " GiB, and every slot is smaller" + (big > 0 ? " (the biggest is " + n1(big) + " GiB)" : "") + ". The plan has no slot for it."));
  // Memory alone is not enough: a full slot count, a running action or an unloading model also stops the load (the same rule as the buttons)
  const blocked = canRun && !m.canLoad;
  if (blocked) {
    // The memory would do, but something else stops the load now: say what, in the words of the Load button
    why.append(line("It cannot be loaded now:", String(m.whyNot || "Not now.").replace(/^Not now: /, "")));
    why.append(line("To keep it inside the plan:", "make one slot at least " + n1(m.needGiB) + " GiB in Settings."));
  } else if (canRun) {
    // It can still be loaded: it runs in a slot called Extra, outside the plan
    why.append(line("If you load it now:", "it still works. It runs in its own slot called Extra, and " + n1(free) + " GiB are free, enough for " + n1(ask) + " GiB (its need plus the margin). The plan does not reserve room for Extra, so it can take memory that other slots were planned to get."));
    why.append(line("To keep it inside the plan:", "make one slot at least " + n1(m.needGiB) + " GiB in Settings."));
  } else {
    // It cannot be loaded at all now: name the limit that decides, and the ways out
    const stricter = b.RoomGreenGiB <= b.RoomReserveGiB ? "the green zone limit (greenPercent " + c.greenPercent + "%)" : "the memory reserve (reserveGiB " + c.reserveGiB + " GiB)";
    why.append(line("It cannot be loaded now:", "it needs " + n1(ask) + " GiB (its need plus the margin) but only " + n1(free) + " GiB are free. Making a slot bigger does not help; the limit is " + stricter + "."));
    why.append(line("Your options:", "(1) unload a running model to free memory; (2) in Settings, " + (b.RoomGreenGiB <= b.RoomReserveGiB ? "raise greenPercent" : "lower reserveGiB") + ", which leaves less spare memory for the system; (3) use a smaller model. Afterwards, make one slot at least " + n1(m.needGiB) + " GiB."));
  }
  // The button
  const act = el("td"), bt = el("button", "plain", "Open slot sizes"); bt.type = "button"; bt.style.cssText = "padding:2px 10px;font-size:0.8rem"; bt.title = "Opens Settings at the slot sizes. Click the red pen there to edit them."; bt.onclick = openSlotSizes; act.append(bt);
  // A model that only the green limit refuses: Force load, with its numbers in the explanation
  if (m.canForce) { why.append(line("Force load:", m.forceNote + " It runs outside the plan, as Extra. Nothing stops it automatically: the alarm warns you when memory gets low.")); act.append(forceBtn(a, m, true)); }
  // The line: slot "No slot", the model, dashes for sizes that do not exist, what it asks, the result
  const tr = el("tr"); tr.className = "noslot"; tr.style.background = "var(--noslot)";
  ["No slot", mname(m) + " (stopped)", "–", "–", n1(ask) + " GiB (incl. " + n1(margin) + " margin)", "no slot is big enough"].forEach(v => tr.append(el("td", "", v)));
  tr.append(why, act); return tr;
}
// Plain advice under the slot plan: a stopped model that fits several slots (a model that fits none has its own "No slot" line)
function drawPlanNotes(a) {
  // Clear the box
  const box = $("plannotes"); box.replaceChildren();
  // The stopped models with a known need, and the slots that are not held by a running workload
  const ms = (a.models || []).filter(m => m.state === "stopped" && m.needGiB > 0), info = slotInfo(a);
  // One line per model
  ms.forEach(m => {
    // The slots (by number) whose size holds the model, free or not
    const holds = (a.budget.Plan || []).filter(r => r.Kind !== "running" && r.PlannedGiB >= m.needGiB - 1e-9 && r.Slice > 0), line = el("div", "msg");
    // Fits no slot: it has its own "No slot" line in the table, so nothing is said here
    if (!holds.length) return;
    // Fits several slots: say so, and what happens when it runs
    const names = holds.map(r => "Slot " + r.Slice + (r.Kind === "remainder" ? " (the rest)" : ""));
    if (holds.length > 1 && info.some(si => si.fits.includes(m))) {
      line.className = "msg"; line.textContent = mname(m) + " (" + n1(m.needGiB) + " GiB) fits " + names.join(" and ") + ". Loading it takes whichever slot is free; once it runs, the plan counts it in the smallest of your typed slots that holds it.";
      box.append(line);
    }
  });
}
// True when the buttons may work: administrator, installed, Kubernetes reachable and no job running
function modelsOpen(a) { return !!(a && allowed(a, "loadModels") && a.installed && !a.error && !(a.job && a.job.state === "running")); }
// True when the server says the person at this window may do something (install, saveSettings, apply, loadModels); the server still checks every change itself
function allowed(a, what) { return !!(a && a.permissions && a.permissions[what]); }
// One small button that opens the dialog
// The small sign next to a model's button: a turning circle while it loads or unloads, a green tick when it is ready
function stateMark(a, m) {
  // No model, no sign
  if (!m) return null;
  // A job of this model is running now: say what it does
  const j = a.job && a.job.state === "running" && (a.job.model === m.name || (a.job.models || []).includes(m.name)) ? a.job : null;
  // Loading: pod wanted but not ready yet (or a load job is running)
  if (m.state === "starting" || (j && j.action === "load")) { const x = el("span", "statemark busy"); x.append(el("i", "spin"), "loading\u2026"); x.title = "The model is loading its weights; this can take several minutes. Unload is possible when it is ready."; return x; }
  // Unloading: a stop job is running, or the pod or its GPU memory is not gone yet (also when the unload was not started here)
  if ((j && j.action === "unload") || m.state === "stopping") { const x = el("span", "statemark busy"); x.append(el("i", "spin"), "unloading\u2026"); x.title = "The model is stopped on paper, but its pod or its GPU memory is not gone yet. The slot is free only when this sign has gone."; return x; }
  // Ready: running with a ready pod
  if (m.state === "running") { const x = el("span", "statemark ready", "\u2713 ready"); x.title = "The model is loaded and ready to answer."; return x; }
  // Stopped: nothing to show
  return null;
}
function modelBtn(a, action, name) {
  const b = el("button", "plain " + (action === "load" ? "loadbtn fit" : "unloadbtn"), (action === "load" ? "Load vLLM " : "Unload vLLM ") + (((a.models || []).find(x => x.name === name) || {}).label || name)); b.type = "button"; b.style.cssText = "padding:2px 8px;margin:1px 4px 1px 0;font-size:0.8rem";
  // The model this button is for (to read its state and the shared load rule)
  const mm = (a.models || []).find(x => x.name === name);
  b.disabled = !modelsOpen(a); b.title = b.disabled ? (a.root ? "not possible now (install first, or a job is running)" : "administrator needed: open the KslotFit icon again and choose administrator") : "";
  // Unload: nothing to do while the model is already unloading
  if (action === "unload" && mm && mm.state === "stopping") { b.disabled = true; b.title = "The model is already unloading: wait until it shows stopped."; }
  // Load: the same rule as the Load dialog; the reason is the button's tooltip and is also written beside it by loadWithReason
  if (action === "load" && mm && !mm.canLoad) { b.disabled = true; b.title = mm.whyNot || "Not now."; }
  b.onclick = () => openModelDialog(action, name); return b;
}
// A Load button with its reason in plain words beside it when it is greyed because of the memory, the slots or another action
function loadWithReason(a, m) {
  // A wrapper that holds the button and the reason line
  const w = el("span"); w.append(modelBtn(a, "load", m.name));
  // The reason is shown only when the rule says no and the window itself would allow buttons (otherwise its own tooltip text applies)
  if (!m.canLoad && m.whyNot && modelsOpen(a)) { const r = el("div", "whynot", m.whyNot); w.append(r); }
  // Only the green limit refuses and the ceiling holds: the red Force load button
  if (m.canForce) w.append(forceBtn(a, m));
  // Done
  return w;
}
// The red Force load button with its numbers (shown only when the rule allows it); it opens the dialog that asks for the word force
function forceBtn(a, m, quiet) {
  // A wrapper for the button and the note
  const w = el("div"), b = el("button", "plain forcebtn", "Force load vLLM " + mname(m)); b.type = "button"; b.style.cssText = "padding:2px 8px;margin:4px 4px 1px 0;font-size:0.8rem";
  // Like every change: administrator, installed, no job running
  b.disabled = !modelsOpen(a); b.title = "Loads the model outside the plan, past the green limit. " + (m.forceNote || "");
  // The dialog
  b.onclick = () => openModelDialog("force", m.name);
  // The numbers in plain words under the button
  w.append(b); if (!quiet) w.append(el("div", "forcenote", m.forceNote || ""));
  // Done
  return w;
}
// The slots in size order (largest first, the rest included), each with its box size, its running model and the stopped models that fit its box
function slotInfo(a) {
  const ms = a.models || [], out = [];
  (a.budget.Plan || []).forEach(r => {
    // Every box is listed so that it keeps its number; only a rest that is too small to use is left out
    const isSlot = r.Kind === "running" || r.Fits; if (!isSlot && r.Kind === "remainder") return;
    // A running row: the model of that namespace
    const ns = String(r.Name).split("/")[0], model = r.Kind === "running" ? ms.find(x => x.name === ns && x.state !== "stopped") || null : null;
    // A free row: the stopped models whose need fits the box
    const fits = r.Kind === "running" || !isSlot ? [] : ms.filter(m => m.state === "stopped" && m.needGiB > 0 && m.needGiB <= r.PlannedGiB + 1e-9);
    // Does any stopped model fit this size at all? (also true for a slot that does not fit the free memory now, so that its text can say the real reason)
    const anyFit = r.Kind === "running" ? true : ms.some(m => m.state === "stopped" && m.needGiB > 0 && m.needGiB <= r.PlannedGiB + 1e-9);
    out.push({ row: r, model, fits, best: [], box: r.PlannedGiB, no: r.Slice, isSlot, anyFit });
  });
  // For every stopped model the closest free box is the smallest one that holds it (the first of equal boxes)
  ms.filter(m => m.state === "stopped" && m.needGiB > 0).forEach(m => {
    let pick = null; out.forEach(si => { if (si.fits.includes(m) && (!pick || si.box < pick.box)) pick = si; }); if (pick) pick.best.push(m);
  });
  // In each box: the models it is closest for come first (the biggest first), then the others that merely fit
  out.forEach(si => { si.best.sort((x, y) => y.needGiB - x.needGiB); si.fits = si.best.concat(si.fits.filter(m => !si.best.includes(m)).sort((x, y) => y.needGiB - x.needGiB)); });
  return out;
}
// How a free box is marked: "best" (closest match for a model: subtle green fill), "fit" (only a larger match: green border) or "" (nothing fits)
// The name of a box: its fixed number, "the rest" for the last one, "extra" for a workload that no box holds
const boxName = si => si.no > 0 ? "Slot " + si.no + (si.row.Kind === "remainder" || si.row.Rest ? " (the rest)" : "") : "Extra";
const boxKind = si => si.fits.length && !si.fits.some(m => m.canLoad) ? "wait" : si.best.length ? "best" : si.fits.length ? "fit" : "";
// The one button of a slot: Unload for a running model, Load for a free box with a fitting model (grey when nothing fits)
function slotButton(a, si) {
  if (si.row.Kind === "running") { if (!si.model) return null; const u = modelBtn(a, "unload", si.model.name); u.textContent = "Unload vLLM"; const wrap = el("span"); wrap.append(u); const mk = stateMark(a, si.model); if (mk) wrap.append(mk); return wrap; }
  if (!si.fits.length) return null;
  // The models of this slot that pass the shared load rule now (the same rule as the Load dialog)
  const ok = si.fits.filter(m => m.canLoad);
  const b = el("button", "plain loadbtn " + boxKind(si), "Load vLLM..."); b.type = "button"; b.style.cssText = "padding:2px 10px;font-size:0.8rem";
  b.disabled = !modelsOpen(a); b.title = b.disabled ? (a.root ? "not possible now (install first, or a job is running)" : "administrator needed: open the KslotFit icon again and choose administrator") : "";
  // No model of this slot can be loaded now: grey the button and say why in plain words
  if (!ok.length) { b.disabled = true; b.title = si.fits[0].whyNot || "Not now."; }
  // The dialog offers only the models that can be loaded now
  b.onclick = () => openModelDialog("load", (ok[0] || si.fits[0]).name, ok.map(m => m.name));
  // The button, and under it the reason when it is greyed because of the rule
  const w = el("span"); w.append(b);
  // The reason line (the first model's reason; it names the memory or slot problem)
  if (!ok.length && si.fits[0].whyNot && modelsOpen(a)) w.append(el("div", "whynot", si.fits[0].whyNot));
  // Only the green limit refuses: the red Force load button for the first model
  if (!ok.length && si.fits[0].canForce) w.append(forceBtn(a, si.fits[0]));
  // Done
  return w;
}
// The text of the "fits this box" column: the closest matches in bold, the larger-box matches in grey
function fitText(si) {
  if (si.row.Kind === "running") return si.model ? "its own memory setting holds it" : "not a vLLM model";
  if (!si.fits.length) return "none: no stopped model fits this slot";
  const t = el("span"); si.fits.forEach((m, i) => { const best = si.best.includes(m), x = el(best ? "b" : "span", "", mname(m) + " needs " + n1(m.needGiB) + " GiB (" + m.setting.toFixed(2) + "): " + (best ? "closest match" : "fits, slot is larger")); if (!best) x.style.color = "var(--muted)"; t.append(i ? el("br") : "", x); });
  return t;
}
// The load or unload whose section was opened already
let jobShown = "";
// The models card: one line per installed model, and the progress of the newest job
function drawModels(a) {
  const box = $("models"); box.replaceChildren();
  if (a.modelsErr) { box.append(el("div", "msg info", "Models are not listed: " + a.modelsErr)); }
  else if (!(a.models || []).length) box.append(el("div", "msg info", "No vLLM models found (selector: " + a.config.vllmSelector + ")."));
  else {
    // The Stop vLLM button: unload several models at once, optionally closing the window
    const on = a.models.filter(m => m.state === "running" || m.state === "starting").length, sb = el("button", "plain unloadbtn", "Stop vLLM..."); sb.type = "button"; sb.style.cssText = "margin:0 0 6px;padding:3px 12px";
    sb.disabled = !modelsOpen(a) || !on; sb.title = !modelsOpen(a) ? (a.root ? "not possible now (install first, or a job is running)" : "administrator needed: open the KslotFit icon again and choose administrator") : !on ? "no model is running" : "Unload all models, or choose which ones, and close the window afterwards"; sb.onclick = () => openStopDialog("stop"); box.append(sb);
    const tb = el("table"); tb.innerHTML = "<tr><th>Model</th><th>State</th><th>Memory setting</th><th>Needs</th><th>Action</th></tr>";
    a.models.forEach(m => { const tr = el("tr"); [mname(m), m.state === "stopping" ? "stopping (unloading)" : m.state, m.setting > 0 ? m.setting.toFixed(2) : "unknown", m.needGiB > 0 ? n1(m.needGiB) + " GiB" : "unknown"].forEach(v => tr.append(el("td", "", v))); const td = el("td"); td.append(m.state === "stopped" ? loadWithReason(a, m) : modelBtn(a, "unload", m.name)); const mk2 = stateMark(a, m); if (mk2) td.append(mk2); tr.append(td); tb.append(tr); });
    box.append(tb);
  }
  // The newest job: one line while it runs, and the log to unfold
  const j = a.job, jl = $("jobline"), jd = $("jobdet");
  // A new load or unload is running: open the section once, so that progress and problems are seen (it can be closed again)
  if (j && j.state === "running" && jobShown !== j.action + j.model + j.started) { jobShown = j.action + j.model + j.started; openForNow($("modelbox")); }
  if (!j) { jl.textContent = ""; jl.className = "msg"; jd.hidden = true; return; }
  const word = j.action === "load" ? (j.forced ? "Force loading" : "Loading") : "Unloading", last1 = j.lines.length ? j.lines[j.lines.length - 1] : "";
  jl.className = "msg " + (j.state === "running" ? "info" : j.state === "done" ? "pass" : "fail");
  const many = (j.models || []).length > 1, what = many ? j.models.length + " models" : j.model, close = j.closing ? " The window closes when all have stopped." : "";
  if (j.state === "done" && j.closing) { jl.textContent = "Stopped " + what + " at " + j.ended + ". The window closes in a few seconds: you can close this browser tab. To start it again use the desktop icon, or run: sudo kslotfit gui"; jd.hidden = false; $("joblog").textContent = j.lines.join("\n"); return; }
  jl.textContent = j.state === "running" ? word + " " + (many ? j.model + " (" + what + " chosen)" : j.model) + " (since " + j.started + ", " + j.seconds + " s): " + (j.steps || last1) + close : j.state === "done" ? (j.action === "load" ? "Loaded " : "Unloaded ") + what + " at " + j.ended + " (took " + j.seconds + " s)" + (j.action === "load" ? (j.forced ? ". Forced load: outside the plan." : "") : ". The pod and its GPU memory are gone. The model files stay on disk, so the next load is fast.") : (j.action === "load" ? "Load" : "Unload") + " of " + what + " did not finish: see the log";
  jd.hidden = false; $("joblog").textContent = j.lines.join("\n");
}
// The memory alarm: a red band and a continuous beep while memory is low during a load or unload; it only tells, you decide
let audioCtx = null, alarmAck = false, alarmShown = false, beepTimer = null, flashTimer = null;
const baseTitle = document.title;
// Browsers allow sound only after a click or a key: the first one anywhere in the window makes the sound ready
function unlockAudio() {
  try { if (!audioCtx) audioCtx = new (window.AudioContext || window.webkitAudioContext)(); if (audioCtx.state === "suspended") audioCtx.resume(); } catch (e) { audioCtx = null; }
}
document.addEventListener("click", unlockAudio); document.addEventListener("keydown", unlockAudio);
// One beep of 0.3 seconds; false when the browser does not allow sound yet
function beepOnce() {
  if (!audioCtx || audioCtx.state !== "running") return false;
  try { const o = audioCtx.createOscillator(), g = audioCtx.createGain(); o.type = "square"; o.frequency.value = 880; g.gain.value = 0.15; o.connect(g); g.connect(audioCtx.destination); o.start(); o.stop(audioCtx.currentTime + 0.3); return true; } catch (e) { return false; }
}
// Take the alarm down (memory has recovered): no band, no beep, the normal tab title
function stopAlarm() {
  alarmShown = false; alarmAck = false; clearInterval(beepTimer); clearInterval(flashTimer); beepTimer = flashTimer = null; $("alarm").hidden = true; document.title = baseTitle;
}
// Show or update the alarm from the newest picture
function drawAlarm(a) {
  const al = a && a.alarm, box = $("alarm");
  // No alarm now: take it down when it was up
  if (!al || !al.active) { if (alarmShown) stopAlarm(); return; }
  // Alarm case: close the large picture until the alarm is acknowledged (an error when it is already closed is harmless)
  if (!alarmAck) { try { $("tombabig").hidePopover(); } catch (e) {} }
  // The alarm starts: band, beep every second (until acknowledged or memory recovers), flashing tab title
  if (!alarmShown) {
    alarmShown = true; alarmAck = false; box.hidden = false;
    beepTimer = setInterval(() => { if (!alarmAck && last && last.alarm && last.alarm.sound && last.config && last.config.alarmSound) beepOnce(); }, 1000);
    let on = false; flashTimer = setInterval(() => { on = !on; document.title = on ? "MEMORY LOW" : baseTitle; box.classList.toggle("flash", on); }, 800);
  }
  // The headline with the live figures, and what you can do
  $("alarmwhy").textContent = al.why;
  $("alarmack").disabled = alarmAck; $("alarmack").textContent = alarmAck ? "Beep stopped" : "Acknowledge (stop the beep)";
  // The sound may be blocked by the browser until one click
  const blocked = al.sound && a.config.alarmSound && (!audioCtx || audioCtx.state !== "running");
  $("alarmhelp").textContent = "You decide: unload the model that is loading (its Unload button), or close programs from the list below. The alarm ends when enough memory is free again. Nothing is stopped automatically." + (blocked ? " The browser blocks the sound until you click once anywhere in this window." : "");
  // The biggest other programs (names are shown here only and never saved)
  const t = el("table"); (al.programs || []).forEach(p => { const tr = el("tr"); tr.append(el("td", "", p.name), el("td", "", n1(p.gib) + " GiB")); t.append(tr); });
  $("alarmprogs").replaceChildren(...((al.programs || []).length ? [el("div", "alarmhelp", "Biggest other programs (close what you do not need; sizes are approximate):"), t] : []));
}
$("alarmack").onclick = () => { alarmAck = true; $("alarmack").disabled = true; $("alarmack").textContent = "Beep stopped"; };
// Settings: three beeps to check that you can hear the alarm
$("alarmtest").onclick = async () => {
  unlockAudio(); const m = $("alarmtestmsg"); m.className = "msg info"; m.textContent = "Playing three beeps...";
  try { if (audioCtx) await audioCtx.resume(); } catch (e) { }
  let heard = 0; for (let i = 0; i < 3; i++) { if (beepOnce()) heard++; await new Promise(r => setTimeout(r, 500)); }
  m.className = heard ? "msg pass" : "msg fail"; m.textContent = heard ? "You should have heard three beeps. If not, check the volume of this computer and that this browser tab is not muted." : "The browser did not allow sound. Click once in this window and try again.";
};
// Open the Load / Unload dialog: fetch the checks first, nothing changes until the word is typed
let mdAction = "", mdName = "", mdAllowed = false;
async function openModelDialog(action, name, cands) {
  mdAction = action; mdName = name; mdAllowed = false; const load = action === "load", word = load ? "load" : "unload";
  // Several models fit this box: let the user choose (the biggest, which fills the box best, is first)
  const pk = $("mpick"); pk.replaceChildren(); (cands || []).forEach(n => { const o = el("option", "", n); o.value = n; pk.append(o); }); pk.value = name; $("mpickrow").hidden = !(cands && cands.length > 1);
  pk.onchange = () => { mdName = pk.value; runModelChecks(); };
  await runModelChecks(true);
}
// Fetch and show the checks of the chosen model; first = true also prepares the dialog
async function runModelChecks(first) {
  const action = mdAction, name = mdName, force = action === "force", load = action === "load" || force, word = force ? "force" : load ? "load" : "unload"; mdAllowed = false; $("mrisk").hidden = true;
  $("mtitle").textContent = (force ? "Force load vLLM: " : load ? "Load vLLM: " : "Unload vLLM: ") + (((((typeof last !== "undefined" && last) || {}).models || []).find(x => x.name === name) || {}).label || name); $("minfo").replaceChildren(el("div", "msg info", "Checking...")); $("mchecks").replaceChildren(); $("mwhat").textContent = ""; $("mmsg").textContent = "";
  $("mwordlabel").innerHTML = "Type <b>" + word + "</b> to continue"; $("mword").value = ""; $("mword").placeholder = "type: " + word; $("mok").disabled = true; if (first) $("mdlg").showModal();
  let r; try { r = await api("/api/model-check?action=" + action + "&name=" + encodeURIComponent(name)); } catch (e) { $("minfo").replaceChildren(el("div", "msg fail", "KslotFit is not answering")); return; }
  if (r.error) { $("minfo").replaceChildren(el("div", "msg fail", r.error)); return; }
  // The list of checks with a sign for each status
  const sign = { ok: "\u2714", warn: "\u26A0", fail: "\u2716", info: "\u2139" }, col = { ok: "var(--ok-fg)", warn: "var(--warn-text)", fail: "var(--bad-fg)", info: "var(--c-now)" };
  const tb = el("table"); r.checks.forEach(c => { const tr = el("tr"); const a1 = el("td", "", sign[c.status] || ""); a1.style.color = col[c.status]; tr.append(a1, el("td", "", c.name), el("td", "", c.detail)); tb.append(tr); });
  $("minfo").replaceChildren(); $("mchecks").replaceChildren(tb);
  // What will be started or stopped, in words and with the real commands
  $("mwhat").textContent = load ? "What will be started: the same as Start vLLM: kubectl scale deployment/" + r.model.deployment + " -n " + r.model.name + " --replicas=1, then waits up to 15 minutes until the model is ready. The model keeps its own memory setting." : "What will be stopped: the same as Stop vLLM: kubectl scale deployment/" + r.model.deployment + " -n " + r.model.name + " --replicas=0, then waits up to 3 minutes until its pod is gone. Requests still running are cut off.";
  if (force) { $("mwhat").textContent = "Forced load, outside the plan. " + $("mwhat").textContent; $("mrisk").hidden = false; $("mrisk").textContent = "Risks you accept: the model runs outside the plan and past the green limit. Memory can run out while it loads, which can freeze the machine or stop other workloads. Nothing stops it automatically. The alarm warns you if memory gets low: then unload the model, or close other programs. Type force to accept."; }
  mdAllowed = r.allowed; if (!r.allowed) $("mmsg").className = "msg fail", $("mmsg").textContent = "A check failed: this cannot be done now."; else $("mmsg").className = "msg", $("mmsg").textContent = "";
  $("mword").dispatchEvent(new Event("input"));
}
$("mword").oninput = () => { $("mok").disabled = !(mdAllowed && $("mword").value === (mdAction === "force" ? "force" : mdAction === "load" ? "load" : "unload")); };
$("mcancel").onclick = () => $("mdlg").close();
$("mok").onclick = async () => {
  $("mok").disabled = true; let r;
  try { r = await api("/api/model-" + mdAction, { word: $("mword").value, name: mdName }); } catch (e) { $("mmsg").className = "msg fail"; $("mmsg").textContent = "KslotFit is not answering"; return; }
  if (r.error) { $("mmsg").className = "msg fail"; $("mmsg").textContent = r.error; return; }
  // An unload that you start is an action taken: the beep stops (the band stays while memory is low)
  if (mdAction === "unload") alarmAck = true;
  $("mdlg").close(); refresh();
};
// Stop vLLM / Close KslotFit: one dialog. Mode "stop" unloads chosen models (and may close afterwards); mode "close" either leaves the models running or unloads chosen ones, then closes
let stopModels = [], stopMode = "stop";
// The page after the window program has closed itself
let closedByUser = false;
function showClosed(text) {
  closedByUser = true; document.body.replaceChildren(el("div", "msg pass", text));
  document.body.firstChild.style.cssText = "margin:40px auto;max-width:36rem;font-size:1.1rem";
}
// Does the dialog unload models now? (stop mode always; close mode only when the second option is chosen)
const stopUnloads = () => stopMode === "stop" || $("smodeunload").checked;
// Is the dialog ready to go on?
function stopReady() { return !stopUnloads() || ($("sword").value === "unload" && !!document.querySelector("#slist input:checked")); }
// Show what belongs to the chosen mode and option
function stopUi() {
  const close = stopMode === "close"; $("stitle").textContent = close ? "Close KslotFit" : "Stop vLLM"; $("srad").hidden = !close;
  $("sbody").hidden = !stopUnloads(); $("sclosebox").hidden = close;
  $("srestart").hidden = !(close || $("sclose").checked); $("sok").disabled = !stopReady(); $("sok").textContent = close ? ($("smodeunload").checked ? "Unload and close" : "Close KslotFit") : "Stop vLLM";
}
// Open the dialog with one tick box per model that is on
async function openStopDialog(mode) {
  stopMode = mode; stopModels = ((last && last.models) || []).filter(m => m.state !== "stopped");
  // Stop mode with nothing running: nothing to do
  if (mode === "stop" && !stopModels.length) return;
  // Build the list (all ticked); the busy warning of each model is added when its check arrives
  const list = $("slist"); list.replaceChildren(); $("sall").checked = true; $("sclose").checked = true; $("sword").value = ""; $("smsg").className = "msg"; $("smsg").textContent = "";
  document.querySelector('input[name="smode"][value="leave"]').checked = true;
  // The unload option needs a running model
  // With a model running there are two options; without one there is a single option, because there is nothing to leave running or to unload
  const some = stopModels.length > 0; $("smodeunload").disabled = !some; $("sunloadrow").hidden = !some; $("snomodel").hidden = true;
  $("sleavetxt").innerHTML = some ? "<b>Leave the vLLMs running</b> and close only KslotFit" : "<b>Close KslotFit</b> (no vLLM is running, nothing to unload)";
  stopModels.forEach(m => {
    const row = el("label"); row.style.cssText = "display:block;margin:3px 0"; const cb = el("input"); cb.type = "checkbox"; cb.checked = true; cb.value = m.name;
    // One tick changes the select-all box and the OK button
    cb.onchange = () => { $("sall").checked = [...list.querySelectorAll("input")].every(x => x.checked); stopUi(); };
    const note = el("small", "", " checking requests\u2026"); note.style.color = "var(--muted)"; note.dataset.name = m.name;
    // The slot the model holds, from the live plan (the same name as in the cards and the table)
    const pr = ((last && last.budget && last.budget.Plan) || []).find(r => r.Kind === "running" && String(r.Name).split("/")[0] === m.name && r.Slice > 0), where = pr ? "Slot " + pr.Slice + (pr.Rest ? " (the rest)" : "") + ": " : "";
    row.append(cb, " " + where + mname(m) + " (" + m.state + ", needs " + n1(m.needGiB) + " GiB)", note); list.append(row);
  });
  stopUi(); $("sdlg").showModal();
  // The requests being answered per model (read only)
  for (const m of stopModels) {
    let r; try { r = await api("/api/model-check?action=unload&name=" + encodeURIComponent(m.name)); } catch (e) { r = null; }
    const note = list.querySelector('small[data-name="' + m.name + '"]'); if (!note) continue;
    const q = r && r.checks ? r.checks.find(c => c.name === "Requests being answered") : null;
    note.textContent = q ? " \u2014 " + q.detail : ""; note.style.color = q && q.status === "warn" ? "var(--warn-text)" : "var(--muted)";
  }
}
// The two options, select all, the close tick and the word all change what the OK button does
document.querySelectorAll('input[name="smode"]').forEach(x => { x.onchange = stopUi; });
$("sall").onchange = () => { document.querySelectorAll("#slist input").forEach(x => { x.checked = $("sall").checked; }); stopUi(); };
$("sclose").onchange = stopUi; $("sword").oninput = stopUi;
$("scancel").onclick = () => $("sdlg").close();
$("sok").onclick = async () => {
  $("sok").disabled = true; let r;
  // Close only: nothing in the cluster changes
  if (!stopUnloads()) {
    try { r = await api("/api/quit", {}); } catch (e) { $("smsg").className = "msg fail"; $("smsg").textContent = "KslotFit is not answering"; return; }
    if (r.error) { $("smsg").className = "msg fail"; $("smsg").textContent = r.error; $("sok").disabled = false; return; }
    $("sdlg").close(); showClosed("KslotFit is closed. Models and slots were not changed. You can close this browser tab. To start it again use the desktop icon, or run: sudo kslotfit gui"); return;
  }
  // Unload the chosen models, and close afterwards when asked (always in close mode)
  const names = [...document.querySelectorAll("#slist input:checked")].map(x => x.value);
  try { r = await api("/api/model-stop", { word: $("sword").value, names: names, close: stopMode === "close" || $("sclose").checked }); } catch (e) { $("smsg").className = "msg fail"; $("smsg").textContent = "KslotFit is not answering"; return; }
  if (r.error) { $("smsg").className = "msg fail"; $("smsg").textContent = r.error; $("sok").disabled = false; return; }
  // Stopping models is an action taken: the beep stops
  alarmAck = true;
  $("sdlg").close(); refresh();
};
// Fill the plannedGiB setting from the running workloads (rounded up to 0.1 GiB), then open Settings to review and save
$("fillplan").onclick = () => {
  // The measured sizes, biggest first
  const sizes = ((last && last.state && last.state.Pods) || []).filter(p => p.Phase === "Running" && p.MemGiB >= 1).map(p => Math.ceil(p.MemGiB * 10) / 10).sort((x, y) => y - x);
  // Nothing running: nothing to copy
  if (!sizes.length) { $("planmsg").textContent = "No running workload with measured memory."; return; }
  // The settings input of the sizes
  const inp = document.querySelector('#setform input[data-key="plannedGiB"]');
  // The form is built after the first picture
  if (!inp) { $("planmsg").textContent = "Settings are not loaded yet."; return; }
  // Unlock the field, write the sizes and mark the row as edited
  inp.disabled = false; inp.value = sizes.join(", "); inp.dispatchEvent(new Event("input")); inp.closest(".setrow").querySelector(".pen").classList.add("on");
  // Go to Settings so that the user can adjust and save
  if (planGridRedraw) planGridRedraw(last);
  $("planmsg").textContent = "Sizes copied to Settings: adjust them there and save.";
  document.querySelector('nav button[data-tab="settings"]').click();
};

// Draw the performance tab from the last picture
function drawPerf(a) {
  // Take the parts of the picture
  const s = a.state, b = a.budget, c = a.config;
  // Show or hide the error line
  $("err").hidden = !a.error; $("err").textContent = a.error || "";
  // Fill the number cards
  const cards = $("cards"); cards.replaceChildren();
  // Each card is a big number with a small label
  [
    // Story step 1: where we are: slots held by running workloads out of the slots set in K3s now
    [s.SlotsInUse + " of " + s.Replicas, "slots used", "Slots held by running workloads, out of the slots set in K3s now.", ["resourceName = " + c.resourceName]],
    // Story step 2: memory in use now and its zone
    [Math.round(b.UsedPercent) + "% " + b.Zone, "memory used", "Share of the memory pool in use now. Green below the green limit, red from the red limit.", ["greenPercent = " + c.greenPercent, "redPercent = " + c.redPercent]],
    // Story step 3: free memory a new workload may use
    [gib(b.FreeGiB), "free memory for new workloads", "Memory a new workload can use without leaving the green zone or touching the reserve.", ["reserveGiB = " + c.reserveGiB, "heldBackGiB = " + c.heldBackGiB, "greenPercent = " + c.greenPercent]],
    // Story step 4: how many more workloads of the planned size fit
    [b.ExtraPods, "more workloads fit" + ((c.plannedGiB || []).length ? " (plan " + c.plannedGiB.join(" + ") + " GiB + rest)" : " of " + c.perPodGiB + " GiB"), "Free memory filled with your planned sizes (each plus a " + n1(c.marginGiB) + " GiB margin); the last slot is the rest. Without sizes: free memory divided by perPodGiB + margin.", [(c.plannedGiB || []).length ? "plannedGiB = " + c.plannedGiB.join(", ") : "perPodGiB = " + c.perPodGiB]],
    // Story step 5: slots that memory allows (the maximum shows only when it caps the number)
    [b.Suggested, "slots memory allows" + (b.FitTotal > b.Suggested ? " (capped at " + c.hardMaxSlots + ")" : ""), "Slots in use plus the extra workloads that fit, never above the hard maximum.", ["hardMaxSlots = " + c.hardMaxSlots]],
    // Story step 6: what KslotFit would set; says why when your ceiling is the limit
    [b.Proposed, "recommended slots" + (c.slotCeiling > 0 ? (b.Proposed < b.FitTotal ? " (memory allows " + b.FitTotal + ", your cap is " + c.slotCeiling + ")" : " (your cap is " + c.slotCeiling + ")") : " (automatic ceiling)"), "The number KslotFit would set: what memory allows, but never above your cap (when you typed one).", ["slotCeiling = " + c.slotCeiling + (c.slotCeiling > 0 ? "" : " (automatic)")]]
  ].forEach(([n, t, tip, sets], k) => {
    // Build one card
    const d = el("div", "cardbox"); d.title = tip;
    // The step number tells the order of the story: 1 where we are, 6 what KslotFit recommends
    d.append(el("i", "step", String(k + 1)), el("b", "", String(n)), el("span", "", t));
    // The settings behind this figure, in red, one per line
    sets.forEach(x => d.append(el("code", "set", x)));
    cards.append(d);
  });
  // Draw the gauges
  drawGauges(a);
  // Work out the parts of the memory bar
  const pool = s.PoolGiB || 1, gpu = s.RunningGiB;
  // Other use is only known on a shared pool
  const other = s.MemSource === "unified" ? Math.max(0, pool - s.AvailGiB - gpu) : 0;
  // Reserve and held-back memory must stay free, so they are shown separately from "free"
  const planned = Math.max(0, Math.min(pool - gpu - other, c.reserveGiB + c.heldBackGiB));
  // The rest is free
  const free = Math.max(0, pool - gpu - other - planned);
  // Draw the bar and its legend
  const bar = $("bar"), leg = $("legend"); bar.replaceChildren(); leg.replaceChildren();
  // One coloured part per kind of memory
  [["GPU workloads", gpu, "var(--blue)"], ["other programs", other, "var(--grey)"], ["reserve + held back", planned, "var(--amber)"], ["free after reserve (Room A)", free, "var(--green)"]].forEach(([t, v, col]) => {
    // Add the part to the bar
    const d = el("div"); d.style.width = (100 * v / pool) + "%"; d.style.background = col; d.title = t + ": " + gib(v); bar.append(d);
    // Add the matching legend entry
    const l = el("span"); const i = el("i"); i.style.background = col; l.append(i, t + " " + gib(v)); leg.append(l);
  });
  // Add the pool size and the two zone limits to the legend
  leg.append(el("span", "", "pool " + gib(pool)), el("span", "", "dashed lines: green limit " + c.greenPercent + "% and red limit " + c.redPercent + "%"));
  // Place the two zone limit markers on the bar
  $("mgreen").style.left = c.greenPercent + "%"; $("mgreen").style.borderColor = "var(--green)"; $("mred").style.left = c.redPercent + "%"; $("mred").style.borderColor = "var(--red)";
  // Show the calculation behind the cards
  drawCalc(a);
  // Show the slot plan
  drawPlan(a);
  // Fill the pod table
  const pods = $("pods"); pods.replaceChildren();
  // One row per GPU pod
  (s.Pods || []).forEach(p => { const tr = el("tr"); [p.Label || p.Namespace + "/" + p.Name, p.Phase, p.Slots, p.Restarts, gib(p.MemGiB)].forEach((v, i) => { const td = el("td", "", String(v)); if (i === 0) td.title = "Full name: " + p.Namespace + "/" + p.Name; tr.append(td); }); pods.append(tr); });
  // Say so when there is no GPU pod
  if (!(s.Pods || []).length) { const tr = el("tr"); const td = el("td", "", "no workload asks for a GPU slot"); td.colSpan = 5; tr.append(td); pods.append(tr); }
  // Monitor mode: list the GPU processes (there are no pods to show)
  const pr = $("procs"); pr.replaceChildren();
  // One row per GPU process
  (s.Procs || []).forEach(p => { const tr = el("tr"); [p.PID, p.Name, gib(p.MemGiB)].forEach(v => tr.append(el("td", "", String(v)))); pr.append(tr); });
  // Say so when no process uses the GPU
  if (!(s.Procs || []).length) { const tr = el("tr"); const td = el("td", "", "no process uses the GPU memory"); td.colSpan = 3; tr.append(td); pr.append(tr); }
  // Fill the warnings
  const w = $("warnings"); w.replaceChildren();
  // Warn when a GPU stayed in the red compute zone for the last 6 readings
  Object.keys(history).forEach(i => { const h = history[i]; if (h.length >= 6 && h.slice(-6).every(v => v >= c.redPercent)) w.append(el("div", "msg warn", "GPU " + i + " compute has stayed in the red zone (" + c.redPercent + "% or more)")); });
  // One line per warning with the red symbol
  (a.warnings || []).forEach(t => w.append(el("div", "msg warn", t)));
  // The number of warnings stands in the heading, so that it is seen even when the person closed the section
  $("warncount").hidden = !w.children.length; $("warncount").textContent = String(w.children.length);
  // Say so when there is none
  if (!w.children.length) w.append(el("div", "msg pass", "no warnings"));
}

// Build the settings form once from the settings in the picture
// The settings that only the settings file may change (the same list as the program checks when saving)
const FILE_ONLY = ["listenAddress", "backupDir", "logFile", "kubectlPath", "nvidiaSmiPath", "vllmLockFile", "language"];
// Open the list that says which settings need Apply; it is made from the real settings, so a new setting can never be missing
$("whenapply").onclick = () => {
  // Nothing was read yet
  if (!last || !last.config) return;
  // The names of all settings; the ones that are neither slot settings nor locked change immediately
  const all = Object.keys(last.config), rest = all.filter(k => !SLOT_KEYS.includes(k) && !FILE_ONLY.includes(k));
  // One group per tag: the tags with their look, what they mean, the settings
  const groups = [
    [[["Type to check", ""]], "Type a new value. The tag then changes to Need to Apply or to Immediate change.", SLOT_KEYS],
    [[["Immediate change", "now"]], "Just save. The new value works at once.", rest],
    [[["Locked here", ""]], "Only the administrator can change them, in the settings file. Then start KslotFit again.", FILE_ONLY]
  ];
  // Fill the list
  $("whenlist").replaceChildren(...groups.map(([tags, text, keys]) => {
    // The tags as they look in the page, then the meaning
    const g = el("div", "wgroup"), line = el("div"); tags.forEach(([t, cls]) => line.append(el("span", "setpill " + cls, t))); line.append(el("span", "", text)); g.append(line);
    // The names; the tooltip says what the setting does
    keys.filter(k => all.includes(k)).forEach(k => { const c = el("code", "", k); c.title = HELP[k] || ""; g.append(c); }); return g;
  }));
  // Show it from the top (the browser would jump to the Close button of a long list)
  $("whendlg").showModal(); $("whendlg").scrollTop = 0;
};
// The row that tests the low-memory alarm; the page moves it into the section of that alarm each time the form is built
const alarmRow = $("alarmtestrow");
// For each slot setting: how to set its label and the sentence in its tooltip
const slotLabels = {};
// The sentence of a slot setting before a value is typed
const TYPE_FIRST = "Type a new value: the label shows whether you need the Apply tab.";
// Close the list
$("whenclose").onclick = () => $("whendlg").close();
function buildForm(a) {
  // Take the form
  const f = $("setform"), testRow = alarmRow;
  // Which sections were open before (null the first time), so that a save does not fold or unfold anything
  const wasOpen = f.children.length ? [...f.children].map(d => d.open) : null; f.replaceChildren();
  // The values on file: the change dialog compares against these
  baseline = JSON.parse(JSON.stringify(a.config));
  // The rows are collected first and then placed into their sections
  const rows = {};
  // One row per setting
  Object.keys(a.config).forEach(k => {
    // The value decides the kind of input
    const v = a.config[k], row = el("div", "setrow"), inp = el("input"), cell = el("div", "cell");
    // True or false becomes a checkbox, a number a number field, everything else a text field
    if (k === "plannedGiB") { inp.type = "text"; inp.dataset.list = "1"; inp.value = shown(v || []); inp.placeholder = "e.g. 27, 8"; } else if (typeof v === "boolean") { inp.type = "checkbox"; inp.checked = v; } else if (typeof v === "number") { inp.type = "number"; inp.step = "any"; inp.value = v; } else { inp.type = "text"; inp.value = v; }
    // Remember which setting this input belongs to; every field starts locked
    inp.dataset.key = k; inp.disabled = true;
    // Name with the tooltip icon (hover or keyboard focus shows what, impact and example)
    const name = el("span", "", k), t = TIPS[k] || ["", "", ""], icon = el("span", "tipicon", "i"), tip = el("span", "tip");
    icon.tabIndex = 0; tip.innerHTML = "<b>What:</b> " + esc(t[0]) + "<br><b>If changed:</b> " + esc(t[1]) + "<br><b>Example:</b> " + esc(t[2]); icon.append(tip); name.append(icon);
    // Red edit icon: unlock this field, or lock it again and restore the old value
    const pen = el("button", "pen", "\u270E"); pen.type = "button"; pen.title = "Edit this setting";
    pen.onclick = () => {
      // Unlock when locked; lock and restore when unlocked
      if (inp.disabled) { inp.disabled = false; pen.classList.add("on"); inp.focus(); } else { if (inp.type === "checkbox") inp.checked = baseline[k]; else inp.value = shown(baseline[k] || ""); inp.disabled = true; pen.classList.remove("on"); row.classList.remove("edited"); }
    };
    // Mark the row as edited as soon as the value differs from the file
    const mark = () => row.classList.toggle("edited", !same(valueOf(inp), baseline[k] === null && inp.dataset.list ? [] : baseline[k]));
    inp.oninput = mark; inp.onchange = mark;
    // Put name, input with pen and the short description into the row
    // The description starts with the label: locked here, immediate change, or (for a slot setting) the answer for the value being typed
    const about = el("small"), pill = el("span", "setpill"), word = HELP[k] || "", say = (label, cls, text) => { pill.hidden = !label; pill.textContent = label; pill.className = "setpill " + cls; pill.title = text; where.textContent = text; };
    // The tooltip of the setting says the same in a sentence
    const where = el("span"); tip.append(el("br"), el("b", "", "To use it:"), " ", where); about.append(pill, document.createTextNode(word));
    // Programs and places that the administrator login uses cannot be changed from this page: no pen
    if (FILE_ONLY.includes(k)) { say("Locked here", "", "Change it in the settings file as administrator, then start KslotFit again."); cell.append(inp); row.append(name, cell, about); rows[k] = row; return; }
    // A slot setting asks to type a value, because the answer depends on it; every other setting changes immediately
    if (SLOT_KEYS.includes(k)) { slotLabels[k] = say; say("Type to check", "", TYPE_FIRST); } else say("Immediate change", "now", "The change is made immediately on save.");
    // The other settings get the pen and the description
    cell.append(inp, pen); row.append(name, cell, about); rows[k] = row;
    // The sizes get a live helper: it shows the memory left after each size while the user types
    if (k === "plannedGiB") { attachPlanHelper(row, inp, pen); attachPlanGrid(row, inp, pen); }
  });
  // Sections with plain headings; a setting that is in no section goes to "Other"
  const groups = [
    ["How many slots", ["slotCeiling", "plannedGiB", "marginGiB", "hardMaxSlots", "perPodGiB"]],
    ["Memory and limits", ["reserveGiB", "heldBackGiB", "minPoolGiB", "greenPercent", "redPercent", "memorySource"]],
    ["Safety checks before a change", ["requireRollbackProof", "idleUtilPercent", "loadSampleSeconds", "minFreeDiskMiB", "verifyLabel"]],
    ["Waiting and timeouts", ["settleSeconds", "commandTimeoutSeconds", "rolloutTimeoutSeconds", "refreshSeconds"]],
    ["Where things are in Kubernetes", ["namespace", "configMapName", "configMapKey", "daemonSetName", "resourceName"]],
    ["Force load and low-memory alarm (with sound test)", ["allowForceLoad", "forceOverheadPercent", "alarmSound", "alarmFloorGiB"]],
    ["Names shown in the window", ["aliases"]],
    ["Window, backups, log and tools", ["listenAddress", "backupDir", "logFile", "kubectlPath", "nvidiaSmiPath"]],
    ["vLLM models", ["vllmSelector", "vllmLockFile", "modelStartSeconds", "modelStopSeconds"]],
    ["Normal users (view only)", ["viewKubeconfig", "logGroup"]]
  ];
  // Settings that no section names
  const named = groups.flatMap(g => g[1]), other = Object.keys(rows).filter(k => !named.includes(k)); if (other.length) groups.push(["Other", other]);
  // The first group (how many slots) always stays open: a plain heading; every other group is a section that folds and starts closed
  groups.forEach(([title, keys], n) => { const d = el(n === 0 ? "div" : "details"); if (n > 0) d.open = wasOpen ? !!wasOpen[n] : false; d.append(el(n === 0 ? "h2" : "summary", "", title + " \u00b7 " + keys.filter(k => rows[k]).length + " settings")); keys.filter(k => rows[k]).forEach(k => d.append(rows[k])); if (keys.includes("alarmFloorGiB")) { testRow.hidden = false; d.append(testRow); } f.append(d); });
  // The form is built
  formBuilt = true;
  // Nothing is changed yet, so there is nothing to save
  checkSave();
}

// Live helper under plannedGiB: asks the program for the plan of the typed sizes and shows the memory left after each one
// The sizes as one box per slot (instead of a text line): a box whose slot holds a workload is locked, the others can be adjusted
let planGridRedraw = null;
// Asks for the what-if table again, and the plan of its last answer (null while the slot boxes are locked)
let planHelpUpdate = null, whatIf = null;
function attachPlanGrid(row, inp, pen) {
  // The text input stays as the one source of truth for saving and for the helper, but it is hidden
  inp.style.display = "none";
  // The row has no field of its own, so it says where the sizes are edited
  pen.after(el("small", "slothint", "Click the red pen, then edit the sizes in the slot boxes below."));
  // The grid is a row of its own under the field name, above the helper
  const grid = el("div", "plangrid"); row.insertBefore(grid, row.querySelector(".planhelp"));
  // The typed splits, one text per box (an empty text is a box that waits for its number); the rest is always the last split and is never typed
  let bx = [];
  // What the grid itself wrote into the list (so that redrawing does not interrupt typing), the signature of what is drawn, and a counter for outside changes
  let written = null, sig = "", ver = 0, restSize = null, restNote = null;
  // Write the boxes into the list: the first empty box ends the list
  const write = () => { const out = []; for (const v of bx) { if (v === "") break; out.push(Number(v)); } written = out.join(", "); inp.value = written; inp.dispatchEvent(new Event("input")); };
  // Draw the boxes
  const draw = a => {
    if (!a || a.error) return;
    // The list was changed from outside (the pencil, the fill button, a save): take it over
    if (inp.value !== written) { bx = inp.value.split(/[\s,;]+/).filter(x => x !== ""); written = inp.value; ver++; }
    // The boxes that hold a workload now (from the plan of the saved sizes): position to workload
    const used = {}; (a.budget.Plan || []).forEach(r => { if (r.Kind === "running" && r.Box > 0) used[r.Box] = String(r.Name).split("/")[0]; });
    // The rest slot: its size is calculated from what is left, with the typed values while the boxes are being edited, else with the saved ones
    const rest = ((whatIf || a.budget).Plan || []).find(r => r.Kind === "remainder" || r.Rest) || null, restText = !rest ? "too small to use" : rest.Kind === "running" ? "in use by " + String(rest.Name).split("/")[0] : rest.Fits ? n1(rest.PlannedGiB) + " GiB" : "too small to use";
    // Draw again only when the structure changed (a new picture arrives every few seconds); the size of the rest only gets new text
    const now = [bx.length, ver, a.state.Replicas, inp.disabled, JSON.stringify(used)].join("|");
    if (now === sig) { if (restSize) restSize.textContent = restText; return; } sig = now;
    grid.replaceChildren(); restSize = null; restNote = null;
    const n = bx.length;
    // Nothing typed yet: say how it works
    if (!n) { const hint = el("div", "", "No splits typed: every workload uses perPodGiB. Add a split to plan sizes; the last split is always the rest of the free memory."); hint.style.cssText = "color:var(--muted);font-size:0.85rem;align-self:center;margin-right:10px"; grid.append(hint); }
    // One box per typed split
    for (let i = 1; i <= n; i++) {
      const box = el("div", "pbox" + (used[i] ? " used" : "")), lab = el("b", "", "Slot " + i), f = el("input"); f.type = "number"; f.step = "any"; f.min = "0.1"; f.value = bx[i - 1];
      // A box is locked while its workload runs, and while the field itself is locked (pencil)
      f.disabled = inp.disabled || !!used[i]; f.dataset.box = i;
      box.append(lab, f);
      // The note under the box: who uses it, or that the slot does not exist yet
      const note = el("small", "", used[i] ? "in use by " + used[i] + ": locked" : i > (a.state.Replicas || 0) ? "no slot yet (Apply adds slots)" : "free"); note.style.color = used[i] ? "var(--good-text)" : "var(--muted)"; box.append(note);
      // Typing in a box writes the list
      f.oninput = () => { bx[i - 1] = f.value; write(); };
      grid.append(box);
    }
    // The last split is always the rest: calculated, not typed (shown as soon as one split is typed)
    if (n) {
      const box = el("div", "pbox rest"), lab = el("b", "", "Slot " + (n + 1) + " (the rest)"); restSize = el("strong", "", restText);
      restNote = el("small", "", n + 1 > (a.state.Replicas || 0) ? "no slot yet (Apply adds slots)" : "what is left: calculated"); restNote.style.color = "var(--muted)"; box.append(lab, restSize, restNote); grid.append(box);
    }
    // Add a split before the rest, or remove the last typed one (not while it holds a running workload)
    const add = el("button", "plain", "+ Add a split"), del = el("button", "plain", "\u2212 Remove last split"); add.type = del.type = "button";
    add.style.cssText = del.style.cssText = "align-self:center;padding:3px 10px;font-size:0.8rem";
    add.disabled = inp.disabled || n >= 31; del.disabled = inp.disabled || !n || !!used[n];
    add.title = inp.disabled ? "click the red pen to edit" : ""; del.title = used[n] ? "this split holds a running workload" : inp.disabled ? "click the red pen to edit" : "";
    add.onclick = () => { bx.push(""); ver++; draw(last); const ins = grid.querySelectorAll("input"); if (ins.length) ins[ins.length - 1].focus(); };
    del.onclick = () => { bx.pop(); write(); ver++; draw(last); };
    grid.append(add, del);
  };
  // The page draws it with every new picture; the pencil and the fill button change the field, so draw after them too
  planGridRedraw = draw; pen.addEventListener("click", () => setTimeout(() => draw(last), 0));
  draw(last);
}
function attachPlanHelper(row, inp, pen) {
  // The box under the field, hidden while the field is locked
  const help = el("div", "planhelp"); help.hidden = true; row.append(help);
  // A timer so that the program is asked once the typing pauses, and a counter so that an old answer never overwrites a newer one
  let timer = null, seq = 0;
  // Ask and draw
  const update = () => {
    // Locked field: nothing to show
    if (inp.disabled) { clearTimeout(timer); seq++; whatIf = null; help.hidden = true; return; }
    // Unlocked: show the box
    help.hidden = false;
    // Restart the timer
    clearTimeout(timer);
    // Wait for a short pause in the typing
    timer = setTimeout(async () => {
      // This is the newest question
      const my = ++seq, sizes = valueOf(inp);
      // Text that is not a number above 0 cannot be planned
      if (sizes.some(x => !(x > 0))) { help.textContent = "Type a number above 0 in every slot box."; return; }
      // Ask the program for the plan of these sizes (nothing is saved)
      // The other slot settings that are being typed go along
      let a; try { a = await api("/api/plan?layout=1&sizes=" + encodeURIComponent(sizes.join(",")) + "&settings=" + encodeURIComponent(JSON.stringify(typedSlotValues(typedChanges())))); } catch (e) { help.textContent = "Cannot calculate now: KslotFit is not answering."; return; }
      // A newer question was asked meanwhile: drop this answer
      if (my !== seq) return;
      // Draw the answer
      drawPlanHelp(help, a);
      // The box of the rest shows the same plan as the table
      whatIf = a.error ? null : a.budget; if (planGridRedraw) planGridRedraw(last);
    }, 350);
  };
  // Update on every keystroke and after the pen locks or unlocks the field
  inp.addEventListener("input", update); pen.addEventListener("click", () => setTimeout(update, 0));
  // Another slot setting was typed: the table must follow
  planHelpUpdate = update;
}
// Draw the helper: free memory, one line per size with the memory left after it, and the remainder
function drawPlanHelp(help, a) {
  // A problem is shown as text
  if (a.error) { help.textContent = a.error; return; }
  // The plan of the typed sizes; a running model that no slot holds comes first, because its memory is reserved first
  const b = a.budget, all = b.Plan || [], extra = r => r.Kind === "running" && !(r.Slice > 0), rows = all.filter(extra).concat(all.filter(r => !extra(r)));
  // The room the layout is planned in: what is free plus what the running workloads hold
  const room = b.FreeGiB + rows.filter(r => r.Kind === "running").reduce((x, r) => x + r.MeasuredGiB, 0);
  // The memory for slots that are still empty: the room without everything the running models reserve
  let empty = room - rows.filter(r => r.Kind === "running").reduce((x, r) => x + r.NeedGiB, 0);
  // The margin that is being typed, else the saved one (the answer of a what-if plan holds no settings)
  const typed = typedChanges(), margin = "marginGiB" in typed ? typed.marginGiB : last && last.config ? last.config.marginGiB : 0;
  // Two plain sentences on how to read the table
  help.replaceChildren(el("div", "", "This is a what-if plan, not what is used now. Every slot reserves its size plus a " + n1(margin) + " GiB margin, loaded or not, so you can see whether all slots can be full at the same time. Room left = what remains after reserving this slot and the ones above it. The last slot is the rest: whatever is left after all the others."));
  // Table: slot, size, memory it takes, room left, result
  const t = el("table"); t.innerHTML = "<tr><th>Slot</th><th>Size</th><th>Reserved (size + margin)</th><th>Room left after reserving</th><th>Result</th></tr>";
  // The first line is the room itself, so that the subtraction can be followed
  const r0 = el("tr"); ["Room at the start", "", "", gib(room), "free memory + what running models hold"].forEach((v, i) => r0.append(el("td", i === 3 ? "" : "", v))); t.append(r0);
  // The room before the current row, so that each line can show its own sum
  let before = room;
  // One line per slot
  rows.forEach(r => {
    // The name: its number, and who holds it when it runs
    const num = r.Slice > 0 ? "Slot " + r.Slice : "Extra", name = r.Kind === "running" ? num + (r.Rest ? " (the rest)" : "") + ": " + r.Name.split("/")[0].slice(0, 24) : r.Kind === "remainder" ? num + ": the rest" : num;
    // The size: the typed size, or what a workload that no slot holds measures
    const size = r.Kind === "remainder" ? (r.Fits ? gib(r.PlannedGiB) : "\u2013") : gib(r.PlannedGiB > 0 ? r.PlannedGiB : r.MeasuredGiB);
    // What it takes from the room
    const takes = r.Kind === "remainder" ? "what is left after all the other slots" : r.Kind === "planned" && !r.Fits ? gib(r.NeedGiB) + " (not reserved)" : gib(r.NeedGiB);
    // Does this line take memory from the room? A slot that does not fit takes none
    const reserves = r.Kind === "running" || (r.Kind === "planned" && r.Fits), misses = r.Kind === "planned" && !r.Fits;
    // The room left after it: a minus becomes words; for a slot that does not fit, what there is for it
    const left = reserves ? before - r.NeedGiB : misses ? Math.max(0, empty) : before, over = left < -0.05;
    // The cell for the room left
    const leftTxt = r.Kind === "remainder" ? "\u2013" : over ? "short by " + gib(-left) : gib(Math.max(0, left));
    // The result and its colour
    let res, cls;
    // A model in a typed slot reserves the whole slot; a model in the rest, or in no slot, takes only what it holds
    if (r.Kind === "running") { const whole = r.Slice > 0 && !r.Rest; res = over ? (whole ? "in use; if it fills its slot the room is over-booked by " : "in use; the room is over-booked by ") + gib(-left) : whole ? "in use (its full size stays reserved: the model can still grow)" : "in use"; cls = over ? "bad" : "good"; }
    else if (r.Kind === "remainder") { res = r.Fits ? "slot of " + gib(r.PlannedGiB) : "too small to use"; cls = r.Fits ? "good" : "bad"; }
    else if (r.Fits) { res = "fits: can be loaded"; cls = "good"; }
    // It does not fit: give the true reason, no room at all or not enough
    else { res = empty > 0.05 ? "does not fit: needs " + gib(r.NeedGiB) + " but only " + gib(empty) + " is left" : "does not fit: no memory is left for it"; cls = "bad"; }
    // The sum behind the room left: the room before, minus what this slot reserves (only for slots that reserve)
    const sum = reserves ? gib(before) + " \u2212 " + gib(r.NeedGiB) : "";
    // The next line starts from what is left after this one; a slot that fits also takes from the memory for empty slots
    if (reserves) before = left;
    if (r.Kind === "planned" && r.Fits) empty -= r.NeedGiB;
    // Add the line
    const tr = el("tr"); [name, size, takes, leftTxt, res].forEach((v, i) => { const td = el("td", i === 4 ? cls : i === 3 && leftTxt.indexOf("short") === 0 ? "bad" : "", v); if (i === 3) { const sm = el("small", "", sum); sm.style.cssText = "display:block;color:var(--muted);font-weight:400"; td.append(sm); } tr.append(td); }); t.append(tr);
  });
  // Add the table and the one-line summary
  help.append(t, el("div", "", "Result: " + b.ExtraPods + " extra slot" + (b.ExtraPods === 1 ? "" : "s") + " fit" + (b.ExtraPods === 1 ? "s" : "") + " in the room. Nothing is saved until you click Save settings."));
}

// Make a tooltip icon for a setting key
function tipIcon(k) { const t = TIPS[k] || ["", "", ""], icon = el("span", "tipicon", "i"), tip = el("span", "tip"); icon.tabIndex = 0; tip.innerHTML = "<b>What:</b> " + esc(t[0]) + "<br><b>If changed:</b> " + esc(t[1]) + "<br><b>Example:</b> " + esc(t[2]); icon.append(tip); return icon; }
// Add the icon to every Apply-tab label marked with data-tip
document.querySelectorAll("[data-tip]").forEach(n => n.append(tipIcon(n.dataset.tip)));
// Red edit icon of the wanted slots: unlock, or lock again and restore the proposal
$("wantpen").onclick = () => { const w = $("want"); if (w.disabled) { w.disabled = false; $("wantpen").classList.add("on"); w.focus(); } else { w.disabled = true; $("wantpen").classList.remove("on"); if (last && !last.error) w.value = last.budget.Proposed; checkWords(); }  redrawBoxes(); };
// Red edit icon of the rehearsal: unlock, or lock again and switch the rehearsal back on
$("rehpen").onclick = () => { const r = $("rehearse"); if (r.disabled) { r.disabled = false; $("rehpen").classList.add("on"); } else { r.disabled = true; r.checked = true; $("rehpen").classList.remove("on"); } };
// Escape text before it goes into a tooltip
function esc(t) { return String(t).replace(/[&<>"]/g, c => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" }[c])); }
// Read an input by its kind
function valueOf(i) { return i.dataset.list ? i.value.split(/[\s,;]+/).filter(x => x !== "").map(Number) : i.type === "checkbox" ? i.checked : i.type === "number" ? Number(i.value) : i.value; }
// Show a value in its input: a list is written as comma separated text
const shown = v => Array.isArray(v) ? v.join(", ") : v;
// Compare two values; lists are compared by content
const same = (x, y) => JSON.stringify(x) === JSON.stringify(y);

// The first line of a technical reason, shortened so that the banner stays readable
function shortReason(t) { const l = String(t || "").split("\n")[0].replace(/^Kubernetes is not reachable:\s*/, "").trim(); return l.length > 220 ? l.slice(0, 217) + "..." : l; }

// Fill the data-source banner: who reads the cluster, with which login, and what is shown when the cluster cannot be read (text only, never HTML)
function drawSource(a) {
  const src = a.source || {}, box = $("srcbanner");
  // Did the cluster answer? (monitor mode means that it did not)
  const failed = !!a.monitor, why = shortReason(a.error), gpu = "GPU figures come from the GPU driver.";
  let lead = "", text = "", warn = false;
  if (src.kind === "admin") {
    // The administrator login
    lead = "Source of the facts:";
    text = failed ? "Kubernetes could not be read (" + why + "). Only GPU figures from the GPU driver are shown. What to do: start the cluster; this page switches back by itself." : "the cluster, read with the administrator login. " + gpu;
    warn = failed;
  } else if (src.kind === "viewer") {
    // A normal user with the read-only account
    lead = "View only.";
    text = failed ? "The read-only KslotFit account could not read Kubernetes (" + why + "). Only GPU figures from the GPU driver are shown. What to do: ask the administrator to check the account (Help, topic 13); this page tries again by itself." : "Cluster facts come from the read-only KslotFit account (kubeconfig file " + src.kubeconfig + "). " + gpu + " You cannot change anything.";
    warn = failed;
  } else {
    // A normal user without a read-only account file
    lead = "View only.";
    text = failed ? "No read-only KslotFit account was found (looked for: " + src.kubeconfig + "), so Kubernetes was not read (" + why + "). Only GPU figures from the GPU driver are shown. What to do: ask the administrator to set up the read-only account (Help, topic 13)." : "No read-only KslotFit account file was found (looked for: " + src.kubeconfig + "), so the cluster facts were read with this user's own kubectl login. " + gpu + " You cannot change anything.";
    warn = true;
  }
  $("srclead").textContent = lead; $("srctext").textContent = text; $("srctime").textContent = (src.readAt ? "read at " + src.readAt : "") + (typeof last.programsStarted === "number" ? " · programs started so far: " + last.programsStarted : "");
  box.classList.toggle("warn", warn);
}

// Draw everything that depends on root and install state
function drawState(a) {
  // Fill the top bar
  // The version is shown on the About page
  $("aboutver").textContent = a.version;
  // Monitor mode (no Kubernetes) hides everything that needs the cluster
  document.body.classList.toggle("monitor", !!a.monitor);
  $("aboutmode").textContent = a.monitor ? "monitor only: no Kubernetes" : a.root ? "administrator: changes possible" : "normal user: view only";
  // Tooltip: what this mode allows and, when read-only, the exact command to enable changes
  $("aboutmodetip").innerHTML = a.monitor
    ? "<b>Monitor only.</b> Kubernetes is not reachable from this machine, so KslotFit shows only what the GPU reports: compute, memory and the processes that use it. Slots, the slot budget and Apply need Kubernetes and are hidden. This page checks again by itself, so it switches to the full view once Kubernetes answers."
    : a.root
    ? "<b>Administrator mode.</b> Install, Settings and Apply/Rollback are possible. Each change still asks for a typed word first."
    : "<b>Normal user: view only.</b> You can look at everything on the Performance tab, but you cannot install, save settings, apply, roll back, load or unload models.<br><br><b>To make changes:</b> open the KslotFit icon again and choose the administrator option (it restarts the window). From a terminal: press Ctrl+C where KslotFit runs, then start it with:<code>sudo kslotfit gui</code>Then reload this page: the yellow tag under the name changes to ADMINISTRATOR.";
  // The role tag under the tag line: who is looking, and whether changes are possible (the words are shown in capitals by the style)
  const rc = $("rolechip"); rc.textContent = a.root ? "Administrator" : "Normal user \u00b7 view only"; rc.title = a.root ? "You are the administrator: you can install, save settings, apply, load and unload." : "You are a normal user: you can look at everything but cannot change anything. To change, open KslotFit again and choose administrator.";
  // The button that copies sizes into Settings is for the administrator only (a normal user cannot save them)
  $("fillplan").disabled = !allowed(a, "saveSettings"); $("fillplan").title = a.root ? "" : "View only: administrator needed";
  // Tell every user where the facts come from (the banner cannot be closed)
  drawSource(a);
  // What "installed" means: the settings file made by the install step exists; the About page says so in words
  $("aboutinst").textContent = a.installed ? "Yes. The install step was done: the settings file exists (" + a.configPath + "). This does not say whether the window is running; you are looking at it, so it is." : "No. The settings file was not found (" + a.configPath + "). Use the Show install dialog button, or run: sudo kslotfit install";
  // Offer the install dialog again while KslotFit is not installed
  $("reinst").hidden = a.installed;
  // Explain the settings tab
  $("setnote").textContent = "Settings file: " + a.configPath + (a.root ? "" : ". Saving needs the administrator mode: open the KslotFit icon again and choose administrator.");
  // Saving needs root
  checkSave();
  // Explain the apply tab
  // Without root or install a short text; otherwise the three boxes
  const an = $("applynote"); if (a.monitor) { an.className = "msg info"; an.textContent = "Monitor only: Kubernetes is not reachable, so nothing can be applied or undone here."; } else if (!a.root || !a.installed) { an.className = "msg info"; an.textContent = !a.root ? "View only: open the KslotFit icon again and choose administrator to apply a change." : "Install KslotFit first (button 'Show install dialog' at the top)."; } else { an.className = ""; an.replaceChildren(slotBoxes(a)); }
  // While the field is locked it follows the proposal on every refresh; once you unlock it with the red pen your own value stays
  if (!a.error && (!wantFilled || $("want").disabled)) { $("want").value = a.budget.Proposed; wantFilled = true; }
  // Show what memory allows next to the field
  $("wantnote").textContent = a.error ? "" : "memory fits " + a.budget.FitTotal + ", ceiling " + (a.config.slotCeiling > 0 ? a.config.slotCeiling : "automatic") + ", in use " + a.state.SlotsInUse;
  // Undo section: explain in simple words where the backup is and what Undo does
  const bi = a.backupInfo || {}, ui = $("undoinfo"); ui.replaceChildren();
  // Helper: bytes in a readable unit
  const sz = n => n < 0 ? "unknown" : n >= 1099511627776 ? (n / 1099511627776).toFixed(1) + " TiB" : n >= 1073741824 ? (n / 1073741824).toFixed(1) + " GiB" : n >= 1048576 ? (n / 1048576).toFixed(0) + " MiB" : Math.max(1, Math.round(n / 1024)) + " KiB";
  // Line 1: the backup is automatic
  ui.append(el("div", "msg info", "KslotFit saves a backup by itself before every change. You do not have to do anything."));
  // Line 2: where it is
  ui.append(el("div", "msg info", "Where: " + bi.dir + " (a folder that only root can read)."));
  // Line 3: what exists now
  ui.append(el("div", "msg " + (bi.count ? "pass" : "info"), !bi.readable ? "How many backups exist: start the window with sudo to see." : !bi.count ? "No backup yet. Undo becomes available right after the first change, because the backup is taken just before it." : bi.count + " backup(s). Newest: " + bi.newest + (bi.newestTime ? ", taken " + stamp(bi.newestTime) : "") + ". Undo would set " + bi.newestReplicas + " slot(s) again."));
  // Line 4: space
  const free = bi.freeBytes, enough = free < 0 || free >= bi.minFreeBytes;
  ui.append(el("div", "msg " + (enough ? "pass" : "fail"), "Space: one backup is about " + (bi.newestBytes ? sz(bi.newestBytes) : "1 KiB") + ". Free on that disk: " + sz(free) + (enough ? " (enough)." : ". That is below the limit of " + sz(bi.minFreeBytes) + ", so a change is refused until space is freed.")));
  // Line 5: what Undo does
  ui.append(el("div", "msg info", "What Undo does: it puts back the slot number from the newest backup (the number before your last change) and restarts the device plugin. It goes one step back. Older backups stay in the folder; KslotFit never deletes them. Undo does not make a new backup of its own."));
  // Rollback status under Step 3: is the newest backup restorable, and is rollback proven on this machine
  const pr = a.proof || {}, pl = $("proofline"); pl.replaceChildren();
  // Rollback needs root to be read; say so without root
  if (!pr.readable) pl.append(el("div", "msg info", "Rollback status: start the window with sudo to see it."));
  else {
    // Line 1: the newest backup passed the restore check
    pl.append(el("div", "msg " + (!bi.count ? "info" : bi.newestOk ? "pass" : "fail"), !bi.count ? "Backup check: no backup yet. Every change saves one and reads it back first; a backup that cannot be restored stops the change before the cluster is touched." : bi.newestOk ? "Backup check: the newest backup (" + bi.newest + ") can be restored. Every change also reads its new backup back before touching the cluster." : "Backup check: the newest backup cannot be restored (" + bi.newestProblem + ")."));
    // Line 2: the proof
    pl.append(el("div", "msg " + (pr.proven ? "pass" : pr.required ? "warn" : "info"), pr.proven ? "Rollback proven on " + stamp(pr.time) + " (" + pr.from + " \u2192 " + pr.to + " \u2192 " + pr.from + "). Real changes are allowed." : pr.required ? "Rollback not proven yet: the first change on this machine is a rollback rehearsal (change, check, restore, check). The rehearsal is switched on and locked until it passes." : "Rollback proof is not required (setting requireRollbackProof is off)."));
  }
  // Colour the backup file name in both boxes
  markFile(ui, bi.newest); markFile(pl, bi.newest);
  // Until rollback is proven, the rehearsal is on and cannot be switched off
  const mustRehearse = !!(pr.required && !pr.proven);
  // Lock the checkbox and hide the red pen while the rule holds; give the normal behaviour back after the proof
  if (mustRehearse) { $("rehearse").checked = true; $("rehearse").disabled = true; $("rehpen").classList.remove("on"); }
  $("rehpen").hidden = mustRehearse;
  // Once rollback is proven the rehearsal box starts switched off (a real change is kept); this is done once, so a box you switched on yourself stays on
  if (!mustRehearse && !rehDefaultDone && $("rehearse").disabled) { $("rehearse").checked = false; rehDefaultDone = true; }
  // The boxes at the top must show the final rehearsal state and number
  redrawBoxes();
  // Step 2: show the load that a change could interrupt
  const ld = a.load || { busy: false, reasons: [], pods: [] }, ls = $("loadstatus"); ls.replaceChildren();
  // Idle: good news; busy: one red line per reason
  if (!ld.busy) ls.append(el("div", "msg pass", "The GPU is idle and no GPU workload is running. You can go on to step 3."));
  else ld.reasons.forEach(r => ls.append(el("div", "msg warn", r)));
  // The list of GPU pods with their memory
  const af = $("affected"); af.replaceChildren();
  // One line per GPU pod
  (a.state.Pods || []).forEach(p => af.append(el("div", "msg info", p.Namespace + "/" + p.Name + " (" + p.Phase + (p.MemGiB ? ", " + p.MemGiB.toFixed(1) + " GiB" : "") + ")")));
  // How to cut the load and the acceptance box only while there is load
  $("loadhow").hidden = !ld.busy; $("acceptrow").hidden = !ld.busy;
  // No load: the acceptance is not needed and is cleared
  if (!ld.busy) $("acceptload").checked = false;
  // Switch the two change buttons on or off
  checkWords();
}

// Decide which buttons work: Apply needs a real change, Rollback needs a backup, the confirm buttons need the typed word
function checkWords() {
  // Changes need root and an installation
  const can = last && allowed(last, "apply") && last.installed && !last.error;
  // Step 2 gate: the load must be cut, or the loss accepted on purpose
  const load = last && last.load ? last.load : { busy: false }, loadOK = !load.busy || $("acceptload").checked;
  // The badge behind the step 2 title
  const b2 = $("st2"); b2.className = "stepbadge " + (!load.busy ? "ok" : loadOK ? "ok" : "bad"); b2.textContent = !load.busy ? "\u2714 idle" : loadOK ? "\u26A0 loss accepted" : "\u2716 load present";
  // Mirror of the rules in the program (CheckTarget), so the page can say WHY Apply is not possible before anything is sent
  let why = "";
  if (can) { const want = Number($("want").value), st = last.state, c = last.config, b = last.budget;
    if (!(want >= 1)) why = "wanted slots must be at least 1";
    else if (want === st.Replicas) why = "no change: wanted slots equal the slots now";
    else if (want < st.SlotsInUse) why = st.SlotsInUse + " slot(s) are in use: cannot go below that";
    else if (want > st.Replicas && want > (c.slotCeiling > 0 ? c.slotCeiling : c.hardMaxSlots)) why = c.slotCeiling > 0 ? "ceiling is " + c.slotCeiling + ": raise slotCeiling in Settings first (memory would fit " + b.FitTotal + ")" : "above hardMaxSlots (" + c.hardMaxSlots + "): raise hardMaxSlots in Settings first (memory would fit " + b.FitTotal + ")";
    else if (want > st.Replicas && want > b.FitTotal) why = "memory fits only " + b.FitTotal + " slot(s) in the green zone"; }
  // Rollback gate: without proof only a rehearsal is allowed
  if (can && !why && last.proof && last.proof.required && !last.proof.proven && !$("rehearse").checked) why = "rollback is not proven yet: the first change must be a rehearsal";
  // The load gate comes first in the sequence
  if (can && !why && !loadOK) why = "step 2: cut the load first (or accept the loss)";
  // A real change that the rules allow
  const changed = can && !why;
  // A rollback is possible when a backup file exists
  // Nothing to undo when the newest backup holds the number of slots the cluster has already
  const bi2 = last.backupInfo || {}, nothingToUndo = can && !!last.backup && bi2.newestReplicas === last.state.Replicas;
  const hasBackup = can && !!last.backup && loadOK && !nothingToUndo;
  // Apply is offered only for a real change; the hint says why not
  // Apply and Rollback stay off while a confirm box is open or a run is going, so a second click is not possible
  const pending = working || !$("applyconfirm").hidden || !$("rbconfirm").hidden;
  $("doapply").disabled = !changed || pending; $("applyhint").textContent = working ? "working: please wait" : why; $("applyhint").className = "msg " + (!working && why && why.indexOf("no change") !== 0 ? "fail" : "info");
  // Rollback is offered only when there is a backup; the hint names it
  $("dorb").disabled = !hasBackup || pending; $("rbhint").textContent = working ? "working: please wait" : !can ? "" : nothingToUndo ? "nothing to undo: the newest backup holds " + bi2.newestReplicas + " slot(s) and the cluster has " + last.state.Replicas : hasBackup ? "newest backup: " + last.backup : "no backup yet: nothing to roll back";
  // A rollback is also held back by the load of step 2
  if (can && last.backup && !loadOK && !nothingToUndo && !working) $("rbhint").textContent = "step 2: cut the load first (or accept the loss)";
  // Hide a confirm box whose button is no longer possible
  if (!changed) $("applyconfirm").hidden = true; if (!hasBackup) $("rbconfirm").hidden = true;
  // The confirm buttons need the exact words
  $("applygo").disabled = !(changed && $("applyword").value === "apply"); $("rbgo").disabled = !(hasBackup && $("rbword").value === "rollback");
}
// Typed-word fields: show the exact word as placeholder and say live whether the typed text matches
function wordHint(id, word) {
  // The field, its placeholder and the small text next to it (created when the row has none)
  const inp = $(id); inp.placeholder = "type: " + word;
  let h = inp.parentElement.querySelector("small"); if (!h) { h = el("small"); inp.parentElement.append(h); }
  // Remember the original text of the hint
  const base = h.textContent;
  // Update the hint from the typed text
  const upd = () => { const v = inp.value; h.textContent = !v ? base : v === word ? "\u2714 matches" : "\u2716 must be exactly \"" + word + "\" (you typed \"" + v + "\")"; h.style.color = !v ? "" : v === word ? "var(--ok-fg)" : "var(--bad-fg)"; };
  inp.addEventListener("input", upd); upd();
}
// Attach the hints to the four confirm fields
wordHint("applyword", "apply"); wordHint("rbword", "rollback"); wordHint("instword", "install"); wordHint("chgword", "change");
// Check while the user types or changes the wanted slots
// Redraw the three boxes when the number or the rehearsal choice changes
function redrawBoxes() { if (last && !last.error && allowed(last, "apply") && last.installed) { const an = $("applynote"); an.className = ""; an.replaceChildren(slotBoxes(last)); } }
$("want").addEventListener("input", redrawBoxes); $("rehearse").addEventListener("change", redrawBoxes);
$("applyword").oninput = checkWords; $("rbword").oninput = checkWords; $("want").oninput = checkWords; $("acceptload").onchange = checkWords;
// Apply (first click) shows the confirm box; Cancel hides it again
$("doapply").onclick = () => { $("applyconfirm").hidden = false; $("applyword").value = ""; $("applyword").dispatchEvent(new Event("input")); $("applyword").focus(); checkWords(); };
$("applycancel").onclick = () => { $("applyconfirm").hidden = true; $("applyword").value = ""; $("applyword").dispatchEvent(new Event("input")); checkWords(); };
// Rollback (first click) shows the confirm box; Cancel hides it again
$("dorb").onclick = () => { $("rbconfirm").hidden = false; $("rbword").value = ""; $("rbword").dispatchEvent(new Event("input")); $("rbword").focus(); checkWords(); };
$("rbcancel").onclick = () => { $("rbconfirm").hidden = true; $("rbword").value = ""; $("rbword").dispatchEvent(new Event("input")); checkWords(); };

// Read the picture and the log and draw them
// True while a refresh is running, so that two refreshes never overlap
let refreshing = false;
// True when a refresh was asked for during a running one (for example after a change): run once more at the end
let refreshAgain = false;
// Ask for the current picture; never two at the same time, and a request made in between is run right after
async function refresh() {
  // A refresh is running: remember the wish and stop
  if (refreshing) { refreshAgain = true; return; }
  // Mark the refresh as running
  refreshing = true;
  // Always clear the mark at the end, whatever happens
  try {
    // Draw once, and once more for each wish made meanwhile (at most one extra)
    do { refreshAgain = false; await refreshOnce(); } while (refreshAgain);
  } finally { refreshing = false; }
}
// Read the change history into the page
async function loadLog() {
  // Ask for the log; an unreadable log leaves the old text
  try { $("log").textContent = (await api("/api/log")).log; } catch (e) { }
}
// One refresh: read the state and draw it
async function refreshOnce() {
  // Closed from the page: nothing more to draw
  if (closedByUser) return;
  // Ask for the current picture
  try { last = await api("/api/state"); } catch (e) { $("err").hidden = false; $("err").textContent = (last && last.job && last.job.closing) ? "KslotFit has closed as you asked. You can close this browser tab. To start it again use the desktop icon, or run: sudo kslotfit gui" : "KslotFit is not answering (was it stopped?)"; return; }
  // Draw the tabs
  drawPerf(last); drawState(last); drawModels(last); drawAlarm(last); drawApplyDue(last); drawUndo(last); if (planGridRedraw) planGridRedraw(last);
  // Build the settings form the first time
  if (!formBuilt) buildForm(last);
  // Read and show the change history, only while the Performance tab is in view
  { const on = document.querySelector("nav button.on"); if (!document.hidden && on && on.dataset.tab === "perf") await loadLog(); }
  // Offer the install dialog once when KslotFit is not installed yet
  if (!last.installed && !dialogOffered) { dialogOffered = true; openDialog(); }
}

// The timer of the next refresh
let refreshTimer = null;
// Seconds between refreshes while the tab is hidden (slow, but the memory alarm still works)
const HIDDEN_REFRESH_SECONDS = 30;
// Plan the next refresh: the rhythm from the settings while the tab is in view, the slow one while it is hidden
function planRefresh() {
  // Only one timer at a time
  clearTimeout(refreshTimer);
  // Closed from the page: nothing more to plan
  if (closedByUser) return;
  // The rhythm from the settings, at least 2 seconds
  const normal = Math.max(2, (last && last.config && last.config.refreshSeconds) || 5);
  // Plan one refresh, and plan the next one when it ends
  refreshTimer = setTimeout(async () => { await refresh(); planRefresh(); }, 1000 * (document.hidden ? HIDDEN_REFRESH_SECONDS : normal));
}

// The settings that decide how many slots KslotFit advises; only a change of one of these can make Apply necessary
const SLOT_KEYS = ["slotCeiling", "plannedGiB", "marginGiB", "hardMaxSlots", "perPodGiB", "reserveGiB", "heldBackGiB", "greenPercent", "memorySource"];
// True while more slots are advised because of a saved change and Apply was not done yet; remembered in this browser, so a reload does not lose it
let applyDue = recall("kslotfit.applywait") === "yes";
// True when the person closed the box of this reminder: the box stays away, the dot on the Apply tab stays
let dueClosed = recall("kslotfit.applyclosed") === "yes";
// A calm note that is only shown until it is closed or Settings is left: "same" (in use now, Apply plays no part), "optional" (fewer slots advised), "fine" (numbers match) or "" (none)
let dueNote = "";
// Right after a save that changed a slot setting: the advice before that save, to see whether the save changed it; null when nothing is to be compared
let savedFrom = null;
// What the line shows now, so that an unchanged line is not written (and read aloud) again at every refresh
let dueShown = "";
// Switch the reminder on or off and remember it; a new reminder is always shown, even when an older one was closed
function setApplyDue(on) { applyDue = on; setDueClosed(false); remember("kslotfit.applywait", on ? "yes" : "no"); }
// Remember whether the person closed the box
function setDueClosed(on) { dueClosed = on; remember("kslotfit.applyclosed", on ? "yes" : "no"); }
// Show whether Apply is needed: the line above Save settings and the dot on the Apply tab (it only tells, it never changes the cluster)
function drawApplyDue(a) {
  // Only a person who may apply needs the reminder, and only an installed KslotFit can apply
  const can = allowed(a, "apply") && a.installed, box = $("applydue"), text = $("applyduetext"), go = $("applyduego");
  // The cluster can be compared only when it was read
  const known = !a.error && !a.monitor, advice = known ? a.budget.Proposed : 0, slots = known ? a.state.Replicas : 0;
  // Compare the slots in the cluster with the advice
  if (can && known) {
    // Right after a save: a save that changed the advised number may need Apply; any other save is in use at once
    if (savedFrom) {
      // More slots advised: Apply is needed. Fewer: optional. The same number as the cluster: not needed
      if (savedFrom.advice !== advice) { setApplyDue(advice > slots); dueNote = advice < slots ? "optional" : advice === slots ? "fine" : ""; if (undoSet) { undoSet.moved = true; keepUndo(undoSet); } }
      // The advice stayed the same: say that the change is in use and that Apply plays no part
      else dueNote = "same";
      // Compared once: done
      savedFrom = null;
    }
    // The reminder ends as soon as the numbers match, for example after Apply
    if (applyDue && advice === slots) { setApplyDue(false); dueNote = "fine"; }
    // A calm note goes away when it is no longer true
    if ((dueNote === "optional" && advice >= slots) || (dueNote === "fine" && advice !== slots)) dueNote = "";
  }
  // Apply is needed: more slots are advised than the cluster has (while a model uses the memory the advice can be lower for a time; the reminder then waits)
  const needed = known && applyDue && advice > slots;
  // The dot stays on the tab as long as Apply is needed, also when the box was closed
  $("applydot").hidden = !(can && needed);
  // Which text to show: nothing, the cluster cannot be read, needed, optional or fine
  const kind = !can ? "" : !known ? (savedFrom || (applyDue && !dueClosed) ? "unknown" : dueNote === "same" ? "same" : "") : needed && !dueClosed ? "needed" : needed && dueNote !== "same" ? "" : dueNote;
  // Nothing to say: no box
  box.hidden = !kind; if (box.hidden) { dueShown = ""; box.classList.remove("look"); return; }
  // The button only helps when there is something to apply
  go.hidden = kind !== "needed" && kind !== "optional";
  // Nothing new to say: leave the line as it is
  const now = [kind, slots, advice].join(); if (now === dueShown) return; dueShown = now;
  // Red blinking border only when Apply is needed; taking the class off and reading the width starts the blinking again for new numbers
  box.classList.remove("look"); void box.offsetWidth; box.classList.toggle("look", kind === "needed");
  // The sign in front of the text: warning, information or a green tick
  text.className = "msg " + (kind === "needed" ? "warn" : kind === "fine" || kind === "same" ? "pass" : "info");
  // The cluster could not be read: say so instead of guessing
  if (kind === "unknown") text.textContent = "The cluster cannot be read now, so KslotFit cannot say whether Apply is needed. This line updates by itself.";
  // Apply is needed: both numbers and the next step
  else if (kind === "needed") text.textContent = "Apply needed. Slots in the cluster now: " + slots + ". Slots advised with your saved settings: " + advice + ". Saving did not change the cluster.";
  // The change works already: say so, and why there is nothing to apply
  else if (kind === "same") text.textContent = "Saved and in use now. This change does not need Apply: it does not change the number of slots.";
  // Fewer slots advised: nothing is broken, the person may leave it
  else if (kind === "optional") text.textContent = "Apply is optional. Slots in the cluster now: " + slots + ". Slots advised with your saved settings: " + advice + ". You can leave it as it is.";
  // Apply is not needed: say that saving was enough
  else text.textContent = "Apply is not needed: the cluster already has the advised number of slots (" + slots + ").";
}
// The button opens the Apply tab at its top, where the advised number is already filled in
$("applyduego").onclick = () => { document.querySelector('nav button[data-tab="apply"]').click(); window.scrollTo(0, 0); };
// Close: a calm note is gone; a needed reminder keeps only its dot until the next save that changes the advice
$("applydueclose").onclick = () => { if (applyDue) setDueClosed(true); dueNote = ""; if (last) drawApplyDue(last); };
// Leaving Settings ends a calm note
document.querySelectorAll('nav button:not([data-tab="settings"])').forEach(b => b.addEventListener("click", () => { dueNote = ""; if (last) drawApplyDue(last); }));

// The last save, so that it can be undone: the old values of the changed settings, the slots in the cluster and the reminder before it, and whether it changed the advice
let undoSet = null;
// Read it back after a reload; anything unreadable means nothing to undo
try { undoSet = JSON.parse(recall("kslotfit.undoset") || "null"); } catch (e) { undoSet = null; }
// True after an undo, until the next save: the Apply tab then says that the old settings are back
let undoDone = false;
// Keep the last save, or forget it (null)
function keepUndo(u) { undoSet = u; remember("kslotfit.undoset", JSON.stringify(u)); }
// The settings that an undo would change now: name, value now, value before the save
function undoRows(a) {
  // Nothing saved, or no settings to compare with
  if (!undoSet || !undoSet.old || !a || !a.config) return [];
  // An empty list and no list are the same
  const norm = v => v === null ? [] : v;
  // Only settings that still exist and really differ
  return Object.keys(undoSet.old).filter(k => k in a.config && !same(norm(a.config[k]), norm(undoSet.old[k]))).map(k => [k, shown(norm(a.config[k])), shown(norm(undoSet.old[k]))]);
}
// Show the undo of the last save: the button in Settings, and the box in Apply when that save changed the advice and Apply was not done
function drawUndo(a) {
  // Only a person who may save can undo a save
  const rows = allowed(a, "saveSettings") ? undoRows(a) : [], box = $("undosetbox"), text = $("undosettext");
  // The button next to Save settings
  $("undoset").hidden = !rows.length;
  // Does something wait for Apply because of the last save?
  const waits = rows.length > 0 && !!undoSet.moved && !a.error && !a.monitor && a.budget.Proposed !== a.state.Replicas;
  // The box in the Apply tab: while something waits, or right after an undo
  box.hidden = !waits && !undoDone; $("undosetapply").hidden = !rows.length;
  // After an undo: say that it worked
  const say = undoDone ? "The previous settings are back. The cluster was not changed." : "Do not want to apply? Undo puts your settings back as they were before the last save. The cluster is not changed.";
  // Write only when it differs, so that it is not read aloud at every refresh
  if (text.dataset.say !== say) { text.dataset.say = say; text.className = undoDone ? "msg pass" : "msg info"; text.textContent = say; }
}

// The values on file, to find what the user changed
let baseline = {};
// The values waiting for the typed word
let pending = null;
// True when the waiting values can alter the number of slots
let slotChange = false;
// True when the waiting values undo the last save
let undoing = false;
// Save the settings: first show what changes, then ask for the word change
$("save").onclick = () => {
  // Collect the values from the form
  const body = {}, rows = [];
  // Read each input by its kind and note every difference
  let reordered = false;
  document.querySelectorAll("#setform input[data-key]").forEach(i => { const k = i.dataset.key; let v = valueOf(i);
    // The sizes are saved largest first (Slot 1 = the biggest); note when that changes the typed order
    if (k === "plannedGiB") { const sorted = v.slice().sort((x, y) => y - x); reordered = !same(v, sorted); v = sorted; }
    body[k] = v; if (!same(v, baseline[k] === null && i.dataset.list ? [] : baseline[k])) rows.push([k, shown(baseline[k] || ""), shown(v)]); });
  // Nothing changed: say so and stop
  if (!rows.length) { $("setmsg").className = "msg info"; $("setmsg").textContent = "no changes to save: these values are already saved and in use" + (reordered ? " (the sizes are saved largest first, so the boxes are back in that order)" : ""); if (reordered) { formBuilt = false; refresh(); } return; }
  // Keep the values until the word is typed
  pending = body; $("setmsg").textContent = "";
  // Show the changes and ask for the word
  askChange(rows, "These settings are written to the settings file. Nothing in the cluster changes now." + (reordered ? " The sizes are saved largest first; the last slot is always the rest." : ""), false);
};
// The settings whose typed value really differs from the settings file, with the typed values; the order of the sizes does not count, because they are saved largest first
function typedChanges() {
  // Name to typed value
  const out = {};
  // Look at every field
  document.querySelectorAll("#setform input[data-key]").forEach(i => { let v = valueOf(i); const k = i.dataset.key, b = baseline[k]; if (i.dataset.list) v = v.slice().sort((x, y) => y - x); if (!same(v, i.dataset.list ? b || [] : b)) out[k] = v; });
  // Hand it back
  return out;
}
// Of the typed changes, the slot values to calculate with (the red limit goes along, because the green limit is checked against it)
function typedSlotValues(changes) { const out = {}; SLOT_KEYS.concat("redPercent").forEach(k => { if (k in changes) out[k] = changes[k]; }); return out; }
// The slot values that the what-if table was last asked about
let planValues = "{}";
// The question that was asked last (typed slot values with the live numbers) and the timer that waits until the typing stops
let adviceAsked = "", adviceTimer = null;
// What the line beside Save settings says now; the save dialog repeats it
let adviceSay = "";
// Show the answer: the line beside Save settings, and the label of every slot setting that was changed ("need", "now" or "" for not known, or a function that gives it per setting)
function showAdvice(changes, kind, cls, text) {
  // The line; written only when it differs, so that it is not read aloud again
  const h = $("savehint"); adviceSay = text; if (h.dataset.say !== text) { h.dataset.say = text; h.className = "msg " + cls; h.textContent = text; }
  // The labels; a slot setting that was not changed asks to type a value
  SLOT_KEYS.forEach(k => { const say = slotLabels[k]; if (!say) return; const show = k in changes ? (typeof kind === "function" ? kind(k) : kind) : ""; if (say.now === show) return; say.now = show; if (show === "need") say("Need to Apply", "need", "Use the Apply tab to make the change."); else if (show === "now") say("Immediate change", "now", "The change is made immediately on save."); else say("Type to check", "", TYPE_FIRST); });
}
// Save settings works only when a value really differs; while typing, KslotFit works out whether Apply is needed after the save
function checkSave() {
  // The person must be allowed to save
  const can = allowed(last, "saveSettings"), changes = typedChanges(), changed = Object.keys(changes).length > 0;
  // The what-if table follows every slot value that is typed, also outside the slot boxes
  const slotValues = JSON.stringify(typedSlotValues(changes)); if (slotValues !== planValues) { planValues = slotValues; if (planHelpUpdate) planHelpUpdate(); }
  // Switch the button, and say in its tooltip why it is off
  $("save").disabled = !can || !changed; $("save").title = !can ? "View only: administrator needed" : changed ? "" : "Nothing to save: no value was changed";
  // Nothing typed: no answer
  if (!changed) { clearTimeout(adviceTimer); adviceAsked = ""; showAdvice(changes, "", "", ""); return; }
  // The messages of the last save are over as soon as something new is typed
  $("setmsg").textContent = ""; if (dueNote) { dueNote = ""; drawApplyDue(last); }
  // No slot setting changed: the answer is known at once
  if (!SLOT_KEYS.some(k => k in changes)) { clearTimeout(adviceTimer); adviceAsked = ""; showAdvice(changes, "now", "pass", "This change does not need Apply. Just save."); return; }
  // Ask again only when a typed value or a live number changed
  const values = JSON.stringify(typedSlotValues(changes)), key = values + (last.error ? "?" : last.state.Replicas + "/" + last.budget.Proposed); if (key === adviceAsked) return; adviceAsked = key;
  // Until the answer comes, nothing is claimed
  showAdvice(changes, "", "info", "Checking whether Apply is needed...");
  // Wait until the typing stops, then ask (this only calculates: nothing is saved)
  clearTimeout(adviceTimer); adviceTimer = setTimeout(async () => {
    // An answer that does not come is no answer
    let r; try { r = await api("/api/advice?settings=" + encodeURIComponent(values)); } catch (e) { r = { error: "KslotFit is not answering (was it stopped?)" }; }
    // Something else was typed meanwhile: this answer is old
    if (adviceAsked !== key) return;
    // The changes of this moment
    const c = typedChanges();
    // A value that cannot be used, or a cluster that cannot be read: say why, claim nothing
    if (r.error) showAdvice(c, "", "fail", "Cannot tell whether Apply is needed: " + r.error);
    // The label of one setting: does this value alone lead to another number of slots than the cluster has? When only the values together do, all of them count
    else { const moves = n => n !== r.before && n !== r.slots, alone = Object.keys(r.each).some(k => moves(r.each[k])), label = k => moves(alone ? r.each[k] : r.after) ? "need" : "now";
    // The advice stays the same, or it becomes what the cluster has: saving is enough
    if (r.after === r.before || r.after === r.slots) showAdvice(c, "now", "pass", "This change does not need Apply. Just save.");
    // More slots: Apply makes them
    else if (r.after > r.slots) showAdvice(c, label, "warn", "Need to Apply after saving: slots " + r.slots + " \u2192 " + r.after + ".");
    // Fewer slots: Apply removes the empty ones, but they do no harm
    else showAdvice(c, label, "warn", "Need to Apply after saving, only to remove empty slots: " + r.slots + " \u2192 " + r.after + ". You can also leave them."); }
  }, 400);
}
// Check again after every key and click in the form (a moment later, when the pen or a split button has done its work)
["input", "change", "click"].forEach(e => $("setform").addEventListener(e, () => setTimeout(checkSave, 0)));
// Undo the last save: the same dialog, with the old values as the new ones
function askUndo() {
  // What would change back now
  const rows = undoRows(last);
  // Nothing left to undo
  if (!rows.length) return;
  // Only the old values are sent; every other setting keeps its value
  pending = {}; rows.forEach(r => { const v = undoSet.old[r[0]]; pending[r[0]] = v === null ? [] : v; });
  // Show the changes and ask for the word
  askChange(rows, "This puts the settings back as they were before the last save. Nothing in the cluster changes now.", true);
}
// Both undo buttons do the same
$("undoset").onclick = askUndo; $("undosetapply").onclick = askUndo;
// Show the table of changes and ask for the word change; undo is true when the last save is taken back
function askChange(rows, note, undo) {
  // Remember whether this is an undo
  undoing = undo;
  // Remember whether one of the changes can alter the number of slots
  slotChange = rows.some(r => SLOT_KEYS.includes(r[0]));
  // Table of changes with the impact of each
  const tb = el("table"); tb.innerHTML = "<tr><th>Setting</th><th>Old</th><th>New</th><th>Impact</th></tr>";
  rows.forEach(r => { const tr = el("tr"); [r[0], String(r[1]), String(r[2]), (TIPS[r[0]] || [])[1] || ""].forEach(x => tr.append(el("td", "", x))); tb.append(tr); });
  // Show the table and ask for the word
  $("chg").replaceChildren(el("div", "msg warn", note), el("div", "msg info", !undo && adviceSay && !/^(Checking|Cannot)/.test(adviceSay) ? adviceSay : "KslotFit uses the new values as soon as you save. If the number of slots must change too, it tells you after saving, and only then you need Apply."), tb);
  $("chgword").value = ""; $("chgword").dispatchEvent(new Event("input")); $("chgok").disabled = true; $("chgmsg").textContent = ""; $("chgdlg").showModal();
}
// OK works only after the exact word
$("chgword").oninput = () => { $("chgok").disabled = $("chgword").value !== "change"; };
// Cancel keeps the form as it is and saves nothing
$("chgcancel").onclick = () => $("chgdlg").close();
// OK saves
$("chgok").onclick = async () => {
  // Block a second click
  $("chgok").disabled = true;
  // The slots and the advice before this save, taken before it is sent, because a refresh may run at the same moment (unknown when the cluster could not be read)
  const read = last && !last.error && !last.monitor, slots = read ? last.state.Replicas : null, advice = read ? last.budget.Proposed : null;
  // Send the values
  const r = await api("/api/settings", pending);
  // Show a problem inside the dialog
  if (r.error) { $("chgmsg").className = "msg fail"; $("chgmsg").textContent = r.error; $("chgok").disabled = false; return; }
  // Close the dialog, show the result and rebuild the locked form from the saved values
  $("chgdlg").close(); $("setmsg").className = r.warning ? "msg warn" : "msg pass"; $("setmsg").textContent = "saved to " + r.saved + (r.warning ? " (" + r.warning + ")" : "");
  // A reading that started before the save still holds the old settings: let it finish first
  while (refreshing) await new Promise(done => setTimeout(done, 50));
  // A calm note of an earlier save is over
  dueNote = "";
  // Undo
  if (undoing) {
    // Nothing was applied since that save: the reminder goes back to what it was before it
    const u = undoSet, untouched = u.slots === slots; keepUndo(null); undoDone = true;
    // Otherwise the cluster was changed meanwhile, so compare again
    if (slotChange) { if (untouched) { setApplyDue(!!u.due); dueNote = "same"; } else savedFrom = { advice: advice }; }
    // Any other setting is in use at once
    else dueNote = "same";
  } else {
    // Save: remember the old values of what was changed, for the undo
    const old = {}; Object.keys(pending).forEach(k => { if (!same(pending[k], baseline[k] === null ? [] : baseline[k])) old[k] = baseline[k]; });
    // With the slots and the reminder of before
    keepUndo({ old: old, due: applyDue, slots: slots }); undoDone = false;
    // Only a slot setting can change the advice
    savedFrom = slotChange ? { advice: advice } : null;
    // Any other setting is in use at once
    if (!slotChange) dueNote = "same";
  }
  // Now read again: rebuild the form and say whether Apply is needed
  formBuilt = false; refresh();
};

// Apply a change
$("applygo").onclick = async () => {
  // The note of an earlier undo is over: from here on the cluster changes
  undoDone = false;
  // Block a second click and say that work is in progress
  $("applygo").disabled = true; $("applyconfirm").hidden = true; $("result").textContent = "working... the device plugin restart can take a few minutes";
  // Both buttons stay off until the run is over
  working = true; checkWords();
  // Send the wanted slots, the rehearsal choice and the typed word
  const r = await api("/api/apply", { word: $("applyword").value, replicas: Number($("want").value), rehearse: $("rehearse").checked, acceptLoad: $("acceptload").checked }).finally(() => { working = false; });
  // Show the log and the exit code
  $("result").textContent = r.error || (r.log + "\nexit code " + r.code);
  // Clear the typed word so that a second change needs a second confirmation
  $("applyword").value = ""; $("applyword").dispatchEvent(new Event("input")); $("acceptload").checked = false; refresh();
};

// Restore the newest backup
$("rbgo").onclick = async () => {
  // Block a second click and say that work is in progress
  $("rbgo").disabled = true; $("rbconfirm").hidden = true; $("result").textContent = "working... the device plugin restart can take a few minutes";
  // Both buttons stay off until the run is over
  working = true; checkWords();
  // Send the typed word
  const r = await api("/api/rollback", { word: $("rbword").value, acceptLoad: $("acceptload").checked }).finally(() => { working = false; });
  // Show the log and the exit code
  $("result").textContent = r.error || (r.log + "\nexit code " + r.code);
  // Clear the typed word
  $("rbword").value = ""; $("rbword").dispatchEvent(new Event("input")); $("acceptload").checked = false; refresh();
};

// Open the install dialog with prerequisites and machine check
async function openDialog() {
  // Ask for the prerequisites and the machine check
  const info = await api("/api/install-info");
  // Fill the prerequisites: red warning symbol for warnings, information symbol for information
  const n = $("notices"); n.replaceChildren(); info.notices.forEach(x => n.append(el("div", "msg " + (x.level === "warning" ? "warn" : "info"), x.text)));
  // Fill the machine check with pass, fail or information symbols
  const c = $("checks"); c.replaceChildren(); info.checks.forEach(x => c.append(el("div", "msg " + (x.Info ? "info" : x.OK ? "pass" : "fail"), x.Name + ": " + x.Detail)));
  // Explain why installing is not possible, if so
  const why = !info.pass ? "This machine does not meet the minimum requirements (see the red lines in the machine check). Installing is not possible." : !info.root ? "This window was opened as a normal user, so it can only show. To install: press Cancel, open the KslotFit icon again and choose administrator (or in a terminal: sudo ./kslotfit gui)" : "";
  // Show the reason as information (missing sudo) or as a failure (machine check)
  $("instmsg").className = "msg " + (!why ? "" : info.pass ? "info" : "fail"); $("instmsg").textContent = why || "Ready: type the word install, then press OK.";
  // The word can only be typed when installing is possible
  $("instword").disabled = !(info.pass && info.root); $("instword").value = ""; $("instword").dispatchEvent(new Event("input"));
  // OK works only when the machine passes, root is there and the exact word is typed
  const check = () => { $("ok").disabled = !(info.pass && info.root && $("instword").value === info.word); };
  // Check while the user types and once now
  $("instword").oninput = check; check();
  // Start from the normal look (a finished install changes the buttons and the heading)
  $("ok").hidden = false; $("cancel").textContent = "Cancel"; $("checkshead").textContent = "Machine check";
  // Show the dialog
  $("dlg").showModal();
}

// The button at the top opens the dialog again
$("reinst").onclick = openDialog;
// Cancel closes the dialog and installs nothing
$("cancel").onclick = () => $("dlg").close();
// OK installs
$("ok").onclick = async () => {
  // Block a second click
  $("ok").disabled = true;
  // Send the typed word
  const r = await api("/api/install", { word: $("instword").value });
  // Show a problem inside the dialog
  if (r.error) { $("instmsg").className = "msg fail"; $("instmsg").textContent = r.error; return; }
  // Show what the install did (a warning line is shown as a warning), keep the dialog open and offer Close
  const c = $("checks"); c.replaceChildren(); (r.done || []).forEach(x => c.append(el("div", "msg " + (x.startsWith("warning: ") ? "warn" : "pass"), x.replace(/^warning: /, ""))));
  // Name the list, hide OK, turn Cancel into Close and clear the typed word
  $("checkshead").textContent = "Installed: what was set up"; $("ok").hidden = true; $("cancel").textContent = "Close"; $("instword").value = ""; $("instword").disabled = true;
  // Tell the user that it is finished
  $("instmsg").className = "msg pass"; $("instmsg").textContent = "KslotFit is installed. The cluster was not touched. Press Close.";
  // Show the new state behind the dialog
  refresh();
};

// Start: draw once, then refresh in the rhythm from the settings
// The header button opens the close dialog; the Models button opens the stop dialog
$("quitbtn").onclick = () => openStopDialog("close");
// The About box: shows the version from the header badge, closes with its button
$("helpbtn").onclick = () => window.open("/help", "_blank", "noopener");
$("aboutbtn").onclick = () => $("aboutdlg").showModal();
$("aboutclose").onclick = () => $("aboutdlg").close();
// Without a key nothing is asked: the notice tells the person how to open the window
if (!KEY) {
  // Show the notice
  showNoKey(false);
} else {
  // Start the refresh loop: the next refresh is planned after the last one ends, never while one is running
  refresh().then(planRefresh);
  // When the tab comes back into view read at once; when it is hidden fall back to the slow rhythm
  document.addEventListener("visibilitychange", () => { if (document.hidden) planRefresh(); else refresh().then(planRefresh); });
  // Second-by-second shares of GPU time per workload
  setInterval(pollShares, 1000);
}

// The tombaCat picture at the left of the header: shown only when the header stays on one row with it
function fitTombaCat() {
  // The header, the product name block and the group of controls
  const head = document.querySelector("header"), brand = head.querySelector("h1.brand"), actions = head.querySelector(".hdractions");
  // Try with the picture first
  head.classList.add("withtomba");
  // When the controls dropped to a second row, take the picture away again
  if (actions.offsetTop >= brand.offsetTop + brand.offsetHeight) head.classList.remove("withtomba");
}
// Check again when the window width changes
window.addEventListener("resize", fitTombaCat);
// Check again when the name block or the controls change size (text size, language, role tag, install button)
const tombaWatch = new ResizeObserver(fitTombaCat);
// Watch both parts of the header
document.querySelectorAll("header h1.brand, header .hdractions").forEach(x => tombaWatch.observe(x));
// Check once at the start
fitTombaCat();
