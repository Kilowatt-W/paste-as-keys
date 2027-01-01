# Paste-as-Keys – Projektkontext für Claude Code

Besitzer: Wolfgang (IT-Manager, Österreich). Sprache in Chat, Doku und Code-Kommentaren: **Deutsch**. Ausnahme: Oberfläche und
Anwender-Anleitungen sind zweisprachig DE/EN (Wunsch des Besitzers, 2026-12-18); GitHub-`README.md` ist Englisch.
Ton: knapp, technisch präzise, gern trocken-ironisch, aber substanziell.

## Zweck
Kleines Windows-Tool, das den Text der Zwischenablage **als Tastenanschläge (Scancodes)** in
VMware-Konsolen und VNC-Viewer tippt – für Konsolen ohne Clipboard-Sync (VMware Tools fehlen,
VNC ohne Clipboard-Channel, BIOS/Bootloader/Installer). Getippt wird nur, wenn ein Ziel-Fenster
den Fokus hat.

## Stand (v1.8, 2026-12-18)
- v1.8: Oberfläche zweisprachig DE/EN (`i18n.go`, `language=auto|de|en`, auto = Windows-Anzeigesprache); Anleitungen
  zweisprachig: `README.md` (EN, GitHub) + `README.de.md`, im ZIP `LIESMICH.txt` (DE) + `README.txt` (EN); ini-Kommentare DE/EN.
- v1.7: Version und „Copyright (c) 2026 kw-world.net" im Tray-Menü (Kopfzeilen), Version im Tooltip, Copyright/Firma in den exe-Eigenschaften.
- v1.6: Echter Tastendruck während des Tippens bricht ab und wird verschluckt (`abortonkey=1`), Meldung mit Prozent und Grund. Vom Benutzer getestet: funktioniert.
- v1.5: Auswahl im Fenster wird gemerkt (`%APPDATA%\Paste-as-Keys\state.ini`, abschaltbar mit `remember=0`).
- v1.4: Button „Markdown/HTML entfernen" im Editor (`markup.go`): nur auf Knopfdruck, Codeblöcke bleiben unverändert.
- v1.3: Tray-Icon mit Status, Fortschritt, Benachrichtigung und Menü; X/Esc blenden ins Tray aus. Vom Benutzer getestet: funktioniert.
- v1.2: Hotkey-Fenster wird Ziel (Browser-Konsolen), Menü-Maske bei Alt/Win-Hotkey, Icon. Erste Praxistests erfolgreich.
- Reines Go, **keine externen Abhängigkeiten**, nur `syscall` auf user32/kernel32/gdi32. Eine einzige exe.
- Läuft **resident** im Hintergrund, Fenster per Hotkey (Standard: Scroll Lock im Ziel-Fenster).
- Editor-Fenster (Win32, ohne GUI-Bibliothek): Zwischenablage als Klartext, editierbar;
  Radios Layout DE/US und Zeichensatz UTF-8/ISO-8859-1; Checkbox „abschließende Zeilenumbrüche entfernen".
- „Tippen"/Strg+Enter → Fenster minimiert → Tool wartet (max. 60 s), bis ein Ziel-Fenster den Fokus hat → tippt. Esc bricht ab.
- Zweiter Programmstart holt das Fenster der laufenden Instanz nach vorn (Mutex + Event). X-Button/Esc blenden ins Tray aus, Beenden per Button oder Tray-Menü.
- **Tray-Icon** (v1.3): Tooltip = laufender Status inkl. Fortschritt in %, Benachrichtigung bei Ende (`notify=1`), Linksklick = Fenster, Rechtsklick = Menü (Fenster zeigen, Zwischenablage tippen, Tippen abbrechen, Beenden). Neu angelegt bei Explorer-Neustart (`TaskbarCreated`).
- Konfiguration optional in `paste-as-keys.ini` neben der exe (Hotkey, delay, layout, encoding, trim, editor, showonstart, match=…, menumask, notify, remember).
- Auswahl im Fenster (Layout, Zeichensatz, Trim) wird bei jedem Klick in `%APPDATA%\Paste-as-Keys\state.ini` gespeichert (v1.5, `state.go`);
  Startreihenfolge: Defaults → `paste-as-keys.ini` → `state.ini`. Bewusst nicht in die ini neben der exe (handgepflegt, Ordner evtl. schreibgeschützt).
