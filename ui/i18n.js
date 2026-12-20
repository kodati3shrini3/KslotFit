// Language engine of the KslotFit window (branches L1 and L2): the language switch, the saved choice, the lookup of a text and the texts of the page shell.
// Simple description: English is the base text of the page. Every other language is one file of its own in ui/lang/ (for example de.js).
// A language file adds itself here; this file holds no German or French text, so adding or removing a language file never changes another language.
(function () {
  // Strict mode catches typing mistakes early
  "use strict";
  // The browser key under which the chosen language is remembered
  const STORE = "kslotfit.lang";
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
    // A click on a button is remembered in this browser (a browser that forbids storage simply forgets)
    if (remember) { try { localStorage.setItem(STORE, use); } catch (e) { } }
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
    if (!box) return;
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
    setLang(saved, false);
  }

  // Called by the generated list of language files: loads each file on its own, and builds the switch when all have answered
  function expect(codes) {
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

  // What the other page files may use
  window.KslotI18n = Object.freeze({ add: add, expect: expect, t: t, set: function (c) { setLang(c, true); }, current: function () { return current; } });
})();
