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
    "does not fit: no memory is left for it": "ne tient pas : il ne reste pas de mémoire pour lui", // Settings tab, what-if table
    "Click the red pen, then edit the sizes in the slot boxes below.": "Cliquez sur le crayon rouge, puis modifiez les tailles dans les cases Slot ci-dessous.", // Settings tab, hint beside the pen of plannedGiB
    "KslotFit plans and sets GPU slots for Kubernetes.": "KslotFit planifie et définit les slots GPU pour Kubernetes.", // Performance tab: notice beside the memory gauge
    "GPU time:": "Temps GPU :", // Performance tab: notice beside the memory gauge
    "shared equally between all GPU processes. A slot has no fixed share, and more slots do not give more compute.": "réparti à parts égales entre tous les processus GPU. Un slot n'a pas de part fixe, et plus de slots ne donnent pas plus de calcul.", // Performance tab: notice beside the memory gauge
    "Memory:": "Mémoire :", // Performance tab: notice beside the memory gauge
    "other programs, such as Docker containers, use the same memory. The more they use, the less room there is for models. KslotFit counts this memory but does not control it.": "d'autres programmes, comme les conteneurs Docker, utilisent la même mémoire. Plus ils en utilisent, moins il reste de place pour les modèles. KslotFit compte cette mémoire mais ne la contrôle pas.", // Performance tab: notice beside the memory gauge
    "other programs that use the GPU take GPU memory too. The more they use, the less room there is for models. KslotFit counts this memory but does not control it.": "d'autres programmes qui utilisent le GPU occupent aussi de la mémoire GPU. Plus ils en utilisent, moins il reste de place pour les modèles. KslotFit compte cette mémoire mais ne la contrôle pas.", // Performance tab: notice beside the memory gauge
    "What do you want to do?": "Que voulez-vous faire ?", // Settings tab: when to use Apply
    "Use the Apply tab?": "Utiliser l'onglet Appliquer ?", // Settings tab: when to use Apply
    "What to do": "Ce qu'il faut faire", // Settings tab: when to use Apply
    "Yes": "Oui", // Settings tab: when to use Apply
    "No": "Non", // Settings tab: when to use Apply
    "Have more slots": "Avoir plus de slots", // Settings tab: when to use Apply
    "Have fewer slots": "Avoir moins de slots", // Settings tab: when to use Apply
    "Save, then go to Apply": "Enregistrer, puis aller à Appliquer", // Settings tab: when to use Apply
    "Change a slot size or margin, and the number of slots stays the same": "Modifier une taille de slot ou la marge, et le nombre de slots reste le même", // Settings tab: when to use Apply
    "Just save": "Il suffit d'enregistrer", // Settings tab: when to use Apply
    "Change anything else, for example the alarm, names or waiting times": "Modifier autre chose, par exemple l'alarme, les noms ou les délais", // Settings tab: when to use Apply
    "Change a setting marked Locked here": "Modifier un paramètre marqué « Verrouillé ici »", // Settings tab: when to use Apply
    "Change it in the settings file, then start KslotFit again": "Le modifier dans le fichier de paramètres, puis redémarrer KslotFit", // Settings tab: when to use Apply
    "Not sure? Type the new value: KslotFit tells you beside Save settings whether you need Apply.": "Pas sûr ? Saisissez la nouvelle valeur : KslotFit vous dit à côté d'« Enregistrer les paramètres » si vous avez besoin d'Appliquer.", // Settings tab: when to use Apply
    "What the tag beside a setting means": "Ce que signifie l'étiquette à côté d'un paramètre", // Settings tab: when to use Apply
    "Type to check": "Saisir pour vérifier", // Settings tab: when to use Apply
    "Type a new value. The tag then changes to Need to Apply or to Immediate change.": "Saisissez une nouvelle valeur. L'étiquette devient alors Appliquer nécessaire ou Modification immédiate.", // Settings tab: when to use Apply
    "Just save. The new value works at once.": "Il suffit d'enregistrer. La nouvelle valeur est utilisée aussitôt.", // Settings tab: when to use Apply
    "Need to Apply": "Appliquer nécessaire", // Settings tab: labels, answer while typing, tooltips
    "Immediate change": "Modification immédiate", // Settings tab: labels, answer while typing, tooltips
    "Locked here": "Verrouillé ici", // Settings tab: labels, answer while typing, tooltips
    "To use it:": "Pour l'utiliser :", // Settings tab: labels, answer while typing, tooltips
    "Use the Apply tab to make the change.": "Utilisez l'onglet Appliquer pour effectuer la modification.", // Settings tab: labels, answer while typing, tooltips
    "The change is made immediately on save.": "La modification est faite immédiatement à l'enregistrement.", // Settings tab: labels, answer while typing, tooltips
    "Change it in the settings file as administrator, then start KslotFit again.": "Modifiez-le dans le fichier de paramètres en tant qu'administrateur, puis redémarrez KslotFit.", // Settings tab: labels, answer while typing, tooltips
    "Type a new value: the label shows whether you need the Apply tab.": "Saisissez une nouvelle valeur : l'étiquette indique si vous avez besoin de l'onglet Appliquer.", // Settings tab: labels, answer while typing, tooltips
    "This change does not need Apply. Just save.": "Cette modification ne nécessite pas Appliquer. Il suffit d'enregistrer.", // Settings tab: labels, answer while typing, tooltips
    "Checking whether Apply is needed...": "Vérification si Appliquer est nécessaire…", // Settings tab: labels, answer while typing, tooltips
    "Cannot tell whether Apply is needed: {why}": "Impossible de dire si Appliquer est nécessaire : {why}", // Settings tab: labels, answer while typing, tooltips
    "Need to Apply after saving: slots {1} → {2}.": "Appliquer est nécessaire après l'enregistrement : slots {1} → {2}.", // Settings tab: labels, answer while typing, tooltips
    "Need to Apply after saving, only to remove empty slots: {1} → {2}. You can also leave them.": "Appliquer est nécessaire après l'enregistrement, seulement pour retirer des slots vides : {1} → {2}. Vous pouvez aussi les laisser.", // Settings tab: labels, answer while typing, tooltips
    "Test low-memory alarm": "Tester l'alarme de mémoire faible", // Settings tab: labels, answer while typing, tooltips
    "Plays {1} beeps. Changes nothing.": "Joue {1} bips. Ne change rien.", // Settings tab: labels, answer while typing, tooltips
    "Plays the sound you hear when free memory gets too low while a model loads or unloads. Use it to check that your speakers work.": "Joue le son que vous entendez quand la mémoire libre devient trop faible pendant le chargement ou le déchargement d'un modèle. Servez-vous-en pour vérifier vos haut-parleurs.", // Settings tab: labels, answer while typing, tooltips
    "Opens every group with a triangle. Changes no setting.": "Ouvre chaque groupe marqué d'un triangle. Ne modifie aucun paramètre.", // Settings tab: labels, answer while typing, tooltips
    "Closes every group with a triangle, so only its title shows. Changes no setting.": "Ferme chaque groupe marqué d'un triangle : seul son titre reste visible. Ne modifie aucun paramètre.", // Settings tab: labels, answer while typing, tooltips
    "Opens every section with a triangle. Changes nothing.": "Ouvre chaque section marquée d'un triangle. Ne change rien.", // Settings tab: labels, answer while typing, tooltips
    "Closes every section with a triangle. Changes nothing.": "Ferme chaque section marquée d'un triangle. Ne change rien.", // Settings tab: labels, answer while typing, tooltips
    "Opens every step with a triangle. Applies nothing.": "Ouvre chaque étape marquée d'un triangle. N'applique rien.", // Settings tab: labels, answer while typing, tooltips
    "Closes every step with a triangle. Applies nothing.": "Ferme chaque étape marquée d'un triangle. N'applique rien.", // Settings tab: labels, answer while typing, tooltips
    "Opens all help topics.": "Ouvre tous les sujets d'aide.", // Settings tab: labels, answer while typing, tooltips
    "Closes all help topics.": "Ferme tous les sujets d'aide.", // Settings tab: labels, answer while typing, tooltips
    "Shows which settings change immediately and which need the Apply tab.": "Montre quels paramètres changent immédiatement et lesquels nécessitent l'onglet Appliquer.", // Settings tab: labels, answer while typing, tooltips
    "When to use Apply": "Quand utiliser Appliquer", // Settings tab, use of Apply, fold buttons and save button
    "Expand all": "Tout ouvrir", // Settings tab, use of Apply, fold buttons and save button
    "Collapse all": "Tout fermer", // Settings tab, use of Apply, fold buttons and save button
    "Nothing to save: no value was changed": "Rien à enregistrer : aucune valeur n'a été modifiée", // Settings tab, use of Apply, fold buttons and save button
    "Only the administrator can change them, in the settings file. Then start KslotFit again.": "Seul l'administrateur peut les modifier, dans le fichier de paramètres. Redémarrez ensuite KslotFit.", // Settings tab, list of the settings that need Apply
    "Saved and in use now. This change does not need Apply: it does not change the number of slots.": "Enregistré et déjà utilisé. Cette modification ne nécessite pas Appliquer : elle ne change pas le nombre de slots.", // Settings tab, what a save means
    "KslotFit uses the new values as soon as you save. If the number of slots must change too, it tells you after saving, and only then you need Apply.": "KslotFit utilise les nouvelles valeurs dès que vous enregistrez. Si le nombre de slots doit aussi changer, il vous le dit après l'enregistrement, et seulement alors vous avez besoin d'Appliquer.", // Settings tab, what a save means
    "no changes to save: these values are already saved and in use": "rien à enregistrer : ces valeurs sont déjà enregistrées et utilisées", // Settings tab, what a save means
    "Slot {1} (the rest)": "Slot {1} (le reste)", // Settings tab, what a save means
    "Undo last settings change": "Annuler la dernière modification des paramètres", // Settings and Apply tab, reminder and undo of the last save
    "Apply is optional. Slots in the cluster now: {1}. Slots advised with your saved settings: {2}. You can leave it as it is.": "Appliquer est facultatif. Slots dans le cluster maintenant : {1}. Slots conseillés avec vos paramètres enregistrés : {2}. Vous pouvez laisser tel quel.", // Settings and Apply tab, reminder and undo of the last save
    "Do not want to apply? Undo puts your settings back as they were before the last save. The cluster is not changed.": "Vous ne voulez pas appliquer ? L'annulation remet vos paramètres comme avant le dernier enregistrement. Le cluster n'est pas modifié.", // Settings and Apply tab, reminder and undo of the last save
    "The previous settings are back. The cluster was not changed.": "Les paramètres précédents sont rétablis. Le cluster n'a pas été modifié.", // Settings and Apply tab, reminder and undo of the last save
    "This puts the settings back as they were before the last save. Nothing in the cluster changes now.": "Ceci remet les paramètres comme avant le dernier enregistrement. Rien ne change dans le cluster maintenant.", // Settings and Apply tab, reminder and undo of the last save
    "Changed your mind? Click Undo last settings change in Settings or in Apply.": "Vous avez changé d'avis ? Cliquez sur Annuler la dernière modification des paramètres dans Paramètres ou Appliquer.", // Settings and Apply tab, reminder and undo of the last save
    "Apply needed": "Appliquer est nécessaire", // Settings tab, reminder that Apply is needed
    "Go to Apply": "Aller à Appliquer", // Settings tab, reminder that Apply is needed
    "The cluster cannot be read now, so KslotFit cannot say whether Apply is needed. This line updates by itself.": "Le cluster ne peut pas être lu maintenant, KslotFit ne peut donc pas dire si Appliquer est nécessaire. Cette ligne se met à jour d'elle-même.", // Settings tab, reminder that Apply is needed
    "Apply needed. Slots in the cluster now: {1}. Slots advised with your saved settings: {2}. Saving did not change the cluster.": "Appliquer est nécessaire. Slots dans le cluster maintenant : {1}. Slots conseillés avec vos paramètres enregistrés : {2}. L'enregistrement n'a pas modifié le cluster.", // Settings tab, reminder that Apply is needed
    "Apply is not needed: the cluster already has the advised number of slots ({1}).": "Appliquer n'est pas nécessaire : le cluster a déjà le nombre de slots conseillé ({1}).", // Settings tab, reminder that Apply is needed
    "Says whether Apply is needed. If it is, a red box with the button Go to Apply appears, and an amber dot stays on the Apply tab until the number of slots matches.": "Indique si Appliquer est nécessaire. Si oui, un cadre rouge avec le bouton « Aller à Appliquer » apparaît, et un point jaune reste sur l'onglet Appliquer jusqu'à ce que le nombre de slots corresponde.", // Settings tab, reminder that Apply is needed
    "GPU slots and monitor for LLMs": "Slots GPU et suivi pour LLM", // page header (shell)
    "Text size": "Taille du texte", // page header (shell)
    "Language": "Langue", // page header (shell)
    "Colour theme": "Thème de couleur", // page header (shell)
    "Light theme": "Thème clair", // page header (shell)
    "Dark theme": "Thème sombre", // page header (shell)
    "Show install dialog": "Afficher la fenêtre d'installation", // page header (shell)
    "Help": "Aide", // page header (shell)
    "Help: a diagram of what happens, step by step, for every task": "Aide : un schéma de ce qui se passe, étape par étape, pour chaque tâche", // page header (shell)
    "About": "À propos", // page header (shell)
    "About KslotFit: what it does and does not do, and who made it": "À propos de KslotFit : ce qu'il fait et ne fait pas, et qui l'a créé", // page header (shell)
    "Close KslotFit": "Fermer KslotFit", // page header (shell)
    "Close KslotFit: leave the models running, or unload some first. Restart with the desktop icon or: sudo kslotfit gui": "Fermer KslotFit : laissez les modèles en cours ou déchargez-en d'abord. Redémarrage avec l'icône du bureau ou : sudo kslotfit gui", // page header (shell)
    "KslotFit: GPU slots and monitor for LLMs": "KslotFit : slots GPU et suivi pour LLM", // header, banner, tabs (shell)
    "Acknowledge (stop the beep)": "Acquitter (arrêter le bip)", // header, banner, tabs (shell)
    "Administrator": "Administrateur", // header, banner, tabs (shell)
    "Source of the facts:": "Source des faits :", // header, banner, tabs (shell)
    "the cluster, read with the administrator login. GPU figures come from the GPU driver.": "le cluster, lu avec l'identifiant administrateur. Les valeurs GPU proviennent du pilote GPU.", // header, banner, tabs (shell)
    "read at {1}:{2}:{3} · programs started so far: {4}": "lu à {1}:{2}:{3} · programmes lancés jusqu'ici : {4}", // header, banner, tabs (shell)
    "Performance": "Performances", // header, banner, tabs (shell)
    "What:": "Quoi :", // header, banner, tabs (shell)
    "the live picture of the GPU: compute, memory, every slot, the slot budget and the workloads. It only shows; it changes nothing.": "l'image en direct du GPU : calcul, mémoire, chaque slot, le budget de slots et les workloads. Elle affiche seulement et ne modifie rien.", // header, banner, tabs (shell)
    "Colour code:": "Code couleur :", // header, banner, tabs (shell)
    "MEMORY": "MÉMOIRE", // header, banner, tabs (shell)
    "blue arc,": "arc bleu,", // header, banner, tabs (shell)
    "COMPUTE": "CALCUL", // header, banner, tabs (shell)
    "purple arc. The thin outer ring shows the limits (green, amber, red); the number turns amber or red when the limit is passed.": "arc violet. L'anneau extérieur fin montre les limites (vert, orange, rouge) ; le nombre devient orange ou rouge quand la limite est dépassée.", // header, banner, tabs (shell)
    "Words:": "Termes :", // header, banner, tabs (shell)
    "workload = what you run; pod = how K3s runs it (one pod per workload).": "workload = ce que vous exécutez ; pod = la façon dont K3s l'exécute (un pod par workload).", // header, banner, tabs (shell)
    "Settings": "Paramètres", // header, banner, tabs (shell)
    "the limits KslotFit follows: memory reserve, slot ceiling, green and red zones, names of the cluster parts.": "les limites que suit KslotFit : réserve de mémoire, plafond de slots, zones verte et rouge, noms des éléments du cluster.", // header, banner, tabs (shell)
    "How:": "Comment :", // header, banner, tabs (shell)
    "fields are locked; click the red pen to edit one. Saving lists every change with its impact and asks for the word": "les champs sont verrouillés ; cliquez sur le crayon rouge pour en modifier un. L'enregistrement liste chaque modification avec son impact et demande le mot", // header, banner, tabs (shell)
    "change": "change", // header, banner, tabs (shell)
    "Apply": "Appliquer", // header, banner, tabs (shell)
    "the guarded steps to change the number of GPU slots, or to undo the last change.": "les étapes protégées pour changer le nombre de slots GPU, ou pour annuler la dernière modification.", // header, banner, tabs (shell)
    "Safety:": "Sécurité :", // header, banner, tabs (shell)
    "it checks load, memory and disk space, takes a backup first, and rolls back by itself if the check after the change fails. Needs sudo and a typed word.": "il vérifie la charge, la mémoire et l'espace disque, fait d'abord une sauvegarde et revient en arrière tout seul si la vérification après la modification échoue. Nécessite sudo et un mot saisi.", // header, banner, tabs (shell)
    "GPU (one compute gauge and one memory gauge per GPU)": "GPU (une jauge de calcul et une jauge de mémoire par GPU)", // Performance tab
    "GPU {1} compute": "GPU {1} calcul", // Performance tab
    "Memory in use": "Mémoire utilisée", // Performance tab
    "{1} GiB of {2} GiB (unified)": "{1} GiB sur {2} GiB (unifiée)", // Performance tab
    "Slots (per used slot: GPU compute and memory held)": "Slots (par slot utilisé : calcul GPU et mémoire occupée)", // Performance tab
    "Slot {1}": "Slot {1}", // Performance tab
    "ACTIVE": "ACTIF", // Performance tab
    "free": "libre", // Performance tab
    "available for a new workload": "disponible pour un nouveau workload", // Performance tab
    "size {1} GiB: no installed model fits": "taille {1} GiB : aucun modèle installé ne convient", // Performance tab
    "whole GPU, one workload": "GPU entier, un workload", // Performance tab
    "Slot –": "Slot –", // Performance tab
    "{1} % of pool, m/vllm (Running)": "{1} % du pool, m/vllm (En cours)", // Performance tab
    "Each workload's": "La jauge", // Performance tab
    "gauge is its share of the GPU time in the last second (": "de chaque workload est sa part du temps GPU durant la dernière seconde (", // Performance tab
    "read with nvidia-smi pmon, updated every second": "lue avec nvidia-smi pmon, mise à jour chaque seconde", // Performance tab
    "). A workload that is not computing shows \"idle\".": "). Un workload qui ne calcule pas affiche « idle ».", // Performance tab
    "It is a share per second, not the millisecond rotation of the time slice. If the shares cannot be read, the gauge shows the whole GPU instead.": "C'est une part par seconde, et non la rotation en millisecondes de la tranche de temps. Si les parts ne peuvent pas être lues, la jauge montre le GPU entier.", // Performance tab
    "Slots and budget": "Slots et budget", // Performance tab
    "Read from {1} to {2}: from where you are now to what KslotFit recommends.": "À lire de {1} à {2} : de votre situation actuelle à ce que KslotFit recommande.", // Performance tab
    "Red = the settings behind that figure.": "Rouge = les paramètres derrière cette valeur.", // Performance tab
    "{1} of {2}": "{1} sur {2}", // Performance tab
    "slots used": "slots utilisés", // Performance tab
    "{1}% green": "{1} % vert", // Performance tab
    "{1}% amber": "{1} % orange", // Performance tab
    "{1}% red": "{1} % rouge", // Performance tab
    "memory used": "mémoire utilisée", // Performance tab
    "{1} GiB": "{1} GiB", // Performance tab
    "free memory for new workloads": "mémoire libre pour de nouveaux workloads", // Performance tab
    "more workloads fit of {1} GiB": "workloads supplémentaires possibles, de {1} GiB chacun", // Performance tab
    "slots memory allows": "slots autorisés par la mémoire", // Performance tab
    "recommended slots (your cap is {1})": "slots recommandés (votre plafond est {1})", // Performance tab
    "recommended slots (automatic ceiling)": "slots recommandés (plafond automatique)", // Performance tab
    "How these numbers are calculated (live)": "Comment ces nombres sont calculés (en direct)", // Performance tab
    "Step": "Étape", // Performance tab
    "Formula": "Formule", // Performance tab
    "With today's numbers": "Avec les nombres d'aujourd'hui", // Performance tab
    "Result": "Résultat", // Performance tab
    "Why": "Pourquoi", // Performance tab
    "{1}. Memory in use": "{1}. Mémoire utilisée", // Performance tab
    "pool − available": "pool − disponible", // Performance tab
    "{1} GiB = {2}% (green)": "{1} GiB = {2} % (vert)", // Performance tab
    "CPU and GPU share one pool here, so everything the system does not report as available is in use by something.": "Le CPU et le GPU partagent ici un seul pool ; tout ce que le système ne signale pas comme disponible est donc utilisé par quelque chose.", // Performance tab
    "{1}. Room A (reserve)": "{1}. Marge A (réserve)", // Performance tab
    "available − reserve − held back": "disponible − réserve − mis de côté", // Performance tab
    "The reserve ({1} GiB) must always stay free for the system and other programs. Held back is memory promised to models that are stopped now.": "La réserve ({1} GiB) doit toujours rester libre pour le système et les autres programmes. « Mis de côté » désigne la mémoire promise aux modèles arrêtés pour l'instant.", // Performance tab
    "{1}. Room B (green zone)": "{1}. Marge B (zone verte)", // Performance tab
    "green limit × pool − in use − held back": "limite verte × pool − utilisé − mis de côté", // Performance tab
    "A split must leave the machine in the green zone (up to {1}%). Red starts at {2}%.": "Un partage doit laisser la machine dans la zone verte (jusqu'à {1} %). Le rouge commence à {2} %.", // Performance tab
    "{1}. Free for new workloads": "{1}. Libre pour de nouveaux workloads", // Performance tab
    "smaller of Room A and Room B": "la plus petite des marges A et B", // Performance tab
    "smaller of {1} and {2}": "la plus petite de {1} et {2}", // Performance tab
    "Both rules must hold at the same time, so the stricter one decides. Today that is Room B (green zone).": "Les deux règles doivent tenir en même temps, c'est donc la plus stricte qui décide. Aujourd'hui, c'est la marge B (zone verte).", // Performance tab
    "Both rules must hold at the same time, so the stricter one decides. Today that is Room A (reserve).": "Les deux règles doivent tenir en même temps, c'est donc la plus stricte qui décide. Aujourd'hui, c'est la marge A (réserve).", // Performance tab
    "{1}. Extra workloads": "{1}. Workloads supplémentaires", // Performance tab
    "fill the free memory with the planned sizes, each plus a {1} GiB margin": "remplir la mémoire libre avec les tailles prévues, chacune plus une marge de {1} GiB", // Performance tab
    "{1} GiB; default {2} GiB each": "{1} GiB ; {2} GiB par défaut chacun", // Performance tab
    "Running workloads keep their growth room (planned − measured + margin) free first. See the slot plan below.": "Les workloads en cours gardent d'abord leur marge de croissance (prévu − mesuré + marge) libre. Voir le plan des slots ci-dessous.", // Performance tab
    "{1}. Slots that fit": "{1}. Slots possibles", // Performance tab
    "slots in use + extra workloads": "slots utilisés + workloads supplémentaires", // Performance tab
    "Slots that are already used stay; the extra ones are what memory still allows.": "Les slots déjà utilisés restent ; les supplémentaires sont ce que la mémoire permet encore.", // Performance tab
    "{1}. Suggested ceiling": "{1}. Plafond suggéré", // Performance tab
    "smaller of slots that fit and maximum": "la plus petite des valeurs : slots possibles et maximum", // Performance tab
    "More slots do not give more compute, so the suggestion never goes above the maximum ({1}) and never below the slots in use.": "Plus de slots ne donnent pas plus de calcul ; la suggestion ne dépasse donc jamais le maximum ({1}) et ne descend jamais sous les slots utilisés.", // Performance tab
    "{1}. Ceiling in use": "{1}. Plafond utilisé", // Performance tab
    "your cap, or automatic = the calculated ceiling": "votre plafond, ou automatique = le plafond calculé", // Performance tab
    "your cap {1}": "votre plafond {1}", // Performance tab
    "You typed a cap, so the proposal never goes above it.": "Vous avez saisi un plafond ; la proposition ne le dépasse donc jamais.", // Performance tab
    "{1}. Proposed slots": "{1}. Slots proposés", // Performance tab
    "smaller of slots that fit and the ceiling in use": "la plus petite des valeurs : slots possibles et plafond utilisé", // Performance tab
    "Apply changes nothing when this equals the current value ({1}).": "Appliquer ne change rien lorsque cette valeur est égale à la valeur actuelle ({1}).", // Performance tab
    "Result: {1} more workloads fit. Slots memory allows: {2}.": "Résultat : {1} workloads supplémentaires sont possibles. Slots autorisés par la mémoire : {2}.", // Performance tab
    "Result: no room for another workload. Memory is at {1}% and only {2} GiB are left before a rule is broken.": "Résultat : plus de place pour un autre workload. La mémoire est à {1} % et il ne reste que {2} GiB avant qu'une règle soit enfreinte.", // Performance tab
    "Slot plan (live): the memory each workload gets, plus a {1} GiB safety margin on top": "Plan des slots (en direct) : la mémoire que reçoit chaque workload, plus une marge de sécurité de {1} GiB", // Performance tab
    "Slot": "Slot", // Performance tab
    "Workload": "Workload", // Performance tab
    "Planned size": "Taille prévue", // Performance tab
    "Measured now": "Mesuré maintenant", // Performance tab
    "Memory held for it": "Mémoire réservée", // Performance tab
    "Models you can load here": "Modèles que vous pouvez charger ici", // Performance tab
    "Action": "Action", // Performance tab
    "planned workload": "workload prévu", // Performance tab
    "{1} GiB (incl. {2} margin)": "{1} GiB (dont {2} de marge)", // Performance tab
    "default size (perPodGiB)": "taille par défaut (perPodGiB)", // Performance tab
    "none: no stopped model fits this slot": "aucun : aucun modèle arrêté ne convient à ce slot", // Performance tab
    "Fill sizes from running workloads": "Remplir les tailles à partir des workloads en cours", // Performance tab
    "Models (vLLM): Load vLLM / Unload vLLM": "Modèles (vLLM) : charger vLLM / décharger vLLM", // Performance tab
    "Progress log": "Journal de progression", // Performance tab
    "Memory pool": "Pool de mémoire", // Performance tab
    "GPU workloads {1} GiB": "Workloads GPU {1} GiB", // Performance tab
    "other programs {1} GiB": "autres programmes {1} GiB", // Performance tab
    "reserve + held back {1} GiB": "réserve + mis de côté {1} GiB", // Performance tab
    "free after reserve (Room A) {1} GiB": "libre après réserve (marge A) {1} GiB", // Performance tab
    "pool {1} GiB": "pool {1} GiB", // Performance tab
    "dashed lines: green limit {1}% and red limit {2}%": "lignes en pointillés : limite verte {1} % et limite rouge {2} %", // Performance tab
    "GPU workloads (pods)": "Workloads GPU (pods)", // Performance tab
    "Workload (pod name)": "Workload (nom du pod)", // Performance tab
    "State": "État", // Performance tab
    "Slots": "Slots", // Performance tab
    "Restarts": "Redémarrages", // Performance tab
    "GPU memory": "Mémoire GPU", // Performance tab
    "Running": "En cours", // Performance tab
    "Pending": "En attente", // Performance tab
    "Failed": "Échec", // Performance tab
    "Succeeded": "Terminé", // Performance tab
    "Unknown": "Inconnu", // Performance tab
    "GPU processes (monitor only)": "Processus GPU (surveillance seule)", // Performance tab
    "Process id": "ID du processus", // Performance tab
    "Name": "Nom", // Performance tab
    "Warnings": "Avertissements", // Performance tab
    "GPU process {1} (VLLM::EngineCore, {2} GiB) belongs to no pod; it is counted as running memory": "Le processus GPU {1} (VLLM::EngineCore, {2} GiB) n'appartient à aucun pod ; il est compté comme mémoire en cours d'utilisation", // Performance tab
    "workload m/vllm holds a slot but shows no GPU memory yet; its memory is not in the budget": "Le workload m/vllm occupe un slot mais n'affiche pas encore de mémoire GPU ; sa mémoire n'est pas dans le budget", // Performance tab
    "heldBackGiB is {1}: if a model is stopped now but will start later, set heldBackGiB to its memory": "heldBackGiB vaut {1} : si un modèle est arrêté maintenant mais redémarrera plus tard, réglez heldBackGiB sur sa mémoire", // Performance tab
    "Change history (log)": "Historique des modifications (journal)", // Performance tab
    "no changes logged yet": "aucune modification journalisée pour l'instant", // Performance tab
    "Settings file: {path}": "Fichier de paramètres : {path}", // Settings tab
    "How many slots · {1} settings": "Combien de slots · {1} paramètres", // Settings tab
    "If changed:": "En cas de modification :", // Settings tab
    "Example:": "Exemple :", // Settings tab
    "Your own cap on the number of slots. {1} = automatic: KslotFit calculates the ceiling from the free memory (never above hardMaxSlots).": "Votre propre plafond pour le nombre de slots. {1} = automatique : KslotFit calcule le plafond à partir de la mémoire libre (jamais au-dessus de hardMaxSlots).", // Settings tab
    "Above {1}: KslotFit never proposes more than this. {2}: it follows what memory allows.": "Au-dessus de {1} : KslotFit ne propose jamais plus que cette valeur. {2} : il suit ce que la mémoire permet.", // Settings tab
    "Cap {1}: even if {2} workloads fit, the proposal is {3}. Cap {4}: the proposal is {5}.": "Plafond {1} : même si {2} workloads conviennent, la proposition est {3}. Plafond {4} : la proposition est {5}.", // Settings tab
    "Your own cap on slots ({1} = automatic, calculated from memory)": "Votre propre plafond de slots ({1} = automatique, calculé à partir de la mémoire)", // Settings tab
    "Planned size of each workload in GiB, one slot box per size. The last slot is always the rest of the free memory. No sizes: every workload uses perPodGiB.": "Taille prévue de chaque workload en GiB, une case Slot par taille. Le dernier slot est toujours le reste de la mémoire libre. Aucune taille : chaque workload utilise perPodGiB.", // Settings tab
    "Each workload also keeps a margin (setting marginGiB). Sizes are saved largest first. The last slot is always the rest of the free memory: calculated, never typed, never an extra one. Running workloads take the smallest size that holds them; the others are tried in that order.": "Chaque workload garde aussi une marge (paramètre marginGiB). Les tailles sont enregistrées de la plus grande à la plus petite. Le dernier slot est toujours le reste de la mémoire libre : calculé, jamais saisi, jamais un slot en plus. Les workloads en cours prennent la plus petite taille qui les contient ; les autres sont essayés dans cet ordre.", // Settings tab
    "{1}, {2}: one {3} GiB model, one {4} GiB model, and the remainder as a third slot.": "{1}, {2} : un modèle de {3} GiB, un modèle de {4} GiB et le reste comme troisième slot.", // Settings tab
    "Planned size of each workload in GiB; saved largest first (no sizes: perPodGiB for each)": "Taille prévue de chaque workload en GiB ; enregistrées de la plus grande à la plus petite (aucune taille : perPodGiB pour chacun)", // Settings tab
    "No splits typed: every workload uses perPodGiB. Add a split to plan sizes; the last split is always the rest of the free memory.": "Aucun partage saisi : chaque workload utilise perPodGiB. Ajoutez un partage pour planifier les tailles ; le dernier partage est toujours le reste de la mémoire libre.", // Settings tab
    "+ Add a split": "+ Ajouter un partage", // Settings tab
    "− Remove last split": "− Retirer le dernier partage", // Settings tab
    "Safety space in GiB kept free around every planned workload (and taken off the rest), so that memory is never pushed to its limit.": "Espace de sécurité en GiB gardé libre autour de chaque workload prévu (et retiré du reste), afin que la mémoire ne soit jamais poussée à sa limite.", // Settings tab
    "Higher: more safety, less room for the rest and for new workloads. Lower: more room, less space if a model grows. {1} to {2}.": "Plus haut : plus de sécurité, moins de place pour le reste et pour de nouveaux workloads. Plus bas : plus de place, moins de marge si un modèle grandit. {1} à {2}.", // Settings tab
    "{1}: a {2} GiB slot reserves {3} GiB; with {4} it would reserve {5}.": "{1} : un slot de {2} GiB réserve {3} GiB ; avec {4}, il réserverait {5}.", // Settings tab
    "Safety space kept free around every planned workload (GiB, {1} to {2})": "Espace de sécurité autour de chaque workload prévu (GiB, {1} à {2})", // Settings tab
    "Upper limit for the calculated ceiling (more slots do not give more compute).": "Limite supérieure du plafond calculé (plus de slots ne donnent pas plus de calcul).", // Settings tab
    "Lower: the ceiling is capped sooner. Higher: it can grow with free memory.": "Plus bas : le plafond est limité plus tôt. Plus haut : il peut croître avec la mémoire libre.", // Settings tab
    "Memory for {1} slots, hard max {2}: the ceiling is {3}.": "Mémoire pour {1} slots, maximum strict {2} : le plafond est {3}.", // Settings tab
    "Upper limit for the calculated ceiling": "Limite supérieure du plafond calculé", // Settings tab
    "Planned memory for each new GPU workload when plannedGiB is empty (the margin, marginGiB, is added to each).": "Mémoire prévue pour chaque nouveau workload GPU lorsque plannedGiB est vide (la marge, marginGiB, s'ajoute à chacun).", // Settings tab
    "Higher: fewer extra workloads fit. Lower: more fit. Ignored while plannedGiB holds sizes.": "Plus haut : moins de workloads supplémentaires conviennent. Plus bas : davantage conviennent. Ignoré tant que plannedGiB contient des tailles.", // Settings tab
    "A workload needs {1} GiB (+{2} margin), {3} GiB free: {4} extra workloads fit; at {5} GiB only {6}.": "Un workload a besoin de {1} GiB (+{2} de marge), {3} GiB libres : {4} workloads supplémentaires conviennent ; à {5} GiB, seulement {6}.", // Settings tab
    "Planned memory per workload when no sizes are typed (GiB)": "Mémoire prévue par workload lorsqu'aucune taille n'est saisie (GiB)", // Settings tab
    "Memory and limits · {1} settings": "Mémoire et limites · {1} paramètres", // Settings tab
    "Memory that must always stay free for the system itself.": "Mémoire qui doit toujours rester libre pour le système lui-même.", // Settings tab
    "Higher: fewer slots fit. Lower: more slots fit but the machine can run short of memory.": "Plus haut : moins de slots conviennent. Plus bas : plus de slots conviennent, mais la machine peut manquer de mémoire.", // Settings tab
    "Pool {1} GiB, reserve {2}: at most {3} GiB can ever be used by workloads.": "Pool de {1} GiB, réserve {2} : au plus {3} GiB peuvent être utilisés par les workloads.", // Settings tab
    "Memory that must always stay free (GiB)": "Mémoire qui doit toujours rester libre (GiB)", // Settings tab
    "Memory kept free for models that are stopped now but will start again.": "Mémoire gardée libre pour les modèles arrêtés maintenant mais qui redémarreront.", // Settings tab
    "Higher: fewer slots proposed today, no surprise when the model returns.": "Plus haut : moins de slots proposés aujourd'hui, pas de surprise quand le modèle revient.", // Settings tab
    "A {1} GiB model is stopped but will return: set {2}.": "Un modèle de {1} GiB est arrêté mais reviendra : saisissez {2}.", // Settings tab
    "Memory held back for models that are stopped but will start again (GiB)": "Mémoire mise de côté pour les modèles arrêtés qui redémarreront (GiB)", // Settings tab
    "Smallest memory pool on which KslotFit may be installed and used.": "Plus petit pool de mémoire sur lequel KslotFit peut être installé et utilisé.", // Settings tab
    "Higher: small machines are refused. Lower: small machines are allowed.": "Plus haut : les petites machines sont refusées. Plus bas : les petites machines sont autorisées.", // Settings tab
    "Minimum {1} and the machine has {2}: preflight fails.": "Minimum {1} et la machine en a {2} : la vérification préalable échoue.", // Settings tab
    "Smallest memory pool on which KslotFit may be used (GiB)": "Plus petit pool de mémoire sur lequel KslotFit peut être utilisé (GiB)", // Settings tab
    "A split may fill memory only up to this share of the pool (the green zone).": "Un partage ne peut remplir la mémoire que jusqu'à cette part du pool (la zone verte).", // Settings tab
    "Lower: safer, fewer slots. Higher: more slots, less headroom.": "Plus bas : plus sûr, moins de slots. Plus haut : plus de slots, moins de marge.", // Settings tab
    "Pool {1} GiB, green {2}: workloads may use up to {3} GiB in total.": "Pool de {1} GiB, vert {2} : les workloads peuvent utiliser jusqu'à {3} GiB au total.", // Settings tab
    "A split may fill memory only up to this share of the pool (%)": "Un partage ne peut remplir la mémoire que jusqu'à cette part du pool (%)", // Settings tab
    "From this share of the pool the machine is in the red zone (warnings).": "À partir de cette part du pool, la machine est dans la zone rouge (avertissements).", // Settings tab
    "Lower: warnings come earlier. Higher: warnings come later.": "Plus bas : les avertissements arrivent plus tôt. Plus haut : ils arrivent plus tard.", // Settings tab
    "Red {1} on {2} GiB: {3} GiB in use shows red.": "Rouge {1} sur {2} GiB : {3} GiB utilisés s'affichent en rouge.", // Settings tab
    "From this share of the pool on the machine is in the red zone (%)": "À partir de cette part du pool, la machine est dans la zone rouge (%)", // Settings tab
    "Where the memory figure comes from: auto, unified or gpu.": "D'où vient la valeur de mémoire : auto, unified ou gpu.", // Settings tab
    "A wrong choice gives wrong free-memory numbers and wrong slot counts.": "Un mauvais choix donne de mauvaises valeurs de mémoire libre et de mauvais nombres de slots.", // Settings tab
    "Machines with unified memory share it between the CPU and the GPU: auto picks unified.": "Les machines à mémoire unifiée la partagent entre le CPU et le GPU : auto choisit unified.", // Settings tab
    "auto, unified (shared CPU and GPU pool) or gpu (GPU's own memory)": "auto, unified (pool partagé CPU et GPU) ou gpu (mémoire propre du GPU)", // Settings tab
    "Safety checks before a change · {1} settings": "Vérifications de sécurité avant une modification · {1} paramètres", // Settings tab
    "A real change is refused until one rollback rehearsal has passed on this machine.": "Une vraie modification est refusée tant qu'un essai à blanc de rollback n'a pas réussi sur cette machine.", // Settings tab
    "On: the first change must be a rehearsal (change, check, restore, check). Off: real changes are allowed without that proof.": "Activé : la première modification doit être un essai à blanc (modifier, vérifier, restaurer, vérifier). Désactivé : les vraies modifications sont permises sans cette preuve.", // Settings tab
    "On, nothing proven yet: the first Apply is a rehearsal and ends at the old slot number; after it passes, real changes work.": "Activé, rien de prouvé pour l'instant : le premier « Appliquer » est un essai à blanc et se termine au nombre de slots d'origine ; une fois réussi, les vraies modifications fonctionnent.", // Settings tab
    "Require a passed rollback rehearsal before a real change": "Exiger un essai à blanc de rollback réussi avant une vraie modification", // Settings tab
    "GPU compute below this percentage counts as idle.": "Un calcul GPU inférieur à ce pourcentage est considéré comme inactif.", // Settings tab
    "Higher: a busier GPU still counts as idle. Lower: stricter. Workloads that hold slots always count as load.": "Plus haut : un GPU plus occupé compte encore comme inactif. Plus bas : plus strict. Les workloads qui occupent des slots comptent toujours comme charge.", // Settings tab
    "{1}: a GPU at {2}% is idle, one at {3}% has load.": "{1} : un GPU à {2} % est inactif, un GPU à {3} % a de la charge.", // Settings tab
    "GPU compute below this share counts as idle (%)": "Un calcul GPU inférieur à cette part est considéré comme inactif (%)", // Settings tab
    "How many seconds the compute is sampled (one sample per second) before a change.": "Pendant combien de secondes le calcul est échantillonné (un échantillon par seconde) avant une modification.", // Settings tab
    "Longer: catches short bursts of work but delays the change. Shorter: faster, may miss a burst.": "Plus long : détecte les courtes rafales de travail mais retarde la modification. Plus court : plus rapide, peut manquer une rafale.", // Settings tab
    "{1}: the highest of {2} readings counts.": "{1} : la plus haute de {2} mesures compte.", // Settings tab
    "Seconds of compute sampling before a change (seconds)": "Secondes d'échantillonnage du calcul avant une modification (secondes)", // Settings tab
    "A change is refused when the disk that holds the backups has less free space than this.": "Une modification est refusée lorsque le disque contenant les sauvegardes a moins d'espace libre que cette valeur.", // Settings tab
    "Higher: stricter, refuses earlier. Lower: allows a change on a nearly full disk, where the backup could fail.": "Plus haut : plus strict, refuse plus tôt. Plus bas : autorise une modification sur un disque presque plein, où la sauvegarde pourrait échouer.", // Settings tab
    "{1}: with {2} MiB free, a change is refused.": "{1} : avec {2} MiB libres, une modification est refusée.", // Settings tab
    "Smallest free disk space for the backups, below it a change is refused (MiB)": "Plus petit espace disque libre pour les sauvegardes ; en dessous, une modification est refusée (MiB)", // Settings tab
    "After a change, write a note to the log when the node's replicas label still shows the old number.": "Après une modification, écrire une note dans le journal lorsque l'étiquette replicas du nœud affiche encore l'ancien nombre.", // Settings tab
    "On or off, the change itself is never failed because of the label: gpu-feature-discovery refreshes it later, not the device plugin.": "Activé ou non, la modification n'échoue jamais à cause de l'étiquette : gpu-feature-discovery la met à jour plus tard, pas le device plugin.", // Settings tab
    "Node offers {1} slots but the label says {2}: the log notes it and the change still succeeds.": "Le nœud offre {1} slots mais l'étiquette indique {2} : le journal le note et la modification réussit quand même.", // Settings tab
    "After a change, note in the log when the node's replicas label lags (never fails the change)": "Après une modification, noter dans le journal lorsque l'étiquette replicas du nœud est en retard (ne fait jamais échouer la modification)", // Settings tab
    "Waiting and timeouts · {1} settings": "Attentes et délais · {1} paramètres", // Settings tab
    "Wait after the device plugin restart before workloads are checked.": "Attente après le redémarrage du device plugin avant la vérification des workloads.", // Settings tab
    "Longer: slow workloads get time to settle. Shorter: faster, but may report false failures.": "Plus long : les workloads lents ont le temps de se stabiliser. Plus court : plus rapide, mais peut signaler de fausses défaillances.", // Settings tab
    "{1}: workloads are checked {2} seconds after the restart.": "{1} : les workloads sont vérifiés {2} secondes après le redémarrage.", // Settings tab
    "Wait after the restart before the workloads are checked (seconds)": "Attente après le redémarrage avant la vérification des workloads (secondes)", // Settings tab
    "Longest wait for one kubectl or nvidia-smi call.": "Attente maximale pour un appel à kubectl ou nvidia-smi.", // Settings tab
    "Shorter: a slow cluster looks broken. Longer: a hanging call blocks longer.": "Plus court : un cluster lent semble en panne. Plus long : un appel bloqué bloque plus longtemps.", // Settings tab
    "{1}: a call that takes {2} seconds is stopped.": "{1} : un appel qui dure {2} secondes est arrêté.", // Settings tab
    "Longest wait for one kubectl or nvidia-smi call (seconds)": "Attente maximale pour un appel à kubectl ou nvidia-smi (secondes)", // Settings tab
    "Longest wait for the device plugin restart to finish.": "Attente maximale de la fin du redémarrage du device plugin.", // Settings tab
    "Shorter: a slow restart counts as failed and rolls back. Longer: more patience.": "Plus court : un redémarrage lent compte comme un échec et revient en arrière. Plus long : plus de patience.", // Settings tab
    "{1}: waits up to {2} minutes.": "{1} : attend jusqu'à {2} minutes.", // Settings tab
    "Longest wait for the device plugin restart (seconds)": "Attente maximale du redémarrage du device plugin (secondes)", // Settings tab
    "How often this window reads the machine again.": "À quelle fréquence cette fenêtre relit la machine.", // Settings tab
    "Shorter: fresher numbers, more load. Longer: calmer. Used at the next start.": "Plus court : des nombres plus frais, plus de charge. Plus long : plus calme. Utilisé au prochain démarrage.", // Settings tab
    "{1}: numbers refresh every {2} seconds.": "{1} : les nombres sont actualisés toutes les {2} secondes.", // Settings tab
    "How often this window refreshes (seconds)": "Fréquence d'actualisation de cette fenêtre (secondes)", // Settings tab
    "Where things are in Kubernetes · {1} settings": "Où se trouvent les éléments dans Kubernetes · {1} paramètres", // Settings tab
    "Kubernetes namespace of the NVIDIA GPU Operator.": "Espace de noms Kubernetes du NVIDIA GPU Operator.", // Settings tab
    "A wrong name: KslotFit cannot find the ConfigMap or the device plugin.": "Un nom incorrect : KslotFit ne trouve ni la ConfigMap ni le device plugin.", // Settings tab
    "Default gpu-operator.": "Par défaut : gpu-operator.", // Settings tab
    "Namespace of the NVIDIA GPU Operator": "Espace de noms du NVIDIA GPU Operator", // Settings tab
    "Name of the time-slicing ConfigMap that holds the replica count.": "Nom de la ConfigMap de time-slicing qui contient le nombre de réplicas.", // Settings tab
    "A wrong name: reading fails, and a change would not be possible.": "Un nom incorrect : la lecture échoue et une modification serait impossible.", // Settings tab
    "Default time-slicing-config.": "Par défaut : time-slicing-config.", // Settings tab
    "Name of the time-slicing ConfigMap": "Nom de la ConfigMap de time-slicing", // Settings tab
    "Data key inside the ConfigMap that contains the replicas line.": "Clé de données dans la ConfigMap qui contient la ligne des réplicas.", // Settings tab
    "A wrong key: KslotFit finds no replicas line and refuses.": "Une clé incorrecte : KslotFit ne trouve pas la ligne des réplicas et refuse.", // Settings tab
    "Default any.": "Par défaut : any.", // Settings tab
    "Data key inside the ConfigMap": "Clé de données dans la ConfigMap", // Settings tab
    "Name of the device plugin DaemonSet that is restarted after a change.": "Nom du DaemonSet du device plugin qui est redémarré après une modification.", // Settings tab
    "A wrong name: the restart fails and the change is rolled back.": "Un nom incorrect : le redémarrage échoue et la modification est annulée.", // Settings tab
    "Default nvidia-device-plugin-daemonset.": "Par défaut : nvidia-device-plugin-daemonset.", // Settings tab
    "Name of the device plugin DaemonSet": "Nom du DaemonSet du device plugin", // Settings tab
    "Kubernetes resource name of one GPU slot.": "Nom de ressource Kubernetes d'un slot GPU.", // Settings tab
    "A wrong name: slots in use are counted as zero.": "Un nom incorrect : les slots utilisés sont comptés comme zéro.", // Settings tab
    "Default nvidia.com/gpu.": "Par défaut : nvidia.com/gpu.", // Settings tab
    "Kubernetes resource name of a GPU slot": "Nom de ressource Kubernetes d'un slot GPU", // Settings tab
    "Force load and low-memory alarm (with sound test) · {1} settings": "Chargement forcé et alarme de mémoire faible (avec test du son) · {1} paramètres", // Settings tab
    "Allow the red Force load button for a model that only the green limit refuses. The red limit and the reserve still hold.": "Autoriser le bouton rouge « Force load » pour un modèle que seule la limite verte refuse. La limite rouge et la réserve restent en vigueur.", // Settings tab
    "On: the button appears when the model fits under the ceiling. Off: it never appears.": "Activé : le bouton apparaît lorsque le modèle tient sous le plafond. Désactivé : il n'apparaît jamais.", // Settings tab
    "A model needs {1} GiB, green allows {2} GiB, the ceiling allows {3} GiB in use: the button appears.": "Un modèle a besoin de {1} GiB, le vert autorise {2} GiB, le plafond autorise {3} GiB utilisés : le bouton apparaît.", // Settings tab
    "Offer the red Force load button when only the green limit refuses a model": "Proposer le bouton rouge « Force load » lorsque seule la limite verte refuse un modèle", // Settings tab
    "Share of a model's need that Force load adds when it checks the ceiling. A real load used about {1} to {2} percent more than its memory setting says (measured with a 27B model).": "Part du besoin d'un modèle que « Force load » ajoute lors de la vérification du plafond. Un vrai chargement a utilisé environ {1} à {2} pour cent de plus que son réglage mémoire ne l'indique (mesuré avec un modèle 27B).", // Settings tab
    "Higher: safer, fewer models can be forced. Lower: more models can be forced, with less room for the real overhead. {1} trusts the setting.": "Plus haut : plus sûr, moins de modèles peuvent être forcés. Plus bas : plus de modèles peuvent être forcés, avec moins de place pour la surcharge réelle. {1} fait confiance au réglage.", // Settings tab
    "Need {1} GiB and overhead {2}: the check counts {3} GiB.": "Besoin de {1} GiB et surcharge de {2} : la vérification compte {3} GiB.", // Settings tab
    "Overhead (%) that Force load adds to a model's need when it checks the ceiling": "Surcharge (%) que « Force load » ajoute au besoin d'un modèle lors de la vérification du plafond", // Settings tab
    "The memory alarm beeps while a model loads or unloads and free memory is under the floor. The red band always shows.": "L'alarme mémoire émet un bip pendant le chargement ou le déchargement d'un modèle lorsque la mémoire libre est sous le seuil. La bande rouge s'affiche toujours.", // Settings tab
    "Off: red band only, no sound.": "Désactivé : bande rouge seulement, pas de son.", // Settings tab
    "On: beeps once a second until memory recovers or you press Acknowledge.": "Activé : émet un bip par seconde jusqu'à ce que la mémoire se rétablisse ou que vous appuyiez sur « Acquitter ».", // Settings tab
    "Beep with the memory alarm (the red band always shows)": "Bip avec l'alarme mémoire (la bande rouge s'affiche toujours)", // Settings tab
    "The alarm starts when less than this much memory is free while a model loads or unloads (also in the red zone). {1} switches the alarm off.": "L'alarme se déclenche lorsque moins de cette quantité de mémoire est libre pendant le chargement ou le déchargement d'un modèle (aussi dans la zone rouge). {1} désactive l'alarme.", // Settings tab
    "Higher: it warns earlier, with more false alarms. Lower: it warns later.": "Plus haut : il avertit plus tôt, avec plus de fausses alarmes. Plus bas : il avertit plus tard.", // Settings tab
    "Floor {1}: below {2} GiB free the band and the beeps start.": "Seuil {1} : sous {2} GiB libres, la bande et les bips démarrent.", // Settings tab
    "Memory alarm: less than this much free (GiB) while a model loads or unloads": "Alarme mémoire : moins que cette quantité libre (GiB) pendant le chargement ou le déchargement d'un modèle", // Settings tab
    "Names shown in the window · {1} settings": "Noms affichés dans la fenêtre · {1} paramètre", // Settings tab
    "Your own readable names for workloads, shown in the window. The real names are never changed.": "Vos propres noms lisibles pour les workloads, affichés dans la fenêtre. Les vrais noms ne sont jamais modifiés.", // Settings tab
    "Format: key=Name pairs separated by semicolons. The key is a namespace, or namespace/workload (the pod name without its random ending). A workload key wins over a namespace key. Letters, digits, spaces and - _ . ( ) only, up to {1} characters.": "Format : paires clé=Nom séparées par des points-virgules. La clé est un espace de noms, ou espace de noms/workload (le nom du pod sans sa terminaison aléatoire). Une clé de workload l'emporte sur une clé d'espace de noms. Uniquement lettres, chiffres, espaces et - _ . ( ), jusqu'à {1} caractères.", // Settings tab
    "my-namespace/my-cache=Cache service; other-namespace=Other app: the window shows Cache service and Other app instead of the long pod names. Empty: automatic short names.": "my-namespace/my-cache=Cache service; other-namespace=Other app : la fenêtre affiche Cache service et Other app à la place des longs noms de pods. Vide : noms courts automatiques.", // Settings tab
    "Own readable names for workloads (key=Name; key=Name)": "Noms lisibles personnalisés pour les workloads (clé=Nom ; clé=Nom)", // Settings tab
    "Window, backups, log and tools · {1} settings": "Fenêtre, sauvegardes, journal et outils · {1} paramètres", // Settings tab
    "Address and port of this window.": "Adresse et port de cette fenêtre.", // Settings tab
    "Used at the next start only. Keep a local-only address so only this machine can open the window.": "Utilisé uniquement au prochain démarrage. Gardez une adresse locale uniquement, afin que seule cette machine puisse ouvrir la fenêtre.", // Settings tab
    "Typed in the address bar of the browser on this machine, it opens this window.": "Saisie dans la barre d'adresse du navigateur de cette machine, elle ouvre cette fenêtre.", // Settings tab
    "Address of this window (used at the next start)": "Adresse de cette fenêtre (utilisée au prochain démarrage)", // Settings tab
    "Root-only folder where ConfigMap backups are written before a change.": "Dossier réservé à root où les sauvegardes de la ConfigMap sont écrites avant une modification.", // Settings tab
    "A new folder starts a new backup history; rollback only finds backups there.": "Un nouveau dossier démarre un nouvel historique de sauvegardes ; le retour arrière ne trouve que les sauvegardes qui s'y trouvent.", // Settings tab
    "Root-only folder for ConfigMap backups": "Dossier réservé à root pour les sauvegardes de la ConfigMap", // Settings tab
    "File with the timestamped log of every change.": "Fichier contenant le journal horodaté de chaque modification.", // Settings tab
    "A new path starts a new log; the old one stays where it is.": "Un nouveau chemin démarre un nouveau journal ; l'ancien reste où il est.", // Settings tab
    "Log file with timestamps": "Fichier journal horodaté", // Settings tab
    "The kubectl program KslotFit calls.": "Le programme kubectl que KslotFit appelle.", // Settings tab
    "A wrong path: every cluster call fails.": "Un chemin incorrect : tous les appels au cluster échouent.", // Settings tab
    "kubectl program to call": "Programme kubectl à appeler", // Settings tab
    "The nvidia-smi program KslotFit calls.": "Le programme nvidia-smi que KslotFit appelle.", // Settings tab
    "A wrong path: no GPU memory or compute figures.": "Un chemin incorrect : aucune valeur de mémoire ou de calcul GPU.", // Settings tab
    "nvidia-smi program to call": "Programme nvidia-smi à appeler", // Settings tab
    "vLLM models · {1} settings": "Modèles vLLM · {1} paramètres", // Settings tab
    "Other · {1} settings": "Autres · {1} paramètre", // Settings tab
    "Normal users (view only) · {1} settings": "Utilisateurs normaux (lecture seule) · {1} paramètres", // Settings tab
    "The kubeconfig file of the read-only account that a normal user reads the cluster with. A leading ~ is the home folder of that user. Empty: no read-only account.": "Le fichier kubeconfig du compte en lecture seule avec lequel un utilisateur normal lit le cluster. Un ~ initial désigne le dossier personnel de cet utilisateur. Vide : pas de compte en lecture seule.", // Settings tab
    "A wrong path: a normal user sees only the GPU figures, and the banner says so. The administrator is not affected.": "Un chemin incorrect : un utilisateur normal ne voit que les valeurs GPU, et la bannière le dit. L'administrateur n'est pas concerné.", // Settings tab
    "~/.config/kslotfit/view.kubeconfig is read from the home folder of whoever opens the window.": "~/.config/kslotfit/view.kubeconfig est lu depuis le dossier personnel de la personne qui ouvre la fenêtre.", // Settings tab
    "Kubeconfig file of the read-only account for normal users (~ = their home folder; empty = none)": "Fichier kubeconfig du compte en lecture seule pour les utilisateurs normaux (~ = leur dossier personnel ; vide = aucun)", // Settings tab
    "The group that may read the log file. The log folder and file are given to it at install and at every change. Empty: only root can read the log.": "Le groupe autorisé à lire le fichier journal. Le dossier et le fichier du journal lui sont attribués à l'installation et à chaque modification. Vide : seul root peut lire le journal.", // Settings tab
    "A group that does not exist: the log stays readable by root only, and the install says so. Users must be members of the group (and sign in again) to read the log.": "Un groupe qui n'existe pas : le journal reste lisible par root uniquement, et l'installation le signale. Les utilisateurs doivent être membres du groupe (et se reconnecter) pour lire le journal.", // Settings tab
    "kslotfit: members of the group kslotfit can open the Log in this window.": "kslotfit : les membres du groupe kslotfit peuvent ouvrir le journal dans cette fenêtre.", // Settings tab
    "Group that may read the log (empty = root only)": "Groupe autorisé à lire le journal (vide = root uniquement)", // Settings tab
    "Save settings": "Enregistrer les paramètres", // Settings tab
    "NOW": "ACTUEL", // Apply tab, dialogs, About
    "{1} slots": "{1} slots", // Apply tab, dialogs, About
    "{1} in use, {2} empty": "{1} utilisé, {2} vide", // Apply tab, dialogs, About
    "KslotFit ADVISES": "KslotFit RECOMMANDE", // Apply tab, dialogs, About
    "How KslotFit worked out its advice (live figures)": "Comment KslotFit a calculé sa recommandation (valeurs en direct)", // Apply tab, dialogs, About
    ": pool − available": ": pool − disponible", // Apply tab, dialogs, About
    ": available − reserve − held back": ": disponible − réserve − mis de côté", // Apply tab, dialogs, About
    ": green limit × pool − in use − held back": ": limite verte × pool − utilisé − mis de côté", // Apply tab, dialogs, About
    ": smaller of Room A and Room B": ": la plus petite des marges A et B", // Apply tab, dialogs, About
    "smaller of {1} and {2} →": "la plus petite de {1} et {2} →", // Apply tab, dialogs, About
    ": fill the free memory with the planned sizes, each plus a {1} GiB margin": ": remplir la mémoire libre avec les tailles prévues, chacune plus une marge de {1} GiB", // Apply tab, dialogs, About
    "{1} GiB; default {2} GiB each →": "{1} GiB ; {2} GiB par défaut chacun →", // Apply tab, dialogs, About
    ": slots in use + extra workloads": ": slots utilisés + workloads supplémentaires", // Apply tab, dialogs, About
    ": smaller of slots that fit and the ceiling in use": ": la plus petite des valeurs : slots possibles et plafond utilisé", // Apply tab, dialogs, About
    "memory allows {1}, the ceiling is {2}": "la mémoire autorise {1}, le plafond est {2}", // Apply tab, dialogs, About
    "APPLY WOULD (your number)": "APPLIQUER FERAIT (votre nombre)", // Apply tab, dialogs, About
    "Add {1} slots": "Ajouter {1} slots", // Apply tab, dialogs, About
    "Remove {1} slots": "Retirer {1} slots", // Apply tab, dialogs, About
    "{1} → {2} slots": "{1} → {2} slots", // Apply tab, dialogs, About
    "Step {1} of {2} · Read the risks": "Étape {1} sur {2} · Lire les risques", // Apply tab, dialogs, About
    "A change restarts the NVIDIA device plugin. Use a maintenance window.": "Une modification redémarre le device plugin NVIDIA. Utilisez une fenêtre de maintenance.", // Apply tab, dialogs, About
    "There is no memory or fault isolation between slots.": "Il n'y a aucune isolation de la mémoire ni des pannes entre les slots.", // Apply tab, dialogs, About
    "More slots do not give more compute.": "Plus de slots ne donnent pas plus de calcul.", // Apply tab, dialogs, About
    "KslotFit saves a backup first and rolls back by itself when a check fails.": "KslotFit fait d'abord une sauvegarde et revient en arrière tout seul lorsqu'une vérification échoue.", // Apply tab, dialogs, About
    "Step {1} of {2} · Cut the load on the GPU": "Étape {1} sur {2} · Supprimer la charge sur le GPU", // Apply tab, dialogs, About
    "✖ load present": "✖ charge présente", // Apply tab, dialogs, About
    "✔ GPU idle": "✔ GPU inactif", // Apply tab, dialogs, About
    "{1} GPU workload(s) are running or waiting: m/vllm": "{1} workload(s) GPU en cours ou en attente : m/vllm", // Apply tab, dialogs, About
    "m/vllm (Running)": "m/vllm (En cours)", // Apply tab, dialogs, About
    "Cut the load first: stop the models that use the GPU (for example scale their deployments to {1}). This page checks again by itself every few seconds and the step turns green when the GPU is idle. A restart of the device plugin has not killed running workloads in tests, but running work is at risk, and a model that is busy loading can run out of memory.": "Supprimez d'abord la charge : arrêtez les modèles qui utilisent le GPU (par exemple en ramenant leurs déploiements à {1}). Cette page vérifie à nouveau d'elle-même toutes les quelques secondes et l'étape devient verte lorsque le GPU est inactif. Un redémarrage du device plugin n'a pas arrêté de workloads en cours lors des tests, mais le travail en cours est à risque, et un modèle en cours de chargement peut manquer de mémoire.", // Apply tab, dialogs, About
    "I accept the loss": "J'accepte la perte", // Apply tab, dialogs, About
    "Confirms that you could not cut the load and accept that the running GPU work may be interrupted.": "Confirme que vous n'avez pas pu supprimer la charge et que vous acceptez que le travail GPU en cours soit interrompu.", // Apply tab, dialogs, About
    "Without it, Apply and Rollback stay blocked while the GPU has load. The acceptance is written to the log.": "Sans cela, Appliquer et Rollback restent bloqués tant que le GPU a de la charge. L'acceptation est écrite dans le journal.", // Apply tab, dialogs, About
    "Two models are loaded and you tick it: the change may interrupt requests they are serving.": "Deux modèles sont chargés et vous cochez la case : la modification peut interrompre les requêtes qu'ils traitent.", // Apply tab, dialogs, About
    "Only if you cannot cut the load: the workloads above may be interrupted by this change": "Seulement si vous ne pouvez pas supprimer la charge : les workloads ci-dessus peuvent être interrompus par cette modification", // Apply tab, dialogs, About
    "Step {1} of {2} · Choose the change": "Étape {1} sur {2} · Choisir la modification", // Apply tab, dialogs, About
    "Wanted slots (starts at the advice)": "Slots souhaités (part de la recommandation)", // Apply tab, dialogs, About
    "The number of GPU slots (replicas) you want after the change.": "Le nombre de slots GPU (réplicas) que vous souhaitez après la modification.", // Apply tab, dialogs, About
    "Higher: more workloads can share the GPU, less memory headroom. Lower: fewer workloads fit. Never below the slots in use.": "Plus haut : plus de workloads peuvent partager le GPU, moins de marge de mémoire. Plus bas : moins de workloads conviennent. Jamais en dessous des slots utilisés.", // Apply tab, dialogs, About
    "{1} now, {2} wanted: the device plugin restarts and offers {3} slots.": "{1} actuellement, {2} souhaités : le device plugin redémarre et offre {3} slots.", // Apply tab, dialogs, About
    "memory fits {1}, ceiling {2}, in use {3}": "la mémoire permet {1}, plafond {2}, utilisés {3}", // Apply tab, dialogs, About
    "Rollback rehearsal": "Essai à blanc de rollback", // Apply tab, dialogs, About
    "Apply the change, check it, then undo it on purpose to prove rollback works.": "Appliquer la modification, la vérifier, puis l'annuler volontairement pour prouver que le retour arrière fonctionne.", // Apply tab, dialogs, About
    "On: the change is not kept, but the rollback is proven (two restarts). Off: the change stays.": "Activé : la modification n'est pas conservée, mais le retour arrière est prouvé (deux redémarrages). Désactivé : la modification reste.", // Apply tab, dialogs, About
    "On with {1}: slots go {2}, {3}, back to {4} and the log shows rollback worked.": "Activé avec {1} : les slots passent de {2} à {3}, puis reviennent à {4}, et le journal montre que le retour arrière a fonctionné.", // Apply tab, dialogs, About
    "On: apply, check, then undo on purpose to prove that rollback works (the change is NOT kept). Switch off to keep the change.": "Activé : appliquer, vérifier, puis annuler volontairement pour prouver que le retour arrière fonctionne (la modification n'est PAS conservée). Désactivez pour conserver la modification.", // Apply tab, dialogs, About
    "Backup check: no backup yet. Every change saves one and reads it back first; a backup that cannot be restored stops the change before the cluster is touched.": "Vérification de la sauvegarde : pas encore de sauvegarde. Chaque modification en enregistre une et la relit d'abord ; une sauvegarde impossible à restaurer arrête la modification avant que le cluster soit touché.", // Apply tab, dialogs, About
    "Rollback proof is not required (setting requireRollbackProof is off).": "La preuve de retour arrière n'est pas exigée (le paramètre requireRollbackProof est désactivé).", // Apply tab, dialogs, About
    "Step {1} of {2} · Apply": "Étape {1} sur {2} · Appliquer", // Apply tab, dialogs, About
    "step {1}: cut the load first (or accept the loss)": "étape {1} : supprimez d'abord la charge (ou acceptez la perte)", // Apply tab, dialogs, About
    "Type 'apply' to confirm": "Saisissez 'apply' pour confirmer", // Apply tab, dialogs, About
    "The word that confirms the change.": "Le mot qui confirme la modification.", // Apply tab, dialogs, About
    "Without the exact word the Confirm button stays disabled. The box appears only after you press Apply for a real change.": "Sans le mot exact, le bouton de confirmation reste désactivé. La zone n'apparaît qu'après avoir appuyé sur « Appliquer » pour une vraie modification.", // Apply tab, dialogs, About
    "Press Apply, type apply, press Confirm and apply.": "Appuyez sur Appliquer, saisissez apply, appuyez sur Confirmer et appliquer.", // Apply tab, dialogs, About
    "Nothing happens without this word": "Rien ne se passe sans ce mot", // Apply tab, dialogs, About
    "Cancel": "Annuler", // Apply tab, dialogs, About
    "Confirm and apply": "Confirmer et appliquer", // Apply tab, dialogs, About
    "Step {1} of {2} · Check the result": "Étape {1} sur {2} · Vérifier le résultat", // Apply tab, dialogs, About
    "nothing was changed": "rien n'a été modifié", // Apply tab, dialogs, About
    "Undo · restore the newest backup": "Annuler · restaurer la sauvegarde la plus récente", // Apply tab, dialogs, About
    "KslotFit saves a backup by itself before every change. You do not have to do anything.": "KslotFit fait lui-même une sauvegarde avant chaque modification. Vous n'avez rien à faire.", // Apply tab, dialogs, About
    "Where: {path} (a folder that only root can read).": "Emplacement : {path} (un dossier que seul root peut lire).", // Apply tab, dialogs, About
    "No backup yet. Undo becomes available right after the first change, because the backup is taken just before it.": "Pas encore de sauvegarde. « Annuler » devient disponible juste après la première modification, car la sauvegarde est faite juste avant.", // Apply tab, dialogs, About
    "Space: one backup is about {1} KiB. Free on that disk: {2} GiB (enough).": "Espace : une sauvegarde fait environ {1} KiB. Libre sur ce disque : {2} GiB (suffisant).", // Apply tab, dialogs, About
    "What Undo does: it puts back the slot number from the newest backup (the number before your last change) and restarts the device plugin. It goes one step back. Older backups stay in the folder; KslotFit never deletes them. Undo does not make a new backup of its own.": "Ce que fait « Annuler » : il remet le nombre de slots de la sauvegarde la plus récente (le nombre d'avant votre dernière modification) et redémarre le device plugin. Il recule d'un pas. Les sauvegardes plus anciennes restent dans le dossier ; KslotFit ne les supprime jamais. « Annuler » ne fait pas de nouvelle sauvegarde.", // Apply tab, dialogs, About
    "no backup yet: nothing to roll back": "pas encore de sauvegarde : rien à restaurer", // Apply tab, dialogs, About
    "Rollback": "Rollback", // Apply tab, dialogs, About
    "Type 'rollback' to confirm": "Saisissez 'rollback' pour confirmer", // Apply tab, dialogs, About
    "The word that confirms a rollback.": "Le mot qui confirme un rollback.", // Apply tab, dialogs, About
    "Without the exact word the Confirm button stays disabled. The box appears only after you press Rollback and only if a backup exists.": "Sans le mot exact, le bouton de confirmation reste désactivé. La zone n'apparaît qu'après avoir appuyé sur « Rollback » et seulement si une sauvegarde existe.", // Apply tab, dialogs, About
    "Press Rollback, type rollback, press Confirm and roll back.": "Appuyez sur Rollback, saisissez rollback, appuyez sur Confirmer et revenir en arrière.", // Apply tab, dialogs, About
    "Puts the last saved ConfigMap back and restarts the device plugin (the load check of step {1} applies here too)": "Remet la dernière ConfigMap enregistrée et redémarre le device plugin (la vérification de charge de l'étape {1} s'applique ici aussi)", // Apply tab, dialogs, About
    "Confirm and roll back": "Confirmer et revenir en arrière", // Apply tab, dialogs, About
    "Install KslotFit - please read everything first": "Installer KslotFit – veuillez tout lire d'abord", // Apply tab, dialogs, About
    "Machine check": "Vérification de la machine", // Apply tab, dialogs, About
    "Type": "Saisissez", // Apply tab, dialogs, About
    "install": "install", // Apply tab, dialogs, About
    "to continue": "pour continuer", // Apply tab, dialogs, About
    "OK": "OK", // Apply tab, dialogs, About
    "Confirm settings change": "Confirmer la modification des paramètres", // Apply tab, dialogs, About
    "Model to load into this slot": "Modèle à charger dans ce slot", // Apply tab, dialogs, About
    "Stop vLLM": "Arrêter vLLM", // Apply tab, dialogs, About
    "Leave the vLLMs running": "Laisser les vLLM en cours d'exécution", // Apply tab, dialogs, About
    "and close only KslotFit": "et fermer seulement KslotFit", // Apply tab, dialogs, About
    "Unload vLLMs": "Décharger les vLLM", // Apply tab, dialogs, About
    "(choose below), then close KslotFit": "(choisissez ci-dessous), puis fermer KslotFit", // Apply tab, dialogs, About
    "No vLLM is running now, so there is nothing to unload.": "Aucun vLLM n'est en cours d'exécution, il n'y a donc rien à décharger.", // Apply tab, dialogs, About
    "Choose the models to unload. Their memory is given back. Requests that are being answered are cut off.": "Choisissez les modèles à décharger. Leur mémoire est restituée. Les requêtes en cours de traitement sont interrompues.", // Apply tab, dialogs, About
    "Select all (unload all models)": "Tout sélectionner (décharger tous les modèles)", // Apply tab, dialogs, About
    "Close the window afterwards (only when every chosen model has stopped)": "Fermer la fenêtre ensuite (seulement lorsque chaque modèle choisi est arrêté)", // Apply tab, dialogs, About
    "unload": "unload", // Apply tab, dialogs, About
    "To start KslotFit again: use the desktop icon, or run": "Pour relancer KslotFit : utilisez l'icône du bureau, ou exécutez", // Apply tab, dialogs, About
    "sudo kslotfit gui": "sudo kslotfit gui", // Apply tab, dialogs, About
    "in a terminal. Running models and the slots stay as they are unless you chose to unload them.": "dans un terminal. Les modèles en cours et les slots restent tels quels, sauf si vous avez choisi de les décharger.", // Apply tab, dialogs, About
    "This window": "Cette fenêtre", // Apply tab, dialogs, About
    "Version": "Version", // Apply tab, dialogs, About
    "Who is looking": "Qui consulte", // Apply tab, dialogs, About
    "administrator: changes possible": "administrateur : modifications possibles", // Apply tab, dialogs, About
    "Administrator mode.": "Mode administrateur.", // Apply tab, dialogs, About
    "Install, Settings and Apply/Rollback are possible. Each change still asks for a typed word first.": "L'installation, les paramètres et Appliquer/Rollback sont possibles. Chaque modification demande encore d'abord un mot saisi.", // Apply tab, dialogs, About
    "Installed": "Installé", // Apply tab, dialogs, About
    "Yes. The install step was done: the settings file exists ({path}). This does not say whether the window is running; you are looking at it, so it is.": "Oui. L'étape d'installation a été faite : le fichier de paramètres existe ({path}). Cela ne dit pas si la fenêtre est en cours d'exécution ; vous la regardez, donc oui.", // Apply tab, dialogs, About
    "What it does": "Ce qu'il fait", // Apply tab, dialogs, About
    "KslotFit sets how many GPU time-slicing slots the NVIDIA GPU offers to K3s pods, worked out from the real memory. It checks the impact first, saves a backup and rolls back by itself when a check fails.": "KslotFit définit combien de slots de time-slicing le GPU NVIDIA offre aux pods K3s, calculés à partir de la mémoire réelle. Il vérifie d'abord l'impact, fait une sauvegarde et revient en arrière tout seul lorsqu'une vérification échoue.", // Apply tab, dialogs, About
    "What it does not do": "Ce qu'il ne fait pas", // Apply tab, dialogs, About
    "The size of a slot is a plan: it is not a memory limit, and nothing stops a pod from using more.": "La taille d'un slot est un plan : ce n'est pas une limite de mémoire, et rien n'empêche un pod d'en utiliser davantage.", // Apply tab, dialogs, About
    "There is no memory or fault isolation between slots, and more slots do not give more compute.": "Il n'y a aucune isolation de la mémoire ni des pannes entre les slots, et plus de slots ne donnent pas plus de calcul.", // Apply tab, dialogs, About
    "It manages K3s pods only.": "Il ne gère que des pods K3s.", // Apply tab, dialogs, About
    "Close": "Fermer", // Apply tab, dialogs, About
    "Open KslotFit from its icon": "Ouvrez KslotFit depuis son icône", // Apply tab, dialogs, About
    "Open KslotFit from its icon (application menu or desktop). The icon opens this window with its key.": "Ouvrez KslotFit depuis son icône (menu des applications ou bureau). L'icône ouvre cette fenêtre avec sa clé.", // Apply tab, dialogs, About
    "If you started it in a terminal, open the address that the terminal printed, including the part after the # sign.": "Si vous l'avez lancé dans un terminal, ouvrez l'adresse affichée par le terminal, y compris la partie après le signe #.", // Apply tab, dialogs, About
    "You are the administrator: you can install, save settings, apply, load and unload.": "Vous êtes l'administrateur : vous pouvez installer, enregistrer les paramètres, appliquer, charger et décharger.", // Apply tab, dialogs, About
    "Source: the GPU driver (nvidia-smi)": "Source : le pilote GPU (nvidia-smi)", // Apply tab, dialogs, About
    "Source: the cluster (Kubernetes) for the pods, the GPU driver for compute and memory": "Source : le cluster (Kubernetes) pour les pods, le pilote GPU pour le calcul et la mémoire", // Apply tab, dialogs, About
    "Source: the cluster (Kubernetes) and the GPU driver, combined with your settings": "Source : le cluster (Kubernetes) et le pilote GPU, combinés avec vos paramètres", // Apply tab, dialogs, About
    "Slots held by running workloads, out of the slots set in K3s now.": "Slots occupés par des workloads en cours, parmi les slots actuellement réglés dans K3s.", // Apply tab, dialogs, About
    "Share of the memory pool in use now. Green below the green limit, red from the red limit.": "Part du pool de mémoire utilisée actuellement. Vert sous la limite verte, rouge à partir de la limite rouge.", // Apply tab, dialogs, About
    "Memory a new workload can use without leaving the green zone or touching the reserve.": "Mémoire qu'un nouveau workload peut utiliser sans quitter la zone verte ni toucher à la réserve.", // Apply tab, dialogs, About
    "Free memory filled with your planned sizes (each plus a {1} GiB margin); the last slot is the rest. Without sizes: free memory divided by perPodGiB + margin.": "Mémoire libre remplie avec vos tailles prévues (chacune plus une marge de {1} GiB) ; le dernier slot est le reste. Sans tailles : mémoire libre divisée par perPodGiB + marge.", // Apply tab, dialogs, About
    "Slots in use plus the extra workloads that fit, never above the hard maximum.": "Slots utilisés plus les workloads supplémentaires possibles, jamais au-dessus du maximum strict.", // Apply tab, dialogs, About
    "The number KslotFit would set: what memory allows, but never above your cap (when you typed one).": "Le nombre que KslotFit réglerait : ce que la mémoire permet, mais jamais au-dessus de votre plafond (si vous en avez saisi un).", // Apply tab, dialogs, About
    "GPU workloads: {1} GiB": "Workloads GPU : {1} GiB", // Apply tab, dialogs, About
    "other programs: {1} GiB": "autres programmes : {1} GiB", // Apply tab, dialogs, About
    "reserve + held back: {1} GiB": "réserve + mis de côté : {1} GiB", // Apply tab, dialogs, About
    "free after reserve (Room A): {1} GiB": "libre après réserve (marge A) : {1} GiB", // Apply tab, dialogs, About
    "Full name: m/vllm": "Nom complet : m/vllm", // Apply tab, dialogs, About
    "Edit this setting": "Modifier ce paramètre", // Apply tab, dialogs, About
    "click the red pen to edit": "cliquez sur le crayon rouge pour modifier", // Apply tab, dialogs, About
    "Edit this value": "Modifier cette valeur", // Apply tab, dialogs, About
    "type: apply": "saisir : apply", // Apply tab, dialogs, About
    "type: rollback": "saisir : rollback", // Apply tab, dialogs, About
    "type: install": "saisir : install", // Apply tab, dialogs, About
    "type: change": "saisir : change", // Apply tab, dialogs, About
    "type: unload": "saisir : unload", // Apply tab, dialogs, About
    "type: load": "saisir : load", // Apply tab, dialogs, About
    "type: force": "saisir : force", // Apply tab, dialogs, About
    "kubectl, or /usr/local/bin/kubectl.": "kubectl, ou /usr/local/bin/kubectl.", // examples and log notes
    "nvidia-smi, or /usr/bin/nvidia-smi.": "nvidia-smi, ou /usr/bin/nvidia-smi.", // examples and log notes
    "KslotFit Help": "Aide de KslotFit", // Help page
    "Click a topic to open a diagram of what happens, step by step. The topics follow the order in which you use KslotFit: set it up first, then use it every day, then change and undo things.": "Cliquez sur un sujet pour ouvrir un schéma de ce qui se passe, étape par étape. Les sujets suivent l'ordre dans lequel vous utilisez KslotFit : d'abord l'installer, puis l'utiliser chaque jour, puis modifier et annuler.", // Help page
    "Install KslotFit (first time only)": "Installer KslotFit (première fois seulement)", // Help page
    "Installing puts KslotFit in its usual place and writes its settings file. It never changes your K3s cluster or your GPU slots. Only an administrator (sudo) can install. A machine below the minimum requirements is refused.": "L'installation place KslotFit à son emplacement habituel et écrit son fichier de paramètres. Elle ne modifie jamais votre cluster K3s ni vos slots GPU. Seul un administrateur (sudo) peut installer. Une machine sous les exigences minimales est refusée.", // Help page
    "You": "Vous", // Help page
    "This computer": "Cet ordinateur", // Help page
    "GPU and K3s": "GPU et K3s", // Help page
    "Settings file": "Fichier de paramètres", // Help page
    "K3s ConfigMap": "ConfigMap K3s", // Help page
    "NVIDIA device plugin": "Device plugin NVIDIA", // Help page
    "K3s cluster": "Cluster K3s", // Help page
    "vLLM model": "Modèle vLLM", // Help page
    "Normal user": "Utilisateur normal", // Help page
    "Open the window for the first time: sudo ./kslotfit gui": "Ouvrez la fenêtre pour la première fois : sudo ./kslotfit gui", // Help page
    "Shows the install dialog: what to know first, then a machine check.": "Affiche la boîte d'installation : d'abord ce qu'il faut savoir, puis une vérification de la machine.", // Help page
    "Answers the machine check. Nothing is changed by checking.": "Répond à la vérification de la machine. Vérifier ne modifie rien.", // Help page
    "Read everything, type install and click OK.": "Lisez tout, saisissez install et cliquez sur OK.", // Help page
    "Writes the settings file (only if none exists), makes the backup and log folders, and shares the log with the group kslotfit when that group exists.": "Écrit le fichier de paramètres (seulement s'il n'en existe pas), crée les dossiers de sauvegarde et de journal et partage le journal avec le groupe kslotfit si ce groupe existe.", // Help page
    "Copies itself to /usr/local/bin and adds the icon and menu entry.": "Se copie dans /usr/local/bin et ajoute l'icône et l'entrée de menu.", // Help page
    "Now holds the settings file, the folders, the program and the icon.": "Contient maintenant le fichier de paramètres, les dossiers, le programme et l'icône.", // Help page
    "From now on open KslotFit with its icon, or: sudo kslotfit gui": "Désormais, ouvrez KslotFit avec son icône, ou : sudo kslotfit gui", // Help page
    "Afterwards:": "Ensuite :", // Help page
    "the About page says Installed (it means that the settings file exists). Nothing in K3s was touched. Installing does not create the read-only account that lets normal users see the cluster facts: an administrator does that once (topic {1}).": "la page À propos indique Installé (cela signifie que le fichier de paramètres existe). Rien n'a été touché dans K3s. L'installation ne crée pas le compte en lecture seule qui permet aux utilisateurs normaux de voir les faits du cluster : un administrateur le fait une seule fois (sujet {1}).", // Help page
    "Open the window (every day)": "Ouvrir la fenêtre (chaque jour)", // Help page
    "The window only answers on this computer. The administrator (sudo) can change things. A normal user can look but cannot change anything. With the read-only account (topic {1}) a normal user sees the same facts as the administrator; without it only the GPU figures. Every start makes a new key for the window. The KslotFit icon opens the window with that key, so open it from the icon. A bookmark of the plain address shows a notice that tells you to do that. If you start the window in a terminal, the terminal prints the address with the key after the # sign.": "La fenêtre ne répond que sur cet ordinateur. L'administrateur (sudo) peut modifier des choses. Un utilisateur normal peut regarder mais ne peut rien modifier. Avec le compte en lecture seule (sujet {1}), un utilisateur normal voit les mêmes faits que l'administrateur ; sans lui, seulement les valeurs GPU. Chaque démarrage crée une nouvelle clé pour la fenêtre. L'icône KslotFit ouvre la fenêtre avec cette clé : ouvrez-la donc depuis l'icône. Un favori de l'adresse simple affiche un avis qui vous dit de le faire. Si vous lancez la fenêtre dans un terminal, le terminal affiche l'adresse avec la clé après le signe #.", // Help page
    "Open the KslotFit icon, or run: sudo kslotfit gui": "Ouvrez l'icône KslotFit, ou exécutez : sudo kslotfit gui", // Help page
    "Starts a window that only this computer can reach and opens your browser.": "Démarre une fenêtre que seul cet ordinateur peut atteindre et ouvre votre navigateur.", // Help page
    "Every few seconds it asks for memory, slots and running workloads.": "Toutes les quelques secondes, il demande la mémoire, les slots et les workloads en cours.", // Help page
    "Answers with the live numbers. Asking changes nothing.": "Répond avec les valeurs en direct. Demander ne modifie rien.", // Help page
    "Look at the yellow tag under the name (ADMINISTRATOR or NORMAL USER) and at the banner under the top bar: it says where the facts come from and when they were read. The About page holds the version, the role in words and the installation state.": "Regardez l'étiquette jaune sous le nom (ADMINISTRATEUR ou UTILISATEUR NORMAL) et la bannière sous la barre du haut : elle indique d'où viennent les faits et quand ils ont été lus. La page À propos contient la version, le rôle en toutes lettres et l'état d'installation.", // Help page
    "Then look at the Performance tab.": "Regardez ensuite l'onglet Performance.", // Help page
    "Open the section Slots and budget: click its line, or click ▼ Expand all at the top. It is closed at the start; afterwards KslotFit remembers what you opened.": "Ouvrez la section Slots et budget : cliquez sur sa ligne, ou sur « ▼ Tout ouvrir » en haut. Elle est fermée au début ; ensuite, KslotFit retient ce que vous avez ouvert.", // Help page
    "Shows a tag beside each setting: Type to check, Immediate change or Locked here. The yellow button When to use Apply explains them.": "Affiche une étiquette à côté de chaque paramètre : « Saisir pour vérifier », « Modification immédiate » ou « Verrouillé ici ». Le bouton jaune « Quand utiliser Appliquer » les explique.", // Help page
    "Tells you when Apply is needed: a red box in Settings with the button Go to Apply, and an amber dot on the Apply tab.": "Vous dit quand Appliquer est nécessaire : un cadre rouge dans Paramètres avec le bouton « Aller à Appliquer », et un point jaune sur l'onglet Appliquer.", // Help page
    "Two kinds of undo:": "Deux façons d'annuler :", // Help page
    "Undo last settings change puts your saved settings back. Rollback (topic {1}) puts the number of slots in the cluster back.": "« Annuler la dernière modification des paramètres » remet vos paramètres enregistrés. Le rollback (sujet {1}) remet le nombre de slots dans le cluster.", // Help page
    "if the tag says normal user and you need to change something, close the window and open it again with the icon and administrator rights. If the banner says that no read-only account was found, ask your administrator to follow topic {1}.": "si l'étiquette indique utilisateur normal et que vous devez modifier quelque chose, fermez la fenêtre et rouvrez-la avec l'icône et les droits d'administrateur. Si la bannière indique qu'aucun compte en lecture seule n'a été trouvé, demandez à votre administrateur de suivre le sujet {1}.", // Help page
    "Read the Performance tab": "Lire l'onglet Performance", // Help page
    "This tab only shows; it changes nothing. It looks the same for the administrator and for a normal user with the read-only account. Hold the pointer over a heading to see where its figures come from: the GPU driver or the cluster. Read the six numbered cards from {1} to {2}, then the Slot plan table. The red words under each card name the setting behind that number.": "Cet onglet affiche seulement ; il ne modifie rien. Il est identique pour l'administrateur et pour un utilisateur normal avec le compte en lecture seule. Placez le pointeur sur un titre pour voir d'où viennent ses valeurs : le pilote GPU ou le cluster. Lisez les six cartes numérotées de {1} à {2}, puis le tableau Plan des slots. Les mots rouges sous chaque carte nomment le paramètre derrière ce nombre.", // Help page
    "First read the banner under the top bar. It names the source of the facts (the cluster with the administrator login, the read-only account, or only the GPU driver) and the time they were read.": "Lisez d'abord la bannière sous la barre du haut. Elle nomme la source des faits (le cluster avec la connexion administrateur, le compte en lecture seule, ou seulement le pilote GPU) et l'heure à laquelle ils ont été lus.", // Help page
    "Asks for memory in use, the slots and the workloads.": "Demande la mémoire utilisée, les slots et les workloads.", // Help page
    "Answers with the live numbers.": "Répond avec les valeurs en direct.", // Help page
    "Works out the free memory: the smaller of the reserve rule and the green zone rule.": "Calcule la mémoire libre : la plus petite valeur entre la règle de réserve et la règle de la zone verte.", // Help page
    "Fills that memory with your planned sizes and draws the Slot plan table.": "Remplit cette mémoire avec vos tailles prévues et dessine le tableau Plan des slots.", // Help page
    "Read cards {1} to {2}, then the Slot plan. A green row has a model that fits.": "Lisez les cartes {1} à {2}, puis le Plan des slots. Une ligne verte a un modèle qui convient.", // Help page
    "A yellow No slot row means a model is bigger than every slot: see topic {1}.": "Une ligne jaune Aucun slot signifie qu'un modèle est plus grand que chaque slot : voir le sujet {1}.", // Help page
    "if you want other slot sizes, go to topic {1}. If you want more slots, go to topic {2}.": "si vous voulez d'autres tailles de slots, allez au sujet {1}. Si vous voulez plus de slots, allez au sujet {2}.", // Help page
    "Plan the slot sizes (Settings)": "Planifier les tailles de slots (Paramètres)", // Help page
    "Settings say how memory is planned across the slots. Saving settings never touches the cluster. The last slot is always the rest of the free memory and is calculated, never typed. Only the administrator can save: a normal user sees the settings but cannot save them. Seven settings are locked in the window and can only be changed in the settings file by the administrator: language, and the six that KslotFit uses as root (listenAddress, backupDir, logFile, kubectlPath, nvidiaSmiPath and vllmLockFile). The section Normal users (view only) holds two settings: viewKubeconfig (the file of the read-only account) and logGroup (the group that may read the log).": "Les paramètres indiquent comment la mémoire est planifiée entre les slots. Enregistrer les paramètres ne touche jamais le cluster. Le dernier slot est toujours le reste de la mémoire libre ; il est calculé, jamais saisi. Seul l'administrateur peut enregistrer : un utilisateur normal voit les paramètres mais ne peut pas les enregistrer. Sept paramètres sont verrouillés dans la fenêtre et ne peuvent être modifiés que dans le fichier de paramètres par l'administrateur : language, et les six que KslotFit utilise en tant que root (listenAddress, backupDir, logFile, kubectlPath, nvidiaSmiPath et vllmLockFile). La section Utilisateurs normaux (lecture seule) contient deux paramètres : viewKubeconfig (le fichier du compte en lecture seule) et logGroup (le groupe autorisé à lire le journal).", // Help page
    "Open the Settings tab. Fields are locked: click the red pen to edit one.": "Ouvrez l'onglet Paramètres. Les champs sont verrouillés : cliquez sur le crayon rouge pour en modifier un.", // Help page
    "Type a size in GiB in each Slot box. Add a split for one more slot.": "Saisissez une taille en GiB dans chaque case Slot. Ajoutez un partage pour un slot de plus.", // Help page
    "Shows the live plan for the sizes you type. The tag changes to Need to Apply or Immediate change.": "Affiche le plan en direct pour les tailles saisies. L'étiquette devient « Appliquer nécessaire » ou « Modification immédiate ».", // Help page
    "Click Save settings. The button stays grey until you really change a value.": "Cliquez sur Enregistrer les paramètres. Le bouton reste grisé tant que vous n'avez pas vraiment modifié une valeur.", // Help page
    "Lists every change with its impact.": "Liste chaque modification avec son impact.", // Help page
    "Read it, type change and click OK.": "Lisez-le, saisissez change et cliquez sur OK.", // Help page
    "KslotFit writes /etc/kslotfit/kslotfit.json. The cluster is not touched.": "KslotFit écrit /etc/kslotfit/kslotfit.json. Le cluster n'est pas touché.", // Help page
    "a slot that does not exist yet says no slot yet (Apply adds slots). Settings only plan memory; to change the real number of slots use topic {1}.": "un slot qui n'existe pas encore indique pas encore de slot (Appliquer ajoute des slots). Les paramètres ne font que planifier la mémoire ; pour changer le nombre réel de slots, utilisez le sujet {1}.", // Help page
    "Change the number of slots (Apply)": "Changer le nombre de slots (Appliquer)", // Help page
    "This is the one step that changes the cluster: it sets the number of time-slicing slots and restarts the NVIDIA device plugin. Use a maintenance window. KslotFit saves a backup first and puts it back by itself if a check fails. Only the administrator can do this: for a normal user the buttons stay grey.": "C'est la seule étape qui modifie le cluster : elle définit le nombre de slots de time-slicing et redémarre le device plugin NVIDIA. Utilisez une fenêtre de maintenance. KslotFit fait d'abord une sauvegarde et la remet lui-même si une vérification échoue. Seul l'administrateur peut le faire : pour un utilisateur normal, les boutons restent grisés.", // Help page
    "Step {1}: read the risks. There is no memory or fault isolation between slots.": "Étape {1} : lisez les risques. Il n'y a aucune isolation de la mémoire ni des pannes entre les slots.", // Help page
    "Step {1}: cut the load. Stop the models that use the GPU, or tick that you accept the loss.": "Étape {1} : supprimez la charge. Arrêtez les modèles qui utilisent le GPU, ou cochez que vous acceptez la perte.", // Help page
    "Step {1}: choose the number of slots. Keep Rollback rehearsal on for the first change: a real change is refused until one rehearsal has passed.": "Étape {1} : choisissez le nombre de slots. Laissez l'essai à blanc de rollback activé pour la première modification : une vraie modification est refusée tant qu'un essai à blanc n'a pas réussi.", // Help page
    "Step {1}: click Apply, type apply and click Confirm and apply.": "Étape {1} : cliquez sur Appliquer, saisissez apply et cliquez sur Confirmer et appliquer.", // Help page
    "Checks GPU load, memory and disk space for the backup.": "Vérifie la charge GPU, la mémoire et l'espace disque pour la sauvegarde.", // Help page
    "Saves a backup that only root can read, and reads it back.": "Enregistre une sauvegarde que seul root peut lire, et la relit.", // Help page
    "Receives the new number of slots.": "Reçoit le nouveau nombre de slots.", // Help page
    "Restarts and offers the new slots.": "Redémarre et offre les nouveaux slots.", // Help page
    "Checks that the node shows the new number. If a check fails it puts the backup back by itself.": "Vérifie que le nœud affiche le nouveau nombre. Si une vérification échoue, il remet la sauvegarde lui-même.", // Help page
    "Step {1}: read the result. With rehearsal on, the change is undone on purpose and rollback is proven.": "Étape {1} : lisez le résultat. Avec l'essai à blanc activé, la modification est annulée volontairement et le retour arrière est prouvé.", // Help page
    "run it once more with Rollback rehearsal switched off to keep the new number of slots. Then load your models (topic {1}).": "relancez-le une fois avec l'essai à blanc de rollback désactivé pour conserver le nouveau nombre de slots. Chargez ensuite vos modèles (sujet {1}).", // Help page
    "Load a model (Load vLLM)": "Charger un modèle (Load vLLM)", // Help page
    "Loading starts a model in a free slot. It does the same as the Start vLLM icon. The window stays usable while the model loads, which can take several minutes. Administrator only: a normal user sees the Load buttons greyed.": "Le chargement démarre un modèle dans un slot libre. Il fait la même chose que l'icône Start vLLM. La fenêtre reste utilisable pendant le chargement du modèle, qui peut prendre plusieurs minutes. Administrateur uniquement : un utilisateur normal voit les boutons Charger grisés.", // Help page
    "Click Load vLLM in a slot box or in the Models list.": "Cliquez sur Load vLLM dans une case de slot ou dans la liste des modèles.", // Help page
    "Checks: the model is stopped, memory it needs, free memory plus margin, green zone after loading, a free slot. The Load button is greyed, with the reason beside it, when one of these fails now (for example a big model holds most of the memory).": "Vérifications : le modèle est arrêté, la mémoire dont il a besoin, la mémoire libre plus la marge, la zone verte après le chargement, un slot libre. Le bouton Charger est grisé, avec la raison à côté, lorsque l'une d'elles échoue actuellement (par exemple un gros modèle occupe la plus grande partie de la mémoire).", // Help page
    "Read the checks. If one failed, nothing can be done now. Otherwise type load and click OK.": "Lisez les vérifications. Si l'une a échoué, rien ne peut être fait maintenant. Sinon, saisissez load et cliquez sur OK.", // Help page
    "Starts the model: scales its deployment to {1} and waits up to {2} minutes.": "Démarre le modèle : met son déploiement à l'échelle {1} et attend jusqu'à {2} minutes.", // Help page
    "Starts the pod in a free slot.": "Démarre le pod dans un slot libre.", // Help page
    "Loads its weights. This takes time.": "Charge ses poids. Cela prend du temps.", // Help page
    "Shows loading... and then a green tick: ready.": "Affiche loading... puis une coche verte : prêt.", // Help page
    "Use the model. Its slot now shows it as running.": "Utilisez le modèle. Son slot l'affiche maintenant comme en cours d'exécution.", // Help page
    "the slot shows the model's name. If Load is greyed, read the reason beside it: usually unload a running model first (topic {1}). If the dialog said no slot is big enough, read topic {2} first.": "le slot affiche le nom du modèle. Si Charger est grisé, lisez la raison à côté : il faut généralement décharger d'abord un modèle en cours (sujet {1}). Si la boîte de dialogue a indiqué qu'aucun slot n'est assez grand, lisez d'abord le sujet {2}.", // Help page
    "A model that fits no slot (No slot row)": "Un modèle qui ne tient dans aucun slot (ligne Aucun slot)", // Help page
    "A stopped model that needs more memory than every slot gets its own yellow No slot row in the Slot plan. The row says what this means and what you can do. It is a message, not an error.": "Un modèle arrêté qui a besoin de plus de mémoire que chaque slot reçoit sa propre ligne jaune Aucun slot dans le Plan des slots. La ligne indique ce que cela signifie et ce que vous pouvez faire. C'est un message, pas une erreur.", // Help page
    "Compares what each stopped model needs with the slot sizes.": "Compare ce dont chaque modèle arrêté a besoin avec les tailles de slots.", // Help page
    "A model bigger than every slot gets a No slot row that explains it.": "Un modèle plus grand que chaque slot reçoit une ligne Aucun slot qui l'explique.", // Help page
    "Choose. A: load it anyway (works while memory is free; when only the green limit refuses it, the red Force load button may be offered: see topic 8a). B: make a slot big enough.": "Choisissez. A : le charger quand même (fonctionne tant que la mémoire est libre ; lorsque seule la limite verte le refuse, le bouton rouge Force load peut être proposé : voir le sujet 8a). B : créer un slot assez grand.", // Help page
    "A: the model runs in its own slot called Extra, outside your plan.": "A : le modèle s'exécute dans son propre slot appelé Extra, en dehors de votre plan.", // Help page
    "B: click Open slot sizes, make one slot at least that big and save (topic {1}).": "B : cliquez sur Ouvrir les tailles de slots, créez un slot au moins aussi grand et enregistrez (sujet {1}).", // Help page
    "If free memory is too small, the row says so and names the limit to change.": "Si la mémoire libre est trop petite, la ligne l'indique et nomme la limite à modifier.", // Help page
    "Good to know:": "Bon à savoir :", // Help page
    "Extra works, but the plan does not reserve room for it, so it can take memory other slots were planned to get.": "Extra fonctionne, mais le plan ne réserve pas de place pour lui ; il peut donc prendre de la mémoire que d'autres slots devaient recevoir.", // Help page
    "Unload models (Unload vLLM and Stop vLLM)": "Décharger des modèles (Unload vLLM et Stop vLLM)", // Help page
    "Unloading stops a model and frees its memory and its slot. Unload vLLM does one model; Stop vLLM lists every running model with a tick box (all ticked). Administrator only: a normal user sees these buttons greyed.": "Le déchargement arrête un modèle et libère sa mémoire et son slot. Unload vLLM traite un modèle ; Stop vLLM liste chaque modèle en cours avec une case à cocher (toutes cochées). Administrateur uniquement : un utilisateur normal voit ces boutons grisés.", // Help page
    "Click Unload vLLM in the slot, or Stop vLLM to stop several models.": "Cliquez sur Unload vLLM dans le slot, ou sur Stop vLLM pour arrêter plusieurs modèles.", // Help page
    "Checks the model and warns if requests are being answered right now.": "Vérifie le modèle et avertit si des requêtes sont en cours de traitement.", // Help page
    "Read the warning. Type unload and click OK.": "Lisez l'avertissement. Saisissez unload et cliquez sur OK.", // Help page
    "Stops the model: scales its deployment to {1}.": "Arrête le modèle : met son déploiement à l'échelle {1}.", // Help page
    "Stops the pod and frees its memory.": "Arrête le pod et libère sa mémoire.", // Help page
    "Shows unloading... until the pod is gone and its GPU memory is free. Only then the slot is free again and Load comes back.": "Affiche unloading... jusqu'à ce que le pod ait disparu et que sa mémoire GPU soit libre. Ce n'est qu'alors que le slot est de nouveau libre et que Charger revient.", // Help page
    "stopping a model that is answering requests cuts those requests. Wait for the warning to clear when you can. Unloading frees GPU memory, not disk: the model files stay on disk, so the next load is fast.": "arrêter un modèle qui répond à des requêtes interrompt ces requêtes. Attendez que l'avertissement disparaisse si vous le pouvez. Le déchargement libère la mémoire GPU, pas le disque : les fichiers du modèle restent sur le disque, le prochain chargement est donc rapide.", // Help page
    "8a. Force load a big model, and the memory alarm": "8a. Forcer le chargement d'un gros modèle, et l'alarme mémoire", // Help page
    "Load is greyed when a model would leave the green zone. Force load is the red exception: it loads the model anyway, outside the plan, when the memory still stays under a ceiling (the red limit, and the reserve stays free). It is your decision and your risk. Administrator only. The memory alarm shows for every user.": "Charger est grisé lorsqu'un modèle quitterait la zone verte. Force load est l'exception rouge : il charge quand même le modèle, en dehors du plan, tant que la mémoire reste sous un plafond (la limite rouge, et la réserve reste libre). C'est votre décision et votre risque. Administrateur uniquement. L'alarme mémoire s'affiche pour chaque utilisateur.", // Help page
    "Offers the red Force load button only when the green limit alone refuses the model and the memory after loading stays under the ceiling. The memory after loading counts the model's need plus a measured overhead of about {1}% (setting forceOverheadPercent). The button shows the numbers: memory in use after loading, the ceiling and what stays free. When the model is just too big, the reason says how much memory you would have to free.": "Propose le bouton rouge Force load seulement lorsque la limite verte seule refuse le modèle et que la mémoire après chargement reste sous le plafond. La mémoire après chargement compte le besoin du modèle plus une surcharge mesurée d'environ {1} % (paramètre forceOverheadPercent). Le bouton affiche les valeurs : mémoire utilisée après chargement, le plafond et ce qui reste libre. Lorsque le modèle est tout simplement trop grand, la raison indique combien de mémoire vous devriez libérer.", // Help page
    "Click Force load, read the checks and the risks, type force and click OK.": "Cliquez sur Force load, lisez les vérifications et les risques, saisissez force et cliquez sur OK.", // Help page
    "Writes a line to the log (the numbers and the word forced), starts the model and says FORCED LOAD at the top of the progress log.": "Écrit une ligne dans le journal (les valeurs et le mot forced), démarre le modèle et affiche FORCED LOAD en haut du journal de progression.", // Help page
    "Starts the pod outside the plan, in a slot called Extra.": "Démarre le pod en dehors du plan, dans un slot appelé Extra.", // Help page
    "While a model loads or unloads and less than the floor of memory is free (setting alarmFloorGiB, {1} GiB at the start), or the red zone is reached: a red band, a flashing tab title and a beep once a second. The band lists the biggest other programs.": "Pendant qu'un modèle se charge ou se décharge et que moins que le seuil de mémoire est libre (paramètre alarmFloorGiB, {1} GiB au départ), ou que la zone rouge est atteinte : une bande rouge, un titre d'onglet clignotant et un bip par seconde. La bande liste les plus gros autres programmes.", // Help page
    "Choose: unload the loading model with its Unload button, or close programs from the list. Press Acknowledge to stop the beep.": "Choisissez : déchargez le modèle en cours de chargement avec son bouton Décharger, ou fermez des programmes de la liste. Appuyez sur Acquitter pour arrêter le bip.", // Help page
    "The alarm ends by itself when enough memory is free again. Nothing is stopped automatically.": "L'alarme se termine d'elle-même lorsque assez de mémoire est de nouveau libre. Rien n'est arrêté automatiquement.", // Help page
    "the alarm cannot work when the whole machine freezes, and the browser must stay open (click once in the window so that the browser allows sound; the button Test low-memory alarm is in Settings, section Force load and low-memory alarm). Switch Force load off with allowForceLoad, the sound with alarmSound.": "l'alarme ne peut pas fonctionner lorsque toute la machine se fige, et le navigateur doit rester ouvert (cliquez une fois dans la fenêtre pour que le navigateur autorise le son ; le bouton « Tester l'alarme de mémoire faible » se trouve dans Paramètres, section « Chargement forcé et alarme de mémoire faible »). Désactivez Force load avec allowForceLoad, le son avec alarmSound.", // Help page
    "Undo the last slot change (Rollback)": "Annuler la dernière modification de slots (Rollback)", // Help page
    "Rollback puts back the number of slots that the cluster had before the newest Apply. It does not change your KslotFit settings. KslotFit makes that backup itself, before every change. Administrator only.": "Le rollback remet le nombre de slots que le cluster avait avant le dernier Appliquer. Il ne modifie pas vos paramètres KslotFit. KslotFit fait lui-même cette sauvegarde avant chaque modification. Administrateur uniquement.", // Help page
    "Open the Apply tab, Undo section. It shows the newest backup. Cut the load first, as in Apply step {1}.": "Ouvrez l'onglet Appliquer, section Annuler. Elle affiche la sauvegarde la plus récente. Supprimez d'abord la charge, comme à l'étape {1} d'Appliquer.", // Help page
    "Click Rollback, type rollback and click Confirm and roll back.": "Cliquez sur Rollback, saisissez rollback et cliquez sur Confirmer et revenir en arrière.", // Help page
    "Checks that the backup can really be restored.": "Vérifie que la sauvegarde peut réellement être restaurée.", // Help page
    "Gets the saved text back.": "Récupère le texte enregistré.", // Help page
    "Restarts with the old number of slots.": "Redémarre avec l'ancien nombre de slots.", // Help page
    "Checks the node again and reports in the result box.": "Vérifie à nouveau le nœud et rend compte dans la zone de résultat.", // Help page
    "Also in a terminal:": "Aussi dans un terminal :", // Help page
    "Check from the terminal (read only)": "Vérifier depuis le terminal (lecture seule)", // Help page
    "Two commands show the same checks without the window. They change nothing.": "Deux commandes affichent les mêmes vérifications sans la fenêtre. Elles ne modifient rien.", // Help page
    "Run: kslotfit preflight (can this machine use KslotFit safely?)": "Exécutez : kslotfit preflight (cette machine peut-elle utiliser KslotFit en toute sécurité ?)", // Help page
    "Prints a checklist. Nothing is changed.": "Affiche une liste de contrôle. Rien n'est modifié.", // Help page
    "Run: kslotfit report (add --replicas N to test a wanted number of slots)": "Exécutez : kslotfit report (ajoutez --replicas N pour tester un nombre de slots souhaité)", // Help page
    "Prints memory, slots and the plan. Nothing is changed.": "Affiche la mémoire, les slots et le plan. Rien n'est modifié.", // Help page
    "a failed line in the checklist says what to fix before you use Apply.": "une ligne en échec dans la liste de contrôle indique quoi corriger avant d'utiliser Appliquer.", // Help page
    "Closing only ends the KslotFit window. Your slots and your models stay exactly as they are, unless you choose to unload models while closing.": "La fermeture met seulement fin à la fenêtre KslotFit. Vos slots et vos modèles restent exactement tels quels, sauf si vous choisissez de décharger des modèles en fermant.", // Help page
    "Click Close KslotFit.": "Cliquez sur Fermer KslotFit.", // Help page
    "Asks: leave the models running, or unload some first.": "Demande : laisser les modèles en cours d'exécution, ou en décharger d'abord.", // Help page
    "Leave them running (the default), or choose unload and type unload.": "Laissez-les en cours d'exécution (par défaut), ou choisissez décharger et saisissez unload.", // Help page
    "Only if you chose unload: the chosen models stop.": "Seulement si vous avez choisi décharger : les modèles choisis s'arrêtent.", // Help page
    "Closes its window program.": "Ferme son programme de fenêtre.", // Help page
    "Open it again with the icon, or: sudo kslotfit gui": "Rouvrez-le avec l'icône, ou : sudo kslotfit gui", // Help page
    "the models keep answering without the window. KslotFit is only needed to look or to change things.": "les modèles continuent de répondre sans la fenêtre. KslotFit n'est nécessaire que pour regarder ou modifier.", // Help page
    "Uninstall": "Désinstaller", // Help page
    "Uninstall removes KslotFit from this computer. It needs sudo and a second word on the command line, so it cannot happen by accident.": "La désinstallation supprime KslotFit de cet ordinateur. Elle nécessite sudo et un deuxième mot sur la ligne de commande, afin de ne pas se produire par accident.", // Help page
    "In a terminal run: sudo kslotfit uninstall": "Dans un terminal, exécutez : sudo kslotfit uninstall", // Help page
    "Says what would be removed and removes nothing yet.": "Indique ce qui serait supprimé et ne supprime encore rien.", // Help page
    "Run it again with --confirm.": "Relancez-le avec --confirm.", // Help page
    "The settings file, the installed program and the icon files are removed. Backups and logs stay.": "Le fichier de paramètres, le programme installé et les fichiers d'icône sont supprimés. Les sauvegardes et les journaux restent.", // Help page
    "uninstall does not change your slots. To go back to the old number of slots, use Rollback first (topic {1}). Uninstall also leaves the read-only account in the cluster and the key file in the user's home folder: topic {2} has the commands to remove them.": "uninstall ne modifie pas vos slots. Pour revenir à l'ancien nombre de slots, utilisez d'abord Rollback (sujet {1}). La désinstallation laisse aussi le compte en lecture seule dans le cluster et le fichier de clé dans le dossier personnel de l'utilisateur : le sujet {2} contient les commandes pour les supprimer.", // Help page
    "Set up the read-only account (administrator)": "Configurer le compte en lecture seule (administrateur)", // Help page
    "A normal user sees the same facts as the administrator only when a read-only account exists in the cluster. Installing KslotFit does not create it, because it changes the cluster: the administrator does it once, by hand, with the commands below. Use Copy under each block, paste it in a terminal and check the result before the next block.": "Un utilisateur normal ne voit les mêmes faits que l'administrateur que lorsqu'un compte en lecture seule existe dans le cluster. L'installation de KslotFit ne le crée pas, car cela modifie le cluster : l'administrateur le fait une seule fois, à la main, avec les commandes ci-dessous. Utilisez Copier sous chaque bloc, collez-le dans un terminal et vérifiez le résultat avant le bloc suivant.", // Help page
    "Run block {1} to look. Then block {2} to create the account. It can only look: nodes, pods, services, deployments, one ConfigMap, one DaemonSet and model logs. It cannot change or delete anything.": "Exécutez le bloc {1} pour regarder. Puis le bloc {2} pour créer le compte. Il peut seulement regarder : nœuds, pods, services, déploiements, une ConfigMap, un DaemonSet et les journaux des modèles. Il ne peut rien modifier ni supprimer.", // Help page
    "Keeps the account, its rights and its key.": "Conserve le compte, ses droits et sa clé.", // Help page
    "Run block {1} as the user who will look. It writes a private file in that user's home folder.": "Exécutez le bloc {1} en tant que l'utilisateur qui va regarder. Il écrit un fichier privé dans le dossier personnel de cet utilisateur.", // Help page
    "Run block {1}: reading must work and writing must say Forbidden. Optional: block {2} lets users read the log.": "Exécutez le bloc {1} : la lecture doit fonctionner et l'écriture doit dire Forbidden. Facultatif : le bloc {2} permet aux utilisateurs de lire le journal.", // Help page
    "The user opens KslotFit: the yellow tag says NORMAL USER, the banner names the account and the file, and every number is shown. All buttons that change something stay grey.": "L'utilisateur ouvre KslotFit : l'étiquette jaune indique UTILISATEUR NORMAL, la bannière nomme le compte et le fichier, et toutes les valeurs sont affichées. Tous les boutons qui modifient quelque chose restent grisés.", // Help page
    "Look first (changes nothing)": "Regarder d'abord (ne modifie rien)", // Help page
    "Lists the model namespaces the account will be allowed to read logs in. Check that the list is the one you expect.": "Liste les espaces de noms de modèles dans lesquels le compte aura le droit de lire les journaux. Vérifiez que la liste est celle que vous attendez.", // Help page
    "Copy": "Copier", // Help page
    "Create the read-only account in the cluster (changes the cluster)": "Créer le compte en lecture seule dans le cluster (modifie le cluster)", // Help page
    "Creates a namespace, a service account and a long-lived token, and gives the account read rights only: look at nodes, pods, services, deployments, one ConfigMap, one DaemonSet and model logs. Nothing can be changed with it. Needs step {1} in the same terminal.": "Crée un espace de noms, un compte de service et un jeton de longue durée, et donne au compte uniquement des droits de lecture : voir les nœuds, pods, services, déploiements, une ConfigMap, un DaemonSet et les journaux des modèles. Rien ne peut être modifié avec lui. Nécessite l'étape {1} dans le même terminal.", // Help page
    "Write the account file for the user who will look (no sudo for the file itself)": "Écrire le fichier du compte pour l'utilisateur qui va regarder (pas de sudo pour le fichier lui-même)", // Help page
    "Writes the file the window reads. It stays in that user's home folder, readable by that user only. Run it as the user who will use the window, not as root. Do not show or share the file.": "Écrit le fichier que la fenêtre lit. Il reste dans le dossier personnel de cet utilisateur, lisible par lui seul. Exécutez-le en tant que l'utilisateur qui utilisera la fenêtre, pas en tant que root. Ne montrez pas et ne partagez pas le fichier.", // Help page
    "Check that it can look but not change (changes nothing)": "Vérifier qu'il peut regarder mais pas modifier (ne modifie rien)", // Help page
    "Both lines must behave as described: the first lists the nodes, the second must say Forbidden.": "Les deux lignes doivent se comporter comme décrit : la première liste les nœuds, la seconde doit dire Forbidden.", // Help page
    "Let a user read the log (optional; changes the computer)": "Permettre à un utilisateur de lire le journal (facultatif ; modifie l'ordinateur)", // Help page
    "The log is shared with the group named in the setting logGroup (kslotfit at the start). Create the group and add each user; the user must sign in again. Then run the installation again (topic {1}) so that the log is shared. Replace USERNAME.": "Le journal est partagé avec le groupe nommé dans le paramètre logGroup (kslotfit au départ). Créez le groupe et ajoutez chaque utilisateur ; l'utilisateur doit se reconnecter. Relancez ensuite l'installation (sujet {1}) pour que le journal soit partagé. Remplacez USERNAME.", // Help page
    "Remove the account (changes the cluster)": "Supprimer le compte (modifie le cluster)", // Help page
    "Takes every right away. Afterwards delete the file in the user's home folder with: rm ~/.config/kslotfit/view.kubeconfig. Needs step {1} in the same terminal.": "Retire tous les droits. Supprimez ensuite le fichier dans le dossier personnel de l'utilisateur avec : rm ~/.config/kslotfit/view.kubeconfig. Nécessite l'étape {1} dans le même terminal.", // Help page
    "the file holds a key. Keep it private, never copy it to another computer, never put it in a repository. The file name is the setting viewKubeconfig (topic {1}). If the banner says the account could not read Kubernetes, check block {2}. Block {3} removes the account.": "le fichier contient une clé. Gardez-le privé, ne le copiez jamais sur un autre ordinateur, ne le mettez jamais dans un dépôt. Le nom du fichier est le paramètre viewKubeconfig (sujet {1}). Si la bannière indique que le compte n'a pas pu lire Kubernetes, vérifiez le bloc {2}. Le bloc {3} supprime le compte.", // Help page
    "Back to KslotFit": "Retour à KslotFit", // Help page
    "Model is stopped": "Le modèle est arrêté", // Program messages: load and unload checks
    "it is still unloading: its pod or its GPU memory is not gone yet": "Il est encore en cours de déchargement : son pod ou sa mémoire GPU n'a pas encore disparu", // Program messages: load and unload checks
    "already": "déjà", // Program messages: load and unload checks
    "Memory the model needs": "Mémoire dont le modèle a besoin", // Program messages: load and unload checks
    "setting {1} x pool {2} GiB = about {3} GiB": "paramètre {1} x pool {2} GiB = environ {3} GiB", // Program messages: load and unload checks
    "unknown: its memory setting cannot be read": "inconnue : son réglage de mémoire est illisible", // Program messages: load and unload checks
    "Free memory covers it (+{1} GiB margin)": "La mémoire libre suffit (+{1} GiB de marge)", // Program messages: load and unload checks
    "{1} GiB free, {2} GiB left after": "{1} GiB libres, il en reste {2} GiB ensuite", // Program messages: load and unload checks
    "needs {1} GiB, only {2} GiB free": "a besoin de {1} GiB, seulement {2} GiB libres", // Program messages: load and unload checks
    "Memory zone after loading": "Zone mémoire après le chargement", // Program messages: load and unload checks
    "{1}% -> {2}% (green up to {3}%)": "{1}% -> {2}% (vert jusqu'à {3}%)", // Program messages: load and unload checks
    "A free slot exists": "Un slot libre existe", // Program messages: load and unload checks
    "{1} of {2} slots in use": "{1} slot sur {2} utilisé", // Program messages: load and unload checks
    "all {1} slots are in use: the pod would stay Pending": "les {1} slots sont tous utilisés : le pod resterait en Pending", // Program messages: load and unload checks
    "A planned slot holds it": "Un slot prévu le contient", // Program messages: load and unload checks
    "{slot}, {1} GiB (the smallest free slot that holds it)": "{slot}, {1} GiB (le plus petit slot libre qui le contient)", // Program messages: load and unload checks
    "no slot is big enough. The model would run in a slot called Extra, outside your plan. It still works when the memory checks pass. To keep it inside the plan, make one slot at least that big (see the No slot line in the Slot plan)": "Aucun slot n'est assez grand. Le modèle s'exécuterait dans un slot appelé Extra, en dehors de votre plan. Cela fonctionne quand même si les vérifications de mémoire réussissent. Pour le garder dans le plan, créez un slot au moins aussi grand (voir la ligne Aucun slot dans le Plan des slots)", // Program messages: load and unload checks
    "Compute is shared equally": "Le calcul est partagé à parts égales", // Program messages: load and unload checks
    "{1} other workload(s) running: GPU time is split in equal turns": "{1} autre(s) workload(s) en cours : le temps GPU est réparti en tours égaux", // Program messages: load and unload checks
    "No other vLLM action runs": "Aucune autre action vLLM n'est en cours", // Program messages: load and unload checks
    "the lock is free": "le verrou est libre", // Program messages: load and unload checks
    "{name} holds the lock": "{name} détient le verrou", // Program messages: load and unload checks
    "Free memory covers": "La mémoire libre suffit", // Program messages: load and unload checks
    "Memory zone": "Zone mémoire", // Program messages: load and unload checks
    "A free slot": "Un slot libre", // Program messages: load and unload checks
    "No other vLLM action": "Aucune autre action vLLM", // Program messages: load and unload checks
    "the lock file {name} is a symbolic link, which KslotFit does not follow: remove the link and try again": "le fichier de verrou {name} est un lien symbolique, que KslotFit ne suit pas : supprimez le lien et réessayez", // Program messages: load and unload checks
    "model list not understood: {name}": "liste des modèles non comprise : {name}", // Program messages: load and unload checks
    "Not now: {name} is still unloading. Its pod or its GPU memory is not gone yet. Wait until it shows stopped.": "Pas maintenant : {name} est encore en cours de déchargement. Son pod ou sa mémoire GPU n'a pas encore disparu. Attendez qu'il s'affiche comme arrêté.", // Program messages: load and unload checks
    "Not now: {name} is loading.": "Pas maintenant : {name} est en cours de chargement.", // Program messages: load and unload checks
    "Not now: {name} is running already.": "Pas maintenant : {name} est déjà en cours d'exécution.", // Program messages: load and unload checks
    "Not now: at most {1} GiB can be used for new workloads under {limit}, and {name} needs {2} GiB. Unloading running models will not help. Raise the limit in Settings, or use a smaller model.": "Pas maintenant : au plus {1} GiB peuvent être utilisés pour de nouveaux workloads sous {limit}, et {name} a besoin de {2} GiB. Décharger des modèles en cours n'aidera pas. Augmentez la limite dans les paramètres, ou utilisez un modèle plus petit.", // Program messages: load and unload checks
    "the green zone limit (greenPercent {1}%)": "la limite de la zone verte (greenPercent {1} %)", // Program messages: load and unload checks
    "the memory reserve (reserveGiB {1} GiB)": "la réserve de mémoire (reserveGiB {1} GiB)", // Program messages: load and unload checks
    "Not now: {who} holds {1} GiB, only {2} GiB are free and {name} needs {3} GiB. Unload a running model first.": "Pas maintenant : {who} occupe {1} GiB, seulement {2} GiB sont libres et {name} a besoin de {3} GiB. Déchargez d'abord un modèle en cours.", // Program messages: load and unload checks
    "Not now: only {1} GiB are free and {name} needs {2} GiB. Unload a running model first.": "Pas maintenant : seulement {1} GiB sont libres et {name} a besoin de {2} GiB. Déchargez d'abord un modèle en cours.", // Program messages: load and unload checks
    "Not now: loading {name} would leave the green memory zone ({detail}). Unload a running model first.": "Pas maintenant : charger {name} ferait quitter la zone mémoire verte ({detail}). Déchargez d'abord un modèle en cours.", // Program messages: load and unload checks
    "Not now: every slot is in use ({detail}). Unload a running workload first.": "Pas maintenant : chaque slot est utilisé ({detail}). Déchargez d'abord un workload en cours.", // Program messages: load and unload checks
    "Not now: {detail}. Wait until it finishes.": "Pas maintenant : {detail}. Attendez qu'il se termine.", // Program messages: load and unload checks
    "Not now: the memory figures are not available.": "Pas maintenant : les valeurs de mémoire ne sont pas disponibles.", // Program messages: load and unload checks
    "Force load is not offered: after loading, about {1} GiB ({2}%) would be in use (the model's need plus {3}% overhead) and only {4} GiB may be (the red limit {5}%, and the {6} GiB reserve must stay free). Freeing about {7} GiB (unload a model or close other programs) would make it possible.": "Force load n'est pas proposé : après le chargement, environ {1} GiB ({2} %) seraient utilisés (le besoin du modèle plus {3} % de surcharge) et seulement {4} GiB sont permis (la limite rouge {5} %, et la réserve de {6} GiB doit rester libre). Libérer environ {7} GiB (décharger un modèle ou fermer d'autres programmes) le rendrait possible.", // Program messages: load and unload checks
    "After loading, about {1} GiB ({2}%) would be in use (the model's need plus {3}% overhead), above the green limit ({4}%) but under the ceiling of {5} GiB (the red limit {6}%, and the {7} GiB reserve stays free). About {8} GiB would stay free.": "Après le chargement, environ {1} GiB ({2} %) seraient utilisés (le besoin du modèle plus {3} % de surcharge), au-dessus de la limite verte ({4} %) mais sous le plafond de {5} GiB (la limite rouge {6} %, et la réserve de {7} GiB reste libre). Environ {8} GiB resteraient libres.", // Program messages: load and unload checks
    "FORCED LOAD: the green limit is overridden by you. About {1} GiB will be in use after loading; the ceiling is {2} GiB (red limit, and the reserve stays free).": "FORCED LOAD : la limite verte est outrepassée par vous. Environ {1} GiB seront utilisés après le chargement ; le plafond est {2} GiB (limite rouge, et la réserve reste libre).", // Program messages: load and unload checks
    "Force load": "Force load", // Program messages: load and unload checks
    "not needed: a normal Load passes every check": "inutile : un chargement normal réussit toutes les vérifications", // Program messages: load and unload checks
    "- overridden by Force load": "– outrepassé par Force load", // Program messages: load and unload checks
    "Ceiling for a forced load": "Plafond pour un chargement forcé", // Program messages: load and unload checks
    "another check fails, and Force load overrides only the green limit": "Une autre vérification échoue, et Force load n'outrepasse que la limite verte", // Program messages: load and unload checks
    "Model is running or starting": "Le modèle est en cours d'exécution ou de démarrage", // Program messages: load and unload checks
    "it is stopped already": "il est déjà arrêté", // Program messages: load and unload checks
    "it is unloading already: wait until it shows stopped": "il est déjà en cours de déchargement : attendez qu'il s'affiche comme arrêté", // Program messages: load and unload checks
    "Memory it frees": "Mémoire qu'il libère", // Program messages: load and unload checks
    "{1} GiB held now": "{1} GiB occupés actuellement", // Program messages: load and unload checks
    "Slot it frees": "Slot qu'il libère", // Program messages: load and unload checks
    "not matched to a slot": "non associé à un slot", // Program messages: load and unload checks
    "Requests being answered": "Requêtes en cours de traitement", // Program messages: load and unload checks
    "unknown (metrics not readable)": "inconnues (métriques illisibles)", // Program messages: load and unload checks
    "none running, none waiting": "aucune en cours, aucune en attente", // Program messages: load and unload checks
    "{a} running, {b} waiting: they are cut off": "{a} en cours, {b} en attente : elles seront interrompues", // Program messages: load and unload checks
    "pod=none yet": "pod=aucun pour l'instant", // Program messages: load and unload checks
    "(the rest)": "(le reste)", // Program messages: load and unload checks
    "another vLLM action": "une autre action vLLM", // Program messages: load and unload checks
    "{1} GPU workload(s) are running or waiting: {names}": "{1} workload(s) GPU en cours ou en attente : {names}", // Program messages: load and unload checks
    "GPU compute is at {1}% (idle means below {2}%)": "Le calcul GPU est à {1} % (inactif signifie sous {2} %)", // Program messages: load and unload checks
    "=== Starting vLLM: {name} (the model loads from disk) ===": "=== Démarrage de vLLM : {name} (le modèle se charge depuis le disque) ===", // Program messages: progress log
    "FAILED: could not scale {name}: {why}": "ÉCHEC : impossible de mettre {name} à l'échelle : {why}", // Program messages: progress log
    "{name} ready={1} {rest}": "{name} ready={1} {rest}", // Program messages: progress log
    "=== READY: {name} is serving the model ===": "=== PRÊT : {name} sert le modèle ===", // Program messages: progress log
    "NOT READY after {1} s. The model still wants {2} pod; nothing was rolled back. Use Unload vLLM to stop it.": "PAS PRÊT après {1} s. Le modèle veut toujours {2} pod ; rien n'a été annulé. Utilisez Unload vLLM pour l'arrêter.", // Program messages: progress log
    "=== Stopping vLLM: {name} ===": "=== Arrêt de vLLM : {name} ===", // Program messages: progress log
    "asking for {1} pods": "demande de {1} pod", // Program messages: progress log
    "asked for {1} pods ({since})": "{1} pod demandé ({since})", // Program messages: progress log
    "waiting for the pod to close": "attente de la fermeture du pod", // Program messages: progress log
    "{name} pods left: {1}": "{name} pods restants : {1}", // Program messages: progress log
    "waiting for the pod to close (pods left: {1}, {since})": "attente de la fermeture du pod (pods restants : {1}, {since})", // Program messages: progress log
    "STILL STOPPING after {1} s. Kubernetes finishes it by itself; nothing was forced.": "ARRÊT ENCORE EN COURS après {1} s. Kubernetes le termine de lui-même ; rien n'a été forcé. ", // Program messages: progress log
    "pod gone after {since}": "pod disparu après {since}", // Program messages: progress log
    "{name} GPU memory still held: {1} GiB": "{name} mémoire GPU encore occupée : {1} GiB", // Program messages: progress log
    "=== STOPPED: {name}: pod gone, GPU memory free again (about {1} GiB freed) ===": "=== ARRÊTÉ : {name} : pod disparu, mémoire GPU de nouveau libre (environ {1} GiB libérés) ===", // Program messages: progress log
    "GPU memory free after {since} (about {1} GiB)": "mémoire GPU libre après {since} (environ {1} GiB)", // Program messages: progress log
    "waiting for the GPU memory ({1} GiB still held, {since})": "attente de la mémoire GPU ({1} GiB encore occupés, {since})", // Program messages: progress log
    "POD GONE, BUT GPU MEMORY NOT FREE after {1} s. A process of {name} still holds GPU memory. Check nvidia-smi on the machine; nothing was forced.": "POD DISPARU, MAIS MÉMOIRE GPU NON LIBRE après {1} s. Un processus de {name} occupe encore de la mémoire GPU. Vérifiez nvidia-smi sur la machine ; rien n'a été forcé.", // Program messages: progress log
    "=== STOPPED: {name}: pod gone (it held no GPU memory) ===": "=== ARRÊTÉ : {name} : pod disparu (il n'occupait pas de mémoire GPU) ===", // Program messages: progress log
    "=== ALL STOPPED: {1} model(s) ===": "=== TOUS ARRÊTÉS : {1} modèle(s) ===", // Program messages: progress log
    "NOT ALL STOPPED: see the lines above": "PAS TOUS ARRÊTÉS : voir les lignes ci-dessus", // Program messages: progress log
    "Kubernetes is not reachable": "Kubernetes n'est pas joignable", // Program messages: window answers
    "cannot read node list: {why}": "impossible de lire la liste des nœuds : {why}", // Program messages: window answers
    "cannot read pod list: {why}": "impossible de lire la liste des pods : {why}", // Program messages: window answers
    "cannot read ConfigMap: {why}": "impossible de lire la ConfigMap : {why}", // Program messages: window answers
    "ConfigMap has no data key {key}": "la ConfigMap n'a pas de clé de données {key}", // Program messages: window answers
    "expected exactly {1} replicas line, found {2}": "exactement {1} ligne replicas attendue, {2} trouvées", // Program messages: window answers
    "replicas value {v} is not a number": "la valeur replicas {v} n'est pas un nombre", // Program messages: window answers
    "memorySource is gpu but nvidia-smi reports no GPU memory total": "memorySource vaut gpu mais nvidia-smi ne signale aucune mémoire GPU totale", // Program messages: window answers
    "MemTotal or MemAvailable not found in /proc/meminfo": "MemTotal ou MemAvailable introuvable dans /proc/meminfo", // Program messages: window answers
    "cannot read /proc/meminfo: {why}": "impossible de lire /proc/meminfo : {why}", // Program messages: window answers
    "node {name} offers {1} slot(s) but the ConfigMap says {2} (device plugin not restarted after a change?)": "le nœud {name} offre {1} slot(s) mais la ConfigMap indique {2} (device plugin non redémarré après une modification ?)", // Program messages: window answers
    "{1} GPU nodes found; this version applies one replicas value to all of them": "{1} nœuds GPU trouvés ; cette version applique une seule valeur replicas à tous", // Program messages: window answers
    "memory use is {1}% of the pool: {zone} zone (green ends at {2}%, red starts at {3}%)": "l'utilisation de la mémoire est de {1} % du pool (zone : {zone} ; le vert se termine à {2} %, le rouge commence à {3} %)", // Program messages: window answers
    "no room for another workload: {1} GiB short of the green zone and reserve rules": "plus de place pour un autre workload : il manque {1} GiB pour respecter les règles de la zone verte et de la réserve", // Program messages: window answers
    "{1} slot(s) are configured but the green zone fits only {2}: do not fill the empty slot(s)": "{1} slot(s) sont configurés mais la zone verte n'en contient que {2} : ne remplissez pas les slot(s) vides", // Program messages: window answers
    "GPU process {1} ({name}, {2} GiB) belongs to no pod; it is counted as running memory": "le processus GPU {1} ({name}, {2} GiB) n'appartient à aucun pod ; il est compté comme mémoire en cours d'utilisation", // Program messages: window answers
    "workload {name} holds a slot but shows no GPU memory yet; its memory is not in the budget": "le workload {name} occupe un slot mais n'affiche pas encore de mémoire GPU ; sa mémoire n'est pas dans le budget", // Program messages: window answers
    "a change restarts the device plugin; use a maintenance window": "une modification redémarre le device plugin ; utilisez une fenêtre de maintenance", // Program messages: window answers
    "no memory or fault isolation between slots": "aucune isolation de la mémoire ni des pannes entre les slots", // Program messages: window answers
    "more slots do not give more compute": "plus de slots ne donnent pas plus de calcul", // Program messages: window answers
    "Not saved: {why}": "Non enregistré : {why}", // Program messages: window answers
    "saved, but the audit log could not be written: {why}": "enregistré, mais le journal d'audit n'a pas pu être écrit : {why}", // Program messages: window answers
    "(saving needs root: start the window with sudo)": "(l'enregistrement nécessite root : lancez la fenêtre avec sudo)", // Program messages: window answers
    "each size must be a number above {1} (at most {2} sizes)": "chaque taille doit être un nombre supérieur à {1} ({2} tailles au plus)", // Program messages: window answers
    "type the word {w} to install": "saisissez le mot {w} pour installer", // Program messages: window answers
    "type the word {w} and give a number of slots": "saisissez le mot {w} et indiquez un nombre de slots", // Program messages: window answers
    "type the word {w} and name a model": "saisissez le mot {w} et nommez un modèle", // Program messages: window answers
    "type the word {w} and choose at least one model": "saisissez le mot {w} et choisissez au moins un modèle", // Program messages: window answers
    "type the word {w} to restore": "saisissez le mot {w} pour restaurer", // Program messages: window answers
    "another change is running; wait until it finishes": "une autre modification est en cours ; attendez qu'elle se termine", // Program messages: window answers
    "a change is running; wait until it finishes, then close": "une modification est en cours ; attendez qu'elle se termine, puis fermez", // Program messages: window answers
    "a model is loading or unloading; wait until it finishes": "un modèle est en cours de chargement ou de déchargement ; attendez qu'il se termine", // Program messages: window answers
    "a model is loading or unloading; wait until it finishes, then close": "un modèle est en cours de chargement ou de déchargement ; attendez qu'il se termine, puis fermez", // Program messages: window answers
    "this machine does not meet the minimum requirements; nothing was installed": "cette machine ne répond pas aux exigences minimales ; rien n'a été installé", // Program messages: window answers
    "no vLLM model named {name}": "aucun modèle vLLM nommé {name}", // Program messages: window answers
    "action must be load, unload or force": "l'action doit être load, unload ou force", // Program messages: window answers
    "cannot open the vLLM lock file: {why}": "impossible d'ouvrir le fichier de verrou vLLM : {why}", // Program messages: window answers
    "{name} holds the vLLM lock; wait until it finishes": "{name} détient le verrou vLLM ; attendez qu'il se termine", // Program messages: window answers
    "the checks no longer allow this {what}; reopen the dialog to see why": "les vérifications ne permettent plus cela ({what}) ; rouvrez la boîte de dialogue pour voir pourquoi", // Program messages: window answers
    "the checks no longer allow stopping {name}; reopen the dialog to see why": "les vérifications ne permettent plus d'arrêter {name} ; rouvrez la boîte de dialogue pour voir pourquoi", // Program messages: window answers
    "cannot write the audit log, so nothing was done: {why}": "impossible d'écrire le journal d'audit, donc rien n'a été fait : {why}", // Program messages: window answers
    "{name} is stopped already; reopen the dialog": "{name} est déjà arrêté ; rouvrez la boîte de dialogue", // Program messages: window answers
    "The log path is a symbolic link, which KslotFit does not follow: {path}": "Le chemin du journal est un lien symbolique, que KslotFit ne suit pas : {path}", // Program messages: window answers
    "local access only": "accès local uniquement", // Program messages: window answers
    "request did not come from the KslotFit window": "la requête ne provient pas de la fenêtre KslotFit", // Program messages: window answers
    "UI folder problem: {why}": "problème de dossier d'interface : {why}", // Program messages: window answers
    "green": "vert", // Zone words
    "amber": "orange", // Zone words
    "red": "rouge" // Zone words
  },
  // Pieces of sentences (a word inside a longer message), used only when no whole text fits
  phrases: {
    "Running": "En cours",
    "Pending": "En attente",
    "Failed": "Échec",
    "Succeeded": "Terminé avec succès",
    "Unknown": "Inconnu",
    "How KslotFit worked out its advice (live figures)": "Comment KslotFit a calculé sa recommandation (valeurs en direct)",
    "memory allows only ": "la mémoire n'autorise que ",
    "your slot ceiling is ": "votre plafond de slots est ",
    "the hard maximum is ": "le maximum strict est ",
    "memory allows ": "la mémoire autorise ",
    ", the ceiling is ": ", le plafond est ",
    "wanted slots must be a number": "les slots souhaités doivent être un nombre",
    "your slot ceiling (Settings)": "votre plafond de slots (Paramètres)",
    "the hard maximum (Settings)": "le maximum strict (Paramètres)",
    "memory fits only ": "la mémoire ne permet que ",
    " empty slot": "slot vide",
    " in use stay": "utilisés restent",
    "wanted equals the slots now": "le nombre souhaité est égal aux slots actuels",
    ", then undone (rehearsal)": ", puis annulé (essai à blanc)",
    "This window did not accept the key of this tab. KslotFit was probably restarted.": "Cette fenêtre n'a pas accepté la clé de cet onglet. KslotFit a probablement été redémarré.",
    "This address has no launch key.": "Cette adresse n'a pas de clé de lancement.",
    "not enough free memory now": "pas assez de mémoire libre actuellement",
    "does not fit now": "ne tient pas actuellement",
    " GiB held, size ": "GiB occupés, taille ",
    ": not enough free memory now": ": pas assez de mémoire libre actuellement",
    ": no installed model fits": ": aucun modèle installé ne convient",
    ": closest match for ": ": correspondance la plus proche pour ",
    " fits, slot is larger": "convient, le slot est plus grand",
    "its share of GPU time (last second)": "sa part du temps GPU (dernière seconde)",
    "not using the GPU right now": "n'utilise pas le GPU actuellement",
    "not reported by NVIDIA": "non signalé par NVIDIA",
    "whole GPU, shared by ": "GPU entier, partagé par ",
    "cannot be read right now": "illisible actuellement",
    "memory of GPU processes": "mémoire des processus GPU",
    "This GPU has its own memory, so only GPU processes use it.": "Ce GPU a sa propre mémoire, seuls les processus GPU l'utilisent donc.",
    "pool − reserve − GPU processes − held back": "pool − réserve − processus GPU − mis de côté",
    "The reserve (": "La réserve (",
    " GiB) must always stay free for the system and other programs. Held back is memory promised to models that are stopped now.": "GiB) doit toujours rester libre pour le système et les autres programmes. « Mis de côté » est la mémoire promise aux modèles actuellement arrêtés.",
    "A split must leave the machine in the green zone (up to ": "Un partage doit laisser la machine dans la zone verte (jusqu'à ",
    "%). Red starts at ": "%). Le rouge commence à ",
    "smaller of ": "la plus petite de ",
    "Both rules must hold at the same time, so the stricter one decides. Today that is Room ": "Les deux règles doivent s'appliquer en même temps, c'est donc la plus stricte qui décide. Aujourd'hui, c'est la marge ",
    "B (green zone)": "B (zone verte)",
    "fill the free memory with the planned sizes, each plus a ": "remplir la mémoire libre avec les tailles prévues, chacune plus une marge de ",
    " GiB margin": "GiB",
    " GiB, then the rest": "GiB, puis le reste",
    " GiB each": "GiB chacun",
    " (last slot: ": "(dernier slot : ",
    " Free is below zero, so nothing fits.": "La mémoire libre est sous zéro, rien ne tient donc.",
    "More slots do not give more compute, so the suggestion never goes above the maximum (": "Plus de slots ne donnent pas plus de calcul, la suggestion ne dépasse donc jamais le maximum (",
    ") and never below the slots in use.": ") et jamais en dessous des slots utilisés.",
    "your cap ": "votre plafond ",
    "automatic: hard maximum ": "automatique : maximum strict ",
    "No cap typed: the ceiling follows what memory allows, up to the hard maximum.": "Aucun plafond saisi : le plafond suit ce que la mémoire permet, jusqu'au maximum strict.",
    "Apply changes nothing when this equals the current value (": "Appliquer ne change rien lorsque cela est égal à la valeur actuelle (",
    "Result: no room for another workload. Memory is at ": "Résultat : plus de place pour un autre workload. La mémoire est à ",
    "% and only ": "% et seulement ",
    " GiB are left before a rule is broken.": "GiB restent avant qu'une règle soit enfreinte.",
    " more workload": "workload(s) supplémentaire(s)",
    " fit. Slots memory allows: ": "conviennent. Slots que la mémoire permet : ",
    " (the last slot takes the rest: ": "(le dernier slot prend le reste : ",
    "Slot plan (live): the memory each workload gets, plus a ": "Plan des slots (en direct) : la mémoire que reçoit chaque workload, plus une ",
    " GiB safety margin on top": "GiB de marge de sécurité en plus",
    "the rest (remainder)": "le reste (solde)",
    " GiB growth room + margin": "GiB de marge de croissance + marge",
    "does not fit": "ne tient pas",
    "No workload fits and nothing is running.": "Aucun workload ne convient et rien ne tourne.",
    "What this means:": "Ce que cela signifie :",
    " GiB, and every slot is smaller": "GiB, et chaque slot est plus petit",
    " (the biggest is ": "(le plus grand est ",
    ". The plan has no slot for it.": ". Le plan n'a pas de slot pour lui.",
    "It cannot be loaded now:": "Il ne peut pas être chargé maintenant :",
    "To keep it inside the plan:": "Pour le garder dans le plan :",
    "make one slot at least ": "créez un slot d'au moins ",
    " GiB in Settings.": "GiB dans les paramètres.",
    "If you load it now:": "Si vous le chargez maintenant :",
    "it still works. It runs in its own slot called Extra, and ": "cela fonctionne quand même. Il s'exécute dans son propre slot appelé Extra, et ",
    " GiB are free, enough for ": "GiB sont libres, assez pour ",
    " GiB (its need plus the margin). The plan does not reserve room for Extra, so it can take memory that other slots were planned to get.": "GiB (son besoin plus la marge). Le plan ne réserve pas de place pour Extra, il peut donc prendre de la mémoire que d'autres slots devaient recevoir.",
    "the green zone limit (greenPercent ": "la limite de la zone verte (greenPercent ",
    "the memory reserve (reserveGiB ": "la réserve de mémoire (reserveGiB ",
    " GiB (its need plus the margin) but only ": "GiB (son besoin plus la marge) mais seulement ",
    " GiB are free. Making a slot bigger does not help; the limit is ": "GiB sont libres. Agrandir un slot n'aide pas ; la limite est ",
    "(1) unload a running model to free memory; (2) in Settings, ": "(1) décharger un modèle en cours pour libérer de la mémoire ; (2) dans les paramètres, ",
    ", which leaves less spare memory for the system; (3) use a smaller model. Afterwards, make one slot at least ": ", ce qui laisse moins de mémoire de réserve au système ; (3) utiliser un modèle plus petit. Ensuite, créez un slot d'au moins ",
    "Open slot sizes": "Ouvrir les tailles de slots",
    "Opens Settings at the slot sizes. Click the red pen there to edit them.": "Ouvre les paramètres aux tailles de slots. Cliquez sur le crayon rouge pour les modifier.",
    " It runs outside the plan, as Extra. Nothing stops it automatically: the alarm warns you when memory gets low.": "Il s'exécute en dehors du plan, comme Extra. Rien ne l'arrête automatiquement : l'alarme vous avertit lorsque la mémoire devient faible.",
    "no slot is big enough": "aucun slot n'est assez grand",
    ". Loading it takes whichever slot is free; once it runs, the plan counts it in the smallest of your typed slots that holds it.": ". Le chargement prend n'importe quel slot libre ; une fois en cours, le plan le compte dans le plus petit de vos slots saisis qui le contient.",
    "The model is loading its weights; this can take several minutes. Unload is possible when it is ready.": "Le modèle charge ses poids ; cela peut prendre plusieurs minutes. Le déchargement est possible lorsqu'il est prêt.",
    "The model is stopped on paper, but its pod or its GPU memory is not gone yet. The slot is free only when this sign has gone.": "Le modèle est arrêté sur le papier, mais son pod ou sa mémoire GPU n'a pas encore disparu. Le slot n'est libre que lorsque ce signe a disparu.",
    "The model is loaded and ready to answer.": "Le modèle est chargé et prêt à répondre.",
    "Load vLLM ": "Load vLLM ",
    "Unload vLLM ": "Unload vLLM ",
    "not possible now (install first, or a job is running)": "impossible maintenant (installez d'abord, ou une tâche est en cours)",
    "administrator needed: open the KslotFit icon again and choose administrator": "administrateur requis : rouvrez l'icône KslotFit et choisissez administrateur",
    "The model is already unloading: wait until it shows stopped.": "Le modèle est déjà en cours de déchargement : attendez qu'il s'affiche comme arrêté.",
    "Force load vLLM ": "Force load vLLM ",
    "Loads the model outside the plan, past the green limit. ": "Charge le modèle en dehors du plan, au-delà de la limite verte. ",
    "fits this box": "tient dans cette case",
    "its own memory setting holds it": "son propre réglage de mémoire le contient",
    "not a vLLM model": "pas un modèle vLLM",
    "fits, slot is larger": "convient, le slot est plus grand",
    "Models are not listed: ": "Les modèles ne sont pas listés : ",
    "No vLLM models found (selector: ": "Aucun modèle vLLM trouvé (sélecteur : ",
    "no model is running": "aucun modèle n'est en cours d'exécution",
    "Unload all models, or choose which ones, and close the window afterwards": "Décharger tous les modèles, ou choisir lesquels, puis fermer la fenêtre",
    " The window closes when all have stopped.": "La fenêtre se ferme lorsque tous sont arrêtés.",
    ". The window closes in a few seconds: you can close this browser tab. To start it again use the desktop icon, or run: sudo kslotfit gui": ". La fenêtre se ferme dans quelques secondes : vous pouvez fermer cet onglet du navigateur. Pour la relancer, utilisez l'icône du bureau ou exécutez : sudo kslotfit gui",
    ". Forced load: outside the plan.": ". Chargement forcé : en dehors du plan.",
    ". The pod and its GPU memory are gone. The model files stay on disk, so the next load is fast.": ". Le pod et sa mémoire GPU ont disparu. Les fichiers du modèle restent sur le disque, le prochain chargement est donc rapide.",
    " did not finish: see the log": "ne s'est pas terminé : voir le journal",
    "You decide: unload the model that is loading (its Unload button), or close programs from the list below. The alarm ends when enough memory is free again. Nothing is stopped automatically.": "Vous décidez : déchargez le modèle en cours de chargement (son bouton Décharger) ou fermez des programmes de la liste ci-dessous. L'alarme se termine lorsque assez de mémoire est de nouveau libre. Rien n'est arrêté automatiquement.",
    " The browser blocks the sound until you click once anywhere in this window.": "Le navigateur bloque le son tant que vous n'avez pas cliqué une fois n'importe où dans cette fenêtre.",
    "Biggest other programs (close what you do not need; sizes are approximate):": "Plus gros autres programmes (fermez ce dont vous n'avez pas besoin ; les tailles sont approximatives) :",
    "Playing three beeps...": "Lecture de trois bips…",
    "You should have heard three beeps. If not, check the volume of this computer and that this browser tab is not muted.": "Vous auriez dû entendre trois bips. Sinon, vérifiez le volume de cet ordinateur et que cet onglet du navigateur n'est pas en sourdine.",
    "The browser did not allow sound. Click once in this window and try again.": "Le navigateur n'a pas autorisé le son. Cliquez une fois dans cette fenêtre et réessayez.",
    "Force load vLLM: ": "Force load vLLM : ",
    "Load vLLM: ": "Load vLLM : ",
    "Unload vLLM: ": "Unload vLLM : ",
    "KslotFit is not answering": "KslotFit ne répond pas",
    "What will be started: the same as Start vLLM: kubectl scale deployment/": "Ce qui sera démarré : la même chose que Start vLLM : kubectl scale deployment/",
    " --replicas=1, then waits up to 15 minutes until the model is ready. The model keeps its own memory setting.": "--replicas=1, puis attend jusqu'à 15 minutes que le modèle soit prêt. Le modèle garde son propre réglage de mémoire.",
    "What will be stopped: the same as Stop vLLM: kubectl scale deployment/": "Ce qui sera arrêté : la même chose que Stop vLLM : kubectl scale deployment/",
    " --replicas=0, then waits up to 3 minutes until its pod is gone. Requests still running are cut off.": "--replicas=0, puis attend jusqu'à 3 minutes que son pod ait disparu. Les requêtes encore en cours sont interrompues.",
    "Forced load, outside the plan. ": "Chargement forcé, en dehors du plan. ",
    "Risks you accept: the model runs outside the plan and past the green limit. Memory can run out while it loads, which can freeze the machine or stop other workloads. Nothing stops it automatically. The alarm warns you if memory gets low: then unload the model, or close other programs. Type force to accept.": "Risques que vous acceptez : le modèle s'exécute en dehors du plan et au-delà de la limite verte. La mémoire peut manquer pendant le chargement, ce qui peut figer la machine ou arrêter d'autres workloads. Rien ne l'arrête automatiquement. L'alarme vous avertit si la mémoire devient faible : déchargez alors le modèle ou fermez d'autres programmes. Saisissez force pour accepter.",
    "A check failed: this cannot be done now.": "Une vérification a échoué : cela ne peut pas être fait maintenant.",
    "Unload and close": "Décharger et fermer",
    "Leave the vLLMs running": "Laisser les vLLM en cours d'exécution",
    "Close KslotFit (no vLLM is running, nothing to unload)": "Fermer KslotFit (aucun vLLM n'est en cours, rien à décharger)",
    " checking requests…": "vérification des requêtes…",
    "KslotFit is closed. Models and slots were not changed. You can close this browser tab. To start it again use the desktop icon, or run: sudo kslotfit gui": "KslotFit est fermé. Les modèles et les slots n'ont pas été modifiés. Vous pouvez fermer cet onglet du navigateur. Pour le relancer, utilisez l'icône du bureau ou exécutez : sudo kslotfit gui",
    "No running workload with measured memory.": "Aucun workload en cours avec une mémoire mesurée.",
    "Settings are not loaded yet.": "Les paramètres ne sont pas encore chargés.",
    "Sizes copied to Settings: adjust them there and save.": "Tailles copiées dans les paramètres : ajustez-les là-bas et enregistrez.",
    "more workloads fit": "workloads supplémentaires conviennent",
    "Free memory filled with your planned sizes (each plus a ": "Mémoire libre remplie avec vos tailles prévues (chacune plus une marge de ",
    " GiB margin); the last slot is the rest. Without sizes: free memory divided by perPodGiB + margin.": "GiB) ; le dernier slot est le reste. Sans tailles : mémoire libre divisée par perPodGiB + marge.",
    " (capped at ": "(plafonné à ",
    " (memory allows ": "(la mémoire autorise ",
    ", your cap is ": ", votre plafond est ",
    " (your cap is ": "(votre plafond est ",
    " (automatic ceiling)": "(plafond automatique)",
    "reserve + held back": "réserve + mis de côté",
    "free after reserve (Room A)": "libre après réserve (marge A)",
    "dashed lines: green limit ": "lignes en pointillé : limite verte ",
    "% and red limit ": "% et limite rouge ",
    "Full name: ": "Nom complet : ",
    "no workload asks for a GPU slot": "aucun workload ne demande de slot GPU",
    "no process uses the GPU memory": "aucun processus n'utilise la mémoire GPU",
    " compute has stayed in the red zone (": "Le calcul est resté dans la zone rouge (",
    "How many slots": "Combien de slots",
    "Memory and limits": "Mémoire et limites",
    "Safety checks before a change": "Vérifications de sécurité avant une modification",
    "Waiting and timeouts": "Attentes et délais",
    "Where things are in Kubernetes": "Où se trouvent les éléments dans Kubernetes",
    "Force load and low-memory alarm (with sound test)": "Chargement forcé et alarme de mémoire faible (avec test du son)",
    "Names shown in the window": "Noms affichés dans la fenêtre",
    "Window, backups, log and tools": "Fenêtre, sauvegardes, journal et outils",
    "Normal users (view only)": "Utilisateurs normaux (lecture seule)",
    "too small to use": "trop petit pour être utilisé",
    " GiB, in use by ": "GiB, utilisés par ",
    "in use by ": "utilisé par ",
    "no slot yet (Apply adds slots)": "pas encore de slot (Appliquer ajoute des slots)",
    "what is left: calculated": "ce qui reste : calculé",
    "this split holds a running workload": "ce partage contient un workload en cours",
    "Type a number above 0 in every slot box.": "Saisissez un nombre supérieur à 0 dans chaque case Slot.",
    "Cannot calculate now: KslotFit is not answering.": "Calcul impossible maintenant : KslotFit ne répond pas.",
    "This is a what-if plan, not what is used now. Every slot reserves its size plus a ": "Ceci est un plan hypothétique, pas ce qui est utilisé maintenant. Chaque slot réserve sa taille plus une marge de ",
    " GiB margin, loaded or not, so you can see whether all slots can be full at the same time. Room left = what remains after reserving this slot and the ones above it. The last slot is the rest: whatever is left after all the others.": "GiB, chargé ou non, afin que vous voyiez si tous les slots peuvent être pleins en même temps. Place restante = ce qui reste après réservation de ce slot et de ceux au-dessus. Le dernier slot est le reste : ce qui reste après tous les autres.",
    "Slot": "Slot",
    "Size": "Taille",
    "Reserved (size + margin)": "Réservé (taille + marge)",
    "Room left after reserving": "Place restante après réservation",
    "Result": "Résultat",
    "Room at the start": "Place au départ",
    "free memory + what running models hold": "mémoire libre + ce que les modèles en cours occupent",
    ": the rest": ": le reste",
    "what is left after all the other slots": "ce qui reste après tous les autres slots",
    " (not reserved)": "(non réservé)",
    "short by ": "il manque ",
    "in use; the room is over-booked by ": "utilisé ; la place est surréservée de ",
    "in use; if it fills its slot the room is over-booked by ": "utilisé ; s'il remplit son slot, la place est surréservée de ",
    "in use (its full size stays reserved: the model can still grow)": "utilisé (sa taille complète reste réservée : le modèle peut encore grandir)",
    "slot of ": "slot de ",
    "fits: can be loaded": "convient : peut être chargé",
    "does not fit: needs ": "ne convient pas : a besoin de ",
    " but only ": "mais seulement ",
    "not reserved: ": "non réservé : ",
    " is more than ": "est supérieur à ",
    " extra slot": "slot supplémentaire",
    " in the room. Nothing is saved until you click Save settings.": "dans la place. Rien n'est enregistré tant que vous ne cliquez pas sur Enregistrer les paramètres.",
    "GPU figures come from the GPU driver.": "Les valeurs GPU proviennent du pilote GPU.",
    "Kubernetes could not be read (": "Kubernetes n'a pas pu être lu (",
    "). Only GPU figures from the GPU driver are shown. What to do: start the cluster; this page switches back by itself.": "). Seules les valeurs GPU du pilote GPU sont affichées. Que faire : démarrez le cluster ; cette page revient d'elle-même.",
    "the cluster, read with the administrator login. ": "le cluster, lu avec la connexion administrateur. ",
    "The read-only KslotFit account could not read Kubernetes (": "Le compte en lecture seule de KslotFit n'a pas pu lire Kubernetes (",
    "). Only GPU figures from the GPU driver are shown. What to do: ask the administrator to check the account (Help, topic 13); this page tries again by itself.": "). Seules les valeurs GPU du pilote GPU sont affichées. Que faire : demandez à l'administrateur de vérifier le compte (Aide, sujet 13) ; cette page réessaie d'elle-même.",
    "Cluster facts come from the read-only KslotFit account (kubeconfig file ": "Les faits du cluster proviennent du compte en lecture seule de KslotFit (fichier kubeconfig ",
    " You cannot change anything.": "Vous ne pouvez rien modifier.",
    "No read-only KslotFit account was found (looked for: ": "Aucun compte en lecture seule de KslotFit n'a été trouvé (recherché : ",
    "), so Kubernetes was not read (": "), Kubernetes n'a donc pas été lu (",
    "). Only GPU figures from the GPU driver are shown. What to do: ask the administrator to set up the read-only account (Help, topic 13).": "). Seules les valeurs GPU du pilote GPU sont affichées. Que faire : demandez à l'administrateur de configurer le compte en lecture seule (Aide, sujet 13).",
    "No read-only KslotFit account file was found (looked for: ": "Aucun fichier de compte en lecture seule de KslotFit n'a été trouvé (recherché : ",
    "), so the cluster facts were read with this user's own kubectl login. ": "), les faits du cluster ont donc été lus avec la propre connexion kubectl de cet utilisateur. ",
    "read at ": "lu à ",
    " · programs started so far: ": "· programmes démarrés jusqu'ici : ",
    "monitor only: no Kubernetes": "surveillance seule : pas de Kubernetes",
    "normal user: view only": "utilisateur normal : lecture seule",
    "Monitor only.": "Surveillance seule.",
    " Kubernetes is not reachable from this machine, so KslotFit shows only what the GPU reports: compute, memory and the processes that use it. Slots, the slot budget and Apply need Kubernetes and are hidden. This page checks again by itself, so it switches to the full view once Kubernetes answers.": "Kubernetes n'est pas joignable depuis cette machine ; KslotFit n'affiche donc que ce que le GPU signale : calcul, mémoire et processus qui l'utilisent. Les slots, le budget de slots et Appliquer nécessitent Kubernetes et sont masqués. Cette page vérifie à nouveau d'elle-même et passe à la vue complète dès que Kubernetes répond.",
    "Administrator mode.": "Mode administrateur.",
    "Normal user: view only.": "Utilisateur normal : lecture seule.",
    " You can look at everything on the Performance tab, but you cannot install, save settings, apply, roll back, load or unload models.": "Vous pouvez tout consulter dans l'onglet Performance, mais vous ne pouvez pas installer, enregistrer les paramètres, appliquer, revenir en arrière, charger ou décharger des modèles.",
    "To make changes:": "Pour effectuer des modifications :",
    " open the KslotFit icon again and choose the administrator option (it restarts the window). From a terminal: press Ctrl+C where KslotFit runs, then start it with:": "rouvrez l'icône KslotFit et choisissez l'option administrateur (la fenêtre redémarre). Depuis un terminal : appuyez sur Ctrl+C là où KslotFit s'exécute, puis lancez-le avec : ",
    "Then reload this page: the yellow tag under the name changes to ADMINISTRATOR.": "Rechargez ensuite cette page : l'étiquette jaune sous le nom passe à ADMINISTRATEUR.",
    "Normal user · view only": "Utilisateur normal · lecture seule",
    "You are a normal user: you can look at everything but cannot change anything. To change, open KslotFit again and choose administrator.": "Vous êtes un utilisateur normal : vous pouvez tout consulter mais rien modifier. Pour modifier, rouvrez KslotFit et choisissez administrateur.",
    "View only: administrator needed": "Lecture seule : administrateur requis",
    "Yes. The install step was done: the settings file exists (": "Oui. L'étape d'installation a été faite : le fichier de paramètres existe (",
    "). This does not say whether the window is running; you are looking at it, so it is.": "). Cela ne dit pas si la fenêtre est en cours d'exécution ; vous la regardez, donc oui.",
    "No. The settings file was not found (": "Non. Le fichier de paramètres est introuvable (",
    "). Use the Show install dialog button, or run: sudo kslotfit install": "). Utilisez le bouton Afficher la fenêtre d'installation, ou exécutez : sudo kslotfit install",
    "Settings file: ": "Fichier de paramètres : ",
    ". Saving needs the administrator mode: open the KslotFit icon again and choose administrator.": ". L'enregistrement nécessite le mode administrateur : rouvrez l'icône KslotFit et choisissez administrateur.",
    "Monitor only: Kubernetes is not reachable, so nothing can be applied or undone here.": "Surveillance seule : Kubernetes n'est pas joignable, rien ne peut donc être appliqué ni annulé ici.",
    "View only: open the KslotFit icon again and choose administrator to apply a change.": "Lecture seule : rouvrez l'icône KslotFit et choisissez administrateur pour appliquer une modification.",
    "Install KslotFit first (button 'Show install dialog' at the top).": "Installez d'abord KslotFit (bouton « Afficher la fenêtre d'installation » en haut).",
    "memory fits ": "la mémoire permet ",
    " (a folder that only root can read).": "(un dossier que seul root peut lire).",
    "How many backups exist: start the window with sudo to see.": "Combien de sauvegardes existent : lancez la fenêtre avec sudo pour le voir.",
    ". Undo would set ": ". Annuler remettrait ",
    "Space: one backup is about ": "Espace : une sauvegarde fait environ ",
    ". Free on that disk: ": ". Libre sur ce disque : ",
    ". That is below the limit of ": ". C'est en dessous de la limite de ",
    ", so a change is refused until space is freed.": ", une modification est donc refusée tant que de l'espace n'est pas libéré.",
    "Rollback status: start the window with sudo to see it.": "État du rollback : lancez la fenêtre avec sudo pour le voir.",
    "Backup check: the newest backup (": "Vérification de la sauvegarde : la sauvegarde la plus récente (",
    ") can be restored. Every change also reads its new backup back before touching the cluster.": ") peut être restaurée. Chaque modification relit aussi sa nouvelle sauvegarde avant de toucher le cluster.",
    "Backup check: the newest backup cannot be restored (": "Vérification de la sauvegarde : la sauvegarde la plus récente ne peut pas être restaurée (",
    "Rollback proven on ": "Rollback prouvé le ",
    "). Real changes are allowed.": "). Les vraies modifications sont autorisées.",
    "Rollback not proven yet: the first change on this machine is a rollback rehearsal (change, check, restore, check). The rehearsal is switched on and locked until it passes.": "Rollback pas encore prouvé : la première modification sur cette machine est un essai à blanc de rollback (modifier, vérifier, restaurer, vérifier). L'essai à blanc est activé et verrouillé jusqu'à sa réussite.",
    "The GPU is idle and no GPU workload is running. You can go on to step 3.": "Le GPU est inactif et aucun workload GPU n'est en cours. Vous pouvez passer à l'étape 3.",
    "⚠ loss accepted": "⚠ perte acceptée",
    "wanted slots must be at least 1": "les slots souhaités doivent être au moins 1",
    "no change: wanted slots equal the slots now": "aucune modification : les slots souhaités sont égaux aux slots actuels",
    " slot(s) are in use: cannot go below that": "slot(s) sont utilisés : impossible de descendre en dessous",
    "ceiling is ": "le plafond est ",
    ": raise slotCeiling in Settings first (memory would fit ": ": augmentez d'abord slotCeiling dans les paramètres (la mémoire permettrait ",
    "above hardMaxSlots (": "au-dessus de hardMaxSlots (",
    "): raise hardMaxSlots in Settings first (memory would fit ": ") : augmentez d'abord hardMaxSlots dans les paramètres (la mémoire permettrait ",
    " slot(s) in the green zone": "slot(s) dans la zone verte",
    "rollback is not proven yet: the first change must be a rehearsal": "le rollback n'est pas encore prouvé : la première modification doit être un essai à blanc",
    "working: please wait": "en cours : veuillez patienter",
    "nothing to undo: the newest backup holds ": "rien à annuler : la sauvegarde la plus récente contient ",
    " slot(s) and the cluster has ": "slot(s) et le cluster en a ",
    "newest backup: ": "sauvegarde la plus récente : ",
    "✖ must be exactly \"": "✖ doit être exactement \"",
    "\" (you typed \"": "\" (vous avez saisi \"",
    "KslotFit has closed as you asked. You can close this browser tab. To start it again use the desktop icon, or run: sudo kslotfit gui": "KslotFit s'est fermé comme demandé. Vous pouvez fermer cet onglet du navigateur. Pour le relancer, utilisez l'icône du bureau ou exécutez : sudo kslotfit gui",
    "KslotFit is not answering (was it stopped?)": "KslotFit ne répond pas (a-t-il été arrêté ?)",
    "no changes to save": "aucune modification à enregistrer",
    " (the sizes are saved largest first, so the boxes are back in that order)": "(les tailles sont enregistrées de la plus grande à la plus petite, les cases sont donc remises dans cet ordre)",
    "These settings are written to the settings file. Nothing in the cluster changes now.": "Ces paramètres sont écrits dans le fichier de paramètres. Rien ne change dans le cluster maintenant.",
    " The sizes are saved largest first; the last slot is always the rest.": "Les tailles sont enregistrées de la plus grande à la plus petite ; le dernier slot est toujours le reste.",
    "saved to ": "enregistré dans ",
    "working... the device plugin restart can take a few minutes": "en cours… le redémarrage du device plugin peut prendre quelques minutes",
    "exit code ": "code de sortie ",
    "This machine does not meet the minimum requirements (see the red lines in the machine check). Installing is not possible.": "Cette machine ne répond pas aux exigences minimales (voir les lignes rouges de la vérification de la machine). L'installation est impossible.",
    "This window was opened as a normal user, so it can only show. To install: press Cancel, open the KslotFit icon again and choose administrator (or in a terminal: sudo ./kslotfit gui)": "Cette fenêtre a été ouverte en tant qu'utilisateur normal, elle ne peut donc qu'afficher. Pour installer : appuyez sur Annuler, rouvrez l'icône KslotFit et choisissez administrateur (ou dans un terminal : sudo ./kslotfit gui)",
    "Ready: type the word install, then press OK.": "Prêt : saisissez le mot install, puis appuyez sur OK.",
    "Installed: what was set up": "Installé : ce qui a été configuré",
    "KslotFit is installed. The cluster was not touched. Press Close.": "KslotFit est installé. Le cluster n'a pas été touché. Appuyez sur Fermer."
  }
});
