# Paste-as-Keys

Tippt die Zwischenablage als Tastenanschläge in VMware-/VNC-Konsolen (wenn dort der Fokus liegt).

## Benutzung
1. `paste-as-keys.exe` starten – Fenster zeigt die Zwischenablage als Klartext.
2. Text ggf. bearbeiten, Layout der VM (Deutsch/US) und Zeichensatz (UTF-8/ISO-8859-1) wählen.
   **Markdown/HTML entfernen** macht aus Markdown (z. B. aus KI-Chats) oder HTML-Quelltext reinen Text;
   Codeblöcke bleiben unverändert. „Zwischenablage neu laden" stellt das Original wieder her.
3. **Tippen** (oder Strg+Enter) → ins VMware-/VNC-Fenster klicken → es wird getippt. **Jede Taste** (auch Esc) bricht ab
   und wird verschluckt, damit sich nichts dazwischenmischt (`abortonkey=0`: nur Esc).
4. Der **Hotkey** (ohne ini Scroll Lock, in der mitgelieferten ini **Alt+F12**) im Ziel-Fenster öffnet das Fenster erneut und macht genau dieses Fenster zum Ziel –
   so funktionieren auch Browser-Konsolen (vSphere Web Console, noVNC). Zweiter Programmstart holt es ebenfalls nach vorn.
5. Tray-Icon: Tooltip zeigt den Status (wartet / tippt xx % / fertig), Linksklick öffnet das Fenster,
   Rechtsklick das Menü (Zwischenablage tippen, Tippen abbrechen, Beenden). X und Esc blenden das Fenster ins Tray aus.
6. Beenden: Button „Beenden" oder Tray-Menü.

Konfiguration: `paste-as-keys.ini` neben der exe (Vorlage liegt bei). Die Auswahl im Fenster (Layout, Zeichensatz,
Zeilenumbrüche) merkt sich das Tool in `%APPDATA%\Paste-as-Keys\state.ini` (abschaltbar mit `remember=0`).

## Build
`build.cmd` (benötigt Go). Release-Paket: `release.cmd` → `dist\paste-as-keys-<Version>.zip` (exe, ini, LIESMICH.txt)
plus SHA256-Prüfsumme. Details und Hintergründe: `CLAUDE.md`.

---
Copyright (c) 2026 kw-world.net
