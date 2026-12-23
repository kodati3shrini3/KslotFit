// Step L4 (language support): the program messages in Deutsch (log file and install dialog)
// Simple description: one table, English text -> Deutsch text. This file only adds itself in init(); no other language is touched.
// GENERATED from the translation list: do not edit by hand.
package main

func init() {
	// The table of this language
	m := map[string]string{}
	// install notices
	m["sudo (root) is required to install KslotFit and to apply a change"] = "sudo (root) ist nötig, um KslotFit zu installieren und eine Änderung anzuwenden"
	// install notices
	m["Applying a change restarts the NVIDIA device plugin; use a maintenance window"] = "Eine Änderung startet das NVIDIA-Device-Plugin neu; nutzen Sie ein Wartungsfenster"
	// install notices
	m["There is no memory or fault isolation between GPU slots; one pod can starve another"] = "Zwischen den GPU-Slots gibt es keine Speicher- oder Fehlerisolierung; ein Pod kann einen anderen aushungern"
	// install notices
	m["More slots do not give more compute"] = "Mehr Slots bringen nicht mehr Rechenleistung"
	// install notices
	m["GPU pods may restart during a change; KslotFit detects it and rolls back, but cannot undo a restart"] = "GPU-Pods können während einer Änderung neu starten; KslotFit erkennt das und setzt zurück, kann einen Neustart aber nicht rückgängig machen"
	// install notices
	m["Linux on arm64 or amd64"] = "Linux auf arm64 oder amd64"
	// install notices
	m["Kubernetes with the NVIDIA GPU Operator and a time-slicing ConfigMap"] = "Kubernetes mit dem NVIDIA-GPU-Operator und einer Time-Slicing-ConfigMap"
	// install notices
	m["kubectl with cluster access, and nvidia-smi"] = "kubectl mit Zugriff auf den Cluster und nvidia-smi"
	// install notices
	m["At least 1 NVIDIA GPU and a memory pool of %.0f GiB or more"] = "Mindestens 1 NVIDIA-GPU und ein Speicherpool von %.0f GiB oder mehr"
	// install notices
	m["A browser for the window; address %s (local only)"] = "Ein Browser für das Fenster; Adresse %s (nur lokal)"
	// install notices
	m["KslotFit reads no Secrets. Installing does not touch the cluster"] = "KslotFit liest keine Secrets. Die Installation berührt den Cluster nicht"
	// install notices
	m["Install also adds the KslotFit icon: in the application menu and on the desktop of the user who started it with sudo"] = "Die Installation fügt auch das KslotFit-Symbol hinzu: im Anwendungsmenü und auf dem Desktop der Person, die sie mit sudo gestartet hat"
	// install notices
	m["Uninstall: 'kslotfit uninstall --confirm' (also removes the icon). The cluster keeps its last value"] = "Deinstallieren: 'kslotfit uninstall --confirm' (entfernt auch das Symbol). Der Cluster behält seinen letzten Wert"
	// install dialog
	m["KslotFit install - please read everything before you continue"] = "KslotFit-Installation - bitte lesen Sie alles, bevor Sie fortfahren"
	// install dialog
	m["Machine check:"] = "Prüfung des Rechners:"
	// install dialog
	m["this machine does not meet the minimum requirements. Nothing was installed."] = "dieser Rechner erfüllt die Mindestanforderungen nicht. Es wurde nichts installiert."
	m["cluster checks are warnings only: start the cluster before you change slots"] = "die Cluster-Prüfungen sind nur Warnungen: starten Sie den Cluster, bevor Sie Slots ändern"
	// install dialog
	m["install needs root: start it with sudo. Nothing was installed."] = "Die Installation braucht root: starten Sie sie mit sudo. Es wurde nichts installiert."
	// install dialog
	m["Type %s and press Enter to install (anything else cancels):"] = "Geben Sie %s ein und drücken Sie die Eingabetaste, um zu installieren (alles andere bricht ab):"
	// install dialog
	m["cancelled. Nothing was installed."] = "abgebrochen. Es wurde nichts installiert."
	// install dialog
	m["KslotFit is installed. The cluster was not touched."] = "KslotFit ist installiert. Der Cluster wurde nicht berührt."
	// install dialog
	m["warning"] = "Warnung"
	// install dialog
	m["install needs root: start KslotFit with sudo"] = "Die Installation braucht root: starten Sie KslotFit mit sudo"
	// install steps
	m["cannot create settings folder"] = "Der Ordner für die Einstellungen kann nicht erstellt werden"
	// install steps
	m["settings file created: %s"] = "Einstellungsdatei erstellt: %s"
	// install steps
	m["settings file kept as it is: %s"] = "Einstellungsdatei unverändert behalten: %s"
	// install steps
	m["cannot save the language in the settings file"] = "Die Sprache kann nicht in der Einstellungsdatei gespeichert werden"
	// install steps
	m["language saved in the settings file: %s"] = "Sprache in der Einstellungsdatei gespeichert: %s"
	// install steps
	m["cannot create backup folder"] = "Der Backup-Ordner kann nicht erstellt werden"
	// install steps
	m["backup folder ready (root-only): %s"] = "Backup-Ordner bereit (nur für root): %s"
	// install steps
	m["cannot create log folder"] = "Der Protokollordner kann nicht erstellt werden"
	// install steps
	m["log folder ready: %s"] = "Protokollordner bereit: %s"
	// install steps
	m["log not shared: %s"] = "Protokoll nicht freigegeben: %s"
	// install steps
	m["log shared with the group %s (read only)"] = "Protokoll mit der Gruppe %s geteilt (nur Lesen)"
	// install steps
	m["cannot find the running program"] = "Das laufende Programm wurde nicht gefunden"
	// install steps
	m["cannot read the running program"] = "Das laufende Programm kann nicht gelesen werden"
	// install steps
	m["cannot write the program"] = "Das Programm kann nicht geschrieben werden"
	// install steps
	m["cannot place the program"] = "Das Programm kann nicht an seinen Platz gelegt werden"
	// install steps
	m["program ready: %s"] = "Programm bereit: %s"
	// install steps
	m["launcher ready: %s"] = "Starter bereit: %s"
	// install steps
	m["icon ready: %s"] = "Symbol bereit: %s"
	// install steps
	m["menu entry ready: %s"] = "Menüeintrag bereit: %s"
	// install steps
	m["cannot write %s: %s"] = "%s kann nicht geschrieben werden: %s"
	// install steps
	m["no desktop icon: %s (the application menu entry works)"] = "kein Desktop-Symbol: %s (der Eintrag im Anwendungsmenü funktioniert)"
	// install steps
	m["no Desktop folder in %s, so no desktop icon (the application menu entry works)"] = "Kein Ordner Desktop in %s, daher kein Desktop-Symbol (der Eintrag im Anwendungsmenü funktioniert)"
	// install steps
	m["cannot write the desktop icon %s: %s"] = "Das Desktop-Symbol %s kann nicht geschrieben werden: %s"
	// install steps
	m["cannot give the desktop icon to %s: %s"] = "Das Desktop-Symbol kann %s nicht übergeben werden: %s"
	// install steps
	m["desktop icon ready for %s: %s"] = "Desktop-Symbol bereit für %s: %s"
	// install steps
	m["right-click the desktop icon and choose Allow Launching (%s)"] = "Klicken Sie das Desktop-Symbol mit der rechten Maustaste an und wählen Sie «Starten erlauben» (%s)"
	// log group sharing
	m["the group %s does not exist, so the log stays readable by root only. To share it: create the group, add the users who may read the log, then run the installation again"] = "Die Gruppe %s existiert nicht, daher bleibt das Protokoll nur für root lesbar. Zum Teilen: Gruppe erstellen, die Personen hinzufügen, die das Protokoll lesen dürfen, und die Installation erneut ausführen"
	// log group sharing
	m["the group %s has no usable number, so the log stays readable by root only"] = "Die Gruppe %s hat keine brauchbare Nummer, daher bleibt das Protokoll nur für root lesbar"
	// log group sharing
	m["the log folder could not be given to the group %s: %s"] = "Der Protokollordner konnte der Gruppe %s nicht übergeben werden: %s"
	// log group sharing
	m["the log folder rights could not be set: %s"] = "Die Rechte des Protokollordners konnten nicht gesetzt werden: %s"
	// log group sharing
	m["the log file could not be given to the group %s: %s"] = "Die Protokolldatei konnte der Gruppe %s nicht übergeben werden: %s"
	// log group sharing
	m["the log file rights could not be set: %s"] = "Die Rechte der Protokolldatei konnten nicht gesetzt werden: %s"
	// machine check
	m["Operating system"] = "Betriebssystem"
	// machine check
	m["kubectl installed"] = "kubectl installiert"
	// machine check
	m["nvidia-smi installed"] = "nvidia-smi installiert"
	// machine check
	m["Cluster reachable with GPU node"] = "Cluster erreichbar mit GPU-Knoten"
	// machine check
	m["Device plugin DaemonSet"] = "DaemonSet des Device-Plugins"
	// machine check
	m["Time-slicing ConfigMap"] = "Time-Slicing-ConfigMap"
	// machine check
	m["Memory pool"] = "Speicherpool"
	// machine check
	m["GPU memory per process"] = "GPU-Speicher pro Prozess"
	// machine check
	m["GUI port"] = "Port des Fensters"
	// machine check
	m["Root (sudo)"] = "Root (sudo)"
	// machine check
	m["no node offers %s"] = "kein Knoten bietet %s an"
	// machine check
	m["%d GPU node(s); %s offers %d slot(s), physical GPUs: %s"] = "%d GPU-Knoten; %s bietet %d Slot(s), physische GPUs: %s"
	// machine check
	m["%s/%s key %q, replicas = %d"] = "%s/%s Schlüssel %q, replicas = %d"
	// machine check
	m["%.1f GiB (%s memory, GPU: %s), minimum is %.0f GiB"] = "%.1f GiB (%s-Speicher, GPU: %s), Minimum ist %.0f GiB"
	// machine check
	m["%d GPU process(es) visible"] = "%d GPU-Prozess(e) sichtbar"
	// machine check
	m["%s is in use by this KslotFit window"] = "%s wird von diesem KslotFit-Fenster benutzt"
	// machine check
	m["%s is free"] = "%s ist frei"
	// machine check
	m["%s is in use; suggested free address: %s"] = "%s ist belegt; vorgeschlagene freie Adresse: %s"
	// machine check
	m["running as root; apply mode is possible"] = "läuft als root; das Anwenden ist möglich"
	// machine check
	m["not root; fine for preflight, report and GUI view. Apply mode needs sudo"] = "nicht root; genügt für Prüfung, Bericht und Ansicht im Fenster. Das Anwenden braucht sudo"
	// apply and rollback log
	m["patching ConfigMap %s/%s key %q to replicas = %d"] = "ConfigMap %s/%s Schlüssel %q wird auf replicas = %d gesetzt"
	// apply and rollback log
	m["restarting daemonset %s/%s and waiting for the rollout"] = "DaemonSet %s/%s wird neu gestartet, danach wird auf den Rollout gewartet"
	// apply and rollback log
	m["checking that every GPU node offers %d slot(s)"] = "Es wird geprüft, ob jeder GPU-Knoten %d Slot(s) anbietet"
	// apply and rollback log
	m["note: node %s label replicas is %q, not %d; gpu-feature-discovery refreshes it later (not an error)"] = "Hinweis: Das Label replicas des Knotens %s ist %q, nicht %d; gpu-feature-discovery aktualisiert es später (kein Fehler)"
	// apply and rollback log
	m["waiting %d second(s), then checking the GPU pods"] = "Es wird %d Sekunde(n) gewartet, danach werden die GPU-Pods geprüft"
	// apply and rollback log
	m["%s cannot check the load, so nothing was changed: %v"] = "%s Die Last kann nicht geprüft werden, daher wurde nichts geändert: %v"
	// apply and rollback log
	m["%s load check: the GPU is idle and no GPU pod is running"] = "%s Lastprüfung: Die GPU ist im Leerlauf und kein GPU-Pod läuft"
	// apply and rollback log
	m["%s load check: %s"] = "%s Lastprüfung: %s"
	// apply and rollback log
	m["%s load ACCEPTED by the user: the work above may be interrupted"] = "%s Last vom Benutzer AKZEPTIERT: Die obigen Arbeiten können unterbrochen werden"
	// apply and rollback log
	m["%s refused: the GPU has load. Cut the load first (stop the models that use the GPU) and run again, or accept the loss on purpose (--accept-load, or the checkbox in the window)"] = "%s abgelehnt: Die GPU ist belastet. Nehmen Sie zuerst die Last weg (stoppen Sie die Modelle, die die GPU nutzen) und starten Sie erneut, oder akzeptieren Sie den Verlust bewusst (--accept-load oder das Kontrollkästchen im Fenster)"
	// apply and rollback log
	m["%s cannot read the state: %v"] = "%s Der Zustand kann nicht gelesen werden: %v"
	// apply and rollback log
	m["%s refused: memory pool %.1f GiB is below the minimum of %.0f GiB"] = "%s abgelehnt: Der Speicherpool von %.1f GiB liegt unter dem Minimum von %.0f GiB"
	// apply and rollback log
	m["%s replicas = %d is already set: nothing changed"] = "%s replicas = %d ist bereits gesetzt: nichts geändert"
	// apply and rollback log
	m["%s refused: rollback is not proven on this machine yet. The first change must be a rollback rehearsal (--rehearse-rollback, or the checkbox in the window): it changes, checks, restores and checks again"] = "%s abgelehnt: Der Rollback ist auf diesem Rechner noch nicht nachgewiesen. Die erste Änderung muss ein Rollback-Probelauf sein (--rehearse-rollback oder das Kontrollkästchen im Fenster): Er ändert, prüft, stellt wieder her und prüft erneut"
	// apply and rollback log
	m["%s refused: only %d MiB free where the backups are (%s); minFreeDiskMiB is %d"] = "%s abgelehnt: Nur %d MiB frei dort, wo die Backups liegen (%s); minFreeDiskMiB ist %d"
	// apply and rollback log
	m["affected pod %s/%s: %s, %d restart(s)"] = "betroffener Pod %s/%s: %s, %d Neustart(s)"
	// apply and rollback log
	m["%s no backup, so nothing was changed: %v"] = "%s Kein Backup, daher wurde nichts geändert: %v"
	// apply and rollback log
	m["backup written: %s"] = "Backup geschrieben: %s"
	// apply and rollback log
	m["%s refused: the backup cannot be restored (%v), so nothing was changed"] = "%s abgelehnt: Das Backup lässt sich nicht wiederherstellen (%v), daher wurde nichts geändert"
	// apply and rollback log
	m["backup verified: it holds replicas = %d and the whole ConfigMap"] = "Backup geprüft: Es enthält replicas = %d und die ganze ConfigMap"
	// apply and rollback log
	m["applying replicas %d -> %d"] = "replicas %d -> %d wird angewendet"
	// apply and rollback log
	m["%s change verified; rollback rehearsal requested, so the change is now undone on purpose"] = "%s Änderung geprüft; ein Rollback-Probelauf wurde verlangt, daher wird die Änderung jetzt absichtlich rückgängig gemacht"
	// apply and rollback log
	m["%s done: replicas = %d, node and pods verified"] = "%s Fertig: replicas = %d, Knoten und Pods geprüft"
	// apply and rollback log
	m["%s check failed: %v"] = "%s Prüfung fehlgeschlagen: %v"
	// apply and rollback log
	m["rolling back to replicas = %d from %s"] = "Zurücksetzen auf replicas = %d aus %s"
	// apply and rollback log
	m["%s ROLLBACK FAILED: %v. Restore by hand from %s"] = "%s ROLLBACK FEHLGESCHLAGEN: %v. Stellen Sie von Hand aus %s wieder her"
	// apply and rollback log
	m["%s after rollback: %v"] = "%s Nach dem Rollback: %v"
	// apply and rollback log
	m["%s rollback rehearsal passed: replicas is back at %d"] = "%s Rollback-Probelauf bestanden: replicas ist wieder bei %d"
	// apply and rollback log
	m["%s the proof could not be saved: %v"] = "%s Der Nachweis konnte nicht gespeichert werden: %v"
	// apply and rollback log
	m["%s rollback proven on this machine (%d -> %d -> %d)"] = "%s Rollback auf diesem Rechner nachgewiesen (%d -> %d -> %d)"
	// apply and rollback log
	m["%s rolled back: replicas is back at %d"] = "%s Zurückgesetzt: replicas ist wieder bei %d"
	// apply and rollback log
	m["restoring replicas = %d from %s"] = "replicas = %d wird aus %s wiederhergestellt"
	// apply and rollback log
	m["%s ROLLBACK FAILED: %v"] = "%s ROLLBACK FEHLGESCHLAGEN: %v"
	// apply and rollback log
	m["%s restored: replicas = %d"] = "%s Wiederhergestellt: replicas = %d"
	// Register the language with its name and its texts
	addMessages("de", "Deutsch", m)
}
