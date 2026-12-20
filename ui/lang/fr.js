// French language file (formal address: vous). This file is the whole French language: delete it and French is gone, nothing else changes.
// It shares nothing with the other language files; English is the base text of the page and needs no file.
KslotI18n.add({
  // The two-letter code: it must be the same as the file name (fr.js)
  code: "fr",
  // The short label (kept for lists and tests)
  label: "FR",
  // The name in its own language: the tooltip of the button and the label for screen readers
  name: "Français",
  // The page language while French is shown (Swiss French)
  htmlLang: "fr-CH",
  // The flag of France, three vertical stripes: blue, white, red (drawn on a 60 by 40 board)
  flag: [
    ["rect", { x: 0, y: 0, width: 21, height: 40, fill: "#0055a4" }],
    ["rect", { x: 20, y: 0, width: 21, height: 40, fill: "#ffffff" }],
    ["rect", { x: 40, y: 0, width: 20, height: 40, fill: "#ef4135" }]
  ],
  // The texts: the English sentence on the left, the French one on the right (filled in the next step, L2)
  texts: {}
});