- **Wichtig: GUI und Tippen sind nie auf echtem Windows/VMware gelaufen.** Entwickelt per Cross-Compile
  unter Linux. Getestet ist nur die plattformunabhängige Logik (`go test`). Erster echter Test steht aus.
- 2026-12-18: Entwicklung jetzt direkt unter Windows (Go 1.26 per Scoop). Erster Praxisversuch mit vSphere-Webkonsole
  in Edge: nichts getippt, weil das Browserfenster nicht als Ziel erkannt wurde → Hotkey-Fenster ist jetzt Ziel.
  Danach **erster erfolgreicher Praxistest**: vSphere-Webkonsole (WebMKS) in Edge, Scancodes kommen an, `delay=12`,
  Hotkey vom Benutzer auf `ctrl+shift+f12` gelegt (Scroll Lock wird sonst überall geschluckt), danach auf `alt+f12`
  (Strg+Shift kann im Windows-Gast das Layout umschalten). **VNC funktioniert ebenfalls.**
  Danach Menü-Maske (Dummy-Taste) und Icon eingebaut – **`alt+f12` und Icon funktionieren** (vom Benutzer bestätigt).
  Offen: VMware Workstation/VMRC, noVNC. Offene Punkte stehen in `TODO.md`.

## Repository
Öffentlich auf GitHub: https://github.com/Kilowatt-W/paste-as-keys (Branch `main`, seit 2026-12-18). Lizenz: MIT
(`LICENSE`, seit 2026-12-18, liegt ab v1.8.1 auch im Release-ZIP). Vor dem ersten Push wurde ein interner Host-Name per `filter-branch` aus der Historie entfernt –
**keine internen Namen, Fenstertitel oder IPs in Code, Tests oder Doku übernehmen.**
Releases: GitHub-Release je Version (Tag `vX.Y.Z`, Assets = ZIP + `.sha256` aus `release.cmd`), erstes Release v1.8.0 am 2026-12-18.
Ablauf: Version heben → committen → `release.cmd` (exe aus sauberem Commit, `vcs.modified=false`) → `git tag -a vX.Y.Z` + push →
`gh release create vX.Y.Z dist\paste-as-keys-X.Y.Z.zip dist\paste-as-keys-X.Y.Z.zip.sha256`. Release-Notes Englisch + kurzer deutscher Teil.

**Kopie nach kw-releases (ab 2027-01-01):** `.github/workflows/copy-release.yml` kopiert jedes veröffentlichte Release (ZIP + `.sha256` + Notes)
1:1 nach `Kilowatt-W/kw-releases` (Tag dort `paste-as-keys-vX.Y.Z`, nicht „Latest“, damit openBOOX Latest bleibt) – ohne Neubau, gleiche Dateien.
Auslöser: normaler Ablauf oben (`gh release create …`) oder manuell in GitHub Actions („Run workflow“, Tag z. B. `v1.8.0`, auch zum Nachholen).
Braucht das Repo-Secret `RELEASE_TOKEN` (Contents-Schreibrecht auf kw-releases). Gleiches Muster wie openBOOX: Quellcode im eigenen Repo, öffentliche Downloads in kw-releases.

