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
  // The texts: the English sentence on the left, the German one on the right (one per line; the page shell for now, the rest follows in the next steps)
  texts: {
    "GPU slots for K3s pods": "GPU-Slots für K3s-Pods", // Subtitle under the logo
    "Text size": "Textgrösse", // Tooltip and label of the text size switch
    "Language": "Sprache", // Label of the language switch
    "Colour theme": "Farbschema", // Label of the colour theme switch
    "Light theme": "Helles Design", // Tooltip and label of the sun button
    "Dark theme": "Dunkles Design", // Tooltip and label of the moon button
    "Show install dialog": "Installationsdialog anzeigen", // Button that reopens the install dialog
    "Help": "Hilfe", // Help button
    "Help: a diagram of what happens, step by step, for every task": "Hilfe: ein Diagramm dessen, was Schritt für Schritt geschieht, für jede Aufgabe", // Tooltip of the Help button
    "About": "Info", // About button
    "About KslotFit: what it does and does not do, and who made it": "Info zu KslotFit: was es tut und was nicht, und wer es gemacht hat", // Tooltip of the About button
    "Close KslotFit": "KslotFit schliessen", // Label of the power button for screen readers
    "Close KslotFit: leave the models running, or unload some first. Restart with the desktop icon or: sudo kslotfit gui": "KslotFit schliessen: Die Modelle laufen weiter, oder entladen Sie zuerst einige. Neustart mit dem Desktop-Symbol oder: sudo kslotfit gui" // Tooltip of the power button
  }
});
