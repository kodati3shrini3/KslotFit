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
  // The texts: the English sentence on the left, the French one on the right (one per line; the page shell for now, the rest follows in the next steps)
  texts: {
    "GPU slots for K3s pods": "Slots GPU pour pods K3s", // Subtitle under the logo
    "Text size": "Taille du texte", // Tooltip and label of the text size switch
    "Language": "Langue", // Label of the language switch
    "Colour theme": "Thème de couleurs", // Label of the colour theme switch
    "Light theme": "Thème clair", // Tooltip and label of the sun button
    "Dark theme": "Thème sombre", // Tooltip and label of the moon button
    "Show install dialog": "Afficher la fenêtre d'installation", // Button that reopens the install dialog
    "Help": "Aide", // Help button
    "Help: a diagram of what happens, step by step, for every task": "Aide\u00a0: un schéma de ce qui se passe, étape par étape, pour chaque tâche", // Tooltip of the Help button
    "About": "À propos", // About button
    "About KslotFit: what it does and does not do, and who made it": "À propos de KslotFit\u00a0: ce qu'il fait et ne fait pas, et qui l'a créé", // Tooltip of the About button
    "Close KslotFit": "Fermer KslotFit", // Label of the power button for screen readers
    "Close KslotFit: leave the models running, or unload some first. Restart with the desktop icon or: sudo kslotfit gui": "Fermer KslotFit\u00a0: laissez les modèles tourner, ou déchargez-en d'abord quelques-uns. Redémarrage avec l'icône du bureau ou\u00a0: sudo kslotfit gui" // Tooltip of the power button
  }
});
