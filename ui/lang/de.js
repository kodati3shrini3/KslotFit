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
    "does not fit: no memory is left for it": "passt nicht: Es ist kein Speicher dafür übrig", // Settings tab, what-if table
    "Click the red pen, then edit the sizes in the slot boxes below.": "Klicken Sie auf den roten Stift und bearbeiten Sie dann die Grössen in den Slot-Feldern unten.", // Settings tab, hint beside the pen of plannedGiB
    "KslotFit plans and sets GPU slots for Kubernetes.": "KslotFit plant und setzt GPU-Slots für Kubernetes.", // Performance tab: notice beside the memory gauge
    "GPU time:": "GPU-Zeit:", // Performance tab: notice beside the memory gauge
    "shared equally between all GPU processes. A slot has no fixed share, and more slots do not give more compute.": "wird gleichmässig auf alle GPU-Prozesse verteilt. Ein Slot hat keinen festen Anteil, und mehr Slots bringen nicht mehr Rechenleistung.", // Performance tab: notice beside the memory gauge
    "Memory:": "Speicher:", // Performance tab: notice beside the memory gauge
    "other programs, such as Docker containers, use the same memory. The more they use, the less room there is for models. KslotFit counts this memory but does not control it.": "Andere Programme, zum Beispiel Docker-Container, nutzen denselben Speicher. Je mehr sie belegen, desto weniger Platz bleibt für Modelle. KslotFit zählt diesen Speicher mit, steuert ihn aber nicht.", // Performance tab: notice beside the memory gauge
    "other programs that use the GPU take GPU memory too. The more they use, the less room there is for models. KslotFit counts this memory but does not control it.": "Auch andere Programme, die die GPU nutzen, belegen GPU-Speicher. Je mehr sie belegen, desto weniger Platz bleibt für Modelle. KslotFit zählt diesen Speicher mit, steuert ihn aber nicht.", // Performance tab: notice beside the memory gauge
    "What do you want to do?": "Was möchten Sie tun?", // Settings tab: when to use Apply
    "Use the Apply tab?": "Reiter «Anwenden» verwenden?", // Settings tab: when to use Apply
    "What to do": "Was zu tun ist", // Settings tab: when to use Apply
    "Yes": "Ja", // Settings tab: when to use Apply
    "No": "Nein", // Settings tab: when to use Apply
    "Have more slots": "Mehr Slots haben", // Settings tab: when to use Apply
    "Have fewer slots": "Weniger Slots haben", // Settings tab: when to use Apply
    "Save, then go to Apply": "Speichern, dann zu «Anwenden» gehen", // Settings tab: when to use Apply
    "Change a slot size or margin, and the number of slots stays the same": "Eine Slot-Grösse oder den Sicherheitsraum ändern, und die Anzahl der Slots bleibt gleich", // Settings tab: when to use Apply
    "Just save": "Einfach speichern", // Settings tab: when to use Apply
    "Change anything else, for example the alarm, names or waiting times": "Etwas anderes ändern, zum Beispiel den Alarm, Namen oder Wartezeiten", // Settings tab: when to use Apply
    "Change a setting marked Locked here": "Eine Einstellung mit «Hier gesperrt» ändern", // Settings tab: when to use Apply
    "Change it in the settings file, then start KslotFit again": "In der Einstellungsdatei ändern, dann KslotFit neu starten", // Settings tab: when to use Apply
    "Not sure? Type the new value: KslotFit tells you beside Save settings whether you need Apply.": "Nicht sicher? Geben Sie den neuen Wert ein: KslotFit sagt Ihnen neben «Einstellungen speichern», ob Sie «Anwenden» brauchen.", // Settings tab: when to use Apply
    "What the tag beside a setting means": "Was das Etikett neben einer Einstellung bedeutet", // Settings tab: when to use Apply
    "Type to check": "Zum Prüfen tippen", // Settings tab: when to use Apply
    "Type a new value. The tag then changes to Need to Apply or to Immediate change.": "Geben Sie einen neuen Wert ein. Das Etikett wechselt dann zu «Anwenden» nötig oder zu Sofortige Änderung.", // Settings tab: when to use Apply
    "Just save. The new value works at once.": "Einfach speichern. Der neue Wert gilt sofort.", // Settings tab: when to use Apply
    "Need to Apply": "«Anwenden» nötig", // Settings tab: labels, answer while typing, tooltips
    "Immediate change": "Sofortige Änderung", // Settings tab: labels, answer while typing, tooltips
    "Locked here": "Hier gesperrt", // Settings tab: labels, answer while typing, tooltips
    "To use it:": "So wird es verwendet:", // Settings tab: labels, answer while typing, tooltips
    "Use the Apply tab to make the change.": "Verwenden Sie den Reiter «Anwenden», um die Änderung vorzunehmen.", // Settings tab: labels, answer while typing, tooltips
    "The change is made immediately on save.": "Die Änderung erfolgt sofort beim Speichern.", // Settings tab: labels, answer while typing, tooltips
    "Change it in the settings file as administrator, then start KslotFit again.": "Ändern Sie es als Administrator in der Einstellungsdatei und starten Sie KslotFit neu.", // Settings tab: labels, answer while typing, tooltips
    "Type a new value: the label shows whether you need the Apply tab.": "Geben Sie einen neuen Wert ein: Das Etikett zeigt, ob Sie den Reiter «Anwenden» brauchen.", // Settings tab: labels, answer while typing, tooltips
    "This change does not need Apply. Just save.": "Diese Änderung braucht kein «Anwenden». Einfach speichern.", // Settings tab: labels, answer while typing, tooltips
    "Checking whether Apply is needed...": "Es wird geprüft, ob «Anwenden» nötig ist…", // Settings tab: labels, answer while typing, tooltips
    "Cannot tell whether Apply is needed: {why}": "Es lässt sich nicht sagen, ob «Anwenden» nötig ist: {why}", // Settings tab: labels, answer while typing, tooltips
    "Need to Apply after saving: slots {1} → {2}.": "Nach dem Speichern ist «Anwenden» nötig: Slots {1} → {2}.", // Settings tab: labels, answer while typing, tooltips
    "Need to Apply after saving, only to remove empty slots: {1} → {2}. You can also leave them.": "Nach dem Speichern ist «Anwenden» nötig, nur um leere Slots zu entfernen: {1} → {2}. Sie können sie auch lassen.", // Settings tab: labels, answer while typing, tooltips
    "Test low-memory alarm": "Alarm für wenig Speicher testen", // Settings tab: labels, answer while typing, tooltips
    "Plays {1} beeps. Changes nothing.": "Spielt {1} Töne ab. Ändert nichts.", // Settings tab: labels, answer while typing, tooltips
    "Plays the sound you hear when free memory gets too low while a model loads or unloads. Use it to check that your speakers work.": "Spielt den Ton ab, den Sie hören, wenn der freie Speicher beim Laden oder Entladen eines Modells zu knapp wird. Prüfen Sie damit, ob Ihre Lautsprecher funktionieren.", // Settings tab: labels, answer while typing, tooltips
    "Opens every group with a triangle. Changes no setting.": "Öffnet jede Gruppe mit einem Dreieck. Ändert keine Einstellung.", // Settings tab: labels, answer while typing, tooltips
    "Closes every group with a triangle, so only its title shows. Changes no setting.": "Schliesst jede Gruppe mit einem Dreieck, sodass nur der Titel sichtbar ist. Ändert keine Einstellung.", // Settings tab: labels, answer while typing, tooltips
    "Opens every section with a triangle. Changes nothing.": "Öffnet jeden Abschnitt mit einem Dreieck. Ändert nichts.", // Settings tab: labels, answer while typing, tooltips
    "Closes every section with a triangle. Changes nothing.": "Schliesst jeden Abschnitt mit einem Dreieck. Ändert nichts.", // Settings tab: labels, answer while typing, tooltips
    "Opens every step with a triangle. Applies nothing.": "Öffnet jeden Schritt mit einem Dreieck. Wendet nichts an.", // Settings tab: labels, answer while typing, tooltips
    "Closes every step with a triangle. Applies nothing.": "Schliesst jeden Schritt mit einem Dreieck. Wendet nichts an.", // Settings tab: labels, answer while typing, tooltips
    "Opens all help topics.": "Öffnet alle Hilfethemen.", // Settings tab: labels, answer while typing, tooltips
    "Closes all help topics.": "Schliesst alle Hilfethemen.", // Settings tab: labels, answer while typing, tooltips
    "Shows which settings change immediately and which need the Apply tab.": "Zeigt, welche Einstellungen sofort wirken und welche den Reiter «Anwenden» brauchen.", // Settings tab: labels, answer while typing, tooltips
    "When to use Apply": "Wann «Anwenden» benutzen", // Settings tab, use of Apply, fold buttons and save button
    "Expand all": "Alle öffnen", // Settings tab, use of Apply, fold buttons and save button
    "Collapse all": "Alle schliessen", // Settings tab, use of Apply, fold buttons and save button
    "Nothing to save: no value was changed": "Nichts zu speichern: Kein Wert wurde geändert", // Settings tab, use of Apply, fold buttons and save button
    "Only the administrator can change them, in the settings file. Then start KslotFit again.": "Nur der Administrator kann sie ändern, in der Einstellungsdatei. Danach KslotFit neu starten.", // Settings tab, list of the settings that need Apply
    "Saved and in use now. This change does not need Apply: it does not change the number of slots.": "Gespeichert und bereits in Gebrauch. Diese Änderung braucht kein «Anwenden»: Sie ändert die Anzahl der Slots nicht.", // Settings tab, what a save means
    "KslotFit uses the new values as soon as you save. If the number of slots must change too, it tells you after saving, and only then you need Apply.": "KslotFit verwendet die neuen Werte, sobald Sie speichern. Wenn sich auch die Anzahl der Slots ändern muss, sagt es Ihnen das nach dem Speichern, und nur dann brauchen Sie «Anwenden».", // Settings tab, what a save means
    "no changes to save: these values are already saved and in use": "nichts zu speichern: Diese Werte sind bereits gespeichert und in Gebrauch", // Settings tab, what a save means
    "Slot {1} (the rest)": "Slot {1} (der Rest)", // Settings tab, what a save means
    "Undo last settings change": "Letzte Einstellungsänderung rückgängig machen", // Settings and Apply tab, reminder and undo of the last save
    "Apply is optional. Slots in the cluster now: {1}. Slots advised with your saved settings: {2}. You can leave it as it is.": "«Anwenden» ist freiwillig. Slots jetzt im Cluster: {1}. Empfohlene Slots mit Ihren gespeicherten Einstellungen: {2}. Sie können alles so lassen.", // Settings and Apply tab, reminder and undo of the last save
    "Do not want to apply? Undo puts your settings back as they were before the last save. The cluster is not changed.": "Sie möchten nicht anwenden? Rückgängig stellt Ihre Einstellungen wie vor dem letzten Speichern wieder her. Der Cluster wird nicht geändert.", // Settings and Apply tab, reminder and undo of the last save
    "The previous settings are back. The cluster was not changed.": "Die vorherigen Einstellungen sind wiederhergestellt. Der Cluster wurde nicht geändert.", // Settings and Apply tab, reminder and undo of the last save
    "This puts the settings back as they were before the last save. Nothing in the cluster changes now.": "Dies stellt die Einstellungen wie vor dem letzten Speichern wieder her. Im Cluster ändert sich jetzt nichts.", // Settings and Apply tab, reminder and undo of the last save
    "Changed your mind? Click Undo last settings change in Settings or in Apply.": "Doch nicht? Klicken Sie in «Einstellungen» oder «Anwenden» auf «Letzte Einstellungsänderung rückgängig machen».", // Settings and Apply tab, reminder and undo of the last save
    "Apply needed": "Anwenden nötig", // Settings tab, reminder that Apply is needed
    "Go to Apply": "Zu «Anwenden»", // Settings tab, reminder that Apply is needed
    "The cluster cannot be read now, so KslotFit cannot say whether Apply is needed. This line updates by itself.": "Der Cluster kann jetzt nicht gelesen werden, darum kann KslotFit nicht sagen, ob «Anwenden» nötig ist. Diese Zeile aktualisiert sich von selbst.", // Settings tab, reminder that Apply is needed
    "Apply needed. Slots in the cluster now: {1}. Slots advised with your saved settings: {2}. Saving did not change the cluster.": "«Anwenden» ist nötig. Slots jetzt im Cluster: {1}. Empfohlene Slots mit Ihren gespeicherten Einstellungen: {2}. Das Speichern hat den Cluster nicht geändert.", // Settings tab, reminder that Apply is needed
    "Apply is not needed: the cluster already has the advised number of slots ({1}).": "«Anwenden» ist nicht nötig: Der Cluster hat bereits die empfohlene Anzahl Slots ({1}).", // Settings tab, reminder that Apply is needed
    "Says whether Apply is needed. If it is, a red box with the button Go to Apply appears, and an amber dot stays on the Apply tab until the number of slots matches.": "Sagt, ob «Anwenden» nötig ist. Wenn ja, erscheint ein roter Kasten mit dem Button «Zu ‹Anwenden›», und ein gelber Punkt bleibt auf dem Reiter «Anwenden», bis die Anzahl der Slots übereinstimmt.", // Settings tab, reminder that Apply is needed
    "GPU slots and monitor for LLMs": "GPU-Slots und Monitor für LLMs", // page header (shell)
    "Text size": "Textgrösse", // page header (shell)
    "Language": "Sprache", // page header (shell)
    "Colour theme": "Farbschema", // page header (shell)
    "Light theme": "Helles Design", // page header (shell)
    "Dark theme": "Dunkles Design", // page header (shell)
    "Show install dialog": "Installationsdialog anzeigen", // page header (shell)
    "Help": "Hilfe", // page header (shell)
    "Help: a diagram of what happens, step by step, for every task": "Hilfe: ein Diagramm dessen, was Schritt für Schritt geschieht, für jede Aufgabe", // page header (shell)
    "About": "Info", // page header (shell)
    "About KslotFit: what it does and does not do, and who made it": "Info zu KslotFit: was es tut und was nicht, und wer es gemacht hat", // page header (shell)
    "Close KslotFit": "KslotFit schliessen", // page header (shell)
    "Close KslotFit: leave the models running, or unload some first. Restart with the desktop icon or: sudo kslotfit gui": "KslotFit schliessen: Die Modelle laufen weiter, oder entladen Sie zuerst einige. Neustart mit dem Desktop-Symbol oder: sudo kslotfit gui", // page header (shell)
    "KslotFit: GPU slots and monitor for LLMs": "KslotFit: GPU-Slots und Monitor für LLMs", // header, banner, tabs (shell)
    "Acknowledge (stop the beep)": "Bestätigen (Signalton beenden)", // header, banner, tabs (shell)
    "Administrator": "Administrator", // header, banner, tabs (shell)
    "Source of the facts:": "Quelle der Fakten:", // header, banner, tabs (shell)
    "the cluster, read with the administrator login. GPU figures come from the GPU driver.": "der Cluster, gelesen mit dem Administrator-Login. Die GPU-Werte stammen vom GPU-Treiber.", // header, banner, tabs (shell)
    "read at {1}:{2}:{3} · programs started so far: {4}": "gelesen um {1}:{2}:{3} · bisher gestartete Programme: {4}", // header, banner, tabs (shell)
    "Performance": "Leistung", // header, banner, tabs (shell)
    "What:": "Was:", // header, banner, tabs (shell)
    "the live picture of the GPU: compute, memory, every slot, the slot budget and the workloads. It only shows; it changes nothing.": "das Live-Bild der GPU: Rechenleistung, Speicher, jeder Slot, das Slot-Budget und die Workloads. Es zeigt nur an und ändert nichts.", // header, banner, tabs (shell)
    "Colour code:": "Farbcode:", // header, banner, tabs (shell)
    "MEMORY": "SPEICHER", // header, banner, tabs (shell)
    "blue arc,": "blauer Bogen,", // header, banner, tabs (shell)
    "COMPUTE": "RECHENLEISTUNG", // header, banner, tabs (shell)
    "purple arc. The thin outer ring shows the limits (green, amber, red); the number turns amber or red when the limit is passed.": "violetter Bogen. Der dünne äussere Ring zeigt die Grenzen (grün, gelb, rot); die Zahl wird gelb oder rot, wenn die Grenze überschritten ist.", // header, banner, tabs (shell)
    "Words:": "Begriffe:", // header, banner, tabs (shell)
    "workload = what you run; pod = how K3s runs it (one pod per workload).": "Workload = was Sie ausführen; Pod = wie K3s es ausführt (ein Pod pro Workload).", // header, banner, tabs (shell)
    "Settings": "Einstellungen", // header, banner, tabs (shell)
    "the limits KslotFit follows: memory reserve, slot ceiling, green and red zones, names of the cluster parts.": "die Grenzen, denen KslotFit folgt: Speicherreserve, Slot-Obergrenze, grüne und rote Zone, Namen der Cluster-Teile.", // header, banner, tabs (shell)
    "How:": "Wie:", // header, banner, tabs (shell)
    "fields are locked; click the red pen to edit one. Saving lists every change with its impact and asks for the word": "Die Felder sind gesperrt; klicken Sie auf den roten Stift, um eines zu ändern. Beim Speichern wird jede Änderung mit ihrer Auswirkung aufgelistet und das Wort", // header, banner, tabs (shell)
    "change": "change", // header, banner, tabs (shell)
    "Apply": "Anwenden", // header, banner, tabs (shell)
    "the guarded steps to change the number of GPU slots, or to undo the last change.": "die abgesicherten Schritte, um die Anzahl der GPU-Slots zu ändern oder die letzte Änderung rückgängig zu machen.", // header, banner, tabs (shell)
    "Safety:": "Sicherheit:", // header, banner, tabs (shell)
    "it checks load, memory and disk space, takes a backup first, and rolls back by itself if the check after the change fails. Needs sudo and a typed word.": "Es prüft Last, Speicher und Speicherplatz, macht zuerst ein Backup und setzt von selbst zurück, wenn die Prüfung nach der Änderung fehlschlägt. Braucht sudo und ein eingetipptes Wort.", // header, banner, tabs (shell)
    "GPU (one compute gauge and one memory gauge per GPU)": "GPU (eine Rechenleistungs-Anzeige und eine Speicher-Anzeige pro GPU)", // Performance tab
    "GPU {1} compute": "GPU {1} Rechenleistung", // Performance tab
    "Memory in use": "Belegter Speicher", // Performance tab
    "{1} GiB of {2} GiB (unified)": "{1} GiB von {2} GiB (vereinheitlicht)", // Performance tab
    "Slots (per used slot: GPU compute and memory held)": "Slots (pro belegtem Slot: GPU-Rechenleistung und belegter Speicher)", // Performance tab
    "Slot {1}": "Slot {1}", // Performance tab
    "ACTIVE": "AKTIV", // Performance tab
    "free": "frei", // Performance tab
    "available for a new workload": "verfügbar für einen neuen Workload", // Performance tab
    "size {1} GiB: no installed model fits": "Grösse {1} GiB: kein installiertes Modell passt", // Performance tab
    "whole GPU, one workload": "ganze GPU, ein Workload", // Performance tab
    "Slot –": "Slot –", // Performance tab
    "{1} % of pool, m/vllm (Running)": "{1} % des Pools, m/vllm (Läuft)", // Performance tab
    "Each workload's": "Die Anzeige", // Performance tab
    "gauge is its share of the GPU time in the last second (": "zeigt den Anteil jedes Workloads an der GPU-Zeit in der letzten Sekunde (", // Performance tab
    "read with nvidia-smi pmon, updated every second": "gelesen mit nvidia-smi pmon, jede Sekunde aktualisiert", // Performance tab
    "). A workload that is not computing shows \"idle\".": "). Ein Workload, der nicht rechnet, zeigt «idle» an.", // Performance tab
    "It is a share per second, not the millisecond rotation of the time slice. If the shares cannot be read, the gauge shows the whole GPU instead.": "Es ist ein Anteil pro Sekunde, nicht der Millisekunden-Wechsel der Zeitscheibe. Können die Anteile nicht gelesen werden, zeigt die Anzeige stattdessen die ganze GPU.", // Performance tab
    "Slots and budget": "Slots und Budget", // Performance tab
    "Read from {1} to {2}: from where you are now to what KslotFit recommends.": "Lesen Sie von {1} bis {2}: von Ihrem heutigen Stand bis zu dem, was KslotFit empfiehlt.", // Performance tab
    "Red = the settings behind that figure.": "Rot = die Einstellungen hinter diesem Wert.", // Performance tab
    "{1} of {2}": "{1} von {2}", // Performance tab
    "slots used": "Slots belegt", // Performance tab
    "{1}% green": "{1}% grün", // Performance tab
    "{1}% amber": "{1}% gelb", // Performance tab
    "{1}% red": "{1}% rot", // Performance tab
    "memory used": "Speicher belegt", // Performance tab
    "{1} GiB": "{1} GiB", // Performance tab
    "free memory for new workloads": "freier Speicher für neue Workloads", // Performance tab
    "more workloads fit of {1} GiB": "weitere Workloads passen hinein, je {1} GiB", // Performance tab
    "slots memory allows": "Slots, die der Speicher erlaubt", // Performance tab
    "recommended slots (your cap is {1})": "empfohlene Slots (Ihre Obergrenze ist {1})", // Performance tab
    "recommended slots (automatic ceiling)": "empfohlene Slots (automatische Obergrenze)", // Performance tab
    "How these numbers are calculated (live)": "So werden diese Zahlen berechnet (live)", // Performance tab
    "Step": "Schritt", // Performance tab
    "Formula": "Formel", // Performance tab
    "With today's numbers": "Mit den heutigen Zahlen", // Performance tab
    "Result": "Ergebnis", // Performance tab
    "Why": "Warum", // Performance tab
    "{1}. Memory in use": "{1}. Belegter Speicher", // Performance tab
    "pool − available": "Pool − verfügbar", // Performance tab
    "{1} GiB = {2}% (green)": "{1} GiB = {2}% (grün)", // Performance tab
    "CPU and GPU share one pool here, so everything the system does not report as available is in use by something.": "CPU und GPU teilen sich hier einen Pool; alles, was das System nicht als verfügbar meldet, wird also von etwas benutzt.", // Performance tab
    "{1}. Room A (reserve)": "{1}. Raum A (Reserve)", // Performance tab
    "available − reserve − held back": "verfügbar − Reserve − zurückgehalten", // Performance tab
    "The reserve ({1} GiB) must always stay free for the system and other programs. Held back is memory promised to models that are stopped now.": "Die Reserve ({1} GiB) muss immer für das System und andere Programme frei bleiben. Zurückgehalten ist Speicher, der Modellen zugesagt ist, die jetzt gestoppt sind.", // Performance tab
    "{1}. Room B (green zone)": "{1}. Raum B (grüne Zone)", // Performance tab
    "green limit × pool − in use − held back": "grüne Grenze × Pool − belegt − zurückgehalten", // Performance tab
    "A split must leave the machine in the green zone (up to {1}%). Red starts at {2}%.": "Eine Aufteilung muss die Maschine in der grünen Zone lassen (bis {1}%). Rot beginnt bei {2}%.", // Performance tab
    "{1}. Free for new workloads": "{1}. Frei für neue Workloads", // Performance tab
    "smaller of Room A and Room B": "der kleinere Wert von Raum A und Raum B", // Performance tab
    "smaller of {1} and {2}": "der kleinere Wert von {1} und {2}", // Performance tab
    "Both rules must hold at the same time, so the stricter one decides. Today that is Room B (green zone).": "Beide Regeln müssen gleichzeitig gelten, daher entscheidet die strengere. Heute ist das Raum B (grüne Zone).", // Performance tab
    "Both rules must hold at the same time, so the stricter one decides. Today that is Room A (reserve).": "Beide Regeln müssen gleichzeitig gelten, daher entscheidet die strengere. Heute ist das Raum A (Reserve).", // Performance tab
    "{1}. Extra workloads": "{1}. Zusätzliche Workloads", // Performance tab
    "fill the free memory with the planned sizes, each plus a {1} GiB margin": "den freien Speicher mit den geplanten Grössen füllen, jeweils plus {1} GiB Reserve", // Performance tab
    "{1} GiB; default {2} GiB each": "{1} GiB; Standard {2} GiB je Workload", // Performance tab
    "Running workloads keep their growth room (planned − measured + margin) free first. See the slot plan below.": "Laufende Workloads behalten zuerst ihren Wachstumsspielraum (geplant − gemessen + Reserve) frei. Siehe den Slot-Plan unten.", // Performance tab
    "{1}. Slots that fit": "{1}. Slots, die passen", // Performance tab
    "slots in use + extra workloads": "belegte Slots + zusätzliche Workloads", // Performance tab
    "Slots that are already used stay; the extra ones are what memory still allows.": "Bereits belegte Slots bleiben; die zusätzlichen sind das, was der Speicher noch erlaubt.", // Performance tab
    "{1}. Suggested ceiling": "{1}. Vorgeschlagene Obergrenze", // Performance tab
    "smaller of slots that fit and maximum": "der kleinere Wert von passenden Slots und Maximum", // Performance tab
    "More slots do not give more compute, so the suggestion never goes above the maximum ({1}) and never below the slots in use.": "Mehr Slots bringen nicht mehr Rechenleistung, daher liegt der Vorschlag nie über dem Maximum ({1}) und nie unter den belegten Slots.", // Performance tab
    "{1}. Ceiling in use": "{1}. Verwendete Obergrenze", // Performance tab
    "your cap, or automatic = the calculated ceiling": "Ihre Obergrenze oder automatisch = die berechnete Obergrenze", // Performance tab
    "your cap {1}": "Ihre Obergrenze {1}", // Performance tab
    "You typed a cap, so the proposal never goes above it.": "Sie haben eine Obergrenze eingegeben, daher geht der Vorschlag nie darüber hinaus.", // Performance tab
    "{1}. Proposed slots": "{1}. Vorgeschlagene Slots", // Performance tab
    "smaller of slots that fit and the ceiling in use": "der kleinere Wert von passenden Slots und der verwendeten Obergrenze", // Performance tab
    "Apply changes nothing when this equals the current value ({1}).": "Anwenden ändert nichts, wenn dieser Wert dem aktuellen Wert ({1}) entspricht.", // Performance tab
    "Result: {1} more workloads fit. Slots memory allows: {2}.": "Ergebnis: {1} weitere Workloads passen hinein. Slots, die der Speicher erlaubt: {2}.", // Performance tab
    "Result: no room for another workload. Memory is at {1}% and only {2} GiB are left before a rule is broken.": "Ergebnis: Kein Platz für einen weiteren Workload. Der Speicher ist bei {1}% und nur noch {2} GiB bleiben, bevor eine Regel verletzt wird.", // Performance tab
    "Slot plan (live): the memory each workload gets, plus a {1} GiB safety margin on top": "Slot-Plan (live): der Speicher, den jeder Workload erhält, plus {1} GiB Sicherheitsreserve obendrauf", // Performance tab
    "Slot": "Slot", // Performance tab
    "Workload": "Workload", // Performance tab
    "Planned size": "Geplante Grösse", // Performance tab
    "Measured now": "Jetzt gemessen", // Performance tab
    "Memory held for it": "Dafür reservierter Speicher", // Performance tab
    "Models you can load here": "Modelle, die Sie hier laden können", // Performance tab
    "Action": "Aktion", // Performance tab
    "planned workload": "geplanter Workload", // Performance tab
    "{1} GiB (incl. {2} margin)": "{1} GiB (inkl. {2} Reserve)", // Performance tab
    "default size (perPodGiB)": "Standardgrösse (perPodGiB)", // Performance tab
    "none: no stopped model fits this slot": "keines: Kein gestopptes Modell passt in diesen Slot", // Performance tab
    "Fill sizes from running workloads": "Grössen aus laufenden Workloads übernehmen", // Performance tab
    "Models (vLLM): Load vLLM / Unload vLLM": "Modelle (vLLM): vLLM laden / vLLM entladen", // Performance tab
    "Progress log": "Fortschrittsprotokoll", // Performance tab
    "Memory pool": "Speicherpool", // Performance tab
    "GPU workloads {1} GiB": "GPU-Workloads {1} GiB", // Performance tab
    "other programs {1} GiB": "andere Programme {1} GiB", // Performance tab
    "reserve + held back {1} GiB": "Reserve + zurückgehalten {1} GiB", // Performance tab
    "free after reserve (Room A) {1} GiB": "frei nach Reserve (Raum A) {1} GiB", // Performance tab
    "pool {1} GiB": "Pool {1} GiB", // Performance tab
    "dashed lines: green limit {1}% and red limit {2}%": "gestrichelte Linien: grüne Grenze {1}% und rote Grenze {2}%", // Performance tab
    "GPU workloads (pods)": "GPU-Workloads (Pods)", // Performance tab
    "Workload (pod name)": "Workload (Pod-Name)", // Performance tab
    "State": "Status", // Performance tab
    "Slots": "Slots", // Performance tab
    "Restarts": "Neustarts", // Performance tab
    "GPU memory": "GPU-Speicher", // Performance tab
    "Running": "Läuft", // Performance tab
    "Pending": "Wartet", // Performance tab
    "Failed": "Fehlgeschlagen", // Performance tab
    "Succeeded": "Abgeschlossen", // Performance tab
    "Unknown": "Unbekannt", // Performance tab
    "GPU processes (monitor only)": "GPU-Prozesse (nur Überwachung)", // Performance tab
    "Process id": "Prozess-ID", // Performance tab
    "Name": "Name", // Performance tab
    "Warnings": "Warnungen", // Performance tab
    "GPU process {1} (VLLM::EngineCore, {2} GiB) belongs to no pod; it is counted as running memory": "GPU-Prozess {1} (VLLM::EngineCore, {2} GiB) gehört zu keinem Pod; er wird als laufender Speicher gezählt", // Performance tab
    "workload m/vllm holds a slot but shows no GPU memory yet; its memory is not in the budget": "Der Workload m/vllm belegt einen Slot, zeigt aber noch keinen GPU-Speicher; sein Speicher ist nicht im Budget", // Performance tab
    "heldBackGiB is {1}: if a model is stopped now but will start later, set heldBackGiB to its memory": "heldBackGiB ist {1}: Wenn ein Modell jetzt gestoppt ist, aber später startet, setzen Sie heldBackGiB auf dessen Speicher", // Performance tab
    "Change history (log)": "Änderungsverlauf (Protokoll)", // Performance tab
    "no changes logged yet": "noch keine Änderungen protokolliert", // Performance tab
    "Settings file: {path}": "Einstellungsdatei: {path}", // Settings tab
    "How many slots · {1} settings": "Wie viele Slots · {1} Einstellungen", // Settings tab
    "If changed:": "Bei Änderung:", // Settings tab
    "Example:": "Beispiel:", // Settings tab
    "Your own cap on the number of slots. {1} = automatic: KslotFit calculates the ceiling from the free memory (never above hardMaxSlots).": "Ihre eigene Obergrenze für die Anzahl der Slots. {1} = automatisch: KslotFit berechnet die Obergrenze aus dem freien Speicher (nie über hardMaxSlots).", // Settings tab
    "Above {1}: KslotFit never proposes more than this. {2}: it follows what memory allows.": "Über {1}: KslotFit schlägt nie mehr als diesen Wert vor. {2}: Es folgt dem, was der Speicher erlaubt.", // Settings tab
    "Cap {1}: even if {2} workloads fit, the proposal is {3}. Cap {4}: the proposal is {5}.": "Obergrenze {1}: Selbst wenn {2} Workloads passen, ist der Vorschlag {3}. Obergrenze {4}: Der Vorschlag ist {5}.", // Settings tab
    "Your own cap on slots ({1} = automatic, calculated from memory)": "Ihre eigene Slot-Obergrenze ({1} = automatisch, aus dem Speicher berechnet)", // Settings tab
    "Planned size of each workload in GiB, one slot box per size. The last slot is always the rest of the free memory. No sizes: every workload uses perPodGiB.": "Geplante Grösse jedes Workloads in GiB, ein Slot-Feld pro Grösse. Der letzte Slot ist immer der Rest des freien Speichers. Keine Grössen: Jeder Workload verwendet perPodGiB.", // Settings tab
    "Each workload also keeps a margin (setting marginGiB). Sizes are saved largest first. The last slot is always the rest of the free memory: calculated, never typed, never an extra one. Running workloads take the smallest size that holds them; the others are tried in that order.": "Jeder Workload behält zudem eine Reserve (Einstellung marginGiB). Die Grössen werden von der grössten zur kleinsten gespeichert. Der letzte Slot ist immer der Rest des freien Speichers: berechnet, nie eingetippt, nie ein zusätzlicher. Laufende Workloads nehmen die kleinste Grösse, die sie fasst; die übrigen werden in dieser Reihenfolge versucht.", // Settings tab
    "{1}, {2}: one {3} GiB model, one {4} GiB model, and the remainder as a third slot.": "{1}, {2}: ein Modell mit {3} GiB, ein Modell mit {4} GiB und der Rest als dritter Slot.", // Settings tab
    "Planned size of each workload in GiB; saved largest first (no sizes: perPodGiB for each)": "Geplante Grösse jedes Workloads in GiB; grösste zuerst gespeichert (keine Grössen: perPodGiB für jeden)", // Settings tab
    "No splits typed: every workload uses perPodGiB. Add a split to plan sizes; the last split is always the rest of the free memory.": "Keine Aufteilung eingegeben: Jeder Workload verwendet perPodGiB. Fügen Sie eine Aufteilung hinzu, um Grössen zu planen; die letzte Aufteilung ist immer der Rest des freien Speichers.", // Settings tab
    "+ Add a split": "+ Aufteilung hinzufügen", // Settings tab
    "− Remove last split": "− Letzte Aufteilung entfernen", // Settings tab
    "Safety space in GiB kept free around every planned workload (and taken off the rest), so that memory is never pushed to its limit.": "Sicherheitsraum in GiB, der um jeden geplanten Workload frei bleibt (und vom Rest abgezogen wird), damit der Speicher nie an seine Grenze getrieben wird.", // Settings tab
    "Higher: more safety, less room for the rest and for new workloads. Lower: more room, less space if a model grows. {1} to {2}.": "Höher: mehr Sicherheit, weniger Platz für den Rest und für neue Workloads. Niedriger: mehr Platz, weniger Spielraum, wenn ein Modell wächst. {1} bis {2}.", // Settings tab
    "{1}: a {2} GiB slot reserves {3} GiB; with {4} it would reserve {5}.": "{1}: Ein Slot mit {2} GiB reserviert {3} GiB; mit {4} würde er {5} reservieren.", // Settings tab
    "Safety space kept free around every planned workload (GiB, {1} to {2})": "Sicherheitsraum rund um jeden geplanten Workload (GiB, {1} bis {2})", // Settings tab
    "Upper limit for the calculated ceiling (more slots do not give more compute).": "Obere Grenze für die berechnete Obergrenze (mehr Slots bringen nicht mehr Rechenleistung).", // Settings tab
    "Lower: the ceiling is capped sooner. Higher: it can grow with free memory.": "Niedriger: Die Obergrenze wird früher begrenzt. Höher: Sie kann mit dem freien Speicher wachsen.", // Settings tab
    "Memory for {1} slots, hard max {2}: the ceiling is {3}.": "Speicher für {1} Slots, hartes Maximum {2}: Die Obergrenze ist {3}.", // Settings tab
    "Upper limit for the calculated ceiling": "Obere Grenze für die berechnete Obergrenze", // Settings tab
    "Planned memory for each new GPU workload when plannedGiB is empty (the margin, marginGiB, is added to each).": "Geplanter Speicher für jeden neuen GPU-Workload, wenn plannedGiB leer ist (die Reserve marginGiB kommt jeweils dazu).", // Settings tab
    "Higher: fewer extra workloads fit. Lower: more fit. Ignored while plannedGiB holds sizes.": "Höher: Es passen weniger zusätzliche Workloads. Niedriger: Es passen mehr. Wird ignoriert, solange plannedGiB Grössen enthält.", // Settings tab
    "A workload needs {1} GiB (+{2} margin), {3} GiB free: {4} extra workloads fit; at {5} GiB only {6}.": "Ein Workload braucht {1} GiB (+{2} Reserve), {3} GiB frei: {4} zusätzliche Workloads passen; bei {5} GiB nur {6}.", // Settings tab
    "Planned memory per workload when no sizes are typed (GiB)": "Geplanter Speicher pro Workload, wenn keine Grössen eingegeben sind (GiB)", // Settings tab
    "Memory and limits · {1} settings": "Speicher und Grenzen · {1} Einstellungen", // Settings tab
    "Memory that must always stay free for the system itself.": "Speicher, der immer für das System selbst frei bleiben muss.", // Settings tab
    "Higher: fewer slots fit. Lower: more slots fit but the machine can run short of memory.": "Höher: Es passen weniger Slots. Niedriger: Es passen mehr Slots, aber der Maschine kann der Speicher ausgehen.", // Settings tab
    "Pool {1} GiB, reserve {2}: at most {3} GiB can ever be used by workloads.": "Pool {1} GiB, Reserve {2}: Höchstens {3} GiB können je von Workloads benutzt werden.", // Settings tab
    "Memory that must always stay free (GiB)": "Speicher, der immer frei bleiben muss (GiB)", // Settings tab
    "Memory kept free for models that are stopped now but will start again.": "Speicher, der für Modelle frei bleibt, die jetzt gestoppt sind, aber wieder starten werden.", // Settings tab
    "Higher: fewer slots proposed today, no surprise when the model returns.": "Höher: Heute werden weniger Slots vorgeschlagen, keine Überraschung, wenn das Modell zurückkehrt.", // Settings tab
    "A {1} GiB model is stopped but will return: set {2}.": "Ein Modell mit {1} GiB ist gestoppt, kehrt aber zurück: Setzen Sie {2}.", // Settings tab
    "Memory held back for models that are stopped but will start again (GiB)": "Zurückgehaltener Speicher für Modelle, die gestoppt sind, aber wieder starten werden (GiB)", // Settings tab
    "Smallest memory pool on which KslotFit may be installed and used.": "Kleinster Speicherpool, auf dem KslotFit installiert und benutzt werden darf.", // Settings tab
    "Higher: small machines are refused. Lower: small machines are allowed.": "Höher: Kleine Maschinen werden abgelehnt. Niedriger: Kleine Maschinen sind erlaubt.", // Settings tab
    "Minimum {1} and the machine has {2}: preflight fails.": "Minimum {1} und die Maschine hat {2}: Der Vorabcheck schlägt fehl.", // Settings tab
    "Smallest memory pool on which KslotFit may be used (GiB)": "Kleinster Speicherpool, auf dem KslotFit benutzt werden darf (GiB)", // Settings tab
    "A split may fill memory only up to this share of the pool (the green zone).": "Eine Aufteilung darf den Speicher nur bis zu diesem Anteil des Pools füllen (die grüne Zone).", // Settings tab
    "Lower: safer, fewer slots. Higher: more slots, less headroom.": "Niedriger: sicherer, weniger Slots. Höher: mehr Slots, weniger Spielraum.", // Settings tab
    "Pool {1} GiB, green {2}: workloads may use up to {3} GiB in total.": "Pool {1} GiB, grün {2}: Workloads dürfen insgesamt bis zu {3} GiB benutzen.", // Settings tab
    "A split may fill memory only up to this share of the pool (%)": "Eine Aufteilung darf den Speicher nur bis zu diesem Anteil des Pools füllen (%)", // Settings tab
    "From this share of the pool the machine is in the red zone (warnings).": "Ab diesem Anteil des Pools befindet sich die Maschine in der roten Zone (Warnungen).", // Settings tab
    "Lower: warnings come earlier. Higher: warnings come later.": "Niedriger: Warnungen kommen früher. Höher: Warnungen kommen später.", // Settings tab
    "Red {1} on {2} GiB: {3} GiB in use shows red.": "Rot {1} bei {2} GiB: {3} GiB belegt wird rot angezeigt.", // Settings tab
    "From this share of the pool on the machine is in the red zone (%)": "Ab diesem Anteil des Pools ist die Maschine in der roten Zone (%)", // Settings tab
    "Where the memory figure comes from: auto, unified or gpu.": "Woher der Speicherwert stammt: auto, unified oder gpu.", // Settings tab
    "A wrong choice gives wrong free-memory numbers and wrong slot counts.": "Eine falsche Wahl ergibt falsche Werte für den freien Speicher und falsche Slot-Zahlen.", // Settings tab
    "Machines with unified memory share it between the CPU and the GPU: auto picks unified.": "Maschinen mit vereinheitlichtem Speicher teilen ihn zwischen CPU und GPU: auto wählt unified.", // Settings tab
    "auto, unified (shared CPU and GPU pool) or gpu (GPU's own memory)": "auto, unified (gemeinsamer Pool von CPU und GPU) oder gpu (eigener Speicher der GPU)", // Settings tab
    "Safety checks before a change · {1} settings": "Sicherheitsprüfungen vor einer Änderung · {1} Einstellungen", // Settings tab
    "A real change is refused until one rollback rehearsal has passed on this machine.": "Eine echte Änderung wird abgelehnt, bis auf dieser Maschine ein Rollback-Probelauf bestanden wurde.", // Settings tab
    "On: the first change must be a rehearsal (change, check, restore, check). Off: real changes are allowed without that proof.": "Ein: Die erste Änderung muss ein Probelauf sein (ändern, prüfen, zurücksetzen, prüfen). Aus: Echte Änderungen sind ohne diesen Nachweis erlaubt.", // Settings tab
    "On, nothing proven yet: the first Apply is a rehearsal and ends at the old slot number; after it passes, real changes work.": "Ein, noch nichts nachgewiesen: Das erste Anwenden ist ein Probelauf und endet bei der alten Slot-Zahl; nach bestandenem Probelauf funktionieren echte Änderungen.", // Settings tab
    "Require a passed rollback rehearsal before a real change": "Vor einer echten Änderung einen bestandenen Rollback-Probelauf verlangen", // Settings tab
    "GPU compute below this percentage counts as idle.": "GPU-Rechenleistung unter diesem Prozentwert gilt als Leerlauf.", // Settings tab
    "Higher: a busier GPU still counts as idle. Lower: stricter. Workloads that hold slots always count as load.": "Höher: Eine stärker ausgelastete GPU gilt noch als Leerlauf. Niedriger: strenger. Workloads, die Slots belegen, zählen immer als Last.", // Settings tab
    "{1}: a GPU at {2}% is idle, one at {3}% has load.": "{1}: Eine GPU bei {2}% ist im Leerlauf, eine bei {3}% hat Last.", // Settings tab
    "GPU compute below this share counts as idle (%)": "GPU-Rechenleistung unter diesem Anteil gilt als Leerlauf (%)", // Settings tab
    "How many seconds the compute is sampled (one sample per second) before a change.": "Wie viele Sekunden die Rechenleistung vor einer Änderung gemessen wird (eine Messung pro Sekunde).", // Settings tab
    "Longer: catches short bursts of work but delays the change. Shorter: faster, may miss a burst.": "Länger: Erfasst kurze Lastspitzen, verzögert aber die Änderung. Kürzer: schneller, kann eine Lastspitze verpassen.", // Settings tab
    "{1}: the highest of {2} readings counts.": "{1}: Der höchste von {2} Messwerten zählt.", // Settings tab
    "Seconds of compute sampling before a change (seconds)": "Sekunden der Rechenleistungs-Messung vor einer Änderung (Sekunden)", // Settings tab
    "A change is refused when the disk that holds the backups has less free space than this.": "Eine Änderung wird abgelehnt, wenn auf dem Datenträger mit den Backups weniger Platz frei ist als dieser Wert.", // Settings tab
    "Higher: stricter, refuses earlier. Lower: allows a change on a nearly full disk, where the backup could fail.": "Höher: strenger, lehnt früher ab. Niedriger: erlaubt eine Änderung auf einem fast vollen Datenträger, auf dem das Backup fehlschlagen könnte.", // Settings tab
    "{1}: with {2} MiB free, a change is refused.": "{1}: Bei {2} MiB frei wird eine Änderung abgelehnt.", // Settings tab
    "Smallest free disk space for the backups, below it a change is refused (MiB)": "Kleinster freier Speicherplatz für die Backups; darunter wird eine Änderung abgelehnt (MiB)", // Settings tab
    "After a change, write a note to the log when the node's replicas label still shows the old number.": "Nach einer Änderung einen Vermerk ins Protokoll schreiben, wenn das Replicas-Label des Knotens noch die alte Zahl zeigt.", // Settings tab
    "On or off, the change itself is never failed because of the label: gpu-feature-discovery refreshes it later, not the device plugin.": "Ob ein oder aus: Die Änderung selbst schlägt nie wegen des Labels fehl; gpu-feature-discovery aktualisiert es später, nicht das Device-Plugin.", // Settings tab
    "Node offers {1} slots but the label says {2}: the log notes it and the change still succeeds.": "Der Knoten bietet {1} Slots, das Label sagt aber {2}: Das Protokoll vermerkt es, und die Änderung gelingt trotzdem.", // Settings tab
    "After a change, note in the log when the node's replicas label lags (never fails the change)": "Nach einer Änderung im Protokoll vermerken, wenn das Replicas-Label des Knotens hinterherhinkt (lässt die Änderung nie fehlschlagen)", // Settings tab
    "Waiting and timeouts · {1} settings": "Warten und Zeitlimits · {1} Einstellungen", // Settings tab
    "Wait after the device plugin restart before workloads are checked.": "Wartezeit nach dem Neustart des Device-Plugins, bevor die Workloads geprüft werden.", // Settings tab
    "Longer: slow workloads get time to settle. Shorter: faster, but may report false failures.": "Länger: Langsame Workloads haben Zeit, sich zu beruhigen. Kürzer: schneller, kann aber falsche Fehler melden.", // Settings tab
    "{1}: workloads are checked {2} seconds after the restart.": "{1}: Die Workloads werden {2} Sekunden nach dem Neustart geprüft.", // Settings tab
    "Wait after the restart before the workloads are checked (seconds)": "Wartezeit nach dem Neustart, bevor die Workloads geprüft werden (Sekunden)", // Settings tab
    "Longest wait for one kubectl or nvidia-smi call.": "Längste Wartezeit für einen einzelnen Aufruf von kubectl oder nvidia-smi.", // Settings tab
    "Shorter: a slow cluster looks broken. Longer: a hanging call blocks longer.": "Kürzer: Ein langsamer Cluster wirkt defekt. Länger: Ein hängender Aufruf blockiert länger.", // Settings tab
    "{1}: a call that takes {2} seconds is stopped.": "{1}: Ein Aufruf, der {2} Sekunden dauert, wird abgebrochen.", // Settings tab
    "Longest wait for one kubectl or nvidia-smi call (seconds)": "Längste Wartezeit für einen Aufruf von kubectl oder nvidia-smi (Sekunden)", // Settings tab
    "Longest wait for the device plugin restart to finish.": "Längste Wartezeit, bis der Neustart des Device-Plugins abgeschlossen ist.", // Settings tab
    "Shorter: a slow restart counts as failed and rolls back. Longer: more patience.": "Kürzer: Ein langsamer Neustart gilt als fehlgeschlagen und wird zurückgesetzt. Länger: mehr Geduld.", // Settings tab
    "{1}: waits up to {2} minutes.": "{1}: Wartet bis zu {2} Minuten.", // Settings tab
    "Longest wait for the device plugin restart (seconds)": "Längste Wartezeit für den Neustart des Device-Plugins (Sekunden)", // Settings tab
    "How often this window reads the machine again.": "Wie oft dieses Fenster die Maschine erneut ausliest.", // Settings tab
    "Shorter: fresher numbers, more load. Longer: calmer. Used at the next start.": "Kürzer: aktuellere Zahlen, mehr Last. Länger: ruhiger. Wird beim nächsten Start verwendet.", // Settings tab
    "{1}: numbers refresh every {2} seconds.": "{1}: Die Zahlen werden alle {2} Sekunden aktualisiert.", // Settings tab
    "How often this window refreshes (seconds)": "Wie oft sich dieses Fenster aktualisiert (Sekunden)", // Settings tab
    "Where things are in Kubernetes · {1} settings": "Wo die Dinge in Kubernetes liegen · {1} Einstellungen", // Settings tab
    "Kubernetes namespace of the NVIDIA GPU Operator.": "Kubernetes-Namespace des NVIDIA GPU Operators.", // Settings tab
    "A wrong name: KslotFit cannot find the ConfigMap or the device plugin.": "Ein falscher Name: KslotFit findet die ConfigMap oder das Device-Plugin nicht.", // Settings tab
    "Default gpu-operator.": "Standard: gpu-operator.", // Settings tab
    "Namespace of the NVIDIA GPU Operator": "Namespace des NVIDIA GPU Operators", // Settings tab
    "Name of the time-slicing ConfigMap that holds the replica count.": "Name der Time-Slicing-ConfigMap, die die Replica-Anzahl enthält.", // Settings tab
    "A wrong name: reading fails, and a change would not be possible.": "Ein falscher Name: Das Lesen schlägt fehl, und eine Änderung wäre nicht möglich.", // Settings tab
    "Default time-slicing-config.": "Standard: time-slicing-config.", // Settings tab
    "Name of the time-slicing ConfigMap": "Name der Time-Slicing-ConfigMap", // Settings tab
    "Data key inside the ConfigMap that contains the replicas line.": "Datenschlüssel in der ConfigMap, der die Replicas-Zeile enthält.", // Settings tab
    "A wrong key: KslotFit finds no replicas line and refuses.": "Ein falscher Schlüssel: KslotFit findet keine Replicas-Zeile und lehnt ab.", // Settings tab
    "Default any.": "Standard: any.", // Settings tab
    "Data key inside the ConfigMap": "Datenschlüssel in der ConfigMap", // Settings tab
    "Name of the device plugin DaemonSet that is restarted after a change.": "Name des Device-Plugin-DaemonSets, das nach einer Änderung neu gestartet wird.", // Settings tab
    "A wrong name: the restart fails and the change is rolled back.": "Ein falscher Name: Der Neustart schlägt fehl, und die Änderung wird zurückgesetzt.", // Settings tab
    "Default nvidia-device-plugin-daemonset.": "Standard: nvidia-device-plugin-daemonset.", // Settings tab
    "Name of the device plugin DaemonSet": "Name des Device-Plugin-DaemonSets", // Settings tab
    "Kubernetes resource name of one GPU slot.": "Kubernetes-Ressourcenname eines GPU-Slots.", // Settings tab
    "A wrong name: slots in use are counted as zero.": "Ein falscher Name: Belegte Slots werden als null gezählt.", // Settings tab
    "Default nvidia.com/gpu.": "Standard: nvidia.com/gpu.", // Settings tab
    "Kubernetes resource name of a GPU slot": "Kubernetes-Ressourcenname eines GPU-Slots", // Settings tab
    "Force load and low-memory alarm (with sound test) · {1} settings": "Erzwungenes Laden und Alarm für wenig Speicher (mit Tontest) · {1} Einstellungen", // Settings tab
    "Allow the red Force load button for a model that only the green limit refuses. The red limit and the reserve still hold.": "Den roten Button «Force load» für ein Modell erlauben, das nur von der grünen Grenze abgelehnt wird. Die rote Grenze und die Reserve gelten weiterhin.", // Settings tab
    "On: the button appears when the model fits under the ceiling. Off: it never appears.": "Ein: Der Button erscheint, wenn das Modell unter die Obergrenze passt. Aus: Er erscheint nie.", // Settings tab
    "A model needs {1} GiB, green allows {2} GiB, the ceiling allows {3} GiB in use: the button appears.": "Ein Modell braucht {1} GiB, grün erlaubt {2} GiB, die Obergrenze erlaubt {3} GiB belegt: Der Button erscheint.", // Settings tab
    "Offer the red Force load button when only the green limit refuses a model": "Den roten Button «Force load» anbieten, wenn nur die grüne Grenze ein Modell ablehnt", // Settings tab
    "Share of a model's need that Force load adds when it checks the ceiling. A real load used about {1} to {2} percent more than its memory setting says (measured with a 27B model).": "Anteil am Bedarf eines Modells, den «Force load» bei der Prüfung der Obergrenze hinzurechnet. Ein echtes Laden brauchte etwa {1} bis {2} Prozent mehr, als seine Speichereinstellung sagt (gemessen mit einem 27B-Modell).", // Settings tab
    "Higher: safer, fewer models can be forced. Lower: more models can be forced, with less room for the real overhead. {1} trusts the setting.": "Höher: sicherer, weniger Modelle können erzwungen werden. Niedriger: mehr Modelle können erzwungen werden, mit weniger Platz für den echten Mehrbedarf. {1} vertraut der Einstellung.", // Settings tab
    "Need {1} GiB and overhead {2}: the check counts {3} GiB.": "Bedarf {1} GiB und Mehrbedarf {2}: Die Prüfung rechnet mit {3} GiB.", // Settings tab
    "Overhead (%) that Force load adds to a model's need when it checks the ceiling": "Mehrbedarf (%), den «Force load» zum Bedarf eines Modells hinzurechnet, wenn es die Obergrenze prüft", // Settings tab
    "The memory alarm beeps while a model loads or unloads and free memory is under the floor. The red band always shows.": "Der Speicheralarm piept, während ein Modell geladen oder entladen wird und der freie Speicher unter der Untergrenze liegt. Das rote Band wird immer angezeigt.", // Settings tab
    "Off: red band only, no sound.": "Aus: nur das rote Band, kein Ton.", // Settings tab
    "On: beeps once a second until memory recovers or you press Acknowledge.": "Ein: Piept einmal pro Sekunde, bis sich der Speicher erholt oder Sie «Bestätigen» drücken.", // Settings tab
    "Beep with the memory alarm (the red band always shows)": "Mit dem Speicheralarm piepen (das rote Band wird immer angezeigt)", // Settings tab
    "The alarm starts when less than this much memory is free while a model loads or unloads (also in the red zone). {1} switches the alarm off.": "Der Alarm startet, wenn weniger als diese Menge Speicher frei ist, während ein Modell geladen oder entladen wird (auch in der roten Zone). {1} schaltet den Alarm aus.", // Settings tab
    "Higher: it warns earlier, with more false alarms. Lower: it warns later.": "Höher: Er warnt früher, mit mehr Fehlalarmen. Niedriger: Er warnt später.", // Settings tab
    "Floor {1}: below {2} GiB free the band and the beeps start.": "Untergrenze {1}: Unter {2} GiB frei beginnen das Band und das Piepen.", // Settings tab
    "Memory alarm: less than this much free (GiB) while a model loads or unloads": "Speicheralarm: weniger als diese Menge frei (GiB), während ein Modell geladen oder entladen wird", // Settings tab
    "Names shown in the window · {1} settings": "Im Fenster angezeigte Namen · {1} Einstellung", // Settings tab
    "Your own readable names for workloads, shown in the window. The real names are never changed.": "Ihre eigenen lesbaren Namen für Workloads, die im Fenster angezeigt werden. Die echten Namen werden nie geändert.", // Settings tab
    "Format: key=Name pairs separated by semicolons. The key is a namespace, or namespace/workload (the pod name without its random ending). A workload key wins over a namespace key. Letters, digits, spaces and - _ . ( ) only, up to {1} characters.": "Format: Paare der Form Schlüssel=Name, durch Semikolons getrennt. Der Schlüssel ist ein Namespace oder Namespace/Workload (der Pod-Name ohne seine zufällige Endung). Ein Workload-Schlüssel hat Vorrang vor einem Namespace-Schlüssel. Nur Buchstaben, Ziffern, Leerzeichen und - _ . ( ), bis zu {1} Zeichen.", // Settings tab
    "my-namespace/my-cache=Cache service; other-namespace=Other app: the window shows Cache service and Other app instead of the long pod names. Empty: automatic short names.": "my-namespace/my-cache=Cache service; other-namespace=Other app: Das Fenster zeigt Cache service und Other app statt der langen Pod-Namen. Leer: automatische Kurznamen.", // Settings tab
    "Own readable names for workloads (key=Name; key=Name)": "Eigene lesbare Namen für Workloads (Schlüssel=Name; Schlüssel=Name)", // Settings tab
    "Window, backups, log and tools · {1} settings": "Fenster, Backups, Protokoll und Werkzeuge · {1} Einstellungen", // Settings tab
    "Address and port of this window.": "Adresse und Port dieses Fensters.", // Settings tab
    "Used at the next start only. Keep a local-only address so only this machine can open the window.": "Wird erst beim nächsten Start verwendet. Behalten Sie eine rein lokale Adresse bei, damit nur diese Maschine das Fenster öffnen kann.", // Settings tab
    "Typed in the address bar of the browser on this machine, it opens this window.": "In die Adressleiste des Browsers auf dieser Maschine eingetippt, öffnet sie dieses Fenster.", // Settings tab
    "Address of this window (used at the next start)": "Adresse dieses Fensters (wird beim nächsten Start verwendet)", // Settings tab
    "Root-only folder where ConfigMap backups are written before a change.": "Ordner, auf den nur root zugreifen kann und in den vor einer Änderung die ConfigMap-Backups geschrieben werden.", // Settings tab
    "A new folder starts a new backup history; rollback only finds backups there.": "Ein neuer Ordner beginnt einen neuen Backup-Verlauf; das Rollback findet nur dort Backups.", // Settings tab
    "Root-only folder for ConfigMap backups": "Nur für root zugänglicher Ordner für ConfigMap-Backups", // Settings tab
    "File with the timestamped log of every change.": "Datei mit dem Protokoll jeder Änderung samt Zeitstempel.", // Settings tab
    "A new path starts a new log; the old one stays where it is.": "Ein neuer Pfad beginnt ein neues Protokoll; das alte bleibt, wo es ist.", // Settings tab
    "Log file with timestamps": "Protokolldatei mit Zeitstempeln", // Settings tab
    "The kubectl program KslotFit calls.": "Das kubectl-Programm, das KslotFit aufruft.", // Settings tab
    "A wrong path: every cluster call fails.": "Ein falscher Pfad: Jeder Cluster-Aufruf schlägt fehl.", // Settings tab
    "kubectl program to call": "kubectl-Programm zum Aufrufen", // Settings tab
    "The nvidia-smi program KslotFit calls.": "Das nvidia-smi-Programm, das KslotFit aufruft.", // Settings tab
    "A wrong path: no GPU memory or compute figures.": "Ein falscher Pfad: keine Werte für GPU-Speicher oder Rechenleistung.", // Settings tab
    "nvidia-smi program to call": "nvidia-smi-Programm zum Aufrufen", // Settings tab
    "vLLM models · {1} settings": "vLLM-Modelle · {1} Einstellungen", // Settings tab
    "Other · {1} settings": "Weitere · {1} Einstellung", // Settings tab
    "Normal users (view only) · {1} settings": "Normale Benutzer (nur Ansicht) · {1} Einstellungen", // Settings tab
    "The kubeconfig file of the read-only account that a normal user reads the cluster with. A leading ~ is the home folder of that user. Empty: no read-only account.": "Die kubeconfig-Datei des Nur-Lese-Kontos, mit dem ein normaler Benutzer den Cluster liest. Eine führende ~ steht für den Home-Ordner dieses Benutzers. Leer: kein Nur-Lese-Konto.", // Settings tab
    "A wrong path: a normal user sees only the GPU figures, and the banner says so. The administrator is not affected.": "Ein falscher Pfad: Ein normaler Benutzer sieht nur die GPU-Werte, und das Banner sagt es. Der Administrator ist nicht betroffen.", // Settings tab
    "~/.config/kslotfit/view.kubeconfig is read from the home folder of whoever opens the window.": "~/.config/kslotfit/view.kubeconfig wird aus dem Home-Ordner dessen gelesen, der das Fenster öffnet.", // Settings tab
    "Kubeconfig file of the read-only account for normal users (~ = their home folder; empty = none)": "kubeconfig-Datei des Nur-Lese-Kontos für normale Benutzer (~ = ihr Home-Ordner; leer = keines)", // Settings tab
    "The group that may read the log file. The log folder and file are given to it at install and at every change. Empty: only root can read the log.": "Die Gruppe, die die Protokolldatei lesen darf. Der Protokollordner und die Datei werden ihr bei der Installation und bei jeder Änderung zugewiesen. Leer: Nur root kann das Protokoll lesen.", // Settings tab
    "A group that does not exist: the log stays readable by root only, and the install says so. Users must be members of the group (and sign in again) to read the log.": "Eine Gruppe, die nicht existiert: Das Protokoll bleibt nur für root lesbar, und die Installation weist darauf hin. Benutzer müssen Mitglied der Gruppe sein (und sich neu anmelden), um das Protokoll zu lesen.", // Settings tab
    "kslotfit: members of the group kslotfit can open the Log in this window.": "kslotfit: Mitglieder der Gruppe kslotfit können das Protokoll in diesem Fenster öffnen.", // Settings tab
    "Group that may read the log (empty = root only)": "Gruppe, die das Protokoll lesen darf (leer = nur root)", // Settings tab
    "Save settings": "Einstellungen speichern", // Settings tab
    "NOW": "JETZT", // Apply tab, dialogs, About
    "{1} slots": "{1} Slots", // Apply tab, dialogs, About
    "{1} in use, {2} empty": "{1} belegt, {2} leer", // Apply tab, dialogs, About
    "KslotFit ADVISES": "KslotFit EMPFIEHLT", // Apply tab, dialogs, About
    "How KslotFit worked out its advice (live figures)": "Wie KslotFit seine Empfehlung berechnet hat (Live-Werte)", // Apply tab, dialogs, About
    ": pool − available": ": Pool − verfügbar", // Apply tab, dialogs, About
    ": available − reserve − held back": ": verfügbar − Reserve − zurückgehalten", // Apply tab, dialogs, About
    ": green limit × pool − in use − held back": ": grüne Grenze × Pool − belegt − zurückgehalten", // Apply tab, dialogs, About
    ": smaller of Room A and Room B": ": der kleinere Wert von Raum A und Raum B", // Apply tab, dialogs, About
    "smaller of {1} and {2} →": "der kleinere Wert von {1} und {2} →", // Apply tab, dialogs, About
    ": fill the free memory with the planned sizes, each plus a {1} GiB margin": ": den freien Speicher mit den geplanten Grössen füllen, jeweils plus {1} GiB Reserve", // Apply tab, dialogs, About
    "{1} GiB; default {2} GiB each →": "{1} GiB; Standard {2} GiB je Workload →", // Apply tab, dialogs, About
    ": slots in use + extra workloads": ": belegte Slots + zusätzliche Workloads", // Apply tab, dialogs, About
    ": smaller of slots that fit and the ceiling in use": ": der kleinere Wert von passenden Slots und der verwendeten Obergrenze", // Apply tab, dialogs, About
    "memory allows {1}, the ceiling is {2}": "Der Speicher erlaubt {1}, die Obergrenze ist {2}", // Apply tab, dialogs, About
    "APPLY WOULD (your number)": "ANWENDEN WÜRDE (Ihre Zahl)", // Apply tab, dialogs, About
    "Add {1} slots": "{1} Slots hinzufügen", // Apply tab, dialogs, About
    "Remove {1} slots": "{1} Slots entfernen", // Apply tab, dialogs, About
    "{1} → {2} slots": "{1} → {2} Slots", // Apply tab, dialogs, About
    "Step {1} of {2} · Read the risks": "Schritt {1} von {2} · Risiken lesen", // Apply tab, dialogs, About
    "A change restarts the NVIDIA device plugin. Use a maintenance window.": "Eine Änderung startet das NVIDIA-Device-Plugin neu. Nutzen Sie ein Wartungsfenster.", // Apply tab, dialogs, About
    "There is no memory or fault isolation between slots.": "Zwischen den Slots gibt es keine Speicher- oder Fehlerisolierung.", // Apply tab, dialogs, About
    "More slots do not give more compute.": "Mehr Slots bringen nicht mehr Rechenleistung.", // Apply tab, dialogs, About
    "KslotFit saves a backup first and rolls back by itself when a check fails.": "KslotFit macht zuerst ein Backup und setzt von selbst zurück, wenn eine Prüfung fehlschlägt.", // Apply tab, dialogs, About
    "Step {1} of {2} · Cut the load on the GPU": "Schritt {1} von {2} · Last auf der GPU wegnehmen", // Apply tab, dialogs, About
    "✖ load present": "✖ Last vorhanden", // Apply tab, dialogs, About
    "✔ GPU idle": "✔ GPU im Leerlauf", // Apply tab, dialogs, About
    "{1} GPU workload(s) are running or waiting: m/vllm": "{1} GPU-Workload(s) laufen oder warten: m/vllm", // Apply tab, dialogs, About
    "m/vllm (Running)": "m/vllm (Läuft)", // Apply tab, dialogs, About
    "Cut the load first: stop the models that use the GPU (for example scale their deployments to {1}). This page checks again by itself every few seconds and the step turns green when the GPU is idle. A restart of the device plugin has not killed running workloads in tests, but running work is at risk, and a model that is busy loading can run out of memory.": "Nehmen Sie zuerst die Last weg: Stoppen Sie die Modelle, die die GPU nutzen (zum Beispiel, indem Sie ihre Deployments auf {1} skalieren). Diese Seite prüft alle paar Sekunden von selbst erneut, und der Schritt wird grün, sobald die GPU im Leerlauf ist. Ein Neustart des Device-Plugins hat in Tests laufende Workloads nicht beendet, aber laufende Arbeit ist gefährdet, und einem Modell, das gerade lädt, kann der Speicher ausgehen.", // Apply tab, dialogs, About
    "I accept the loss": "Ich akzeptiere den Verlust", // Apply tab, dialogs, About
    "Confirms that you could not cut the load and accept that the running GPU work may be interrupted.": "Bestätigt, dass Sie die Last nicht wegnehmen konnten und akzeptieren, dass die laufende GPU-Arbeit unterbrochen werden kann.", // Apply tab, dialogs, About
    "Without it, Apply and Rollback stay blocked while the GPU has load. The acceptance is written to the log.": "Ohne dies bleiben Anwenden und Rollback gesperrt, solange die GPU Last hat. Die Zustimmung wird ins Protokoll geschrieben.", // Apply tab, dialogs, About
    "Two models are loaded and you tick it: the change may interrupt requests they are serving.": "Zwei Modelle sind geladen und Sie haken es an: Die Änderung kann Anfragen unterbrechen, die sie gerade bearbeiten.", // Apply tab, dialogs, About
    "Only if you cannot cut the load: the workloads above may be interrupted by this change": "Nur wenn Sie die Last nicht wegnehmen können: Die obigen Workloads können durch diese Änderung unterbrochen werden", // Apply tab, dialogs, About
    "Step {1} of {2} · Choose the change": "Schritt {1} von {2} · Änderung wählen", // Apply tab, dialogs, About
    "Wanted slots (starts at the advice)": "Gewünschte Slots (beginnt bei der Empfehlung)", // Apply tab, dialogs, About
    "The number of GPU slots (replicas) you want after the change.": "Die Anzahl der GPU-Slots (Replicas), die Sie nach der Änderung wünschen.", // Apply tab, dialogs, About
    "Higher: more workloads can share the GPU, less memory headroom. Lower: fewer workloads fit. Never below the slots in use.": "Höher: Mehr Workloads können sich die GPU teilen, weniger Speicherspielraum. Niedriger: Es passen weniger Workloads. Nie unter den belegten Slots.", // Apply tab, dialogs, About
    "{1} now, {2} wanted: the device plugin restarts and offers {3} slots.": "{1} jetzt, {2} gewünscht: Das Device-Plugin startet neu und bietet {3} Slots an.", // Apply tab, dialogs, About
    "memory fits {1}, ceiling {2}, in use {3}": "Der Speicher fasst {1}, Obergrenze {2}, belegt {3}", // Apply tab, dialogs, About
    "Rollback rehearsal": "Rollback-Probelauf", // Apply tab, dialogs, About
    "Apply the change, check it, then undo it on purpose to prove rollback works.": "Die Änderung anwenden, prüfen und dann absichtlich rückgängig machen, um zu beweisen, dass das Rollback funktioniert.", // Apply tab, dialogs, About
    "On: the change is not kept, but the rollback is proven (two restarts). Off: the change stays.": "Ein: Die Änderung wird nicht behalten, aber das Rollback ist nachgewiesen (zwei Neustarts). Aus: Die Änderung bleibt.", // Apply tab, dialogs, About
    "On with {1}: slots go {2}, {3}, back to {4} and the log shows rollback worked.": "Ein mit {1}: Die Slots gehen von {2} auf {3} und zurück auf {4}, und das Protokoll zeigt, dass das Rollback funktioniert hat.", // Apply tab, dialogs, About
    "On: apply, check, then undo on purpose to prove that rollback works (the change is NOT kept). Switch off to keep the change.": "Ein: anwenden, prüfen und dann absichtlich rückgängig machen, um zu beweisen, dass das Rollback funktioniert (die Änderung wird NICHT behalten). Schalten Sie aus, um die Änderung zu behalten.", // Apply tab, dialogs, About
    "Backup check: no backup yet. Every change saves one and reads it back first; a backup that cannot be restored stops the change before the cluster is touched.": "Backup-Prüfung: noch kein Backup. Jede Änderung speichert eines und liest es zuerst zurück; ein Backup, das sich nicht wiederherstellen lässt, stoppt die Änderung, bevor der Cluster berührt wird.", // Apply tab, dialogs, About
    "Rollback proof is not required (setting requireRollbackProof is off).": "Ein Rollback-Nachweis ist nicht erforderlich (die Einstellung requireRollbackProof ist aus).", // Apply tab, dialogs, About
    "Step {1} of {2} · Apply": "Schritt {1} von {2} · Anwenden", // Apply tab, dialogs, About
    "step {1}: cut the load first (or accept the loss)": "Schritt {1}: zuerst die Last wegnehmen (oder den Verlust akzeptieren)", // Apply tab, dialogs, About
    "Type 'apply' to confirm": "Geben Sie 'apply' zur Bestätigung ein", // Apply tab, dialogs, About
    "The word that confirms the change.": "Das Wort, das die Änderung bestätigt.", // Apply tab, dialogs, About
    "Without the exact word the Confirm button stays disabled. The box appears only after you press Apply for a real change.": "Ohne das genaue Wort bleibt der Button «Bestätigen» deaktiviert. Das Feld erscheint erst, nachdem Sie für eine echte Änderung auf «Anwenden» gedrückt haben.", // Apply tab, dialogs, About
    "Press Apply, type apply, press Confirm and apply.": "Auf «Anwenden» drücken, apply eintippen, auf «Bestätigen und anwenden» drücken.", // Apply tab, dialogs, About
    "Nothing happens without this word": "Ohne dieses Wort passiert nichts", // Apply tab, dialogs, About
    "Cancel": "Abbrechen", // Apply tab, dialogs, About
    "Confirm and apply": "Bestätigen und anwenden", // Apply tab, dialogs, About
    "Step {1} of {2} · Check the result": "Schritt {1} von {2} · Ergebnis prüfen", // Apply tab, dialogs, About
    "nothing was changed": "Es wurde nichts geändert", // Apply tab, dialogs, About
    "Undo · restore the newest backup": "Rückgängig · das neueste Backup wiederherstellen", // Apply tab, dialogs, About
    "KslotFit saves a backup by itself before every change. You do not have to do anything.": "KslotFit macht vor jeder Änderung von selbst ein Backup. Sie müssen nichts tun.", // Apply tab, dialogs, About
    "Where: {path} (a folder that only root can read).": "Ort: {path} (ein Ordner, den nur root lesen kann).", // Apply tab, dialogs, About
    "No backup yet. Undo becomes available right after the first change, because the backup is taken just before it.": "Noch kein Backup. «Rückgängig» wird direkt nach der ersten Änderung verfügbar, weil das Backup unmittelbar davor erstellt wird.", // Apply tab, dialogs, About
    "Space: one backup is about {1} KiB. Free on that disk: {2} GiB (enough).": "Platz: Ein Backup umfasst etwa {1} KiB. Frei auf diesem Datenträger: {2} GiB (ausreichend).", // Apply tab, dialogs, About
    "What Undo does: it puts back the slot number from the newest backup (the number before your last change) and restarts the device plugin. It goes one step back. Older backups stay in the folder; KslotFit never deletes them. Undo does not make a new backup of its own.": "Was «Rückgängig» tut: Es stellt die Slot-Zahl aus dem neuesten Backup wieder her (die Zahl vor Ihrer letzten Änderung) und startet das Device-Plugin neu. Es geht einen Schritt zurück. Ältere Backups bleiben im Ordner; KslotFit löscht sie nie. «Rückgängig» erstellt kein eigenes neues Backup.", // Apply tab, dialogs, About
    "no backup yet: nothing to roll back": "noch kein Backup: nichts zum Zurücksetzen", // Apply tab, dialogs, About
    "Rollback": "Rollback", // Apply tab, dialogs, About
    "Type 'rollback' to confirm": "Geben Sie 'rollback' zur Bestätigung ein", // Apply tab, dialogs, About
    "The word that confirms a rollback.": "Das Wort, das ein Rollback bestätigt.", // Apply tab, dialogs, About
    "Without the exact word the Confirm button stays disabled. The box appears only after you press Rollback and only if a backup exists.": "Ohne das genaue Wort bleibt der Button «Bestätigen» deaktiviert. Das Feld erscheint erst, nachdem Sie auf «Rollback» gedrückt haben, und nur, wenn ein Backup existiert.", // Apply tab, dialogs, About
    "Press Rollback, type rollback, press Confirm and roll back.": "Auf «Rollback» drücken, rollback eintippen, auf «Bestätigen und zurücksetzen» drücken.", // Apply tab, dialogs, About
    "Puts the last saved ConfigMap back and restarts the device plugin (the load check of step {1} applies here too)": "Stellt die zuletzt gespeicherte ConfigMap wieder her und startet das Device-Plugin neu (die Lastprüfung aus Schritt {1} gilt auch hier)", // Apply tab, dialogs, About
    "Confirm and roll back": "Bestätigen und zurücksetzen", // Apply tab, dialogs, About
    "Install KslotFit - please read everything first": "KslotFit installieren – bitte zuerst alles lesen", // Apply tab, dialogs, About
    "Machine check": "Maschinenprüfung", // Apply tab, dialogs, About
    "Type": "Geben Sie", // Apply tab, dialogs, About
    "install": "install", // Apply tab, dialogs, About
    "to continue": "ein, um fortzufahren", // Apply tab, dialogs, About
    "OK": "OK", // Apply tab, dialogs, About
    "Confirm settings change": "Einstellungsänderung bestätigen", // Apply tab, dialogs, About
    "Model to load into this slot": "Modell, das in diesen Slot geladen werden soll", // Apply tab, dialogs, About
    "Stop vLLM": "vLLM stoppen", // Apply tab, dialogs, About
    "Leave the vLLMs running": "Die vLLMs weiterlaufen lassen", // Apply tab, dialogs, About
    "and close only KslotFit": "und nur KslotFit schliessen", // Apply tab, dialogs, About
    "Unload vLLMs": "vLLMs entladen", // Apply tab, dialogs, About
    "(choose below), then close KslotFit": "(unten auswählen), dann KslotFit schliessen", // Apply tab, dialogs, About
    "No vLLM is running now, so there is nothing to unload.": "Es läuft gerade kein vLLM, daher gibt es nichts zu entladen.", // Apply tab, dialogs, About
    "Choose the models to unload. Their memory is given back. Requests that are being answered are cut off.": "Wählen Sie die Modelle zum Entladen. Ihr Speicher wird zurückgegeben. Anfragen, die gerade beantwortet werden, werden abgebrochen.", // Apply tab, dialogs, About
    "Select all (unload all models)": "Alle auswählen (alle Modelle entladen)", // Apply tab, dialogs, About
    "Close the window afterwards (only when every chosen model has stopped)": "Fenster danach schliessen (erst wenn jedes gewählte Modell gestoppt ist)", // Apply tab, dialogs, About
    "unload": "unload", // Apply tab, dialogs, About
    "To start KslotFit again: use the desktop icon, or run": "Um KslotFit wieder zu starten: Nutzen Sie das Desktop-Symbol oder führen Sie", // Apply tab, dialogs, About
    "sudo kslotfit gui": "sudo kslotfit gui", // Apply tab, dialogs, About
    "in a terminal. Running models and the slots stay as they are unless you chose to unload them.": "in einem Terminal aus. Laufende Modelle und die Slots bleiben, wie sie sind, es sei denn, Sie haben sich zum Entladen entschieden.", // Apply tab, dialogs, About
    "This window": "Dieses Fenster", // Apply tab, dialogs, About
    "Version": "Version", // Apply tab, dialogs, About
    "Who is looking": "Wer schaut zu", // Apply tab, dialogs, About
    "administrator: changes possible": "Administrator: Änderungen möglich", // Apply tab, dialogs, About
    "Administrator mode.": "Administrator-Modus.", // Apply tab, dialogs, About
    "Install, Settings and Apply/Rollback are possible. Each change still asks for a typed word first.": "Installieren, Einstellungen und Anwenden/Rollback sind möglich. Jede Änderung verlangt weiterhin zuerst ein eingetipptes Wort.", // Apply tab, dialogs, About
    "Installed": "Installiert", // Apply tab, dialogs, About
    "Yes. The install step was done: the settings file exists ({path}). This does not say whether the window is running; you are looking at it, so it is.": "Ja. Der Installationsschritt wurde durchgeführt: Die Einstellungsdatei existiert ({path}). Das sagt nicht, ob das Fenster läuft; Sie sehen es gerade, also tut es das.", // Apply tab, dialogs, About
    "What it does": "Was es tut", // Apply tab, dialogs, About
    "KslotFit sets how many GPU time-slicing slots the NVIDIA GPU offers to K3s pods, worked out from the real memory. It checks the impact first, saves a backup and rolls back by itself when a check fails.": "KslotFit legt fest, wie viele GPU-Time-Slicing-Slots die NVIDIA-GPU den K3s-Pods anbietet, berechnet aus dem echten Speicher. Es prüft zuerst die Auswirkung, macht ein Backup und setzt von selbst zurück, wenn eine Prüfung fehlschlägt.", // Apply tab, dialogs, About
    "What it does not do": "Was es nicht tut", // Apply tab, dialogs, About
    "The size of a slot is a plan: it is not a memory limit, and nothing stops a pod from using more.": "Die Grösse eines Slots ist ein Plan: Sie ist keine Speichergrenze, und nichts hindert einen Pod daran, mehr zu benutzen.", // Apply tab, dialogs, About
    "There is no memory or fault isolation between slots, and more slots do not give more compute.": "Zwischen den Slots gibt es keine Speicher- oder Fehlerisolierung, und mehr Slots bringen nicht mehr Rechenleistung.", // Apply tab, dialogs, About
    "It manages K3s pods only.": "Es verwaltet nur K3s-Pods.", // Apply tab, dialogs, About
    "Close": "Schliessen", // Apply tab, dialogs, About
    "Open KslotFit from its icon": "KslotFit über sein Symbol öffnen", // Apply tab, dialogs, About
    "Open KslotFit from its icon (application menu or desktop). The icon opens this window with its key.": "Öffnen Sie KslotFit über sein Symbol (Anwendungsmenü oder Desktop). Das Symbol öffnet dieses Fenster mit seinem Schlüssel.", // Apply tab, dialogs, About
    "If you started it in a terminal, open the address that the terminal printed, including the part after the # sign.": "Wenn Sie es in einem Terminal gestartet haben, öffnen Sie die Adresse, die das Terminal ausgegeben hat, einschliesslich des Teils nach dem #-Zeichen.", // Apply tab, dialogs, About
    "You are the administrator: you can install, save settings, apply, load and unload.": "Sie sind der Administrator: Sie können installieren, Einstellungen speichern, anwenden, laden und entladen.", // Apply tab, dialogs, About
    "Source: the GPU driver (nvidia-smi)": "Quelle: der GPU-Treiber (nvidia-smi)", // Apply tab, dialogs, About
    "Source: the cluster (Kubernetes) for the pods, the GPU driver for compute and memory": "Quelle: der Cluster (Kubernetes) für die Pods, der GPU-Treiber für Rechenleistung und Speicher", // Apply tab, dialogs, About
    "Source: the cluster (Kubernetes) and the GPU driver, combined with your settings": "Quelle: der Cluster (Kubernetes) und der GPU-Treiber, kombiniert mit Ihren Einstellungen", // Apply tab, dialogs, About
    "Slots held by running workloads, out of the slots set in K3s now.": "Von laufenden Workloads belegte Slots, von den jetzt in K3s eingestellten Slots.", // Apply tab, dialogs, About
    "Share of the memory pool in use now. Green below the green limit, red from the red limit.": "Anteil des jetzt belegten Speicherpools. Grün unter der grünen Grenze, rot ab der roten Grenze.", // Apply tab, dialogs, About
    "Memory a new workload can use without leaving the green zone or touching the reserve.": "Speicher, den ein neuer Workload benutzen kann, ohne die grüne Zone zu verlassen oder die Reserve anzutasten.", // Apply tab, dialogs, About
    "Free memory filled with your planned sizes (each plus a {1} GiB margin); the last slot is the rest. Without sizes: free memory divided by perPodGiB + margin.": "Freier Speicher, gefüllt mit Ihren geplanten Grössen (jeweils plus {1} GiB Reserve); der letzte Slot ist der Rest. Ohne Grössen: freier Speicher geteilt durch perPodGiB + Reserve.", // Apply tab, dialogs, About
    "Slots in use plus the extra workloads that fit, never above the hard maximum.": "Belegte Slots plus die zusätzlichen Workloads, die passen, nie über dem harten Maximum.", // Apply tab, dialogs, About
    "The number KslotFit would set: what memory allows, but never above your cap (when you typed one).": "Die Zahl, die KslotFit einstellen würde: was der Speicher erlaubt, aber nie über Ihrer Obergrenze (falls Sie eine eingegeben haben).", // Apply tab, dialogs, About
    "GPU workloads: {1} GiB": "GPU-Workloads: {1} GiB", // Apply tab, dialogs, About
    "other programs: {1} GiB": "andere Programme: {1} GiB", // Apply tab, dialogs, About
    "reserve + held back: {1} GiB": "Reserve + zurückgehalten: {1} GiB", // Apply tab, dialogs, About
    "free after reserve (Room A): {1} GiB": "frei nach Reserve (Raum A): {1} GiB", // Apply tab, dialogs, About
    "Full name: m/vllm": "Vollständiger Name: m/vllm", // Apply tab, dialogs, About
    "Edit this setting": "Diese Einstellung bearbeiten", // Apply tab, dialogs, About
    "click the red pen to edit": "Zum Bearbeiten auf den roten Stift klicken", // Apply tab, dialogs, About
    "Edit this value": "Diesen Wert bearbeiten", // Apply tab, dialogs, About
    "type: apply": "eintippen: apply", // Apply tab, dialogs, About
    "type: rollback": "eintippen: rollback", // Apply tab, dialogs, About
    "type: install": "eintippen: install", // Apply tab, dialogs, About
    "type: change": "eintippen: change", // Apply tab, dialogs, About
    "type: unload": "eintippen: unload", // Apply tab, dialogs, About
    "type: load": "eintippen: load", // Apply tab, dialogs, About
    "type: force": "eintippen: force", // Apply tab, dialogs, About
    "kubectl, or /usr/local/bin/kubectl.": "kubectl oder /usr/local/bin/kubectl.", // examples and log notes
    "nvidia-smi, or /usr/bin/nvidia-smi.": "nvidia-smi oder /usr/bin/nvidia-smi.", // examples and log notes
    "KslotFit Help": "KslotFit Hilfe", // Help page
    "Click a topic to open a diagram of what happens, step by step. The topics follow the order in which you use KslotFit: set it up first, then use it every day, then change and undo things.": "Klicken Sie auf ein Thema, um ein Diagramm dessen zu öffnen, was Schritt für Schritt geschieht. Die Themen folgen der Reihenfolge, in der Sie KslotFit benutzen: zuerst einrichten, dann täglich benutzen, dann Dinge ändern und rückgängig machen.", // Help page
    "Install KslotFit (first time only)": "KslotFit installieren (nur beim ersten Mal)", // Help page
    "Installing puts KslotFit in its usual place and writes its settings file. It never changes your K3s cluster or your GPU slots. Only an administrator (sudo) can install. A machine below the minimum requirements is refused.": "Die Installation legt KslotFit an seinen üblichen Ort und schreibt seine Einstellungsdatei. Sie ändert nie Ihren K3s-Cluster oder Ihre GPU-Slots. Nur ein Administrator (sudo) kann installieren. Eine Maschine unterhalb der Mindestanforderungen wird abgelehnt.", // Help page
    "You": "Sie", // Help page
    "This computer": "Dieser Computer", // Help page
    "GPU and K3s": "GPU und K3s", // Help page
    "Settings file": "Einstellungsdatei", // Help page
    "K3s ConfigMap": "K3s-ConfigMap", // Help page
    "NVIDIA device plugin": "NVIDIA-Device-Plugin", // Help page
    "K3s cluster": "K3s-Cluster", // Help page
    "vLLM model": "vLLM-Modell", // Help page
    "Normal user": "Normaler Benutzer", // Help page
    "Open the window for the first time: sudo ./kslotfit gui": "Öffnen Sie das Fenster zum ersten Mal: sudo ./kslotfit gui", // Help page
    "Shows the install dialog: what to know first, then a machine check.": "Zeigt den Installationsdialog: zuerst, was man wissen sollte, dann eine Maschinenprüfung.", // Help page
    "Answers the machine check. Nothing is changed by checking.": "Beantwortet die Maschinenprüfung. Durch das Prüfen wird nichts geändert.", // Help page
    "Read everything, type install and click OK.": "Lesen Sie alles, geben Sie install ein und klicken Sie auf OK.", // Help page
    "Writes the settings file (only if none exists), makes the backup and log folders, and shares the log with the group kslotfit when that group exists.": "Schreibt die Einstellungsdatei (nur wenn keine existiert), legt die Ordner für Backups und Protokoll an und gibt das Protokoll für die Gruppe kslotfit frei, wenn diese Gruppe existiert.", // Help page
    "Copies itself to /usr/local/bin and adds the icon and menu entry.": "Kopiert sich nach /usr/local/bin und fügt das Symbol und den Menüeintrag hinzu.", // Help page
    "Now holds the settings file, the folders, the program and the icon.": "Enthält jetzt die Einstellungsdatei, die Ordner, das Programm und das Symbol.", // Help page
    "From now on open KslotFit with its icon, or: sudo kslotfit gui": "Öffnen Sie KslotFit ab jetzt über sein Symbol oder mit: sudo kslotfit gui", // Help page
    "Afterwards:": "Danach:", // Help page
    "the About page says Installed (it means that the settings file exists). Nothing in K3s was touched. Installing does not create the read-only account that lets normal users see the cluster facts: an administrator does that once (topic {1}).": "Die Info-Seite zeigt «Installiert» (das bedeutet, dass die Einstellungsdatei existiert). In K3s wurde nichts angerührt. Die Installation erstellt nicht das Nur-Lese-Konto, mit dem normale Benutzer die Cluster-Fakten sehen: Das macht ein Administrator einmalig (Thema {1}).", // Help page
    "Open the window (every day)": "Das Fenster öffnen (jeden Tag)", // Help page
    "The window only answers on this computer. The administrator (sudo) can change things. A normal user can look but cannot change anything. With the read-only account (topic {1}) a normal user sees the same facts as the administrator; without it only the GPU figures. Every start makes a new key for the window. The KslotFit icon opens the window with that key, so open it from the icon. A bookmark of the plain address shows a notice that tells you to do that. If you start the window in a terminal, the terminal prints the address with the key after the # sign.": "Das Fenster antwortet nur auf diesem Computer. Der Administrator (sudo) kann Dinge ändern. Ein normaler Benutzer kann nur ansehen, aber nichts ändern. Mit dem Nur-Lese-Konto (Thema {1}) sieht ein normaler Benutzer dieselben Fakten wie der Administrator; ohne es nur die GPU-Werte. Jeder Start erzeugt einen neuen Schlüssel für das Fenster. Das KslotFit-Symbol öffnet das Fenster mit diesem Schlüssel, öffnen Sie es also über das Symbol. Ein Lesezeichen auf die einfache Adresse zeigt einen Hinweis, der Ihnen genau das sagt. Wenn Sie das Fenster in einem Terminal starten, gibt das Terminal die Adresse mit dem Schlüssel nach dem #-Zeichen aus.", // Help page
    "Open the KslotFit icon, or run: sudo kslotfit gui": "Öffnen Sie das KslotFit-Symbol oder führen Sie aus: sudo kslotfit gui", // Help page
    "Starts a window that only this computer can reach and opens your browser.": "Startet ein Fenster, das nur dieser Computer erreichen kann, und öffnet Ihren Browser.", // Help page
    "Every few seconds it asks for memory, slots and running workloads.": "Alle paar Sekunden fragt es nach Speicher, Slots und laufenden Workloads.", // Help page
    "Answers with the live numbers. Asking changes nothing.": "Antwortet mit den Live-Werten. Das Fragen ändert nichts.", // Help page
    "Look at the yellow tag under the name (ADMINISTRATOR or NORMAL USER) and at the banner under the top bar: it says where the facts come from and when they were read. The About page holds the version, the role in words and the installation state.": "Sehen Sie sich das gelbe Schild unter dem Namen an (ADMINISTRATOR oder NORMALER BENUTZER) und das Banner unter der oberen Leiste: Es sagt, woher die Fakten stammen und wann sie gelesen wurden. Die Info-Seite enthält die Version, die Rolle in Worten und den Installationsstatus.", // Help page
    "Then look at the Performance tab.": "Sehen Sie sich danach den Reiter «Leistung» an.", // Help page
    "Open the section Slots and budget: click its line, or click ▼ Expand all at the top. It is closed at the start; afterwards KslotFit remembers what you opened.": "Öffnen Sie den Abschnitt «Slots und Budget»: Klicken Sie auf seine Zeile oder oben auf «▼ Alle öffnen». Am Anfang ist er geschlossen; danach merkt sich KslotFit, was Sie geöffnet haben.", // Help page
    "Shows a tag beside each setting: Type to check, Immediate change or Locked here. The yellow button When to use Apply explains them.": "Zeigt neben jeder Einstellung eine Markierung: «Zum Prüfen tippen», «Sofortige Änderung» oder «Hier gesperrt». Der gelbe Button «Wann ‹Anwenden› benutzen» erklärt sie.", // Help page
    "Tells you when Apply is needed: a red box in Settings with the button Go to Apply, and an amber dot on the Apply tab.": "Sagt Ihnen, wann «Anwenden» nötig ist: ein roter Kasten in den Einstellungen mit dem Button «Zu ‹Anwenden›» und ein gelber Punkt auf dem Reiter «Anwenden».", // Help page
    "Two kinds of undo:": "Zwei Arten, etwas rückgängig zu machen:", // Help page
    "Undo last settings change puts your saved settings back. Rollback (topic {1}) puts the number of slots in the cluster back.": "«Letzte Einstellungsänderung rückgängig machen» stellt Ihre gespeicherten Einstellungen wieder her. Das Rollback (Thema {1}) stellt die Anzahl der Slots im Cluster wieder her.", // Help page
    "if the tag says normal user and you need to change something, close the window and open it again with the icon and administrator rights. If the banner says that no read-only account was found, ask your administrator to follow topic {1}.": "Wenn das Schild «normaler Benutzer» zeigt und Sie etwas ändern müssen, schliessen Sie das Fenster und öffnen Sie es mit dem Symbol und Administratorrechten erneut. Wenn das Banner sagt, dass kein Nur-Lese-Konto gefunden wurde, bitten Sie Ihren Administrator, Thema {1} zu befolgen.", // Help page
    "Read the Performance tab": "Den Reiter «Leistung» lesen", // Help page
    "This tab only shows; it changes nothing. It looks the same for the administrator and for a normal user with the read-only account. Hold the pointer over a heading to see where its figures come from: the GPU driver or the cluster. Read the six numbered cards from {1} to {2}, then the Slot plan table. The red words under each card name the setting behind that number.": "Dieser Reiter zeigt nur an; er ändert nichts. Er sieht für den Administrator und für einen normalen Benutzer mit dem Nur-Lese-Konto gleich aus. Halten Sie den Zeiger über eine Überschrift, um zu sehen, woher ihre Werte stammen: vom GPU-Treiber oder vom Cluster. Lesen Sie die sechs nummerierten Karten von {1} bis {2}, dann die Tabelle «Slot-Plan». Die roten Wörter unter jeder Karte nennen die Einstellung hinter dieser Zahl.", // Help page
    "First read the banner under the top bar. It names the source of the facts (the cluster with the administrator login, the read-only account, or only the GPU driver) and the time they were read.": "Lesen Sie zuerst das Banner unter der oberen Leiste. Es nennt die Quelle der Fakten (den Cluster mit dem Administrator-Login, das Nur-Lese-Konto oder nur den GPU-Treiber) und den Zeitpunkt, zu dem sie gelesen wurden.", // Help page
    "Asks for memory in use, the slots and the workloads.": "Fragt nach dem belegten Speicher, den Slots und den Workloads.", // Help page
    "Answers with the live numbers.": "Antwortet mit den Live-Werten.", // Help page
    "Works out the free memory: the smaller of the reserve rule and the green zone rule.": "Berechnet den freien Speicher: den kleineren Wert aus der Reserveregel und der Regel der grünen Zone.", // Help page
    "Fills that memory with your planned sizes and draws the Slot plan table.": "Füllt diesen Speicher mit Ihren geplanten Grössen und zeichnet die Tabelle «Slot-Plan».", // Help page
    "Read cards {1} to {2}, then the Slot plan. A green row has a model that fits.": "Lesen Sie die Karten {1} bis {2}, dann den Slot-Plan. Eine grüne Zeile hat ein Modell, das passt.", // Help page
    "A yellow No slot row means a model is bigger than every slot: see topic {1}.": "Eine gelbe Zeile «Kein Slot» bedeutet, dass ein Modell grösser ist als jeder Slot: siehe Thema {1}.", // Help page
    "if you want other slot sizes, go to topic {1}. If you want more slots, go to topic {2}.": "Wenn Sie andere Slot-Grössen wollen, gehen Sie zu Thema {1}. Wenn Sie mehr Slots wollen, gehen Sie zu Thema {2}.", // Help page
    "Plan the slot sizes (Settings)": "Die Slot-Grössen planen (Einstellungen)", // Help page
    "Settings say how memory is planned across the slots. Saving settings never touches the cluster. The last slot is always the rest of the free memory and is calculated, never typed. Only the administrator can save: a normal user sees the settings but cannot save them. Seven settings are locked in the window and can only be changed in the settings file by the administrator: language, and the six that KslotFit uses as root (listenAddress, backupDir, logFile, kubectlPath, nvidiaSmiPath and vllmLockFile). The section Normal users (view only) holds two settings: viewKubeconfig (the file of the read-only account) and logGroup (the group that may read the log).": "Die Einstellungen legen fest, wie der Speicher auf die Slots verteilt geplant wird. Das Speichern der Einstellungen berührt den Cluster nie. Der letzte Slot ist immer der Rest des freien Speichers und wird berechnet, nie eingetippt. Nur der Administrator kann speichern: Ein normaler Benutzer sieht die Einstellungen, kann sie aber nicht speichern. Sieben Einstellungen sind im Fenster gesperrt und können nur vom Administrator in der Einstellungsdatei geändert werden: language sowie die sechs, die KslotFit als root verwendet (listenAddress, backupDir, logFile, kubectlPath, nvidiaSmiPath und vllmLockFile). Der Abschnitt «Normale Benutzer (nur Ansicht)» enthält zwei Einstellungen: viewKubeconfig (die Datei des Nur-Lese-Kontos) und logGroup (die Gruppe, die das Protokoll lesen darf).", // Help page
    "Open the Settings tab. Fields are locked: click the red pen to edit one.": "Öffnen Sie den Reiter «Einstellungen». Die Felder sind gesperrt: Klicken Sie auf den roten Stift, um eines zu bearbeiten.", // Help page
    "Type a size in GiB in each Slot box. Add a split for one more slot.": "Tippen Sie in jedem Slot-Feld eine Grösse in GiB ein. Fügen Sie eine Aufteilung für einen weiteren Slot hinzu.", // Help page
    "Shows the live plan for the sizes you type. The tag changes to Need to Apply or Immediate change.": "Zeigt den Live-Plan für die eingegebenen Grössen. Die Markierung wechselt zu «‹Anwenden› nötig» oder «Sofortige Änderung».", // Help page
    "Click Save settings. The button stays grey until you really change a value.": "Klicken Sie auf «Einstellungen speichern». Der Button bleibt grau, bis Sie wirklich einen Wert ändern.", // Help page
    "Lists every change with its impact.": "Listet jede Änderung mit ihrer Auswirkung auf.", // Help page
    "Read it, type change and click OK.": "Lesen Sie es, geben Sie change ein und klicken Sie auf OK.", // Help page
    "KslotFit writes /etc/kslotfit/kslotfit.json. The cluster is not touched.": "KslotFit schreibt /etc/kslotfit/kslotfit.json. Der Cluster wird nicht berührt.", // Help page
    "a slot that does not exist yet says no slot yet (Apply adds slots). Settings only plan memory; to change the real number of slots use topic {1}.": "Ein Slot, den es noch nicht gibt, zeigt «noch kein Slot» (Anwenden fügt Slots hinzu). Die Einstellungen planen nur den Speicher; um die echte Anzahl der Slots zu ändern, nutzen Sie Thema {1}.", // Help page
    "Change the number of slots (Apply)": "Die Anzahl der Slots ändern (Anwenden)", // Help page
    "This is the one step that changes the cluster: it sets the number of time-slicing slots and restarts the NVIDIA device plugin. Use a maintenance window. KslotFit saves a backup first and puts it back by itself if a check fails. Only the administrator can do this: for a normal user the buttons stay grey.": "Dies ist der eine Schritt, der den Cluster ändert: Er setzt die Anzahl der Time-Slicing-Slots und startet das NVIDIA-Device-Plugin neu. Nutzen Sie ein Wartungsfenster. KslotFit macht zuerst ein Backup und spielt es von selbst zurück, wenn eine Prüfung fehlschlägt. Nur der Administrator kann das tun: Für einen normalen Benutzer bleiben die Buttons grau.", // Help page
    "Step {1}: read the risks. There is no memory or fault isolation between slots.": "Schritt {1}: Risiken lesen. Zwischen den Slots gibt es keine Speicher- oder Fehlerisolierung.", // Help page
    "Step {1}: cut the load. Stop the models that use the GPU, or tick that you accept the loss.": "Schritt {1}: Last wegnehmen. Stoppen Sie die Modelle, die die GPU nutzen, oder haken Sie an, dass Sie den Verlust akzeptieren.", // Help page
    "Step {1}: choose the number of slots. Keep Rollback rehearsal on for the first change: a real change is refused until one rehearsal has passed.": "Schritt {1}: Anzahl der Slots wählen. Lassen Sie den Rollback-Probelauf bei der ersten Änderung eingeschaltet: Eine echte Änderung wird abgelehnt, bis ein Probelauf bestanden wurde.", // Help page
    "Step {1}: click Apply, type apply and click Confirm and apply.": "Schritt {1}: Klicken Sie auf «Anwenden», geben Sie apply ein und klicken Sie auf «Bestätigen und anwenden».", // Help page
    "Checks GPU load, memory and disk space for the backup.": "Prüft GPU-Last, Speicher und Platz auf dem Datenträger für das Backup.", // Help page
    "Saves a backup that only root can read, and reads it back.": "Speichert ein Backup, das nur root lesen kann, und liest es zurück.", // Help page
    "Receives the new number of slots.": "Erhält die neue Anzahl der Slots.", // Help page
    "Restarts and offers the new slots.": "Startet neu und bietet die neuen Slots an.", // Help page
    "Checks that the node shows the new number. If a check fails it puts the backup back by itself.": "Prüft, dass der Knoten die neue Zahl anzeigt. Schlägt eine Prüfung fehl, spielt es das Backup von selbst zurück.", // Help page
    "Step {1}: read the result. With rehearsal on, the change is undone on purpose and rollback is proven.": "Schritt {1}: Ergebnis lesen. Bei eingeschaltetem Probelauf wird die Änderung absichtlich rückgängig gemacht und das Rollback nachgewiesen.", // Help page
    "run it once more with Rollback rehearsal switched off to keep the new number of slots. Then load your models (topic {1}).": "Führen Sie es noch einmal mit ausgeschaltetem Rollback-Probelauf aus, um die neue Anzahl der Slots zu behalten. Laden Sie danach Ihre Modelle (Thema {1}).", // Help page
    "Load a model (Load vLLM)": "Ein Modell laden (vLLM laden)", // Help page
    "Loading starts a model in a free slot. It does the same as the Start vLLM icon. The window stays usable while the model loads, which can take several minutes. Administrator only: a normal user sees the Load buttons greyed.": "Das Laden startet ein Modell in einem freien Slot. Es tut dasselbe wie das Symbol «Start vLLM». Das Fenster bleibt benutzbar, während das Modell lädt, was mehrere Minuten dauern kann. Nur für Administratoren: Ein normaler Benutzer sieht die Laden-Buttons grau.", // Help page
    "Click Load vLLM in a slot box or in the Models list.": "Klicken Sie in einem Slot-Feld oder in der Modellliste auf «vLLM laden».", // Help page
    "Checks: the model is stopped, memory it needs, free memory plus margin, green zone after loading, a free slot. The Load button is greyed, with the reason beside it, when one of these fails now (for example a big model holds most of the memory).": "Prüfungen: Das Modell ist gestoppt, der benötigte Speicher, freier Speicher plus Reserve, grüne Zone nach dem Laden, ein freier Slot. Der Button «Laden» ist grau, mit dem Grund daneben, wenn eine davon jetzt fehlschlägt (zum Beispiel, wenn ein grosses Modell den meisten Speicher belegt).", // Help page
    "Read the checks. If one failed, nothing can be done now. Otherwise type load and click OK.": "Lesen Sie die Prüfungen. Ist eine fehlgeschlagen, kann jetzt nichts getan werden. Geben Sie andernfalls load ein und klicken Sie auf OK.", // Help page
    "Starts the model: scales its deployment to {1} and waits up to {2} minutes.": "Startet das Modell: Skaliert sein Deployment auf {1} und wartet bis zu {2} Minuten.", // Help page
    "Starts the pod in a free slot.": "Startet den Pod in einem freien Slot.", // Help page
    "Loads its weights. This takes time.": "Lädt seine Gewichte. Das braucht Zeit.", // Help page
    "Shows loading... and then a green tick: ready.": "Zeigt «loading…» und dann einen grünen Haken: bereit.", // Help page
    "Use the model. Its slot now shows it as running.": "Benutzen Sie das Modell. Sein Slot zeigt es jetzt als laufend an.", // Help page
    "the slot shows the model's name. If Load is greyed, read the reason beside it: usually unload a running model first (topic {1}). If the dialog said no slot is big enough, read topic {2} first.": "Der Slot zeigt den Namen des Modells. Ist «Laden» grau, lesen Sie den Grund daneben: Meist müssen Sie zuerst ein laufendes Modell entladen (Thema {1}). Hat der Dialog gesagt, dass kein Slot gross genug ist, lesen Sie zuerst Thema {2}.", // Help page
    "A model that fits no slot (No slot row)": "Ein Modell, das in keinen Slot passt (Zeile «Kein Slot»)", // Help page
    "A stopped model that needs more memory than every slot gets its own yellow No slot row in the Slot plan. The row says what this means and what you can do. It is a message, not an error.": "Ein gestopptes Modell, das mehr Speicher braucht als jeder Slot, bekommt im Slot-Plan eine eigene gelbe Zeile «Kein Slot». Die Zeile sagt, was das bedeutet und was Sie tun können. Es ist eine Mitteilung, kein Fehler.", // Help page
    "Compares what each stopped model needs with the slot sizes.": "Vergleicht, was jedes gestoppte Modell braucht, mit den Slot-Grössen.", // Help page
    "A model bigger than every slot gets a No slot row that explains it.": "Ein Modell, das grösser ist als jeder Slot, bekommt eine Zeile «Kein Slot», die es erklärt.", // Help page
    "Choose. A: load it anyway (works while memory is free; when only the green limit refuses it, the red Force load button may be offered: see topic 8a). B: make a slot big enough.": "Wählen Sie. A: Trotzdem laden (funktioniert, solange Speicher frei ist; wenn nur die grüne Grenze es ablehnt, kann der rote Button «Force load» angeboten werden: siehe Thema 8a). B: einen ausreichend grossen Slot schaffen.", // Help page
    "A: the model runs in its own slot called Extra, outside your plan.": "A: Das Modell läuft in seinem eigenen Slot namens «Extra», ausserhalb Ihres Plans.", // Help page
    "B: click Open slot sizes, make one slot at least that big and save (topic {1}).": "B: Klicken Sie auf «Slot-Grössen öffnen», machen Sie einen Slot mindestens so gross und speichern Sie (Thema {1}).", // Help page
    "If free memory is too small, the row says so and names the limit to change.": "Ist der freie Speicher zu klein, sagt die Zeile das und nennt die Grenze, die zu ändern ist.", // Help page
    "Good to know:": "Gut zu wissen:", // Help page
    "Extra works, but the plan does not reserve room for it, so it can take memory other slots were planned to get.": "«Extra» funktioniert, aber der Plan reserviert keinen Platz dafür, es kann also Speicher nehmen, den andere Slots laut Plan bekommen sollten.", // Help page
    "Unload models (Unload vLLM and Stop vLLM)": "Modelle entladen (vLLM entladen und vLLM stoppen)", // Help page
    "Unloading stops a model and frees its memory and its slot. Unload vLLM does one model; Stop vLLM lists every running model with a tick box (all ticked). Administrator only: a normal user sees these buttons greyed.": "Das Entladen stoppt ein Modell und gibt seinen Speicher und seinen Slot frei. «vLLM entladen» betrifft ein Modell; «vLLM stoppen» listet jedes laufende Modell mit einem Kästchen auf (alle angehakt). Nur für Administratoren: Ein normaler Benutzer sieht diese Buttons grau.", // Help page
    "Click Unload vLLM in the slot, or Stop vLLM to stop several models.": "Klicken Sie im Slot auf «vLLM entladen» oder auf «vLLM stoppen», um mehrere Modelle zu stoppen.", // Help page
    "Checks the model and warns if requests are being answered right now.": "Prüft das Modell und warnt, wenn gerade Anfragen beantwortet werden.", // Help page
    "Read the warning. Type unload and click OK.": "Lesen Sie die Warnung. Geben Sie unload ein und klicken Sie auf OK.", // Help page
    "Stops the model: scales its deployment to {1}.": "Stoppt das Modell: Skaliert sein Deployment auf {1}.", // Help page
    "Stops the pod and frees its memory.": "Stoppt den Pod und gibt seinen Speicher frei.", // Help page
    "Shows unloading... until the pod is gone and its GPU memory is free. Only then the slot is free again and Load comes back.": "Zeigt «unloading…», bis der Pod weg ist und sein GPU-Speicher frei ist. Erst dann ist der Slot wieder frei und «Laden» kommt zurück.", // Help page
    "stopping a model that is answering requests cuts those requests. Wait for the warning to clear when you can. Unloading frees GPU memory, not disk: the model files stay on disk, so the next load is fast.": "Das Stoppen eines Modells, das gerade Anfragen beantwortet, bricht diese Anfragen ab. Warten Sie, bis die Warnung verschwindet, wenn Sie können. Das Entladen gibt GPU-Speicher frei, nicht Festplattenplatz: Die Modelldateien bleiben auf dem Datenträger, das nächste Laden ist also schnell.", // Help page
    "8a. Force load a big model, and the memory alarm": "8a. Ein grosses Modell erzwungen laden, und der Speicheralarm", // Help page
    "Load is greyed when a model would leave the green zone. Force load is the red exception: it loads the model anyway, outside the plan, when the memory still stays under a ceiling (the red limit, and the reserve stays free). It is your decision and your risk. Administrator only. The memory alarm shows for every user.": "«Laden» ist grau, wenn ein Modell die grüne Zone verlassen würde. «Force load» ist die rote Ausnahme: Es lädt das Modell trotzdem, ausserhalb des Plans, wenn der Speicher noch unter einer Obergrenze bleibt (der roten Grenze, und die Reserve bleibt frei). Es ist Ihre Entscheidung und Ihr Risiko. Nur für Administratoren. Der Speicheralarm wird für jeden Benutzer angezeigt.", // Help page
    "Offers the red Force load button only when the green limit alone refuses the model and the memory after loading stays under the ceiling. The memory after loading counts the model's need plus a measured overhead of about {1}% (setting forceOverheadPercent). The button shows the numbers: memory in use after loading, the ceiling and what stays free. When the model is just too big, the reason says how much memory you would have to free.": "Bietet den roten Button «Force load» nur an, wenn allein die grüne Grenze das Modell ablehnt und der Speicher nach dem Laden unter der Obergrenze bleibt. Der Speicher nach dem Laden rechnet den Bedarf des Modells plus einen gemessenen Mehrbedarf von etwa {1}% (Einstellung forceOverheadPercent). Der Button zeigt die Zahlen: belegter Speicher nach dem Laden, die Obergrenze und was frei bleibt. Ist das Modell schlicht zu gross, sagt der Grund, wie viel Speicher Sie freigeben müssten.", // Help page
    "Click Force load, read the checks and the risks, type force and click OK.": "Klicken Sie auf «Force load», lesen Sie die Prüfungen und die Risiken, geben Sie force ein und klicken Sie auf OK.", // Help page
    "Writes a line to the log (the numbers and the word forced), starts the model and says FORCED LOAD at the top of the progress log.": "Schreibt eine Zeile ins Protokoll (die Zahlen und das Wort forced), startet das Modell und schreibt FORCED LOAD an den Anfang des Fortschrittsprotokolls.", // Help page
    "Starts the pod outside the plan, in a slot called Extra.": "Startet den Pod ausserhalb des Plans, in einem Slot namens «Extra».", // Help page
    "While a model loads or unloads and less than the floor of memory is free (setting alarmFloorGiB, {1} GiB at the start), or the red zone is reached: a red band, a flashing tab title and a beep once a second. The band lists the biggest other programs.": "Während ein Modell lädt oder entlädt und weniger als die Untergrenze an Speicher frei ist (Einstellung alarmFloorGiB, am Anfang {1} GiB), oder wenn die rote Zone erreicht ist: ein rotes Band, ein blinkender Reitertitel und ein Piepton pro Sekunde. Das Band listet die grössten anderen Programme auf.", // Help page
    "Choose: unload the loading model with its Unload button, or close programs from the list. Press Acknowledge to stop the beep.": "Wählen Sie: Entladen Sie das ladende Modell mit seinem Button «Entladen» oder schliessen Sie Programme aus der Liste. Drücken Sie «Bestätigen», um das Piepen zu beenden.", // Help page
    "The alarm ends by itself when enough memory is free again. Nothing is stopped automatically.": "Der Alarm endet von selbst, wenn wieder genug Speicher frei ist. Es wird nichts automatisch gestoppt.", // Help page
    "the alarm cannot work when the whole machine freezes, and the browser must stay open (click once in the window so that the browser allows sound; the button Test low-memory alarm is in Settings, section Force load and low-memory alarm). Switch Force load off with allowForceLoad, the sound with alarmSound.": "Der Alarm kann nicht funktionieren, wenn die ganze Maschine einfriert, und der Browser muss geöffnet bleiben (klicken Sie einmal ins Fenster, damit der Browser Ton erlaubt; der Button «Alarm für wenig Speicher testen» ist in den Einstellungen, Abschnitt «Erzwungenes Laden und Alarm für wenig Speicher»). Schalten Sie «Force load» mit allowForceLoad aus, den Ton mit alarmSound.", // Help page
    "Undo the last slot change (Rollback)": "Die letzte Slot-Änderung rückgängig machen (Rollback)", // Help page
    "Rollback puts back the number of slots that the cluster had before the newest Apply. It does not change your KslotFit settings. KslotFit makes that backup itself, before every change. Administrator only.": "Das Rollback stellt die Anzahl der Slots wieder her, die der Cluster vor dem neuesten «Anwenden» hatte. Ihre KslotFit-Einstellungen ändert es nicht. KslotFit macht dieses Backup vor jeder Änderung selbst. Nur für Administratoren.", // Help page
    "Open the Apply tab, Undo section. It shows the newest backup. Cut the load first, as in Apply step {1}.": "Öffnen Sie den Reiter «Anwenden», Abschnitt «Rückgängig». Er zeigt das neueste Backup. Nehmen Sie zuerst die Last weg, wie in Anwenden-Schritt {1}.", // Help page
    "Click Rollback, type rollback and click Confirm and roll back.": "Klicken Sie auf «Rollback», geben Sie rollback ein und klicken Sie auf «Bestätigen und zurücksetzen».", // Help page
    "Checks that the backup can really be restored.": "Prüft, ob sich das Backup wirklich wiederherstellen lässt.", // Help page
    "Gets the saved text back.": "Holt den gespeicherten Text zurück.", // Help page
    "Restarts with the old number of slots.": "Startet mit der alten Anzahl der Slots neu.", // Help page
    "Checks the node again and reports in the result box.": "Prüft den Knoten erneut und meldet im Ergebnisfeld.", // Help page
    "Also in a terminal:": "Auch in einem Terminal:", // Help page
    "Check from the terminal (read only)": "Vom Terminal aus prüfen (nur lesen)", // Help page
    "Two commands show the same checks without the window. They change nothing.": "Zwei Befehle zeigen dieselben Prüfungen ohne das Fenster. Sie ändern nichts.", // Help page
    "Run: kslotfit preflight (can this machine use KslotFit safely?)": "Ausführen: kslotfit preflight (kann diese Maschine KslotFit sicher benutzen?)", // Help page
    "Prints a checklist. Nothing is changed.": "Gibt eine Checkliste aus. Es wird nichts geändert.", // Help page
    "Run: kslotfit report (add --replicas N to test a wanted number of slots)": "Ausführen: kslotfit report (fügen Sie --replicas N hinzu, um eine gewünschte Anzahl Slots zu testen)", // Help page
    "Prints memory, slots and the plan. Nothing is changed.": "Gibt Speicher, Slots und den Plan aus. Es wird nichts geändert.", // Help page
    "a failed line in the checklist says what to fix before you use Apply.": "Eine fehlgeschlagene Zeile in der Checkliste sagt, was Sie beheben müssen, bevor Sie «Anwenden» benutzen.", // Help page
    "Closing only ends the KslotFit window. Your slots and your models stay exactly as they are, unless you choose to unload models while closing.": "Das Schliessen beendet nur das KslotFit-Fenster. Ihre Slots und Ihre Modelle bleiben genau, wie sie sind, es sei denn, Sie entscheiden sich beim Schliessen, Modelle zu entladen.", // Help page
    "Click Close KslotFit.": "Klicken Sie auf «KslotFit schliessen».", // Help page
    "Asks: leave the models running, or unload some first.": "Fragt: Die Modelle weiterlaufen lassen oder zuerst einige entladen.", // Help page
    "Leave them running (the default), or choose unload and type unload.": "Lassen Sie sie laufen (die Vorgabe) oder wählen Sie «Entladen» und geben Sie unload ein.", // Help page
    "Only if you chose unload: the chosen models stop.": "Nur wenn Sie «Entladen» gewählt haben: Die gewählten Modelle stoppen.", // Help page
    "Closes its window program.": "Beendet sein Fensterprogramm.", // Help page
    "Open it again with the icon, or: sudo kslotfit gui": "Öffnen Sie es wieder über das Symbol oder mit: sudo kslotfit gui", // Help page
    "the models keep answering without the window. KslotFit is only needed to look or to change things.": "Die Modelle antworten auch ohne das Fenster weiter. KslotFit wird nur zum Ansehen oder Ändern gebraucht.", // Help page
    "Uninstall": "Deinstallieren", // Help page
    "Uninstall removes KslotFit from this computer. It needs sudo and a second word on the command line, so it cannot happen by accident.": "Die Deinstallation entfernt KslotFit von diesem Computer. Sie braucht sudo und ein zweites Wort in der Befehlszeile, damit sie nicht versehentlich geschehen kann.", // Help page
    "In a terminal run: sudo kslotfit uninstall": "Führen Sie in einem Terminal aus: sudo kslotfit uninstall", // Help page
    "Says what would be removed and removes nothing yet.": "Sagt, was entfernt würde, und entfernt noch nichts.", // Help page
    "Run it again with --confirm.": "Führen Sie es erneut mit --confirm aus.", // Help page
    "The settings file, the installed program and the icon files are removed. Backups and logs stay.": "Die Einstellungsdatei, das installierte Programm und die Symboldateien werden entfernt. Backups und Protokolle bleiben.", // Help page
    "uninstall does not change your slots. To go back to the old number of slots, use Rollback first (topic {1}). Uninstall also leaves the read-only account in the cluster and the key file in the user's home folder: topic {2} has the commands to remove them.": "uninstall ändert Ihre Slots nicht. Um zur alten Anzahl der Slots zurückzukehren, nutzen Sie zuerst das Rollback (Thema {1}). Die Deinstallation lässt auch das Nur-Lese-Konto im Cluster und die Schlüsseldatei im Home-Ordner des Benutzers zurück: Thema {2} enthält die Befehle, um sie zu entfernen.", // Help page
    "Set up the read-only account (administrator)": "Das Nur-Lese-Konto einrichten (Administrator)", // Help page
    "A normal user sees the same facts as the administrator only when a read-only account exists in the cluster. Installing KslotFit does not create it, because it changes the cluster: the administrator does it once, by hand, with the commands below. Use Copy under each block, paste it in a terminal and check the result before the next block.": "Ein normaler Benutzer sieht nur dann dieselben Fakten wie der Administrator, wenn im Cluster ein Nur-Lese-Konto existiert. Die Installation von KslotFit erstellt es nicht, weil sie den Cluster ändern würde: Der Administrator macht es einmalig von Hand mit den Befehlen unten. Nutzen Sie «Kopieren» unter jedem Block, fügen Sie ihn in ein Terminal ein und prüfen Sie das Ergebnis vor dem nächsten Block.", // Help page
    "Run block {1} to look. Then block {2} to create the account. It can only look: nodes, pods, services, deployments, one ConfigMap, one DaemonSet and model logs. It cannot change or delete anything.": "Führen Sie Block {1} aus, um nachzusehen. Dann Block {2}, um das Konto zu erstellen. Es kann nur ansehen: Knoten, Pods, Services, Deployments, eine ConfigMap, ein DaemonSet und Modellprotokolle. Es kann nichts ändern oder löschen.", // Help page
    "Keeps the account, its rights and its key.": "Behält das Konto, seine Rechte und seinen Schlüssel.", // Help page
    "Run block {1} as the user who will look. It writes a private file in that user's home folder.": "Führen Sie Block {1} als der Benutzer aus, der nachsehen wird. Er schreibt eine private Datei in den Home-Ordner dieses Benutzers.", // Help page
    "Run block {1}: reading must work and writing must say Forbidden. Optional: block {2} lets users read the log.": "Führen Sie Block {1} aus: Lesen muss funktionieren, und Schreiben muss «Forbidden» sagen. Optional: Block {2} lässt Benutzer das Protokoll lesen.", // Help page
    "The user opens KslotFit: the yellow tag says NORMAL USER, the banner names the account and the file, and every number is shown. All buttons that change something stay grey.": "Der Benutzer öffnet KslotFit: Das gelbe Schild sagt NORMALER BENUTZER, das Banner nennt das Konto und die Datei, und jede Zahl wird angezeigt. Alle Buttons, die etwas ändern, bleiben grau.", // Help page
    "Look first (changes nothing)": "Zuerst ansehen (ändert nichts)", // Help page
    "Lists the model namespaces the account will be allowed to read logs in. Check that the list is the one you expect.": "Listet die Modell-Namespaces auf, in denen das Konto Protokolle lesen darf. Prüfen Sie, dass die Liste der erwarteten entspricht.", // Help page
    "Copy": "Kopieren", // Help page
    "Create the read-only account in the cluster (changes the cluster)": "Das Nur-Lese-Konto im Cluster erstellen (ändert den Cluster)", // Help page
    "Creates a namespace, a service account and a long-lived token, and gives the account read rights only: look at nodes, pods, services, deployments, one ConfigMap, one DaemonSet and model logs. Nothing can be changed with it. Needs step {1} in the same terminal.": "Erstellt einen Namespace, ein Service-Konto und ein langlebiges Token und gibt dem Konto nur Leserechte: Knoten, Pods, Services, Deployments, eine ConfigMap, ein DaemonSet und Modellprotokolle ansehen. Damit kann nichts geändert werden. Braucht Schritt {1} im selben Terminal.", // Help page
    "Write the account file for the user who will look (no sudo for the file itself)": "Die Kontodatei für den Benutzer schreiben, der nachsehen wird (kein sudo für die Datei selbst)", // Help page
    "Writes the file the window reads. It stays in that user's home folder, readable by that user only. Run it as the user who will use the window, not as root. Do not show or share the file.": "Schreibt die Datei, die das Fenster liest. Sie bleibt im Home-Ordner dieses Benutzers und ist nur für ihn lesbar. Führen Sie es als der Benutzer aus, der das Fenster nutzen wird, nicht als root. Zeigen oder teilen Sie die Datei nicht.", // Help page
    "Check that it can look but not change (changes nothing)": "Prüfen, dass es ansehen, aber nicht ändern kann (ändert nichts)", // Help page
    "Both lines must behave as described: the first lists the nodes, the second must say Forbidden.": "Beide Zeilen müssen sich wie beschrieben verhalten: Die erste listet die Knoten auf, die zweite muss «Forbidden» sagen.", // Help page
    "Let a user read the log (optional; changes the computer)": "Einen Benutzer das Protokoll lesen lassen (optional; ändert den Computer)", // Help page
    "The log is shared with the group named in the setting logGroup (kslotfit at the start). Create the group and add each user; the user must sign in again. Then run the installation again (topic {1}) so that the log is shared. Replace USERNAME.": "Das Protokoll wird mit der Gruppe geteilt, die in der Einstellung logGroup genannt ist (am Anfang kslotfit). Erstellen Sie die Gruppe und fügen Sie jeden Benutzer hinzu; der Benutzer muss sich neu anmelden. Führen Sie danach die Installation erneut aus (Thema {1}), damit das Protokoll geteilt wird. Ersetzen Sie USERNAME.", // Help page
    "Remove the account (changes the cluster)": "Das Konto entfernen (ändert den Cluster)", // Help page
    "Takes every right away. Afterwards delete the file in the user's home folder with: rm ~/.config/kslotfit/view.kubeconfig. Needs step {1} in the same terminal.": "Nimmt alle Rechte weg. Löschen Sie danach die Datei im Home-Ordner des Benutzers mit: rm ~/.config/kslotfit/view.kubeconfig. Braucht Schritt {1} im selben Terminal.", // Help page
    "the file holds a key. Keep it private, never copy it to another computer, never put it in a repository. The file name is the setting viewKubeconfig (topic {1}). If the banner says the account could not read Kubernetes, check block {2}. Block {3} removes the account.": "Die Datei enthält einen Schlüssel. Halten Sie sie privat, kopieren Sie sie nie auf einen anderen Computer, legen Sie sie nie in einem Repository ab. Der Dateiname ist die Einstellung viewKubeconfig (Thema {1}). Sagt das Banner, dass das Konto Kubernetes nicht lesen konnte, prüfen Sie Block {2}. Block {3} entfernt das Konto.", // Help page
    "Back to KslotFit": "Zurück zu KslotFit", // Help page
    "Model is stopped": "Modell ist gestoppt", // Program messages: load and unload checks
    "it is still unloading: its pod or its GPU memory is not gone yet": "Es wird noch entladen: Sein Pod oder sein GPU-Speicher ist noch nicht weg", // Program messages: load and unload checks
    "already": "bereits", // Program messages: load and unload checks
    "Memory the model needs": "Speicher, den das Modell braucht", // Program messages: load and unload checks
    "setting {1} x pool {2} GiB = about {3} GiB": "Einstellung {1} x Pool {2} GiB = etwa {3} GiB", // Program messages: load and unload checks
    "unknown: its memory setting cannot be read": "unbekannt: Seine Speichereinstellung kann nicht gelesen werden", // Program messages: load and unload checks
    "Free memory covers it (+{1} GiB margin)": "Der freie Speicher reicht (+{1} GiB Reserve)", // Program messages: load and unload checks
    "{1} GiB free, {2} GiB left after": "{1} GiB frei, danach bleiben {2} GiB", // Program messages: load and unload checks
    "needs {1} GiB, only {2} GiB free": "braucht {1} GiB, nur {2} GiB frei", // Program messages: load and unload checks
    "Memory zone after loading": "Speicherzone nach dem Laden", // Program messages: load and unload checks
    "{1}% -> {2}% (green up to {3}%)": "{1}% -> {2}% (grün bis {3}%)", // Program messages: load and unload checks
    "A free slot exists": "Ein freier Slot ist vorhanden", // Program messages: load and unload checks
    "{1} of {2} slots in use": "{1} von {2} Slots belegt", // Program messages: load and unload checks
    "all {1} slots are in use: the pod would stay Pending": "alle {1} Slots sind belegt: Der Pod bliebe auf «Pending»", // Program messages: load and unload checks
    "A planned slot holds it": "Ein geplanter Slot fasst es", // Program messages: load and unload checks
    "{slot}, {1} GiB (the smallest free slot that holds it)": "{slot}, {1} GiB (der kleinste freie Slot, der es fasst)", // Program messages: load and unload checks
    "no slot is big enough. The model would run in a slot called Extra, outside your plan. It still works when the memory checks pass. To keep it inside the plan, make one slot at least that big (see the No slot line in the Slot plan)": "Kein Slot ist gross genug. Das Modell würde in einem Slot namens «Extra» laufen, ausserhalb Ihres Plans. Es funktioniert trotzdem, wenn die Speicherprüfungen bestanden werden. Um es im Plan zu halten, machen Sie einen Slot mindestens so gross (siehe die Zeile «Kein Slot» im Slot-Plan)", // Program messages: load and unload checks
    "Compute is shared equally": "Die Rechenleistung wird gleichmässig geteilt", // Program messages: load and unload checks
    "{1} other workload(s) running: GPU time is split in equal turns": "{1} andere(r) Workload(s) laufen: Die GPU-Zeit wird in gleichen Abschnitten aufgeteilt", // Program messages: load and unload checks
    "No other vLLM action runs": "Keine andere vLLM-Aktion läuft", // Program messages: load and unload checks
    "the lock is free": "Die Sperre ist frei", // Program messages: load and unload checks
    "{name} holds the lock": "{name} hält die Sperre", // Program messages: load and unload checks
    "Free memory covers": "Der freie Speicher reicht", // Program messages: load and unload checks
    "Memory zone": "Speicherzone", // Program messages: load and unload checks
    "A free slot": "Ein freier Slot", // Program messages: load and unload checks
    "No other vLLM action": "Keine andere vLLM-Aktion", // Program messages: load and unload checks
    "the lock file {name} is a symbolic link, which KslotFit does not follow: remove the link and try again": "Die Sperrdatei {name} ist ein symbolischer Link, dem KslotFit nicht folgt: Entfernen Sie den Link und versuchen Sie es erneut", // Program messages: load and unload checks
    "model list not understood: {name}": "Modellliste nicht verstanden: {name}", // Program messages: load and unload checks
    "Not now: {name} is still unloading. Its pod or its GPU memory is not gone yet. Wait until it shows stopped.": "Jetzt nicht: {name} wird noch entladen. Sein Pod oder sein GPU-Speicher ist noch nicht weg. Warten Sie, bis es als gestoppt angezeigt wird.", // Program messages: load and unload checks
    "Not now: {name} is loading.": "Jetzt nicht: {name} wird geladen.", // Program messages: load and unload checks
    "Not now: {name} is running already.": "Jetzt nicht: {name} läuft bereits.", // Program messages: load and unload checks
    "Not now: at most {1} GiB can be used for new workloads under {limit}, and {name} needs {2} GiB. Unloading running models will not help. Raise the limit in Settings, or use a smaller model.": "Jetzt nicht: Unter {limit} können höchstens {1} GiB für neue Workloads benutzt werden, und {name} braucht {2} GiB. Das Entladen laufender Modelle hilft nicht. Erhöhen Sie die Grenze in den Einstellungen oder nehmen Sie ein kleineres Modell.", // Program messages: load and unload checks
    "the green zone limit (greenPercent {1}%)": "der Grenze der grünen Zone (greenPercent {1}%)", // Program messages: load and unload checks
    "the memory reserve (reserveGiB {1} GiB)": "der Speicherreserve (reserveGiB {1} GiB)", // Program messages: load and unload checks
    "Not now: {who} holds {1} GiB, only {2} GiB are free and {name} needs {3} GiB. Unload a running model first.": "Jetzt nicht: {who} belegt {1} GiB, nur {2} GiB sind frei und {name} braucht {3} GiB. Entladen Sie zuerst ein laufendes Modell.", // Program messages: load and unload checks
    "Not now: only {1} GiB are free and {name} needs {2} GiB. Unload a running model first.": "Jetzt nicht: Nur {1} GiB sind frei und {name} braucht {2} GiB. Entladen Sie zuerst ein laufendes Modell.", // Program messages: load and unload checks
    "Not now: loading {name} would leave the green memory zone ({detail}). Unload a running model first.": "Jetzt nicht: Das Laden von {name} würde die grüne Speicherzone verlassen ({detail}). Entladen Sie zuerst ein laufendes Modell.", // Program messages: load and unload checks
    "Not now: every slot is in use ({detail}). Unload a running workload first.": "Jetzt nicht: Jeder Slot ist belegt ({detail}). Entladen Sie zuerst einen laufenden Workload.", // Program messages: load and unload checks
    "Not now: {detail}. Wait until it finishes.": "Jetzt nicht: {detail}. Warten Sie, bis es fertig ist.", // Program messages: load and unload checks
    "Not now: the memory figures are not available.": "Jetzt nicht: Die Speicherwerte sind nicht verfügbar.", // Program messages: load and unload checks
    "Force load is not offered: after loading, about {1} GiB ({2}%) would be in use (the model's need plus {3}% overhead) and only {4} GiB may be (the red limit {5}%, and the {6} GiB reserve must stay free). Freeing about {7} GiB (unload a model or close other programs) would make it possible.": "«Force load» wird nicht angeboten: Nach dem Laden wären etwa {1} GiB ({2}%) belegt (der Bedarf des Modells plus {3}% Mehrbedarf), und nur {4} GiB dürfen es sein (die rote Grenze {5}%, und die Reserve von {6} GiB muss frei bleiben). Wenn etwa {7} GiB frei würden (ein Modell entladen oder andere Programme schliessen), wäre es möglich.", // Program messages: load and unload checks
    "After loading, about {1} GiB ({2}%) would be in use (the model's need plus {3}% overhead), above the green limit ({4}%) but under the ceiling of {5} GiB (the red limit {6}%, and the {7} GiB reserve stays free). About {8} GiB would stay free.": "Nach dem Laden wären etwa {1} GiB ({2}%) belegt (der Bedarf des Modells plus {3}% Mehrbedarf), über der grünen Grenze ({4}%), aber unter der Obergrenze von {5} GiB (die rote Grenze {6}%, und die Reserve von {7} GiB bleibt frei). Etwa {8} GiB würden frei bleiben.", // Program messages: load and unload checks
    "FORCED LOAD: the green limit is overridden by you. About {1} GiB will be in use after loading; the ceiling is {2} GiB (red limit, and the reserve stays free).": "FORCED LOAD: Die grüne Grenze wird von Ihnen übersteuert. Nach dem Laden werden etwa {1} GiB belegt sein; die Obergrenze ist {2} GiB (rote Grenze, und die Reserve bleibt frei).", // Program messages: load and unload checks
    "Force load": "Force load", // Program messages: load and unload checks
    "not needed: a normal Load passes every check": "nicht nötig: Ein normales Laden besteht jede Prüfung", // Program messages: load and unload checks
    "- overridden by Force load": "– durch Force load übersteuert", // Program messages: load and unload checks
    "Ceiling for a forced load": "Obergrenze für ein erzwungenes Laden", // Program messages: load and unload checks
    "another check fails, and Force load overrides only the green limit": "Eine andere Prüfung schlägt fehl, und Force load übersteuert nur die grüne Grenze", // Program messages: load and unload checks
    "Model is running or starting": "Modell läuft oder startet", // Program messages: load and unload checks
    "it is stopped already": "Es ist bereits gestoppt", // Program messages: load and unload checks
    "it is unloading already: wait until it shows stopped": "Es wird bereits entladen: Warten Sie, bis es als gestoppt angezeigt wird", // Program messages: load and unload checks
    "Memory it frees": "Speicher, den es freigibt", // Program messages: load and unload checks
    "{1} GiB held now": "{1} GiB jetzt belegt", // Program messages: load and unload checks
    "Slot it frees": "Slot, den es freigibt", // Program messages: load and unload checks
    "not matched to a slot": "keinem Slot zugeordnet", // Program messages: load and unload checks
    "Requests being answered": "Anfragen, die gerade beantwortet werden", // Program messages: load and unload checks
    "unknown (metrics not readable)": "unbekannt (Messwerte nicht lesbar)", // Program messages: load and unload checks
    "none running, none waiting": "keine laufend, keine wartend", // Program messages: load and unload checks
    "{a} running, {b} waiting: they are cut off": "{a} laufend, {b} wartend: Sie werden abgebrochen", // Program messages: load and unload checks
    "pod=none yet": "Pod=noch keiner", // Program messages: load and unload checks
    "(the rest)": "(der Rest)", // Program messages: load and unload checks
    "another vLLM action": "eine andere vLLM-Aktion", // Program messages: load and unload checks
    "{1} GPU workload(s) are running or waiting: {names}": "{1} GPU-Workload(s) laufen oder warten: {names}", // Program messages: load and unload checks
    "GPU compute is at {1}% (idle means below {2}%)": "Die GPU-Rechenleistung liegt bei {1}% (Leerlauf heisst unter {2}%)", // Program messages: load and unload checks
    "=== Starting vLLM: {name} (the model loads from disk) ===": "=== vLLM wird gestartet: {name} (das Modell lädt von der Festplatte) ===", // Program messages: progress log
    "FAILED: could not scale {name}: {why}": "FEHLGESCHLAGEN: {name} konnte nicht skaliert werden: {why}", // Program messages: progress log
    "{name} ready={1} {rest}": "{name} ready={1} {rest}", // Program messages: progress log
    "=== READY: {name} is serving the model ===": "=== BEREIT: {name} stellt das Modell bereit ===", // Program messages: progress log
    "NOT READY after {1} s. The model still wants {2} pod; nothing was rolled back. Use Unload vLLM to stop it.": "NICHT BEREIT nach {1} s. Das Modell will weiterhin {2} Pod; nichts wurde zurückgesetzt. Nutzen Sie «vLLM entladen», um es zu stoppen.", // Program messages: progress log
    "=== Stopping vLLM: {name} ===": "=== vLLM wird gestoppt: {name} ===", // Program messages: progress log
    "asking for {1} pods": "fragt nach {1} Pods", // Program messages: progress log
    "asked for {1} pods ({since})": "nach {1} Pods gefragt ({since})", // Program messages: progress log
    "waiting for the pod to close": "wartet auf das Schliessen des Pods", // Program messages: progress log
    "{name} pods left: {1}": "{name} Pods übrig: {1}", // Program messages: progress log
    "waiting for the pod to close (pods left: {1}, {since})": "wartet auf das Schliessen des Pods (übrige Pods: {1}, {since})", // Program messages: progress log
    "STILL STOPPING after {1} s. Kubernetes finishes it by itself; nothing was forced.": "STOPPT NOCH nach {1} s. Kubernetes beendet es von selbst; nichts wurde erzwungen.", // Program messages: progress log
    "pod gone after {since}": "Pod weg nach {since}", // Program messages: progress log
    "{name} GPU memory still held: {1} GiB": "{name} GPU-Speicher noch belegt: {1} GiB", // Program messages: progress log
    "=== STOPPED: {name}: pod gone, GPU memory free again (about {1} GiB freed) ===": "=== GESTOPPT: {name}: Pod weg, GPU-Speicher wieder frei (etwa {1} GiB freigegeben) ===", // Program messages: progress log
    "GPU memory free after {since} (about {1} GiB)": "GPU-Speicher frei nach {since} (etwa {1} GiB)", // Program messages: progress log
    "waiting for the GPU memory ({1} GiB still held, {since})": "wartet auf den GPU-Speicher ({1} GiB noch belegt, {since})", // Program messages: progress log
    "POD GONE, BUT GPU MEMORY NOT FREE after {1} s. A process of {name} still holds GPU memory. Check nvidia-smi on the machine; nothing was forced.": "POD WEG, ABER GPU-SPEICHER NICHT FREI nach {1} s. Ein Prozess von {name} belegt noch GPU-Speicher. Prüfen Sie nvidia-smi auf der Maschine; nichts wurde erzwungen.", // Program messages: progress log
    "=== STOPPED: {name}: pod gone (it held no GPU memory) ===": "=== GESTOPPT: {name}: Pod weg (er belegte keinen GPU-Speicher) ===", // Program messages: progress log
    "=== ALL STOPPED: {1} model(s) ===": "=== ALLE GESTOPPT: {1} Modell(e) ===", // Program messages: progress log
    "NOT ALL STOPPED: see the lines above": "NICHT ALLE GESTOPPT: siehe die Zeilen oben", // Program messages: progress log
    "Kubernetes is not reachable": "Kubernetes ist nicht erreichbar", // Program messages: window answers
    "cannot read node list: {why}": "Knotenliste kann nicht gelesen werden: {why}", // Program messages: window answers
    "cannot read pod list: {why}": "Pod-Liste kann nicht gelesen werden: {why}", // Program messages: window answers
    "cannot read ConfigMap: {why}": "ConfigMap kann nicht gelesen werden: {why}", // Program messages: window answers
    "ConfigMap has no data key {key}": "Die ConfigMap hat keinen Datenschlüssel {key}", // Program messages: window answers
    "expected exactly {1} replicas line, found {2}": "Genau {1} Replicas-Zeile erwartet, {2} gefunden", // Program messages: window answers
    "replicas value {v} is not a number": "Der Replicas-Wert {v} ist keine Zahl", // Program messages: window answers
    "memorySource is gpu but nvidia-smi reports no GPU memory total": "memorySource ist gpu, aber nvidia-smi meldet keinen GPU-Speicher gesamt", // Program messages: window answers
    "MemTotal or MemAvailable not found in /proc/meminfo": "MemTotal oder MemAvailable in /proc/meminfo nicht gefunden", // Program messages: window answers
    "cannot read /proc/meminfo: {why}": "/proc/meminfo kann nicht gelesen werden: {why}", // Program messages: window answers
    "node {name} offers {1} slot(s) but the ConfigMap says {2} (device plugin not restarted after a change?)": "Knoten {name} bietet {1} Slot(s), aber die ConfigMap sagt {2} (Device-Plugin nach einer Änderung nicht neu gestartet?)", // Program messages: window answers
    "{1} GPU nodes found; this version applies one replicas value to all of them": "{1} GPU-Knoten gefunden; diese Version wendet einen Replicas-Wert auf alle an", // Program messages: window answers
    "memory use is {1}% of the pool: {zone} zone (green ends at {2}%, red starts at {3}%)": "Die Speicherbelegung beträgt {1}% des Pools: Zone {zone} (grün endet bei {2}%, rot beginnt bei {3}%)", // Program messages: window answers
    "no room for another workload: {1} GiB short of the green zone and reserve rules": "Kein Platz für einen weiteren Workload: {1} GiB fehlen bis zu den Regeln für grüne Zone und Reserve", // Program messages: window answers
    "{1} slot(s) are configured but the green zone fits only {2}: do not fill the empty slot(s)": "{1} Slot(s) sind konfiguriert, aber die grüne Zone fasst nur {2}: Füllen Sie die leeren Slot(s) nicht", // Program messages: window answers
    "GPU process {1} ({name}, {2} GiB) belongs to no pod; it is counted as running memory": "GPU-Prozess {1} ({name}, {2} GiB) gehört zu keinem Pod; er wird als laufender Speicher gezählt", // Program messages: window answers
    "workload {name} holds a slot but shows no GPU memory yet; its memory is not in the budget": "Workload {name} belegt einen Slot, zeigt aber noch keinen GPU-Speicher; sein Speicher ist nicht im Budget", // Program messages: window answers
    "a change restarts the device plugin; use a maintenance window": "Eine Änderung startet das Device-Plugin neu; nutzen Sie ein Wartungsfenster", // Program messages: window answers
    "no memory or fault isolation between slots": "keine Speicher- oder Fehlerisolierung zwischen den Slots", // Program messages: window answers
    "more slots do not give more compute": "Mehr Slots bringen nicht mehr Rechenleistung", // Program messages: window answers
    "Not saved: {why}": "Nicht gespeichert: {why}", // Program messages: window answers
    "saved, but the audit log could not be written: {why}": "gespeichert, aber das Prüfprotokoll konnte nicht geschrieben werden: {why}", // Program messages: window answers
    "(saving needs root: start the window with sudo)": "(Speichern braucht root: Starten Sie das Fenster mit sudo)", // Program messages: window answers
    "each size must be a number above {1} (at most {2} sizes)": "Jede Grösse muss eine Zahl über {1} sein (höchstens {2} Grössen)", // Program messages: window answers
    "type the word {w} to install": "Geben Sie das Wort {w} zum Installieren ein", // Program messages: window answers
    "type the word {w} and give a number of slots": "Geben Sie das Wort {w} ein und nennen Sie eine Anzahl Slots", // Program messages: window answers
    "type the word {w} and name a model": "Geben Sie das Wort {w} ein und nennen Sie ein Modell", // Program messages: window answers
    "type the word {w} and choose at least one model": "Geben Sie das Wort {w} ein und wählen Sie mindestens ein Modell", // Program messages: window answers
    "type the word {w} to restore": "Geben Sie das Wort {w} zum Wiederherstellen ein", // Program messages: window answers
    "another change is running; wait until it finishes": "Eine andere Änderung läuft; warten Sie, bis sie fertig ist", // Program messages: window answers
    "a change is running; wait until it finishes, then close": "Eine Änderung läuft; warten Sie, bis sie fertig ist, und schliessen Sie dann", // Program messages: window answers
    "a model is loading or unloading; wait until it finishes": "Ein Modell wird geladen oder entladen; warten Sie, bis es fertig ist", // Program messages: window answers
    "a model is loading or unloading; wait until it finishes, then close": "Ein Modell wird geladen oder entladen; warten Sie, bis es fertig ist, und schliessen Sie dann", // Program messages: window answers
    "this machine does not meet the minimum requirements; nothing was installed": "Diese Maschine erfüllt die Mindestanforderungen nicht; es wurde nichts installiert", // Program messages: window answers
    "no vLLM model named {name}": "Kein vLLM-Modell namens {name}", // Program messages: window answers
    "action must be load, unload or force": "Die Aktion muss load, unload oder force sein", // Program messages: window answers
    "cannot open the vLLM lock file: {why}": "Die vLLM-Sperrdatei kann nicht geöffnet werden: {why}", // Program messages: window answers
    "{name} holds the vLLM lock; wait until it finishes": "{name} hält die vLLM-Sperre; warten Sie, bis es fertig ist", // Program messages: window answers
    "the checks no longer allow this {what}; reopen the dialog to see why": "Die Prüfungen erlauben dies nicht mehr ({what}); öffnen Sie den Dialog erneut, um den Grund zu sehen", // Program messages: window answers
    "the checks no longer allow stopping {name}; reopen the dialog to see why": "Die Prüfungen erlauben das Stoppen von {name} nicht mehr; öffnen Sie den Dialog erneut, um den Grund zu sehen", // Program messages: window answers
    "cannot write the audit log, so nothing was done: {why}": "Das Prüfprotokoll kann nicht geschrieben werden, daher wurde nichts getan: {why}", // Program messages: window answers
    "{name} is stopped already; reopen the dialog": "{name} ist bereits gestoppt; öffnen Sie den Dialog erneut", // Program messages: window answers
    "The log path is a symbolic link, which KslotFit does not follow: {path}": "Der Protokollpfad ist ein symbolischer Link, dem KslotFit nicht folgt: {path}", // Program messages: window answers
    "local access only": "nur lokaler Zugriff", // Program messages: window answers
    "request did not come from the KslotFit window": "Die Anfrage kam nicht vom KslotFit-Fenster", // Program messages: window answers
    "UI folder problem: {why}": "Problem mit dem Oberflächenordner: {why}", // Program messages: window answers
    "green": "grün", // Zone words
    "amber": "gelb", // Zone words
    "red": "rot" // Zone words
  },
  // Pieces of sentences (a word inside a longer message), used only when no whole text fits
  phrases: {
    "Running": "Läuft",
    "Pending": "Wartet",
    "Failed": "Fehlgeschlagen",
    "Succeeded": "Erfolgreich beendet",
    "Unknown": "Unbekannt",
    "How KslotFit worked out its advice (live figures)": "Wie KslotFit seine Empfehlung berechnet hat (Live-Werte)",
    "memory allows only ": "der Speicher erlaubt nur ",
    "your slot ceiling is ": "Ihre Slot-Obergrenze ist ",
    "the hard maximum is ": "das harte Maximum ist ",
    "memory allows ": "der Speicher erlaubt ",
    ", the ceiling is ": ", die Obergrenze ist ",
    "wanted slots must be a number": "Die gewünschten Slots müssen eine Zahl sein",
    "your slot ceiling (Settings)": "Ihre Slot-Obergrenze (Einstellungen)",
    "the hard maximum (Settings)": "das harte Maximum (Einstellungen)",
    "memory fits only ": "Der Speicher fasst nur ",
    " empty slot": "leerer Slot",
    " in use stay": "belegt bleiben",
    "wanted equals the slots now": "gewünscht entspricht den jetzigen Slots",
    ", then undone (rehearsal)": ", dann rückgängig gemacht (Probelauf)",
    "This window did not accept the key of this tab. KslotFit was probably restarted.": "Dieses Fenster hat den Schlüssel dieses Reiters nicht akzeptiert. KslotFit wurde wahrscheinlich neu gestartet.",
    "This address has no launch key.": "Diese Adresse hat keinen Startschlüssel.",
    "not enough free memory now": "im Moment nicht genug freier Speicher",
    "does not fit now": "passt jetzt nicht",
    " GiB held, size ": "GiB belegt, Grösse ",
    ": not enough free memory now": ": im Moment nicht genug freier Speicher",
    ": no installed model fits": ": kein installiertes Modell passt",
    ": closest match for ": ": nächstliegende Übereinstimmung für ",
    " fits, slot is larger": "passt, der Slot ist grösser",
    "its share of GPU time (last second)": "sein Anteil an der GPU-Zeit (letzte Sekunde)",
    "not using the GPU right now": "nutzt die GPU im Moment nicht",
    "not reported by NVIDIA": "von NVIDIA nicht gemeldet",
    "whole GPU, shared by ": "ganze GPU, geteilt von ",
    "cannot be read right now": "kann im Moment nicht gelesen werden",
    "memory of GPU processes": "Speicher der GPU-Prozesse",
    "This GPU has its own memory, so only GPU processes use it.": "Diese GPU hat einen eigenen Speicher, daher nutzen ihn nur GPU-Prozesse.",
    "pool − reserve − GPU processes − held back": "Pool − Reserve − GPU-Prozesse − zurückgehalten",
    "The reserve (": "Die Reserve (",
    " GiB) must always stay free for the system and other programs. Held back is memory promised to models that are stopped now.": "GiB) muss immer für das System und andere Programme frei bleiben. «Zurückgehalten» ist Speicher, der Modellen zugesagt ist, die jetzt gestoppt sind.",
    "A split must leave the machine in the green zone (up to ": "Eine Aufteilung muss die Maschine in der grünen Zone lassen (bis ",
    "%). Red starts at ": "%). Rot beginnt bei ",
    "smaller of ": "der kleinere Wert von ",
    "Both rules must hold at the same time, so the stricter one decides. Today that is Room ": "Beide Regeln müssen gleichzeitig gelten, daher entscheidet die strengere. Heute ist das Raum ",
    "B (green zone)": "B (grüne Zone)",
    "fill the free memory with the planned sizes, each plus a ": "den freien Speicher mit den geplanten Grössen füllen, jeweils plus ",
    " GiB margin": "GiB Reserve",
    " GiB, then the rest": "GiB, dann der Rest",
    " GiB each": "GiB je Workload",
    " (last slot: ": "(letzter Slot: ",
    " Free is below zero, so nothing fits.": "Der freie Speicher liegt unter null, daher passt nichts.",
    "More slots do not give more compute, so the suggestion never goes above the maximum (": "Mehr Slots bringen nicht mehr Rechenleistung, daher geht der Vorschlag nie über das Maximum (",
    ") and never below the slots in use.": ") und nie unter die belegten Slots.",
    "your cap ": "Ihre Obergrenze ",
    "automatic: hard maximum ": "automatisch: hartes Maximum ",
    "No cap typed: the ceiling follows what memory allows, up to the hard maximum.": "Keine Obergrenze eingegeben: Die Obergrenze folgt dem, was der Speicher erlaubt, bis zum harten Maximum.",
    "Apply changes nothing when this equals the current value (": "«Anwenden» ändert nichts, wenn dies dem aktuellen Wert entspricht (",
    "Result: no room for another workload. Memory is at ": "Ergebnis: Kein Platz für einen weiteren Workload. Der Speicher liegt bei ",
    "% and only ": "% und nur ",
    " GiB are left before a rule is broken.": "GiB bleiben, bevor eine Regel verletzt wird.",
    " more workload": "weitere(r) Workload(s)",
    " fit. Slots memory allows: ": "passen. Slots, die der Speicher erlaubt: ",
    " (the last slot takes the rest: ": "(der letzte Slot nimmt den Rest: ",
    "Slot plan (live): the memory each workload gets, plus a ": "Slot-Plan (live): der Speicher, den jeder Workload bekommt, plus ",
    " GiB safety margin on top": "GiB Sicherheitsreserve obendrauf",
    "the rest (remainder)": "der Rest (Restbetrag)",
    " GiB growth room + margin": "GiB Wachstumsraum + Reserve",
    "does not fit": "passt nicht",
    "No workload fits and nothing is running.": "Kein Workload passt, und nichts läuft.",
    "What this means:": "Was das bedeutet:",
    " GiB, and every slot is smaller": "GiB, und jeder Slot ist kleiner",
    " (the biggest is ": "(der grösste ist ",
    ". The plan has no slot for it.": ". Der Plan hat keinen Slot dafür.",
    "It cannot be loaded now:": "Es kann jetzt nicht geladen werden:",
    "To keep it inside the plan:": "Um es im Plan zu halten:",
    "make one slot at least ": "machen Sie einen Slot mindestens ",
    " GiB in Settings.": "GiB gross in den Einstellungen.",
    "If you load it now:": "Wenn Sie es jetzt laden:",
    "it still works. It runs in its own slot called Extra, and ": "Es funktioniert trotzdem. Es läuft in einem eigenen Slot namens «Extra», und ",
    " GiB are free, enough for ": "GiB sind frei, genug für ",
    " GiB (its need plus the margin). The plan does not reserve room for Extra, so it can take memory that other slots were planned to get.": "GiB (sein Bedarf plus Reserve). Der Plan reserviert keinen Platz für «Extra», es kann also Speicher nehmen, den andere Slots laut Plan bekommen sollten.",
    "the green zone limit (greenPercent ": "die Grenze der grünen Zone (greenPercent ",
    "the memory reserve (reserveGiB ": "die Speicherreserve (reserveGiB ",
    " GiB (its need plus the margin) but only ": "GiB (sein Bedarf plus Reserve), aber nur ",
    " GiB are free. Making a slot bigger does not help; the limit is ": "GiB sind frei. Einen Slot zu vergrössern hilft nicht; die Grenze ist ",
    "(1) unload a running model to free memory; (2) in Settings, ": "(1) ein laufendes Modell entladen, um Speicher freizugeben; (2) in den Einstellungen ",
    ", which leaves less spare memory for the system; (3) use a smaller model. Afterwards, make one slot at least ": ", was weniger freien Speicher für das System lässt; (3) ein kleineres Modell nehmen. Machen Sie danach einen Slot mindestens ",
    "Open slot sizes": "Slot-Grössen öffnen",
    "Opens Settings at the slot sizes. Click the red pen there to edit them.": "Öffnet die Einstellungen bei den Slot-Grössen. Klicken Sie dort auf den roten Stift, um sie zu bearbeiten.",
    " It runs outside the plan, as Extra. Nothing stops it automatically: the alarm warns you when memory gets low.": "Es läuft ausserhalb des Plans, als «Extra». Nichts stoppt es automatisch: Der Alarm warnt Sie, wenn der Speicher knapp wird.",
    "no slot is big enough": "kein Slot ist gross genug",
    ". Loading it takes whichever slot is free; once it runs, the plan counts it in the smallest of your typed slots that holds it.": ". Beim Laden wird irgendein freier Slot genommen; sobald es läuft, zählt der Plan es zum kleinsten Ihrer eingegebenen Slots, der es fasst.",
    "The model is loading its weights; this can take several minutes. Unload is possible when it is ready.": "Das Modell lädt seine Gewichte; das kann mehrere Minuten dauern. Entladen ist möglich, wenn es bereit ist.",
    "The model is stopped on paper, but its pod or its GPU memory is not gone yet. The slot is free only when this sign has gone.": "Das Modell ist auf dem Papier gestoppt, aber sein Pod oder sein GPU-Speicher ist noch nicht weg. Der Slot ist erst frei, wenn dieses Zeichen verschwunden ist.",
    "The model is loaded and ready to answer.": "Das Modell ist geladen und bereit zu antworten.",
    "Load vLLM ": "vLLM laden ",
    "Unload vLLM ": "vLLM entladen ",
    "not possible now (install first, or a job is running)": "jetzt nicht möglich (zuerst installieren, oder ein Auftrag läuft)",
    "administrator needed: open the KslotFit icon again and choose administrator": "Administrator nötig: Öffnen Sie das KslotFit-Symbol erneut und wählen Sie «Administrator»",
    "The model is already unloading: wait until it shows stopped.": "Das Modell wird bereits entladen: Warten Sie, bis es als gestoppt angezeigt wird.",
    "Force load vLLM ": "vLLM erzwungen laden ",
    "Loads the model outside the plan, past the green limit. ": "Lädt das Modell ausserhalb des Plans, über die grüne Grenze hinaus. ",
    "fits this box": "passt in dieses Feld",
    "its own memory setting holds it": "seine eigene Speichereinstellung fasst es",
    "not a vLLM model": "kein vLLM-Modell",
    "fits, slot is larger": "passt, der Slot ist grösser",
    "Models are not listed: ": "Die Modelle werden nicht aufgelistet: ",
    "No vLLM models found (selector: ": "Keine vLLM-Modelle gefunden (Selektor: ",
    "no model is running": "kein Modell läuft",
    "Unload all models, or choose which ones, and close the window afterwards": "Alle Modelle entladen oder auswählen, welche, und danach das Fenster schliessen",
    " The window closes when all have stopped.": "Das Fenster schliesst sich, wenn alle gestoppt sind.",
    ". The window closes in a few seconds: you can close this browser tab. To start it again use the desktop icon, or run: sudo kslotfit gui": ". Das Fenster schliesst sich in wenigen Sekunden: Sie können diesen Browser-Reiter schliessen. Um es wieder zu starten, nutzen Sie das Desktop-Symbol oder führen Sie aus: sudo kslotfit gui",
    ". Forced load: outside the plan.": ". Erzwungenes Laden: ausserhalb des Plans.",
    ". The pod and its GPU memory are gone. The model files stay on disk, so the next load is fast.": ". Der Pod und sein GPU-Speicher sind weg. Die Modelldateien bleiben auf dem Datenträger, das nächste Laden ist also schnell.",
    " did not finish: see the log": "wurde nicht fertig: siehe das Protokoll",
    "You decide: unload the model that is loading (its Unload button), or close programs from the list below. The alarm ends when enough memory is free again. Nothing is stopped automatically.": "Sie entscheiden: Entladen Sie das ladende Modell (sein Button «Entladen») oder schliessen Sie Programme aus der Liste unten. Der Alarm endet, wenn wieder genug Speicher frei ist. Es wird nichts automatisch gestoppt.",
    " The browser blocks the sound until you click once anywhere in this window.": "Der Browser blockiert den Ton, bis Sie einmal irgendwo in dieses Fenster klicken.",
    "Biggest other programs (close what you do not need; sizes are approximate):": "Grösste andere Programme (schliessen Sie, was Sie nicht brauchen; die Grössen sind ungefähr):",
    "Playing three beeps...": "Spielt drei Pieptöne ab…",
    "You should have heard three beeps. If not, check the volume of this computer and that this browser tab is not muted.": "Sie sollten drei Pieptöne gehört haben. Wenn nicht, prüfen Sie die Lautstärke dieses Computers und dass dieser Browser-Reiter nicht stummgeschaltet ist.",
    "The browser did not allow sound. Click once in this window and try again.": "Der Browser hat den Ton nicht erlaubt. Klicken Sie einmal in dieses Fenster und versuchen Sie es erneut.",
    "Force load vLLM: ": "vLLM erzwungen laden: ",
    "Load vLLM: ": "vLLM laden: ",
    "Unload vLLM: ": "vLLM entladen: ",
    "KslotFit is not answering": "KslotFit antwortet nicht",
    "What will be started: the same as Start vLLM: kubectl scale deployment/": "Was gestartet wird: dasselbe wie «Start vLLM»: kubectl scale deployment/",
    " --replicas=1, then waits up to 15 minutes until the model is ready. The model keeps its own memory setting.": "--replicas=1, wartet dann bis zu 15 Minuten, bis das Modell bereit ist. Das Modell behält seine eigene Speichereinstellung.",
    "What will be stopped: the same as Stop vLLM: kubectl scale deployment/": "Was gestoppt wird: dasselbe wie «Stop vLLM»: kubectl scale deployment/",
    " --replicas=0, then waits up to 3 minutes until its pod is gone. Requests still running are cut off.": "--replicas=0, wartet dann bis zu 3 Minuten, bis sein Pod weg ist. Noch laufende Anfragen werden abgebrochen.",
    "Forced load, outside the plan. ": "Erzwungenes Laden, ausserhalb des Plans. ",
    "Risks you accept: the model runs outside the plan and past the green limit. Memory can run out while it loads, which can freeze the machine or stop other workloads. Nothing stops it automatically. The alarm warns you if memory gets low: then unload the model, or close other programs. Type force to accept.": "Risiken, die Sie akzeptieren: Das Modell läuft ausserhalb des Plans und über der grünen Grenze. Der Speicher kann beim Laden ausgehen, was die Maschine einfrieren oder andere Workloads stoppen kann. Nichts stoppt es automatisch. Der Alarm warnt Sie, wenn der Speicher knapp wird: Entladen Sie dann das Modell oder schliessen Sie andere Programme. Geben Sie force ein, um zuzustimmen.",
    "A check failed: this cannot be done now.": "Eine Prüfung ist fehlgeschlagen: Das kann jetzt nicht getan werden.",
    "Unload and close": "Entladen und schliessen",
    "Leave the vLLMs running": "Die vLLMs weiterlaufen lassen",
    "Close KslotFit (no vLLM is running, nothing to unload)": "KslotFit schliessen (kein vLLM läuft, nichts zu entladen)",
    " checking requests…": "prüft Anfragen…",
    "KslotFit is closed. Models and slots were not changed. You can close this browser tab. To start it again use the desktop icon, or run: sudo kslotfit gui": "KslotFit ist geschlossen. Modelle und Slots wurden nicht geändert. Sie können diesen Browser-Reiter schliessen. Um es wieder zu starten, nutzen Sie das Desktop-Symbol oder führen Sie aus: sudo kslotfit gui",
    "No running workload with measured memory.": "Kein laufender Workload mit gemessenem Speicher.",
    "Settings are not loaded yet.": "Die Einstellungen sind noch nicht geladen.",
    "Sizes copied to Settings: adjust them there and save.": "Grössen in die Einstellungen kopiert: Passen Sie sie dort an und speichern Sie.",
    "more workloads fit": "weitere Workloads passen",
    "Free memory filled with your planned sizes (each plus a ": "Freier Speicher, gefüllt mit Ihren geplanten Grössen (jeweils plus ",
    " GiB margin); the last slot is the rest. Without sizes: free memory divided by perPodGiB + margin.": "GiB Reserve); der letzte Slot ist der Rest. Ohne Grössen: freier Speicher geteilt durch perPodGiB + Reserve.",
    " (capped at ": "(begrenzt auf ",
    " (memory allows ": "(der Speicher erlaubt ",
    ", your cap is ": ", Ihre Obergrenze ist ",
    " (your cap is ": "(Ihre Obergrenze ist ",
    " (automatic ceiling)": "(automatische Obergrenze)",
    "reserve + held back": "Reserve + zurückgehalten",
    "free after reserve (Room A)": "frei nach Reserve (Raum A)",
    "dashed lines: green limit ": "gestrichelte Linien: grüne Grenze ",
    "% and red limit ": "% und rote Grenze ",
    "Full name: ": "Vollständiger Name: ",
    "no workload asks for a GPU slot": "kein Workload verlangt einen GPU-Slot",
    "no process uses the GPU memory": "kein Prozess nutzt den GPU-Speicher",
    " compute has stayed in the red zone (": "Die Rechenleistung ist in der roten Zone geblieben (",
    "How many slots": "Wie viele Slots",
    "Memory and limits": "Speicher und Grenzen",
    "Safety checks before a change": "Sicherheitsprüfungen vor einer Änderung",
    "Waiting and timeouts": "Warten und Zeitlimits",
    "Where things are in Kubernetes": "Wo die Dinge in Kubernetes liegen",
    "Force load and low-memory alarm (with sound test)": "Erzwungenes Laden und Alarm für wenig Speicher (mit Tontest)",
    "Names shown in the window": "Im Fenster angezeigte Namen",
    "Window, backups, log and tools": "Fenster, Backups, Protokoll und Werkzeuge",
    "Normal users (view only)": "Normale Benutzer (nur Ansicht)",
    "too small to use": "zu klein zum Benutzen",
    " GiB, in use by ": "GiB, belegt von ",
    "in use by ": "belegt von ",
    "no slot yet (Apply adds slots)": "noch kein Slot (Anwenden fügt Slots hinzu)",
    "what is left: calculated": "was übrig bleibt: berechnet",
    "this split holds a running workload": "Diese Aufteilung enthält einen laufenden Workload",
    "Type a number above 0 in every slot box.": "Geben Sie in jedes Slot-Feld eine Zahl über 0 ein.",
    "Cannot calculate now: KslotFit is not answering.": "Jetzt nicht berechenbar: KslotFit antwortet nicht.",
    "This is a what-if plan, not what is used now. Every slot reserves its size plus a ": "Dies ist ein Was-wäre-wenn-Plan, nicht das, was jetzt benutzt wird. Jeder Slot reserviert seine Grösse plus ",
    " GiB margin, loaded or not, so you can see whether all slots can be full at the same time. Room left = what remains after reserving this slot and the ones above it. The last slot is the rest: whatever is left after all the others.": "GiB Reserve, geladen oder nicht, damit Sie sehen, ob alle Slots gleichzeitig voll sein können. Verbleibender Platz = was nach der Reservierung dieses Slots und der darüberliegenden übrig bleibt. Der letzte Slot ist der Rest: was nach allen anderen übrig ist.",
    "Slot": "Slot",
    "Size": "Grösse",
    "Reserved (size + margin)": "Reserviert (Grösse + Reserve)",
    "Room left after reserving": "Verbleibender Platz nach Reservierung",
    "Result": "Ergebnis",
    "Room at the start": "Platz am Anfang",
    "free memory + what running models hold": "freier Speicher + was laufende Modelle belegen",
    ": the rest": ": der Rest",
    "what is left after all the other slots": "was nach allen anderen Slots übrig ist",
    " (not reserved)": "(nicht reserviert)",
    "short by ": "es fehlen ",
    "in use; the room is over-booked by ": "belegt; der Platz ist überbucht um ",
    "in use; if it fills its slot the room is over-booked by ": "belegt; wenn er seinen Slot füllt, ist der Platz überbucht um ",
    "in use (its full size stays reserved: the model can still grow)": "belegt (seine volle Grösse bleibt reserviert: Das Modell kann noch wachsen)",
    "slot of ": "Slot mit ",
    "fits: can be loaded": "passt: kann geladen werden",
    "does not fit: needs ": "passt nicht: braucht ",
    " but only ": ", aber nur ",
    "not reserved: ": "nicht reserviert: ",
    " is more than ": "ist mehr als ",
    " extra slot": "zusätzlicher Slot",
    " in the room. Nothing is saved until you click Save settings.": "im Platz. Es wird nichts gespeichert, bis Sie auf «Einstellungen speichern» klicken.",
    "GPU figures come from the GPU driver.": "Die GPU-Werte stammen vom GPU-Treiber.",
    "Kubernetes could not be read (": "Kubernetes konnte nicht gelesen werden (",
    "). Only GPU figures from the GPU driver are shown. What to do: start the cluster; this page switches back by itself.": "). Es werden nur GPU-Werte vom GPU-Treiber angezeigt. Was zu tun ist: Starten Sie den Cluster; diese Seite wechselt von selbst zurück.",
    "the cluster, read with the administrator login. ": "der Cluster, gelesen mit dem Administrator-Login. ",
    "The read-only KslotFit account could not read Kubernetes (": "Das Nur-Lese-Konto von KslotFit konnte Kubernetes nicht lesen (",
    "). Only GPU figures from the GPU driver are shown. What to do: ask the administrator to check the account (Help, topic 13); this page tries again by itself.": "). Es werden nur GPU-Werte vom GPU-Treiber angezeigt. Was zu tun ist: Bitten Sie den Administrator, das Konto zu prüfen (Hilfe, Thema 13); diese Seite versucht es von selbst erneut.",
    "Cluster facts come from the read-only KslotFit account (kubeconfig file ": "Die Cluster-Fakten stammen vom Nur-Lese-Konto von KslotFit (kubeconfig-Datei ",
    " You cannot change anything.": "Sie können nichts ändern.",
    "No read-only KslotFit account was found (looked for: ": "Es wurde kein Nur-Lese-Konto von KslotFit gefunden (gesucht: ",
    "), so Kubernetes was not read (": "), daher wurde Kubernetes nicht gelesen (",
    "). Only GPU figures from the GPU driver are shown. What to do: ask the administrator to set up the read-only account (Help, topic 13).": "). Es werden nur GPU-Werte vom GPU-Treiber angezeigt. Was zu tun ist: Bitten Sie den Administrator, das Nur-Lese-Konto einzurichten (Hilfe, Thema 13).",
    "No read-only KslotFit account file was found (looked for: ": "Es wurde keine Datei des Nur-Lese-Kontos von KslotFit gefunden (gesucht: ",
    "), so the cluster facts were read with this user's own kubectl login. ": "), daher wurden die Cluster-Fakten mit dem eigenen kubectl-Login dieses Benutzers gelesen. ",
    "read at ": "gelesen um ",
    " · programs started so far: ": "· bisher gestartete Programme: ",
    "monitor only: no Kubernetes": "nur Überwachung: kein Kubernetes",
    "normal user: view only": "normaler Benutzer: nur Ansicht",
    "Monitor only.": "Nur Überwachung.",
    " Kubernetes is not reachable from this machine, so KslotFit shows only what the GPU reports: compute, memory and the processes that use it. Slots, the slot budget and Apply need Kubernetes and are hidden. This page checks again by itself, so it switches to the full view once Kubernetes answers.": "Kubernetes ist von dieser Maschine nicht erreichbar, daher zeigt KslotFit nur, was die GPU meldet: Rechenleistung, Speicher und die Prozesse, die sie nutzen. Slots, das Slot-Budget und «Anwenden» brauchen Kubernetes und sind ausgeblendet. Diese Seite prüft von selbst erneut und wechselt zur vollen Ansicht, sobald Kubernetes antwortet.",
    "Administrator mode.": "Administrator-Modus.",
    "Normal user: view only.": "Normaler Benutzer: nur Ansicht.",
    " You can look at everything on the Performance tab, but you cannot install, save settings, apply, roll back, load or unload models.": "Sie können alles im Reiter «Leistung» ansehen, aber nicht installieren, Einstellungen speichern, anwenden, zurücksetzen, Modelle laden oder entladen.",
    "To make changes:": "Um Änderungen vorzunehmen:",
    " open the KslotFit icon again and choose the administrator option (it restarts the window). From a terminal: press Ctrl+C where KslotFit runs, then start it with:": "Öffnen Sie das KslotFit-Symbol erneut und wählen Sie die Option «Administrator» (das Fenster wird neu gestartet). Aus einem Terminal: Drücken Sie Strg+C dort, wo KslotFit läuft, und starten Sie es dann mit:",
    "Then reload this page: the yellow tag under the name changes to ADMINISTRATOR.": "Laden Sie diese Seite danach neu: Das gelbe Schild unter dem Namen wechselt zu ADMINISTRATOR.",
    "Normal user · view only": "Normaler Benutzer · nur Ansicht",
    "You are a normal user: you can look at everything but cannot change anything. To change, open KslotFit again and choose administrator.": "Sie sind ein normaler Benutzer: Sie können alles ansehen, aber nichts ändern. Um etwas zu ändern, öffnen Sie KslotFit erneut und wählen Sie «Administrator».",
    "View only: administrator needed": "Nur Ansicht: Administrator nötig",
    "Yes. The install step was done: the settings file exists (": "Ja. Der Installationsschritt wurde durchgeführt: Die Einstellungsdatei existiert (",
    "). This does not say whether the window is running; you are looking at it, so it is.": "). Das sagt nicht, ob das Fenster läuft; Sie sehen es gerade, also tut es das.",
    "No. The settings file was not found (": "Nein. Die Einstellungsdatei wurde nicht gefunden (",
    "). Use the Show install dialog button, or run: sudo kslotfit install": "). Nutzen Sie den Button «Installationsdialog anzeigen» oder führen Sie aus: sudo kslotfit install",
    "Settings file: ": "Einstellungsdatei: ",
    ". Saving needs the administrator mode: open the KslotFit icon again and choose administrator.": ". Das Speichern braucht den Administrator-Modus: Öffnen Sie das KslotFit-Symbol erneut und wählen Sie «Administrator».",
    "Monitor only: Kubernetes is not reachable, so nothing can be applied or undone here.": "Nur Überwachung: Kubernetes ist nicht erreichbar, daher kann hier nichts angewendet oder rückgängig gemacht werden.",
    "View only: open the KslotFit icon again and choose administrator to apply a change.": "Nur Ansicht: Öffnen Sie das KslotFit-Symbol erneut und wählen Sie «Administrator», um eine Änderung anzuwenden.",
    "Install KslotFit first (button 'Show install dialog' at the top).": "Installieren Sie zuerst KslotFit (Button «Installationsdialog anzeigen» oben).",
    "memory fits ": "der Speicher fasst ",
    " (a folder that only root can read).": "(ein Ordner, den nur root lesen kann).",
    "How many backups exist: start the window with sudo to see.": "Wie viele Backups existieren: Starten Sie das Fenster mit sudo, um es zu sehen.",
    ". Undo would set ": ". «Rückgängig» würde ",
    "Space: one backup is about ": "Platz: Ein Backup umfasst etwa ",
    ". Free on that disk: ": ". Frei auf diesem Datenträger: ",
    ". That is below the limit of ": ". Das liegt unter der Grenze von ",
    ", so a change is refused until space is freed.": ", daher wird eine Änderung abgelehnt, bis Platz frei ist.",
    "Rollback status: start the window with sudo to see it.": "Rollback-Status: Starten Sie das Fenster mit sudo, um ihn zu sehen.",
    "Backup check: the newest backup (": "Backup-Prüfung: Das neueste Backup (",
    ") can be restored. Every change also reads its new backup back before touching the cluster.": ") lässt sich wiederherstellen. Jede Änderung liest ihr neues Backup ausserdem zurück, bevor sie den Cluster berührt.",
    "Backup check: the newest backup cannot be restored (": "Backup-Prüfung: Das neueste Backup lässt sich nicht wiederherstellen (",
    "Rollback proven on ": "Rollback nachgewiesen am ",
    "). Real changes are allowed.": "). Echte Änderungen sind erlaubt.",
    "Rollback not proven yet: the first change on this machine is a rollback rehearsal (change, check, restore, check). The rehearsal is switched on and locked until it passes.": "Rollback noch nicht nachgewiesen: Die erste Änderung auf dieser Maschine ist ein Rollback-Probelauf (ändern, prüfen, zurücksetzen, prüfen). Der Probelauf ist eingeschaltet und gesperrt, bis er bestanden ist.",
    "The GPU is idle and no GPU workload is running. You can go on to step 3.": "Die GPU ist im Leerlauf, und kein GPU-Workload läuft. Sie können mit Schritt 3 weitermachen.",
    "⚠ loss accepted": "⚠ Verlust akzeptiert",
    "wanted slots must be at least 1": "Die gewünschten Slots müssen mindestens 1 sein",
    "no change: wanted slots equal the slots now": "keine Änderung: Die gewünschten Slots entsprechen den jetzigen Slots",
    " slot(s) are in use: cannot go below that": "Slot(s) sind belegt: Weniger ist nicht möglich",
    "ceiling is ": "Die Obergrenze ist ",
    ": raise slotCeiling in Settings first (memory would fit ": ": Erhöhen Sie zuerst slotCeiling in den Einstellungen (der Speicher würde ",
    "above hardMaxSlots (": "über hardMaxSlots (",
    "): raise hardMaxSlots in Settings first (memory would fit ": "): Erhöhen Sie zuerst hardMaxSlots in den Einstellungen (der Speicher würde ",
    " slot(s) in the green zone": "Slot(s) in der grünen Zone",
    "rollback is not proven yet: the first change must be a rehearsal": "Das Rollback ist noch nicht nachgewiesen: Die erste Änderung muss ein Probelauf sein",
    "working: please wait": "in Arbeit: bitte warten",
    "nothing to undo: the newest backup holds ": "nichts rückgängig zu machen: Das neueste Backup enthält ",
    " slot(s) and the cluster has ": "Slot(s), und der Cluster hat ",
    "newest backup: ": "neuestes Backup: ",
    "✖ must be exactly \"": "✖ muss genau \"",
    "\" (you typed \"": "\" lauten (eingegeben: \"",
    "KslotFit has closed as you asked. You can close this browser tab. To start it again use the desktop icon, or run: sudo kslotfit gui": "KslotFit wurde wie gewünscht geschlossen. Sie können diesen Browser-Reiter schliessen. Um es wieder zu starten, nutzen Sie das Desktop-Symbol oder führen Sie aus: sudo kslotfit gui",
    "KslotFit is not answering (was it stopped?)": "KslotFit antwortet nicht (wurde es gestoppt?)",
    "no changes to save": "keine Änderungen zu speichern",
    " (the sizes are saved largest first, so the boxes are back in that order)": "(die Grössen werden von der grössten zur kleinsten gespeichert, die Felder sind danach in dieser Reihenfolge)",
    "These settings are written to the settings file. Nothing in the cluster changes now.": "Diese Einstellungen werden in die Einstellungsdatei geschrieben. Im Cluster ändert sich jetzt nichts.",
    " The sizes are saved largest first; the last slot is always the rest.": "Die Grössen werden von der grössten zur kleinsten gespeichert; der letzte Slot ist immer der Rest.",
    "saved to ": "gespeichert in ",
    "working... the device plugin restart can take a few minutes": "in Arbeit… der Neustart des Device-Plugins kann einige Minuten dauern",
    "exit code ": "Exit-Code ",
    "This machine does not meet the minimum requirements (see the red lines in the machine check). Installing is not possible.": "Diese Maschine erfüllt die Mindestanforderungen nicht (siehe die roten Zeilen in der Maschinenprüfung). Die Installation ist nicht möglich.",
    "This window was opened as a normal user, so it can only show. To install: press Cancel, open the KslotFit icon again and choose administrator (or in a terminal: sudo ./kslotfit gui)": "Dieses Fenster wurde als normaler Benutzer geöffnet, kann also nur anzeigen. Zum Installieren: Drücken Sie «Abbrechen», öffnen Sie das KslotFit-Symbol erneut und wählen Sie «Administrator» (oder in einem Terminal: sudo ./kslotfit gui)",
    "Ready: type the word install, then press OK.": "Bereit: Geben Sie das Wort install ein und drücken Sie dann auf OK.",
    "Installed: what was set up": "Installiert: was eingerichtet wurde",
    "KslotFit is installed. The cluster was not touched. Press Close.": "KslotFit ist installiert. Der Cluster wurde nicht berührt. Drücken Sie «Schliessen»."
  }
});
