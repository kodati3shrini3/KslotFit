// German language file (Swiss spelling: ss and no eszett; formal address: Sie). This file is the whole German language: delete it and German is gone, nothing else changes.
// It shares nothing with the other language files; English is the base text of the page and needs no file.
KslotI18n.add({
  // The two-letter code: it must be the same as the file name (de.js)
  code: "de",
  // The short label (kept for lists and tests)
  label: "DE",
  // The name in its own language: the tooltip of the button and the label for screen readers
  name: "Deutsch",
  // The page language while German is shown (Swiss German rules)
  htmlLang: "de-CH",
  // The flag of Germany, three horizontal stripes: black, red, gold (drawn on a 60 by 40 board)
  flag: [
    ["rect", { x: 0, y: 0, width: 60, height: 14, fill: "#000000" }],
    ["rect", { x: 0, y: 13, width: 60, height: 14, fill: "#dd0000" }],
    ["rect", { x: 0, y: 26, width: 60, height: 14, fill: "#ffce00" }]
  ],
  // The texts: the English sentence on the left, the German one on the right (filled in the next step, L2)
  texts: {}
});
