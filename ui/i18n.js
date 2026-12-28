// Language engine of the KslotFit window (branches L1 and L2): the language switch, the saved choice, the lookup of a text and the texts of the page shell.
// Simple description: English is the base text of the page. Every other language is one file of its own in ui/lang/ (for example de.js).
// A language file adds itself here; this file holds no German or French text, so adding or removing a language file never changes another language.
(function () {
  // Strict mode catches typing mistakes early
  "use strict";
  // The browser key under which the chosen language is remembered
  const STORE = "kslotfit.lang";
  // The language chosen at install (from the generated list); it is shown until the user clicks a flag
  let installLang = null;
  // The only shapes and attributes a flag drawing may use (a language file cannot put anything else into the page)
  const SHAPES = { rect: ["x", "y", "width", "height", "fill", "rx"], path: ["d", "fill", "stroke", "stroke-width"], circle: ["cx", "cy", "r", "fill"], polygon: ["points", "fill"] };
  // English is the base text: its words are the keys, so it needs no texts of its own. Its flag lives here, not in any other language file
  const EN = {
    code: "en", label: "EN", name: "English", htmlLang: "en", texts: {},
    // The flag of the United Kingdom: blue field, white and red diagonals, white and red cross (drawn on a 60 by 40 board)
    flag: [
      ["rect", { x: 0, y: 0, width: 60, height: 40, fill: "#012169" }],
      ["path", { d: "M0 0L60 40M60 0L0 40", stroke: "#ffffff", "stroke-width": 8, fill: "none" }],
      ["path", { d: "M0 0L60 40M60 0L0 40", stroke: "#c8102e", "stroke-width": 3, fill: "none" }],
      ["path", { d: "M30 0V40M0 20H60", stroke: "#ffffff", "stroke-width": 13, fill: "none" }],
      ["path", { d: "M30 0V40M0 20H60", stroke: "#c8102e", "stroke-width": 8, fill: "none" }]
    ]
  };
  // Every known language by its code; English is always there
  const langs = { en: EN };
  // The language shown now
  let current = "en";
  // Whether the buttons were built already
  let built = false;

  // Tells whether a flag drawing is a list of allowed shapes with allowed attributes
  function flagOk(flag) {
    // It must be a short list
    if (!Array.isArray(flag) || flag.length < 1 || flag.length > 20) return false;
    // Check every shape
    return flag.every(function (s) {
      // A shape is [name, attributes]
      if (!Array.isArray(s) || s.length !== 2 || typeof s[0] !== "string" || !s[1] || typeof s[1] !== "object") return false;
      // The shape name must be on the list
      if (!Object.prototype.hasOwnProperty.call(SHAPES, s[0])) return false;
      // Every attribute must be on the list for that shape and be a plain text or number
      return Object.keys(s[1]).every(function (k) { return SHAPES[s[0]].indexOf(k) >= 0 && /^[A-Za-z0-9#., -]*$/.test(String(s[1][k])); });
    });
  }

  // Called by a language file to register itself; a file that breaks the rules is skipped and no other language is touched
  function add(def) {
    // A mistake inside one file must stay inside that file
    try {
      // The definition must be an object with a two-letter code that is not English
      if (!def || typeof def !== "object" || !/^[a-z]{2}$/.test(def.code) || def.code === "en") throw new Error("bad code");
      // The label, the name and the page language must be short plain texts
      if (typeof def.label !== "string" || !/^[A-Z]{2}$/.test(def.label)) throw new Error("bad label");
      // The name is shown as a tooltip and read by screen readers
      if (typeof def.name !== "string" || def.name.length < 1 || def.name.length > 40) throw new Error("bad name");
      // The page language, for example de-CH
      if (typeof def.htmlLang !== "string" || !/^[a-z]{2}(-[A-Z]{2})?$/.test(def.htmlLang)) throw new Error("bad htmlLang");
      // The flag drawing
      if (!flagOk(def.flag)) throw new Error("bad flag");
      // The texts: English sentence on the left, its translation on the right
      if (!def.texts || typeof def.texts !== "object") throw new Error("bad texts");
      // The phrases (pieces of sentences) are optional
      if (def.phrases !== undefined && (typeof def.phrases !== "object" || def.phrases === null)) throw new Error("bad phrases");
      // Keep it
      langs[def.code] = def;
    } catch (e) {
      // Say it in the console, so that the maker of the file can see why the language is missing
      if (window.console) console.warn("KslotFit language file skipped: " + e.message);
    }
  }

  // Looks up a text in the current language; a text that is missing falls back to English for that text only
  function t(english, params) {
    // The texts of the current language
    const table = langs[current].texts;
    // The translation, if there is one (own keys only, so a word like "constructor" is safe)
    let out = Object.prototype.hasOwnProperty.call(table, english) ? table[english] : english;
    // Fill the places like {pct} with the given values
    if (params) out = out.replace(/\{(\w+)\}/g, function (m, k) { return Object.prototype.hasOwnProperty.call(params, k) ? String(params[k]) : m; });
    // Hand the text back
    return out;
  }

  // Shows the fixed texts of the page shell in the current language: the English text written in the page is the key
  function applyShell() {
    // Text of an element: data-i18n holds the English text
    document.querySelectorAll("[data-i18n]").forEach(function (el) { el.textContent = t(el.getAttribute("data-i18n")); });
    // Tooltip of an element: data-i18n-title holds the English text
    document.querySelectorAll("[data-i18n-title]").forEach(function (el) { el.title = t(el.getAttribute("data-i18n-title")); });
    // Screen-reader label of an element: data-i18n-aria holds the English text
    document.querySelectorAll("[data-i18n-aria]").forEach(function (el) { el.setAttribute("aria-label", t(el.getAttribute("data-i18n-aria"))); });
  }

  // ---- The page translator (branch L4/L5): translates the texts that the page shows, from the texts of the chosen language ----
  // The texts shown on the page are English; the language file lists them with their translation (the English text is the key).
  // A text that has no translation stays English, for that text only. Numbers are handled by place holders: {1}, {2} ...

  // The elements whose text is data, not a sentence of the page (logs, code, typed input)
  const SKIP = { SCRIPT: 1, STYLE: 1, TEXTAREA: 1, INPUT: 1, OPTION: 0, NOSCRIPT: 1 };
  // The attributes that hold a sentence for the reader
  const ATTRS = ["title", "aria-label", "placeholder"];
  // For every text node that was translated: its English text and the text that was put in its place
  const seenText = new WeakMap();
  // For every element whose attribute was translated: the same, per attribute
  const seenAttr = new WeakMap();
  // The compiled tables of the current language (made on a language change)
  let tables = null;
  // The watcher that translates what the page adds or changes later
  let watcher = null;

  // Escapes a text for use inside a regular expression
  function esc(s) { return s.replace(/[.*+?^${}()|[\]\\\/]/g, "\\$&"); }

  // Turns every number of a text into a place holder {1}, {2} ...; hands back the new text and the numbers in order
  function numbered(core) {
    // The numbers found, in order
    const nums = [];
    // A number is digits (with a point or comma inside) that are not part of a word like K3s or GB10
    const out = core.replace(/(?<![\w.])\d+(?:[.,]\d+)*(?![\w])/g, function (m) { nums.push(m); return "{" + nums.length + "}"; });
    // Hand both back
    return { text: out, nums: nums };
  }

  // Puts the numbers back into a translation: {1} becomes the first number and so on
  function fill(tr, nums) {
    // Replace each place holder that has a number
    return tr.replace(/\{(\d+)\}/g, function (m, i) { return nums[Number(i) - 1] !== undefined ? nums[Number(i) - 1] : m; });
  }

  // Makes the lookup tables of a language: exact texts, texts with named places ({name}), and phrases for pieces of sentences
  function compile(lang) {
    // Exact texts (including the ones with numbered places)
    const exact = new Map();
    // Texts with named places, as patterns
    const pats = [];
    // Every text of the language
    Object.keys(lang.texts).forEach(function (k) {
      // A text with a named place like {pod} becomes a pattern; anything else is an exact text
      if (/\{[A-Za-z_]\w*\}/.test(k)) {
        // The names of the places, in order
        const names = [];
        // The pattern: the plain parts are escaped, each place matches any text
        const src = k.split(/(\{\w+\})/).map(function (part) {
          // A place
          const m = /^\{(\w+)\}$/.exec(part);
          // A place becomes a group (a digit-only place stays a number place)
          if (m) { names.push(m[1]); return "([\\s\\S]+?)"; }
          // A plain part
          return esc(part);
        }).join("");
        // Keep it; longer plain parts first, so the most specific pattern wins
        pats.push({ re: new RegExp("^" + src + "$"), names: names, tr: lang.texts[k], weight: k.replace(/\{\w+\}/g, "").length });
      } else {
        // An exact text
        exact.set(k, lang.texts[k]);
      }
    });
    // The most specific patterns first
    pats.sort(function (a, b) { return b.weight - a.weight; });
    // The phrases: pieces of sentences replaced in one pass, longest first
    // The blanks at the edges of a piece are cut off (the page may write the piece alone or inside a longer text)
    const ph = {};
    // Every piece
    Object.keys(lang.phrases || {}).forEach(function (k) { const tk = k.trim(); if (tk) ph[tk] = String(lang.phrases[k]).trim(); });
    // Longest first, so that the most specific piece wins
    const keys = Object.keys(ph).sort(function (a, b) { return b.length - a.length; });
    // One pattern for all phrases; a phrase starts and ends at a word edge
    const phrase = keys.length === 0 ? null : new RegExp(keys.map(function (k) {
      // The start edge only when the phrase starts with a letter or digit, the end edge likewise
      return (/^[\p{L}\p{N}_]/u.test(k) ? "(?<![\\p{L}\\p{N}_-])" : "") + esc(k) + (/[\p{L}\p{N}_]$/u.test(k) ? "(?![\\p{L}\\p{N}_-])" : "");
    }).join("|"), "gu");
    // Hand the tables back, with a memory of answers already found
    return { exact: exact, pats: pats, phrase: phrase, phrases: ph, memo: new Map() };
  }

  // Finds the translation of one text (its edges cut off and its blanks made single); gives it back unchanged when there is none
  function lookup(core, exactOnly) {
    // The tables of the current language
    const T = tables;
    // An answer found before
    const mk = exactOnly ? "x:" + core : core;
    if (T.memo.has(mk)) return T.memo.get(mk);
    // The result
    let out = core;
    // 1. The text as it is
    if (T.exact.has(core)) out = T.exact.get(core);
    else {
      // 2. The text with its numbers turned into places
      const n = numbered(core);
      // Exact, with the numbers put back
      if (n.nums.length && T.exact.has(n.text)) out = fill(T.exact.get(n.text), n.nums);
      // A numbered line of a list ("3. Open the window"): the text after the number is looked up, the number stays in front
      else if (!exactOnly && /^\d+\.\s+\S/.test(core) && lookup(core.replace(/^\d+\.\s+/, "")) !== core.replace(/^\d+\.\s+/, "")) out = core.replace(/^(\d+\.\s+)([\s\S]*)$/, function (m, lead, rest) { return lead + lookup(rest); });
      else if (!exactOnly) {
        // 3. The texts with named places (tried on the text with numbers, and on the plain text)
        let done = false;
        // Try the plain text first, then the numbered one
        [core, n.text].forEach(function (subject, idx) {
          // Stop after the first match
          if (done) return;
          // Try each pattern
          for (let i = 0; i < T.pats.length && !done; i++) {
            // A match
            const m = T.pats[i].re.exec(subject);
            // Fill the translation with what each place matched
            if (m) {
              // The values by name
              const vals = {};
              // Read the groups
              T.pats[i].names.forEach(function (nm, j) { if (!(nm in vals)) vals[nm] = /^[\d.,{}\s]*$/.test(m[j + 1]) ? m[j + 1] : lookup(m[j + 1]); }); // a captured word like Running is translated too; a number stays as it is
              // Build the text
              let t2 = T.pats[i].tr.replace(/\{(\w+)\}/g, function (x, nm) { return nm in vals ? vals[nm] : x; });
              // The numbers of the numbered subject are put back
              if (idx === 1) t2 = fill(t2, n.nums);
              // Keep it
              out = t2; done = true;
            }
          }
        });
        // 4. Pieces of the sentence
        if (!done && T.phrase) out = core.replace(T.phrase, function (m) { return T.phrases[m]; });
      }
    }
    // Remember the answer
    T.memo.set(mk, out);
    // Hand it back
    return out;
  }

  // Translates a text keeping the blanks at its edges; gives it back unchanged when nothing applies
  function tr(raw, exactOnly) {
    // Split the edges from the core
    const m = /^(\s*)([\s\S]*?)(\s*)$/.exec(raw);
    // The core with single blanks
    const core = m[2].replace(/\s+/g, " ");
    // Nothing to translate in a text with no letters
    if (!/[A-Za-z]/.test(core)) return raw;
    // Look it up
    const out = lookup(core, exactOnly);
    // Unchanged: hand the original back
    return out === core ? raw : m[1] + out + m[3];
  }

  // Tells whether an element is outside the translation (data areas and the elements with their own marked texts)
  function skipped(el) {
    // No parent: nothing to do
    if (!el) return true;
    // Data areas
    if (SKIP[el.tagName] === 1) return true;
    // A marked text translates itself (data-i18n), and so does everything inside a skipped area
    return !!(el.closest && el.closest("[data-i18n],textarea"));
  }

  // Shows one text node in the current language (or back in English)
  function doText(node, back) {
    // What we know about this node
    const rec = seenText.get(node);
    // The text that is English now: the remembered one when the node still shows our text, else what the page wrote
    const english = rec && rec.shown === node.data ? rec.en : node.data;
    // Back to English
    if (back) { if (rec && rec.shown === node.data) node.data = rec.en; seenText.delete(node); return; }
    // The translation
    // The change log is an audit trail: only whole known texts (like the empty-log note) are translated there, never pieces of a line
    const out = tr(english, !!(node.parentElement && node.parentElement.closest("#log")));
    // Keep the record and show the text
    seenText.set(node, { en: english, shown: out });
    // Only write when it differs (a write makes the watcher run again)
    if (node.data !== out) node.data = out;
  }

  // Shows the sentence attributes of one element in the current language (or back in English)
  function doAttrs(el, back) {
    // The record of this element
    const rec = seenAttr.get(el) || {};
    // Each attribute
    ATTRS.forEach(function (a) {
      // The value now
      const v = el.getAttribute(a);
      // None
      if (v === null) return;
      // The record of this attribute
      const r = rec[a];
      // The English text: the remembered one when the attribute still shows our text
      const english = r && r.shown === v ? r.en : v;
      // Elements with their own marked texts handle themselves
      if (el.hasAttribute("data-i18n-" + (a === "aria-label" ? "aria" : a))) return;
      // Back to English
      if (back) { if (r && r.shown === v) el.setAttribute(a, r.en); delete rec[a]; return; }
      // The translation
      const out = tr(english);
      // Keep the record
      rec[a] = { en: english, shown: out };
      // Write only when it differs
      if (v !== out) el.setAttribute(a, out);
    });
    // Keep the records
    seenAttr.set(el, rec);
  }

  // Goes through a part of the page: its text nodes and its attributes
  function walk(root, back) {
    // A text node alone
    if (root.nodeType === 3) { if (!skipped(root.parentElement)) doText(root, back); return; }
    // Only elements and the document are walked
    if (root.nodeType !== 1 && root.nodeType !== 9) return;
    // The sentence attributes of the element itself and of everything inside
    if (root.nodeType === 1) doAttrs(root, back);
    // Every element inside with such an attribute
    root.querySelectorAll("[title],[aria-label],[placeholder]").forEach(function (el) { doAttrs(el, back); });
    // Every text node inside
    const w = document.createTreeWalker(root, 4);
    // Collect first, then write (writing while walking is safe here, but collecting keeps it simple)
    const nodes = [];
    // Walk
    while (w.nextNode()) nodes.push(w.currentNode);
    // Show each
    nodes.forEach(function (n) { if (!skipped(n.parentElement)) doText(n, back); });
  }

  // Starts the watcher that translates what the page adds or changes later (only while a language other than English is shown)
  function watch() {
    // The watcher exists (a change from one translated language to another): it was stopped for the change, so connect it again
    if (watcher) { attach(); return; }
    // The watcher
    watcher = new MutationObserver(function (records) {
      // Stop watching while we write, so that our own writes do not call us again
      watcher.disconnect();
      // A failure here must never break the page
      try {
        // Each change
        records.forEach(function (r) {
          // New parts of the page
          if (r.type === "childList") r.addedNodes.forEach(function (n) { walk(n, false); });
          // A text that the page changed
          else if (r.type === "characterData") { if (!skipped(r.target.parentElement)) doText(r.target, false); }
          // A sentence attribute that the page changed
          else if (r.type === "attributes") doAttrs(r.target, false);
        });
      } catch (e) { if (window.console) console.warn("KslotFit translation: " + e.message); }
      // Watch again
      attach();
    });
    // Start
    attach();
  }

  // Connects the watcher to the page
  function attach() {
    // Watch the whole page: new parts, changed texts and changed sentence attributes
    watcher.observe(document.documentElement, { childList: true, subtree: true, characterData: true, attributes: true, attributeFilter: ATTRS });
  }

  // Shows the whole page in the current language (or back in English) and starts or stops the watcher
  function translatePage() {
    // Stop the watcher while we write
    if (watcher) watcher.disconnect();
    // English: put every translated text back and stop watching
    if (current === "en") { walk(document, true); watcher = null; return; }
    // The tables of this language
    tables = compile(langs[current]);
    // Walk the page: first back to English (so that a text of another language is never translated again), then forward
    walk(document, true);
    // Then into this language
    walk(document, false);
    // Keep watching
    watch();
  }

  // Draws one flag as a small picture built from the allowed shapes
  function drawFlag(flag) {
    // The picture and its board
    const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
    // The board is 60 wide and 40 high; the picture is for the eye only
    svg.setAttribute("viewBox", "0 0 60 40"); svg.setAttribute("class", "flag"); svg.setAttribute("aria-hidden", "true");
    // Add every shape
    flag.forEach(function (s) {
      // One shape
      const el = document.createElementNS("http://www.w3.org/2000/svg", s[0]);
      // Its attributes
      Object.keys(s[1]).forEach(function (k) { el.setAttribute(k, String(s[1][k])); });
      // Put it on the board
      svg.appendChild(el);
    });
    // Hand it back
    return svg;
  }

  // Shows the language: marks the button, sets the page language and tells the page code
  function setLang(code, remember) {
    // An unknown language (for example a saved one whose file is gone) means English
    const use = Object.prototype.hasOwnProperty.call(langs, code) ? code : "en";
    // Keep it
    current = use;
    // The page language (screen readers and hyphenation follow it)
    document.documentElement.lang = langs[use].htmlLang;
    // Mark the chosen button
    document.querySelectorAll("#langsw button").forEach(function (b) {
      // On or off
      const on = b.getAttribute("data-lang") === use;
      // Look and screen-reader state
      b.classList.toggle("on", on); b.setAttribute("aria-pressed", String(on));
    });
    // Show the fixed texts of the page in this language (English when a text has no translation)
    applyShell();
    // Show the page texts in this language (a failure must never break the page)
    try { translatePage(); } catch (e) { if (window.console) console.warn("KslotFit translation: " + e.message); }
    // A click on a button is remembered in this browser (a browser that forbids storage simply forgets)
    if (remember) { try { localStorage.setItem(STORE, use); } catch (e) { } }
    // The program may need to know the language (the install dialog of the window keeps it in the settings): a plain cookie for this window only
    try { document.cookie = "kslotfit_lang=" + use + "; path=/; SameSite=Strict"; } catch (e) { }
    // Tell the page code, so it can show its texts again
    document.dispatchEvent(new CustomEvent("kslotfit:lang", { detail: { code: use } }));
  }

  // Builds the buttons from the languages that exist; with English only, the switch stays hidden
  function build() {
    // Only once
    if (built) return;
    // The switch box in the header
    const box = document.getElementById("langsw");
    // A page without the box has no switch
    if (!box) {
      // Done (a page like Help has no switch, but it still follows the language the window saved)
      built = true;
      // The remembered language
      let kept = null;
      // A browser that forbids storage gives nothing
      try { kept = localStorage.getItem(STORE); } catch (e) { }
      // Show it
      setLang(kept || installLang, false);
      return;
    }
    // English first, then the others in order of their codes
    const codes = Object.keys(langs).sort(function (a, b) { return a === "en" ? -1 : b === "en" ? 1 : a < b ? -1 : 1; });
    // One button per language
    codes.forEach(function (c) {
      // The button: the flag is the picture, the name is the tooltip and the screen-reader label
      const b = document.createElement("button");
      // A plain button that never submits anything
      b.type = "button"; b.setAttribute("data-lang", c); b.title = langs[c].name; b.setAttribute("aria-label", langs[c].name);
      // The flag inside it
      b.appendChild(drawFlag(langs[c].flag));
      // A click chooses the language and remembers it
      b.onclick = function () { setLang(c, true); };
      // Add it to the box
      box.appendChild(b);
    });
    // Show the box only when there is a choice
    box.hidden = codes.length < 2;
    // Done
    built = true;
    // Start with the remembered language (English the first time)
    let saved = null;
    // A browser that forbids storage gives nothing
    try { saved = localStorage.getItem(STORE); } catch (e) { }
    // Show it
    setLang(saved || installLang, false);
  }

  // Called by the generated list of language files: loads each file on its own, and builds the switch when all have answered
  function expect(codes, def) {
    // The install language, when it is a plain code
    if (typeof def === "string" && /^[a-z]{2}$/.test(def)) installLang = def;
    // Only plain two-letter codes are loaded
    const list = (Array.isArray(codes) ? codes : []).filter(function (c) { return /^[a-z]{2}$/.test(c); });
    // Nothing to load: English only
    if (list.length === 0) { build(); return; }
    // How many files have answered so far
    let answered = 0;
    // One answer (loaded or failed) counts the same: a missing or broken file only drops that language
    function one() { answered += 1; if (answered === list.length) build(); }
    // Load each file
    list.forEach(function (c) {
      // A script from this window itself (the page policy allows that, and nothing from outside)
      const s = document.createElement("script");
      // The file of this language
      s.src = "/ui/lang/" + c + ".js";
      // Loaded or failed, count it
      s.onload = one; s.onerror = one;
      // Start loading
      document.head.appendChild(s);
    });
  }

  // Translates one part of the page at once (for code that must measure the final text, such as the Help diagrams); English does nothing
  function applyNow(root) {
    // Only while another language is shown and the watcher runs
    if (!watcher || !root) return;
    // Stop the watcher while we write, so that our own writes do not call us again
    watcher.disconnect();
    // A failure here must never break the page
    try { walk(root, false); } catch (e) { if (window.console) console.warn("KslotFit translation: " + e.message); }
    // Watch again
    attach();
  }

  // What the other page files may use
  window.KslotI18n = Object.freeze({ add: add, expect: expect, t: t, apply: applyNow, set: function (c) { setLang(c, true); }, current: function () { return current; } });
})();
