# TODO – Paste-as-Keys

## Offen

### Praxistest
- [ ] VMware Workstation / VMRC (native Konsole, nicht Browser)
- [ ] noVNC im Browser
- [ ] Windows-Gast: bekommt der Gast das einzelne Alt von `alt+f12` ab (Menü im Gast)?
- [ ] Lange Texte / Sonderzeichen (DE: `@ € { } [ ] \ | ~`, Akzente) im Gast prüfen; `delay` ggf. anpassen

### Funktionen (Backlog aus CLAUDE.md)
- [ ] Weitere Layouts: CH-DE, UK, FR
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
- [x] Button „Markdown/HTML entfernen" (markup.go, Tests), Codeblöcke bleiben unverändert (2026-12-18)
- [x] Gruppenboxen innen grau statt weiß (kein WS_CLIPCHILDREN + WM_PRINTCLIENT/WM_CTLCOLOR*) (2026-12-18)
- [x] Auswahl im Fenster merken: %APPDATA%\Paste-as-Keys\state.ini, `remember=0` schaltet ab (2026-12-18)
- [x] Echter Tastendruck während des Tippens bricht ab und wird verschluckt (`abortonkey`), ohne BlockInput/Admin (2026-12-18)
- [x] Release-Paket: release.cmd → dist\paste-as-keys-<Version>.zip (exe, ini, LIESMICH.txt) + SHA256 (2026-12-18)
- [x] Version und Copyright (c) 2026 kw-world.net im Tray-Menü, Tooltip und in den exe-Eigenschaften; version_test.go hält Code und winres.json synchron (2026-12-18)
- [x] Oberfläche und Anleitungen zweisprachig DE/EN (i18n.go, language=auto|de|en, README.md/README.de.md, LIESMICH.txt/README.txt, ini) (2026-12-18)
- [x] Alte 1.6.0-Dateien aus dist entfernt (2026-12-18)
- [x] Öffentliches GitHub-Repo Kilowatt-W/paste-as-keys, interner Host-Name vorher aus der Historie entfernt (2026-12-18)
- [x] Erstes GitHub-Release v1.8.0 mit ZIP und SHA256, Download-Link in README.md/README.de.md (2026-12-18)
- [x] Update-Check gegen kw-releases (tägl., Tray-Menü, `updatecheck=0|1`), v1.9.0 (2027-01-01)
- [ ] Update-Check im Praxistest (Proxy-Umgebung, ohne Internet)
- [x] MIT-Lizenz (LICENSE), in READMEs/Anleitungen erwähnt, ab nächstem Release im ZIP (2026-12-18)
