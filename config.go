package main

import (
	"bufio"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// options sind die im Fenster waehlbaren Einstellungen.
type options struct {
	layout string // "de" | "us" : Tastaturlayout im Gast
	iso    bool   // true: auf ISO-8859-1 (Latin-1) reduzieren, sonst UTF-8 unveraendert
	trimNL bool   // abschliessende Zeilenumbrueche entfernen
}

type config struct {
	ctrl, shift, alt, win bool
	vk                    uint32
	hotkeyText            string
	delay                 time.Duration
	exes                  []string // Glob-Muster auf den Exe-Namen
	titles                []string // Teilstrings im Fenstertitel (klein geschrieben)
	everywhere            bool
	opts                  options
	editor                bool // Hotkey oeffnet das Editor-Fenster (sonst direkt tippen)
	showOnStart           bool
	menuMask              bool   // bei Alt/Win-Hotkey Dummy-Taste senden (kein Alt-Menue/Startmenue)
	notify                bool   // Windows-Benachrichtigung, wenn das Tippen endet
	remember              bool   // Fensterauswahl in %APPDATA%\Paste-as-Keys\state.ini merken
	updateCheck           bool   // taeglich bei GitHub nach neuer Version fragen (einziger Netzwerkzugriff)
	abortOnKey            bool   // echter Tastendruck waehrend des Tippens bricht ab (und wird verschluckt)
	language              string // Oberflaechensprache: auto (Windows), de, en
}

var cfg = config{
	vk:         0x91, // Scroll Lock
	hotkeyText: "Scroll Lock",
	delay:      12 * time.Millisecond,
	exes: []string{
		"vmware.exe", "vmplayer.exe", "vmrc.exe", "vmware-remotemks.exe",
		"vncviewer*.exe", "tvnviewer.exe", "ultravnc*.exe",
	},
	titles:      []string{"vmware", "novnc", "vnc"},
	opts:        options{layout: "de", trimNL: true},
	editor:      true,
	showOnStart: true,
	menuMask:    true,
	notify:      true,
	remember:    true,
	abortOnKey:  true,
	updateCheck: true,
}

// matches prueft Prozessname (Glob) und Fenstertitel (Teilstring) gegen die konfigurierten Ziele.
// exe und title werden klein geschrieben erwartet.
func (c *config) matches(exe, title string) bool {
	if c.everywhere {
		return true
	}
	for _, p := range c.exes {
		if ok, _ := path.Match(p, exe); ok {
			return true
		}
	}
	for _, t := range c.titles {
		if strings.Contains(title, t) {
			return true
		}
	}
	return false
}

// isModifierVK: Shift/Strg/Alt/Win (generisch und links/rechts) sowie Feststell-/Num-/Rollen-Taste.
// Solche Tasten loesen keinen Abbruch des Tippens aus.
func isModifierVK(vk uint32) bool {
	switch vk {
	case 0x10, 0x11, 0x12, // Shift, Ctrl, Alt
		0xA0, 0xA1, 0xA2, 0xA3, 0xA4, 0xA5, // L/R Shift, Ctrl, Alt
		0x5B, 0x5C, // LWin, RWin
		0x14, 0x90, 0x91: // CapsLock, NumLock, ScrollLock
		return true
	}
	return false
}

var keyNames = map[string]uint32{
	"insert": 0x2D, "delete": 0x2E, "home": 0x24, "end": 0x23, "pageup": 0x21,
	"pagedown": 0x22, "pause": 0x13, "scrolllock": 0x91, "printscreen": 0x2C, "space": 0x20,
}

func parseHotkey(s string) bool {
	var c config
	vk := uint32(0)
	for _, p := range strings.Split(strings.ToLower(strings.ReplaceAll(s, " ", "")), "+") {
		switch {
		case p == "ctrl" || p == "strg":
			c.ctrl = true
		case p == "shift":
			c.shift = true
		case p == "alt":
			c.alt = true
		case p == "win":
			c.win = true
		case len(p) == 1 && ((p[0] >= 'a' && p[0] <= 'z') || (p[0] >= '0' && p[0] <= '9')):
			vk = uint32(strings.ToUpper(p)[0])
		case len(p) >= 2 && p[0] == 'f':
			n, err := strconv.Atoi(p[1:])
			if err != nil || n < 1 || n > 24 {
				return false
			}
			vk = uint32(0x70 + n - 1)
		default:
			v, ok := keyNames[p]
			if !ok {
				return false
			}
			vk = v
		}
	}
	if vk == 0 {
		return false
	}
	cfg.ctrl, cfg.shift, cfg.alt, cfg.win, cfg.vk = c.ctrl, c.shift, c.alt, c.win, vk
	cfg.hotkeyText = s
	return true
}

func parseBool(v string) (val, ok bool) {
	switch strings.ToLower(v) {
	case "1", "true", "ja", "yes", "an", "on":
		return true, true
	case "0", "false", "nein", "no", "aus", "off":
		return false, true
	}
	return false, false
}

func loadConfig() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	f, err := os.Open(filepath.Join(filepath.Dir(exe), "paste-as-keys.ini"))
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || line[0] == '#' || line[0] == ';' {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k, v = strings.ToLower(strings.TrimSpace(k)), strings.TrimSpace(v)
		switch k {
		case "hotkey":
			parseHotkey(v)
		case "delay":
			if n, err := strconv.Atoi(v); err == nil && n >= 1 && n <= 500 {
				cfg.delay = time.Duration(n) * time.Millisecond
			}
		case "layout":
			switch strings.ToLower(v) {
			case "de", "deutsch":
				cfg.opts.layout = "de"
			case "us", "en", "englisch":
				cfg.opts.layout = "us"
			}
		case "encoding", "zeichensatz":
			switch strings.ToLower(v) {
			case "utf8", "utf-8":
				cfg.opts.iso = false
			case "iso", "latin1", "iso-8859-1", "iso8859-1":
				cfg.opts.iso = true
			}
		case "trim":
			if b, ok := parseBool(v); ok {
				cfg.opts.trimNL = b
			}
		case "editor":
			if b, ok := parseBool(v); ok {
				cfg.editor = b
			}
		case "language", "sprache":
			cfg.language = v
		case "abortonkey":
			if b, ok := parseBool(v); ok {
				cfg.abortOnKey = b
			}
		case "remember":
			if b, ok := parseBool(v); ok {
				cfg.remember = b
			}
		case "notify":
			if b, ok := parseBool(v); ok {
				cfg.notify = b
			}
		case "updatecheck":
			if b, ok := parseBool(v); ok {
				cfg.updateCheck = b
			}
		case "menumask":
			if b, ok := parseBool(v); ok {
				cfg.menuMask = b
			}
		case "showonstart":
			if b, ok := parseBool(v); ok {
				cfg.showOnStart = b
			}
		case "match":
			lv := strings.ToLower(v)
			switch {
			case lv == "*":
				cfg.everywhere = true
			case strings.HasSuffix(lv, ".exe"):
				cfg.exes = append(cfg.exes, lv)
			case lv != "":
				cfg.titles = append(cfg.titles, lv)
			}
		}
	}
}