**Update-Check (ab v1.9.0):** `update.go` (plattformunabhängig, getestet: Tag-Filter `paste-as-keys-v`, Semver-Vergleich, Link-Validierung auf
`github.com/Kilowatt-W/kw-releases/`) und `update_windows.go` (WinHTTP, Systemproxy, 30 s nach Start + alle 24 h, Tray-Menüpunkt, `updatecheck=0|1`).
Bewusst **nicht** `/releases/latest` (dort liegt openBOOX). Bei Tag-Schema-Änderung im Workflow beides anpassen. Nie Token/Secrets ins Binary.

## Dateien
| Datei | Inhalt |
|---|---|
| `main.go` | Einstieg, Low-Level-Tastatur-Hook (Hotkey), Single-Instance, Message-Loop (Strg+Enter, Strg+A) |
| `gui.go` | Fenster, Controls, Layout (DPI-skaliert), `wndProc`, Zwischenablage→Editor, `startSend` |
| `tray.go` | Tray-Icon (`Shell_NotifyIconW`, NOTIFYICONDATAW 976 Bytes x64), Tooltip/Benachrichtigung, Kontextmenü, `quit` |
| `update.go`, `update_windows.go` | Update-Check (Logik + Tests / WinHTTP, Tray-Anbindung) |
| `typing.go` | `typeFlow` (auf Fokus warten, tippen, Esc-Abbruch), `pressStep`, Ziel-Fenster-Erkennung (`allowed`) |
| `winapi.go` | alle DLL-Procs, `SendInput`-Wrapper, Clipboard (CF_UNICODETEXT), Vordergrundfenster, Hilfsfunktionen |
| `text.go` | **plattformunabhängig**: `cleanText`, `toLatin1`, DE/US-Tastentabellen, `planText` (Text → Tastenplan) |
| `config.go` | **plattformunabhängig**: `options`, `config`, ini-Parser, Hotkey-Parser |
| `markup.go` | **plattformunabhängig**: `stripMarkup` (Erkennung HTML vs. Markdown), `stripHTML`, `stripMarkdown`; Tests in `markup_test.go` |
| `state.go` | **plattformunabhängig**: Fensterauswahl merken (`statePath`, `formatState`, `parseState`, `loadState`, `saveState` atomar); Tests in `state_test.go` |
| `text_test.go` | Unit-Tests (laufen auf jedem OS: `go test ./...`) |
| `winres/winres.json` + `rsrc_windows_*.syso` | Manifest (Common Controls v6, DPI „system"), Versionsinfo, Icon `APP`; erzeugt mit `go-winres make` |
| `winres/make-icon.ps1` → `icon.ico`, `icon.png` | Icon per Skript gezeichnet (System.Drawing): Tastenkappe + Klemmbrett-Clip + `>_`, 16–256 px; danach `go-winres make` |
| `build.cmd` | Build unter Windows (go-winres, vet, test, build) |
| `release.cmd` | Release: ruft `build.cmd`, erzeugt `dist\paste-as-keys-<Version>.zip` (exe, ini, `LIESMICH.txt`) + `.sha256`; Version aus `winres.json` |
| `version.go` | `appVersion`, `appCopyright` (Tray). **Version heben = `version.go` + `winres/winres.json`**; `version_test.go` schlägt fehl, wenn sie auseinanderlaufen |
| `i18n.go` | **plattformunabhängig**: alle sichtbaren Texte DE/EN (`texts[msgID]`, `tr(id)`), `pickLang`; `i18n_test.go` prüft Vollständigkeit und gleiche Platzhalter. **Neuer UI-Text = neue msgID mit beiden Sprachen** |
| `README.md` / `README.de.md` | GitHub-Readme Englisch / Deutsch |
| `README.txt` / `LIESMICH.txt` | Anwender-Anleitung Englisch / Deutsch (im Release-ZIP) |

| `.gitattributes` | `*.cmd` immer CRLF (cmd verträgt LF bei `goto`/Labels schlecht), Binärdateien als binary |

## Build
Windows: `build.cmd` (installiert bei Bedarf `go-winres`, erzeugt `.syso`, testet, baut).
Release: `release.cmd` → `dist\paste-as-keys-<Version>.zip` + `.sha256` (tar.exe/certutil, Bordmittel ab Win10). Version vorher in `winres/winres.json` heben.
Hinweis: Skripte rufen andere Skripte mit vollem Pfad (`"%~dp0build.cmd"`), weil `NoDefaultCurrentDirectoryInExePath=1` gesetzt sein kann.
Manuell: `go-winres make` → `go build -trimpath -ldflags "-H=windowsgui -s -w" -o paste-as-keys.exe .`
Cross-Compile unter Linux/macOS: zusätzlich `GOOS=windows GOARCH=amd64 CGO_ENABLED=0`.
Die `.syso`-Dateien liegen bewusst im Repo, damit `go build` auch ohne `go-winres` das Manifest einbindet.
Hinweis: `go vet` meldet 3× „possible misuse of unsafe.Pointer" (Win32-Zeiger) – bekannt, harmlos.

## Architektur-Eckpunkte
- **Ein UI-Thread** (`runtime.LockOSThread` in `main`) besitzt Fenster, Hook und Message-Loop. Hook-Callback muss schnell
  sein (LL-Hook-Timeout) → macht nur `PostMessage(wmShowEditor)` bzw. `go directPaste()`.
- Tippen läuft in einer Goroutine (`typeFlow`), Statusanzeige per `SetWindowText` von dort (SendMessage über Thread-Grenzen, UI-Thread pumpt).
- Eigene Eingaben (`SendInput`) tragen `LLKHF_INJECTED` und werden im Hook ignoriert.
- Zwischenablage wird nur neu geladen, wenn sich `GetClipboardSequenceNumber` geändert hat (Bearbeitung im Fenster bleibt erhalten); Button „neu laden" erzwingt.
- **Fensterhintergrund:** Hauptfenster ohne `WS_CLIPCHILDREN`, und `wndProc` beantwortet `WM_ERASEBKGND`/`WM_PRINTCLIENT`/`WM_CTLCOLORSTATIC`/`WM_CTLCOLORBTN`
  mit `COLOR_BTNFACE`. Beides nötig, sonst sind die Gruppenboxen (Common Controls v6) innen weiß (per Pixelmessung geprüft, 2026-12-18).

## Entscheidungen (und warum)
- **Scancodes statt Unicode-Events:** VMware/VNC ignorieren `KEYEVENTF_UNICODE` meist. Unicode nur als Fallback für Zeichen, die im Layout fehlen.
- **Eigene Layout-Tabellen (DE, US) statt `LoadKeyboardLayout`/`VkKeyScanEx`:** unabhängig vom Host-Layout, keine Nebenwirkung auf die Sprachleiste des Users.
  Gewählt wird das Layout **im Gast**. DE: AltGr = RAlt (E0 38), tote Tasten `^ ´ `` bekommen ein Leerzeichen, Akzentbuchstaben (é è â …) über tote Taste + Basis.
- **Hotkey Scroll Lock (nicht Strg+Alt+…):** Strg+Alt ist in VMware Workstation der Cursor-Release; Strg+Shift schaltet in Windows-Gästen das Layout um.
  Per ini änderbar (`hotkey=ctrl+shift+f12`). Aktuell vom Benutzer gewählt: `alt+f12`.
- **Menü-Maske (`menumask=1`, Standard):** Bei Hotkeys mit Alt/Win schickt der Hook im Moment des Abfangens eine
  unbelegte Taste (VK E8, ohne Scancode) ab. Sonst sieht Windows ein allein losgelassenes Alt und aktiviert das Menü
  des Fensters mit Fokus (Browser, eigenes Editor-Fenster), bzw. Win öffnet das Startmenü. Gleicher Trick wie
  AutoHotkey. Grenze: Der **Gast** bekommt Alt weiterhin allein zu sehen (VMware/VNC leiten Scancodes weiter, VK E8 nicht).
- **„ISO-8859-1" bedeutet Zeichenreduktion, keine Byte-Kodierung:** Getippt werden Tasten, den Zeichensatz bestimmt die Locale der VM.
  ISO ersetzt Nicht-Latin-1-Zeichen („ “ → `"`, – → `-`, € → `EUR`, … → `...`, Rest `?`).
- **Klartext:** gelesen wird nur `CF_UNICODETEXT`; zusätzlich `cleanText` (Zero-Width, Soft-Hyphen, BOM, NBSP→Space, Steuerzeichen raus, Zeilenenden vereinheitlicht).
- **Markdown/HTML entfernen nur per Button, nie automatisch:** In Shell-Skripten wäre `# Kommentar` sonst eine „Überschrift". Codeblöcke (``` / ~~~) bleiben
  Zeichen für Zeichen erhalten, Inline-Code verliert nur die Backticks. `\\` ist kein Escape (UNC-Pfade). HTML gilt ab zwei bekannten Tags;
  `<pre>` behält Leerzeichen, `<script>`/`<style>`/`<head>` fliegen samt Inhalt raus, Entities werden dekodiert.
- **Zielerkennung:** (a) das Fenster, in dem zuletzt der Hotkey gedrückt wurde (`target`, seit 2026-12-18), oder
  (b) Prozessname (Glob, z. B. `vncviewer*.exe`) bzw. Titelteil (`vmware`, `vnc`, `novnc`); `match=*` = überall.
  Das eigene Fenster ist nie Ziel. Grund für (a): Die vSphere-Webkonsole im Browser hat als Titel nur den VM-Namen
  (z. B. „srv-test01 … – Microsoft Edge") und wurde von (b) nie erkannt. Folge: Der Hotkey wirkt jetzt in
  **jedem** Fenster (Scroll Lock wird dort geschluckt). Bei Browsern ist das Ziel das ganze Fenster, nicht der Tab.
- **Zweiter Start = Fenster zeigen** (nicht beenden), Beenden nur über Button/Task-Manager.

## Bekannte Schwächen / Ideen (Backlog)
1. **Echter Praxistest** mit VMware Workstation, VMRC, VNC-Viewern (RealVNC, TightVNC, TigerVNC), noVNC im Browser; `delay` ggf. anpassen.
2. ~~Status nur im Taskleisten-Tooltip~~ → erledigt in v1.3 (Tray-Icon). Overlay optional.
3. Weitere Layouts (CH-DE, UK, FR) – Tabellen in `text.go` sind klein und leicht erweiterbar.
4. ~~Auswahl wird nicht persistiert~~ → erledigt in v1.5 (`state.ini` in %APPDATA%).
5. Unsigniert + globaler Tastatur-Hook → Defender/EDR kann anschlagen. Ggf. signieren oder Ausnahme eintragen.
6. ~~Benutzer tippt dazwischen~~ → erledigt in v1.6: Hook erkennt echte (nicht injizierte) Tasten nur während der Tipp-Schleife
   (`typingNow`), bricht ab und verschluckt die Taste. Modifikatoren ausgenommen (AltGr erzeugt evtl. ein unechtes LCtrl). Kein `BlockInput`, keine Admin-Rechte.
7. ~~Kein Fortschrittsanzeiger~~ → erledigt in v1.3 (Prozent in Tooltip/Titel).

## Entstehung
Anfrage: „Kleines Copy-and-Paste-Tool, das Text auch in VMware-Konsole/VNC einfügen kann – nur tippen, wenn der Fokus im Konsolenfenster ist."
Stufen: (1) AutoHotkey-v2-Skript → (2) Go-exe mit Hook + Scroll Lock → (3) v1.1: Editor-Fenster, Klartext-Bereinigung,
Layout DE/EN, UTF-8/ISO. Entwicklungsumgebung war ein Linux-Container (Cross-Compile), daher Punkt 1 im Backlog.
