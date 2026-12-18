package main

// Merkt sich die im Fenster gewaehlten Optionen (Layout, Zeichensatz, Zeilenumbrueche) ueber
// Programmende hinaus. Datei: %APPDATA%\Paste-as-Keys\state.ini - bewusst nicht die
// paste-as-keys.ini neben der exe: die bleibt handgepflegte Vorlage, und der exe-Ordner kann
// schreibgeschuetzt sein. Reihenfolge beim Start: eingebaute Defaults -> paste-as-keys.ini -> state.ini.
// Plattformunabhaengig (os.UserConfigDir), Tests laufen auf jedem OS.

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const stateDirName = "Paste-as-Keys"

// statePath liefert den Pfad der State-Datei ("" wenn kein Konfig-Verzeichnis ermittelbar).
func statePath() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		return ""
	}
	return filepath.Join(dir, stateDirName, "state.ini")
}

// formatState erzeugt den Dateiinhalt.
func formatState(o options) string {
	enc := "utf8"
	if o.iso {
		enc = "iso"
	}
	trim := "0"
	if o.trimNL {
		trim = "1"
	}
	return fmt.Sprintf("# Paste-as-Keys: zuletzt im Fenster gewaehlte Optionen (automatisch geschrieben).\n"+
		"# Loeschen = wieder die Startwerte aus paste-as-keys.ini. Abschalten: remember=0 in der ini.\n"+
		"layout=%s\nencoding=%s\ntrim=%s\n", o.layout, enc, trim)
}

// parseState uebernimmt bekannte, gueltige Werte in o; Unbekanntes wird ignoriert.
func parseState(text string, o *options) {
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || line[0] == '#' || line[0] == ';' {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k, v = strings.ToLower(strings.TrimSpace(k)), strings.ToLower(strings.TrimSpace(v))
		switch k {
		case "layout":
			if v == "de" || v == "us" {
				o.layout = v
			}
		case "encoding":
			switch v {
			case "utf8":
				o.iso = false
			case "iso":
				o.iso = true
			}
		case "trim":
			if b, ok := parseBool(v); ok {
				o.trimNL = b
			}
		}
	}
}

// loadState liest die State-Datei in cfg.opts (nur wenn remember=1).
func loadState() {
	if !cfg.remember {
		return
	}
	p := statePath()
	if p == "" {
		return
	}
	if b, err := os.ReadFile(p); err == nil {
		parseState(string(b), &cfg.opts)
	}
}

// saveState schreibt die Optionen atomar (temporaere Datei + Umbenennen).
// Unveraenderte Werte werden nicht erneut geschrieben.
func saveState(o options) error {
	if !cfg.remember {
		return nil
	}
	p := statePath()
	if p == "" {
		return nil
	}
	data := formatState(o)
	if old, err := os.ReadFile(p); err == nil && string(old) == data {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, []byte(data), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}
