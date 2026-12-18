# TODO – Paste-as-Keys

## Offen

### Housekeeping
- [ ] Git-Repo anlegen (`git init`, erster Commit) – bisher keine Versionskontrolle
- [ ] Version auf 1.2.0 heben (`winres/winres.json`, `go-winres make`) – Hotkey-Ziel, Menü-Maske, Icon sind neu
- [ ] `build.cmd` einmal komplett unter Windows durchlaufen lassen (bisher nur Einzelschritte manuell)

### Praxistest
- [ ] VMware Workstation / VMRC (native Konsole, nicht Browser)
- [ ] noVNC im Browser
- [ ] Windows-Gast: bekommt der Gast das einzelne Alt von `alt+f12` ab (Menü im Gast)?
- [ ] Lange Texte / Sonderzeichen (DE: `@ € { } [ ] \ | ~`, Akzente) im Gast prüfen; `delay` ggf. anpassen

### Funktionen (Backlog aus CLAUDE.md)
- [ ] Status (wartet / tippt / fertig) sichtbar machen: Tray-Icon mit Menü (Fenster zeigen, Beenden) oder kleines Overlay – bisher nur Titel/Taskleisten-Tooltip
- [ ] Fortschrittsanzeige bei langen Texten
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
