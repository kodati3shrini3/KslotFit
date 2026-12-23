// Step L4 (language support): the program messages in Français (log file and install dialog)
// Simple description: one table, English text -> Français text. This file only adds itself in init(); no other language is touched.
// GENERATED from the translation list: do not edit by hand.
package main

func init() {
	// The table of this language
	m := map[string]string{}
	// install notices
	m["sudo (root) is required to install KslotFit and to apply a change"] = "sudo (root) est nécessaire pour installer KslotFit et appliquer une modification"
	// install notices
	m["Applying a change restarts the NVIDIA device plugin; use a maintenance window"] = "Appliquer une modification redémarre le plugin de périphérique NVIDIA ; utilisez une fenêtre de maintenance"
	// install notices
	m["There is no memory or fault isolation between GPU slots; one pod can starve another"] = "Il n'y a aucune isolation de mémoire ni de panne entre les slots GPU ; un pod peut en priver un autre"
	// install notices
	m["More slots do not give more compute"] = "Plus de slots ne donnent pas plus de puissance de calcul"
	// install notices
	m["GPU pods may restart during a change; KslotFit detects it and rolls back, but cannot undo a restart"] = "Les pods GPU peuvent redémarrer pendant une modification ; KslotFit le détecte et revient en arrière, mais ne peut pas annuler un redémarrage"
	// install notices
	m["Linux on arm64 or amd64"] = "Linux sur arm64 ou amd64"
	// install notices
	m["Kubernetes with the NVIDIA GPU Operator and a time-slicing ConfigMap"] = "Kubernetes avec le NVIDIA GPU Operator et une ConfigMap de time-slicing"
	// install notices
	m["kubectl with cluster access, and nvidia-smi"] = "kubectl avec accès au cluster, et nvidia-smi"
	// install notices
	m["At least 1 NVIDIA GPU and a memory pool of %.0f GiB or more"] = "Au moins 1 GPU NVIDIA et un pool de mémoire de %.0f GiB ou plus"
	// install notices
	m["A browser for the window; address %s (local only)"] = "Un navigateur pour la fenêtre ; adresse %s (en local uniquement)"
	// install notices
	m["KslotFit reads no Secrets. Installing does not touch the cluster"] = "KslotFit ne lit aucun Secret. L'installation ne touche pas au cluster"
	// install notices
	m["Install also adds the KslotFit icon: in the application menu and on the desktop of the user who started it with sudo"] = "L'installation ajoute aussi l'icône KslotFit : dans le menu des applications et sur le bureau de la personne qui l'a lancée avec sudo"
	// install notices
	m["Uninstall: 'kslotfit uninstall --confirm' (also removes the icon). The cluster keeps its last value"] = "Désinstaller : 'kslotfit uninstall --confirm' (supprime aussi l'icône). Le cluster garde sa dernière valeur"
	// install dialog
	m["KslotFit install - please read everything before you continue"] = "Installation de KslotFit - veuillez tout lire avant de continuer"
	// install dialog
	m["Machine check:"] = "Contrôle de la machine :"
	// install dialog
	m["this machine does not meet the minimum requirements. Nothing was installed."] = "cette machine ne répond pas aux exigences minimales. Rien n'a été installé."
	m["cluster checks are warnings only: start the cluster before you change slots"] = "les contrôles du cluster ne sont que des avertissements : démarrez le cluster avant de modifier les slots"
	// install dialog
	m["install needs root: start it with sudo. Nothing was installed."] = "L'installation nécessite root : lancez-la avec sudo. Rien n'a été installé."
	// install dialog
	m["Type %s and press Enter to install (anything else cancels):"] = "Tapez %s puis appuyez sur Entrée pour installer (toute autre saisie annule) :"
	// install dialog
	m["cancelled. Nothing was installed."] = "annulé. Rien n'a été installé."
	// install dialog
	m["KslotFit is installed. The cluster was not touched."] = "KslotFit est installé. Le cluster n'a pas été touché."
	// install dialog
	m["warning"] = "avertissement"
	// install dialog
	m["install needs root: start KslotFit with sudo"] = "L'installation nécessite root : lancez KslotFit avec sudo"
	// install steps
	m["cannot create settings folder"] = "Impossible de créer le dossier des paramètres"
	// install steps
	m["settings file created: %s"] = "fichier de paramètres créé : %s"
	// install steps
	m["settings file kept as it is: %s"] = "fichier de paramètres conservé tel quel : %s"
	// install steps
	m["cannot save the language in the settings file"] = "Impossible d'enregistrer la langue dans le fichier de paramètres"
	// install steps
	m["language saved in the settings file: %s"] = "langue enregistrée dans le fichier de paramètres : %s"
	// install steps
	m["cannot create backup folder"] = "Impossible de créer le dossier des sauvegardes"
	// install steps
	m["backup folder ready (root-only): %s"] = "dossier des sauvegardes prêt (root uniquement) : %s"
	// install steps
	m["cannot create log folder"] = "Impossible de créer le dossier du journal"
	// install steps
	m["log folder ready: %s"] = "dossier du journal prêt : %s"
	// install steps
	m["log not shared: %s"] = "journal non partagé : %s"
	// install steps
	m["log shared with the group %s (read only)"] = "journal partagé avec le groupe %s (lecture seule)"
	// install steps
	m["cannot find the running program"] = "Impossible de trouver le programme en cours d'exécution"
	// install steps
	m["cannot read the running program"] = "Impossible de lire le programme en cours d'exécution"
	// install steps
	m["cannot write the program"] = "Impossible d'écrire le programme"
	// install steps
	m["cannot place the program"] = "Impossible de placer le programme"
	// install steps
	m["program ready: %s"] = "programme prêt : %s"
	// install steps
	m["launcher ready: %s"] = "lanceur prêt : %s"
	// install steps
	m["icon ready: %s"] = "icône prête : %s"
	// install steps
	m["menu entry ready: %s"] = "entrée de menu prête : %s"
	// install steps
	m["cannot write %s: %s"] = "impossible d'écrire %s : %s"
	// install steps
	m["no desktop icon: %s (the application menu entry works)"] = "pas d'icône de bureau : %s (l'entrée du menu des applications fonctionne)"
	// install steps
	m["no Desktop folder in %s, so no desktop icon (the application menu entry works)"] = "pas de dossier Desktop dans %s, donc pas d'icône de bureau (l'entrée du menu des applications fonctionne)"
	// install steps
	m["cannot write the desktop icon %s: %s"] = "impossible d'écrire l'icône de bureau %s : %s"
	// install steps
	m["cannot give the desktop icon to %s: %s"] = "impossible de remettre l'icône de bureau à %s : %s"
	// install steps
	m["desktop icon ready for %s: %s"] = "icône de bureau prête pour %s : %s"
	// install steps
	m["right-click the desktop icon and choose Allow Launching (%s)"] = "faites un clic droit sur l'icône de bureau et choisissez « Autoriser le lancement » (%s)"
	// log group sharing
	m["the group %s does not exist, so the log stays readable by root only. To share it: create the group, add the users who may read the log, then run the installation again"] = "le groupe %s n'existe pas, le journal reste donc lisible par root uniquement. Pour le partager : créez le groupe, ajoutez les personnes autorisées à lire le journal, puis relancez l'installation"
	// log group sharing
	m["the group %s has no usable number, so the log stays readable by root only"] = "le groupe %s n'a pas de numéro utilisable, le journal reste donc lisible par root uniquement"
	// log group sharing
	m["the log folder could not be given to the group %s: %s"] = "le dossier du journal n'a pas pu être remis au groupe %s : %s"
	// log group sharing
	m["the log folder rights could not be set: %s"] = "les droits du dossier du journal n'ont pas pu être définis : %s"
	// log group sharing
	m["the log file could not be given to the group %s: %s"] = "le fichier du journal n'a pas pu être remis au groupe %s : %s"
	// log group sharing
	m["the log file rights could not be set: %s"] = "les droits du fichier du journal n'ont pas pu être définis : %s"
	// machine check
	m["Operating system"] = "Système d'exploitation"
	// machine check
	m["kubectl installed"] = "kubectl installé"
	// machine check
	m["nvidia-smi installed"] = "nvidia-smi installé"
	// machine check
	m["Cluster reachable with GPU node"] = "Cluster joignable avec nœud GPU"
	// machine check
	m["Device plugin DaemonSet"] = "DaemonSet du plugin de périphérique"
	// machine check
	m["Time-slicing ConfigMap"] = "ConfigMap de time-slicing"
	// machine check
	m["Memory pool"] = "Pool de mémoire"
	// machine check
	m["GPU memory per process"] = "Mémoire GPU par processus"
	// machine check
	m["GUI port"] = "Port de la fenêtre"
	// machine check
	m["Root (sudo)"] = "Root (sudo)"
	// machine check
	m["no node offers %s"] = "aucun nœud ne propose %s"
	// machine check
	m["%d GPU node(s); %s offers %d slot(s), physical GPUs: %s"] = "%d nœud(s) GPU ; %s propose %d slot(s), GPU physiques : %s"
	// machine check
	m["%s/%s key %q, replicas = %d"] = "%s/%s clé %q, replicas = %d"
	// machine check
	m["%.1f GiB (%s memory, GPU: %s), minimum is %.0f GiB"] = "%.1f GiB (mémoire %s, GPU : %s), le minimum est de %.0f GiB"
	// machine check
	m["%d GPU process(es) visible"] = "%d processus GPU visible(s)"
	// machine check
	m["%s is in use by this KslotFit window"] = "%s est utilisé par cette fenêtre KslotFit"
	// machine check
	m["%s is free"] = "%s est libre"
	// machine check
	m["%s is in use; suggested free address: %s"] = "%s est occupé ; adresse libre suggérée : %s"
	// machine check
	m["running as root; apply mode is possible"] = "exécuté en tant que root ; le mode Appliquer est possible"
	// machine check
	m["not root; fine for preflight, report and GUI view. Apply mode needs sudo"] = "pas root ; suffisant pour le contrôle, le rapport et la vue dans la fenêtre. Le mode Appliquer nécessite sudo"
	// apply and rollback log
	m["patching ConfigMap %s/%s key %q to replicas = %d"] = "modification de la ConfigMap %s/%s clé %q avec replicas = %d"
	// apply and rollback log
	m["restarting daemonset %s/%s and waiting for the rollout"] = "redémarrage du daemonset %s/%s et attente du déploiement"
	// apply and rollback log
	m["checking that every GPU node offers %d slot(s)"] = "vérification que chaque nœud GPU propose %d slot(s)"
	// apply and rollback log
	m["note: node %s label replicas is %q, not %d; gpu-feature-discovery refreshes it later (not an error)"] = "remarque : le label replicas du nœud %s est %q et non %d ; gpu-feature-discovery le met à jour plus tard (pas une erreur)"
	// apply and rollback log
	m["waiting %d second(s), then checking the GPU pods"] = "attente de %d seconde(s), puis vérification des pods GPU"
	// apply and rollback log
	m["%s cannot check the load, so nothing was changed: %v"] = "%s impossible de vérifier la charge, rien n'a donc été modifié : %v"
	// apply and rollback log
	m["%s load check: the GPU is idle and no GPU pod is running"] = "%s contrôle de la charge : le GPU est inactif et aucun pod GPU ne tourne"
	// apply and rollback log
	m["%s load check: %s"] = "%s contrôle de la charge : %s"
	// apply and rollback log
	m["%s load ACCEPTED by the user: the work above may be interrupted"] = "%s charge ACCEPTÉE par l'utilisateur : le travail ci-dessus peut être interrompu"
	// apply and rollback log
	m["%s refused: the GPU has load. Cut the load first (stop the models that use the GPU) and run again, or accept the loss on purpose (--accept-load, or the checkbox in the window)"] = "%s refusé : le GPU est chargé. Retirez d'abord la charge (arrêtez les modèles qui utilisent le GPU) et relancez, ou acceptez la perte en connaissance de cause (--accept-load, ou la case à cocher dans la fenêtre)"
	// apply and rollback log
	m["%s cannot read the state: %v"] = "%s impossible de lire l'état : %v"
	// apply and rollback log
	m["%s refused: memory pool %.1f GiB is below the minimum of %.0f GiB"] = "%s refusé : le pool de mémoire de %.1f GiB est inférieur au minimum de %.0f GiB"
	// apply and rollback log
	m["%s replicas = %d is already set: nothing changed"] = "%s replicas = %d est déjà défini : rien n'a été modifié"
	// apply and rollback log
	m["%s refused: rollback is not proven on this machine yet. The first change must be a rollback rehearsal (--rehearse-rollback, or the checkbox in the window): it changes, checks, restores and checks again"] = "%s refusé : le retour arrière n'est pas encore prouvé sur cette machine. La première modification doit être un essai de retour arrière (--rehearse-rollback, ou la case à cocher dans la fenêtre) : il modifie, vérifie, restaure et vérifie à nouveau"
	// apply and rollback log
	m["%s refused: only %d MiB free where the backups are (%s); minFreeDiskMiB is %d"] = "%s refusé : seulement %d MiB libres là où se trouvent les sauvegardes (%s) ; minFreeDiskMiB vaut %d"
	// apply and rollback log
	m["affected pod %s/%s: %s, %d restart(s)"] = "pod concerné %s/%s : %s, %d redémarrage(s)"
	// apply and rollback log
	m["%s no backup, so nothing was changed: %v"] = "%s pas de sauvegarde, rien n'a donc été modifié : %v"
	// apply and rollback log
	m["backup written: %s"] = "sauvegarde écrite : %s"
	// apply and rollback log
	m["%s refused: the backup cannot be restored (%v), so nothing was changed"] = "%s refusé : la sauvegarde ne peut pas être restaurée (%v), rien n'a donc été modifié"
	// apply and rollback log
	m["backup verified: it holds replicas = %d and the whole ConfigMap"] = "sauvegarde vérifiée : elle contient replicas = %d et toute la ConfigMap"
	// apply and rollback log
	m["applying replicas %d -> %d"] = "application de replicas %d -> %d"
	// apply and rollback log
	m["%s change verified; rollback rehearsal requested, so the change is now undone on purpose"] = "%s modification vérifiée ; un essai de retour arrière a été demandé, la modification est donc annulée volontairement"
	// apply and rollback log
	m["%s done: replicas = %d, node and pods verified"] = "%s terminé : replicas = %d, nœud et pods vérifiés"
	// apply and rollback log
	m["%s check failed: %v"] = "%s échec du contrôle : %v"
	// apply and rollback log
	m["rolling back to replicas = %d from %s"] = "retour arrière vers replicas = %d depuis %s"
	// apply and rollback log
	m["%s ROLLBACK FAILED: %v. Restore by hand from %s"] = "%s ÉCHEC DU RETOUR ARRIÈRE : %v. Restaurez à la main depuis %s"
	// apply and rollback log
	m["%s after rollback: %v"] = "%s après le retour arrière : %v"
	// apply and rollback log
	m["%s rollback rehearsal passed: replicas is back at %d"] = "%s essai de retour arrière réussi : replicas est revenu à %d"
	// apply and rollback log
	m["%s the proof could not be saved: %v"] = "%s la preuve n'a pas pu être enregistrée : %v"
	// apply and rollback log
	m["%s rollback proven on this machine (%d -> %d -> %d)"] = "%s retour arrière prouvé sur cette machine (%d -> %d -> %d)"
	// apply and rollback log
	m["%s rolled back: replicas is back at %d"] = "%s retour arrière effectué : replicas est revenu à %d"
	// apply and rollback log
	m["restoring replicas = %d from %s"] = "restauration de replicas = %d depuis %s"
	// apply and rollback log
	m["%s ROLLBACK FAILED: %v"] = "%s ÉCHEC DU RETOUR ARRIÈRE : %v"
	// apply and rollback log
	m["%s restored: replicas = %d"] = "%s restauré : replicas = %d"
	// Register the language with its name and its texts
	addMessages("fr", "Français", m)
}
