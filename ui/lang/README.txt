One file per language lives in this folder: xx.js (two letters, like de.js or fr.js).
Each file holds the whole language: the window texts, the program messages and the Help page texts.
To add a language: add its file here. To remove one: delete its file. No other file changes.
English is the base text of the page and has no file.
Typed words (apply, rollback, install, change, unload, load, force) must stay English in every language: the program checks the exact word.

THE PROGRAM MESSAGES (log file and install dialog in the terminal)
-------------------------------------------------------------------
The window texts above are shown by the browser. The log file and the install dialog in the terminal are written by the program itself, so
every language also has ONE Go file with its program messages: msg_xx.go (next to msg_de.go and msg_fr.go in the program folder).
 - The file only adds its own table in init(); no other language is touched when it is added or removed.
 - English is the key. A text without a translation is shown in English.
 - Install asks "Language / Sprache / Langue" first and keeps the answer in the settings file (setting "language").
   The log file is written in that language. The key=value AUDIT lines stay English on purpose, so tools can still read them.
 - The typed word (install) stays English in every language.
