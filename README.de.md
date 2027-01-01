# Paste-as-Keys

*English version: [README.md](README.md)*

Kleines Windows-Tool, das die **Zwischenablage als echte Tastenanschläge (Scancodes)** in VMware- und
VNC-Konsolen tippt – für Konsolen ohne Zwischenablage-Abgleich: fehlende VMware Tools, VNC ohne
Clipboard-Kanal, BIOS, Bootloader, Installer oder die vSphere-Webkonsole im Browser. Getippt wird nur,
wenn das Ziel-Fenster den Fokus hat.

**Download:** [aktuelles Release](https://github.com/Kilowatt-W/paste-as-keys/releases/latest) – entpacken, `paste-as-keys.exe` starten.

- Eine einzige `.exe`, reines Go, keine Abhängigkeiten, keine Installation, keine Admin-Rechte
- Oberfläche in Deutsch und Englisch (folgt der Windows-Anzeigesprache oder `language=de|en`)

## Benutzung
1. `paste-as-keys.exe` starten – läuft im Hintergrund mit Tray-Icon.
2. Text kopieren, dann **im Konsolenfenster** den **Hotkey** drücken (ohne ini Scroll Lock, mit der
   mitgelieferten ini **Alt+F12**). Das Fenster zeigt die Zwischenablage als Klartext, und genau dieses
   Konsolenfenster wird zum Ziel – so funktionieren auch Browser-Konsolen (vSphere Web Console, noVNC).
3. Text ggf. bearbeiten, **Tastaturlayout im Gast** (Deutsch/US) und **Zeichensatz** (UTF-8/ISO-8859-1)
   wählen. **Markdown/HTML entfernen** macht aus Markdown (z. B. aus KI-Chats) oder HTML-Quelltext reinen
   Text; Codeblöcke bleiben unverändert. **Zwischenablage neu laden** stellt das Original wieder her.
4. **Tippen** (oder Strg+Enter) – das Fenster wird minimiert, die Konsole bekommt den Fokus, es wird getippt.
   **Jede Taste** (auch Esc) bricht ab und wird verschluckt, damit sich nichts dazwischenmischt
   (`abortonkey=0`: nur Esc).
5. **Tray-Icon:** Tooltip zeigt den Status (wartet / tippt xx % / fertig), Linksklick öffnet das Fenster,
   Rechtsklick das Menü (Version, Zwischenablage tippen, Tippen abbrechen, Beenden). X und Esc blenden
   das Fenster ins Tray aus.

Konfiguration: `paste-as-keys.ini` neben der exe (kommentierte Vorlage liegt bei, Deutsch/Englisch).
Die Auswahl im Fenster (Layout, Zeichensatz, Zeilenumbrüche) merkt sich das Tool in
`%APPDATA%\Paste-as-Keys\state.ini` (abschaltbar mit `remember=0`).

Update-Prüfung: Einmal täglich (und kurz nach dem Start) fragt das Tool bei GitHub (`api.github.com`, Releases von
`Kilowatt-W/kw-releases`) nach einer neueren Version und zeigt einen Tray-Hinweis plus Menüpunkt „Download öffnen“.
Das ist der einzige Netzwerkzugriff; außer der Anfrage wird nichts gesendet. Abschaltbar mit `updatecheck=0`
(der Menüpunkt „Nach Updates suchen“ geht trotzdem auf Wunsch).

Anleitungen für Anwender im Release-ZIP: `LIESMICH.txt` (Deutsch), `README.txt` (Englisch).

## Build
Benötigt Go (≥ 1.22) unter Windows.

- `build.cmd` – erzeugt die Windows-Ressourcen (`go-winres`), führt `go vet` und die Tests aus, baut `paste-as-keys.exe`
- `release.cmd` – ruft `build.cmd` und erzeugt `dist\paste-as-keys-<Version>.zip` (exe, ini, README.txt, LICENSE,
  LIESMICH.txt) plus SHA256-Prüfsumme

Die Version steht in `version.go` und `winres/winres.json`; ein Test schlägt fehl, wenn sie abweichen.
Hintergründe und Entscheidungen: `CLAUDE.md`.

---
Copyright (c) 2026 kw-world.net – lizenziert unter der [MIT-Lizenz](LICENSE).
