# Paste-as-Keys

Tippt die Zwischenablage als Tastenanschläge in VMware-/VNC-Konsolen (wenn dort der Fokus liegt).

## Benutzung
1. `paste-as-keys.exe` starten – Fenster zeigt die Zwischenablage als Klartext.
2. Text ggf. bearbeiten, Layout der VM (Deutsch/US) und Zeichensatz (UTF-8/ISO-8859-1) wählen.
3. **Tippen** (oder Strg+Enter) → ins VMware-/VNC-Fenster klicken → es wird getippt. **Esc** bricht ab.
4. **Scroll Lock** im Ziel-Fenster öffnet das Fenster erneut und macht genau dieses Fenster zum Ziel –
   so funktionieren auch Browser-Konsolen (vSphere Web Console, noVNC). Zweiter Programmstart holt es ebenfalls nach vorn.
5. Beenden: Button „Beenden".

Konfiguration: `paste-as-keys.ini` neben der exe (Vorlage liegt bei).

## Build
`build.cmd` (benötigt Go). Details und Hintergründe: `CLAUDE.md`.
