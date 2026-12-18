//go:build windows

package main

import (
	"fmt"
	"sync/atomic"
	"time"
	"unicode/utf8"
)

const captionBase = "Paste-as-Keys"

var busy int32

// target ist das Fenster, in dem zuletzt der Hotkey gedrueckt wurde (0 = keins).
// Geschrieben im Hook (UI-Thread), gelesen in typeFlow (Goroutine).
var target atomic.Uintptr

// allowed: Hotkey-Fenster oder ein per Prozessname/Titel konfiguriertes Ziel.
func (f fgInfo) allowed() bool {
	if f.hwnd == 0 || f.hwnd == hMain { // das eigene Fenster ist nie ein Ziel
		return false
	}
	if t := target.Load(); t != 0 && f.hwnd == t {
		return true
	}
	return cfg.matches(f.exe, f.title)
}

// targetHint liefert " - Ziel: <Fenstertitel>" fuer die Titelleiste, sonst "".
func targetHint() string {
	t := target.Load()
	if t == 0 {
		return ""
	}
	if r, _, _ := pIsWindow.Call(t); r == 0 { // Ziel-Fenster wurde inzwischen geschlossen
		target.CompareAndSwap(t, 0)
		return ""
	}
	title := []rune(getText(t))
	if len(title) > 60 {
		title = append(title[:57], []rune("...")...)
	}
	return " - Ziel: " + string(title)
}

// pressStep sendet einen Tastendruck samt Modifikatoren.
func pressStep(s step, d time.Duration) {
	if s.sc == 0 {
		sendUnicode(s.unicode)
		time.Sleep(d)
		return
	}
	type mod struct {
		sc  uint16
		ext bool
	}
	var mods []mod
	if s.shift {
		mods = append(mods, mod{0x2A, false}) // LShift
	}
	if s.altgr {
		mods = append(mods, mod{0x38, true}) // AltGr = RAlt (E0 38)
	}
	for _, m := range mods {
		sendScan(m.sc, m.ext, false)
	}
	if len(mods) > 0 {
		time.Sleep(d)
	}
	sendScan(s.sc, false, false)
	time.Sleep(d)
	sendScan(s.sc, false, true)
	for i := len(mods) - 1; i >= 0; i-- {
		sendScan(mods[i].sc, mods[i].ext, true)
	}
	time.Sleep(d)
}

// typeFlow wartet, bis ein Ziel-Fenster (VMware/VNC) den Fokus hat, und tippt dann den Text.
func typeFlow(text string, o options) {
	if !atomic.CompareAndSwapInt32(&busy, 0, 1) {
		setStatus("Es wird gerade getippt - bitte warten.")
		return
	}
	defer atomic.StoreInt32(&busy, 0)

	text = prepare(text, o)
	if text == "" {
		setCaption(captionBase + " - nichts zu tippen")
		setStatus("Nichts zu tippen (Text leer).")
		return
	}
	steps, fallback := planText(text, layoutFor(o.layout))

	setCaption(captionBase + " - wartet auf Ziel-Fenster (Esc = Abbruch)")
	waitUntil(func() bool { return !down(vkEscape) }, time.Second)
	deadline := time.Now().Add(60 * time.Second)
	for !foreground().allowed() {
		if down(vkEscape) {
			setCaption(captionBase + " - abgebrochen")
			return
		}
		if time.Now().After(deadline) {
			setCaption(captionBase + " - Zeitueberschreitung: kein Ziel-Fenster")
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	// Hotkey und Modifikatoren muessen losgelassen sein, Fokus soll sich setzen
	waitUntil(func() bool {
		return !(down(vkControl) || down(vkShift) || down(vkAlt) || down(vkLWin) || down(vkRWin) || down(int(cfg.vk)))
	}, 3*time.Second)
	time.Sleep(250 * time.Millisecond)
	if !foreground().allowed() {
		setCaption(captionBase + " - Fokus verloren, nichts getippt")
		return
	}

	setCaption(captionBase + " - tippt ... (Esc = Abbruch)")
	aborted := false
	for _, s := range steps {
		if down(vkEscape) {
			aborted = true
			break
		}
		pressStep(s, cfg.delay)
	}

	switch {
	case aborted:
		setCaption(captionBase + " - abgebrochen")
	case fallback > 0:
		setCaption(fmt.Sprintf("%s - fertig (%d Zeichen nicht im Layout, Unicode-Fallback)", captionBase, fallback))
	default:
		setCaption(fmt.Sprintf("%s - fertig (%d Zeichen)", captionBase, utf8.RuneCountInString(text)))
	}
}
