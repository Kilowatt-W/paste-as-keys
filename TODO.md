# TODO – Paste-as-Keys

## Offen

### Praxistest
- [ ] VMware Workstation / VMRC (native Konsole, nicht Browser)
- [ ] noVNC im Browser
- [ ] Windows-Gast: bekommt der Gast das einzelne Alt von `alt+f12` ab (Menü im Gast)?
- [ ] Lange Texte / Sonderzeichen (DE: `@ € { } [ ] \ | ~`, Akzente) im Gast prüfen; `delay` ggf. anpassen

### Funktionen (Backlog aus CLAUDE.md)
- [ ] Markdown/HTML entfernen → reiner Text (z. B. Befehle aus KI-Chats, Wikis, HTML-Quelltext). Vorschlag: Button im Editor
      statt Automatik (sonst werden `#`-Kommentare in Shell-Skripten zu „Überschriften" und gelöscht); Codeblöcke
      unverändert lassen, nur Zäune entfernen; HTML: Tags raus, `<br>`/`</p>` → Zeilenumbruch, Entities dekodieren,
      `<script>`/`<style>` samt Inhalt weg. Logik plattformunabhängig in `text.go` mit Tests.
- [ ] Auswahl im Fenster (Layout, Zeichensatz, Trim) persistieren
- [ ] Weitere Layouts: CH-DE, UK, FR
- [ ] Eingaben des Benutzers während des Tippens: Warnhinweis oder `BlockInput` (braucht Admin)
- [ ] Defender/EDR: signieren oder Ausnahme dokumentieren (unsigniert + globaler Tastatur-Hook)

### Bekannte Grenzen (bewusst offen)
- Browser: Ziel ist das ganze Fenster, nicht der Tab – Tab-Wechsel nach dem Hotkey wird nicht erkannt
- Sprachwahl Go vs. C#/WinForms: geparkt; C# lohnt, wenn die GUI (Tray, Overlay, Einstellungen) deutlich wächst

## Erledigt
- [x] Go 1.26 per Scoop installiert, erster Build unter Windows (2026-12-18)
- [x] Hotkey-Fenster wird zum Ziel – vSphere-Webkonsole in Edge funktioniert (2026-12-18)
- [x] Praxistest vSphere-Webkonsole (Edge) und VNC erfolgreich (2026-12-18)
- [x] Hotkey `alt+f12` statt Scroll Lock / `ctrl+shift+f12` (2026-12-18)
- [x] Menü-Maske (Dummy-Taste VK E8) gegen Alt-Menü/Startmenü, `menumask=1` (2026-12-18)
- [x] Icon (Tastenkappe + Clip + `>_`), in exe, Titel- und Taskleiste (2026-12-18)
- [x] Version 1.2.0 (winres.json, Ressourcen neu erzeugt) (2026-12-18)
- [x] `build.cmd` komplett unter Windows durchgelaufen; wechselt jetzt ins eigene Verzeichnis (2026-12-18)
- [x] Git-Repo angelegt, erster Commit `Paste-as-Keys v1.2.0` (2026-12-18)
- [x] Tray-Icon: Status-Tooltip, Benachrichtigung bei Ende (`notify`), Menü mit Fenster/Tippen/Abbrechen/Beenden; X/Esc = ins Tray (2026-12-18)
- [x] Fortschritt in Prozent während des Tippens (Tooltip/Titel) (2026-12-18)
