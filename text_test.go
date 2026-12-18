package main

import "testing"

func TestCleanText(t *testing.T) {
	in := "a\u00A0b\u200Bc\r\nd\re\u0007f\u00ADg\uFEFFh\ti"
	want := "a bc\nd\nef" + "gh\ti"
	if got := cleanText(in); got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestPrepare(t *testing.T) {
	o := options{iso: true, trimNL: true}
	got := prepare("\u201EHallo\u201C \u2013 5 \u20AC \u2026\n\n", o)
	want := "\"Hallo\" - 5 EUR ..."
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	if got := prepare("ä ö ü ß \u4E2D", options{iso: true}); got != "ä ö ü ß ?" {
		t.Fatalf("latin1: %q", got)
	}
	if got := prepare("x\n\n", options{}); got != "x\n\n" {
		t.Fatalf("no trim: %q", got)
	}
	if got := prepare("→ ł", options{iso: false}); got != "→ ł" {
		t.Fatalf("utf8 unchanged: %q", got)
	}
}

func one(t *testing.T, lay *layoutT, s string) []step {
	t.Helper()
	st, _ := planText(s, lay)
	return st
}

func TestLayoutDE(t *testing.T) {
	cases := []struct {
		in   string
		want []step
	}{
		{"z", []step{{sc: 0x15}}}, // QWERTZ: z sitzt auf der US-Y-Position
		{"Y", []step{{sc: 0x2C, shift: true}}},
		{"@", []step{{sc: 0x10, altgr: true}}},
		{"€", []step{{sc: 0x12, altgr: true}}},
		{"|", []step{{sc: 0x56, altgr: true}}},
		{"ß", []step{{sc: 0x0C}}},
		{"?", []step{{sc: 0x0C, shift: true}}},
		{"\\", []step{{sc: 0x0C, altgr: true}}},
		{"ä", []step{{sc: 0x28}}},
		{"-", []step{{sc: 0x35}}},
		{"^", []step{{sc: 0x29}, {sc: scSpace}}},                        // tote Taste + Leerzeichen
		{"é", []step{{sc: 0x0D}, {sc: 0x12}}},                           // ´ + e
		{"È", []step{{sc: 0x0D, shift: true}, {sc: 0x12, shift: true}}}, // ` + E
	}
	for _, c := range cases {
		got := one(t, layoutDE, c.in)
		if len(got) != len(c.want) {
			t.Fatalf("%q: got %+v want %+v", c.in, got, c.want)
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Fatalf("%q[%d]: got %+v want %+v", c.in, i, got[i], c.want[i])
			}
		}
	}
}

func TestLayoutUS(t *testing.T) {
	if g := one(t, layoutUS, "z"); g[0].sc != 0x2C {
		t.Fatalf("z: %+v", g)
	}
	if g := one(t, layoutUS, "@"); g[0].sc != 0x03 || !g[0].shift {
		t.Fatalf("@: %+v", g)
	}
	if g := one(t, layoutUS, "`"); len(g) != 1 || g[0].sc != 0x29 {
		t.Fatalf("`: %+v", g) // im US-Layout keine tote Taste
	}
	st, fb := planText("ä", layoutUS)
	if fb != 1 || st[0].sc != 0 || st[0].unicode != 'ä' {
		t.Fatalf("fallback: %+v %d", st, fb)
	}
}

// Jedes ASCII-Zeichen muss in beiden Layouts tippbar sein (ohne Unicode-Fallback).
func TestASCIIComplete(t *testing.T) {
	for _, lay := range []*layoutT{layoutDE, layoutUS} {
		for r := rune(0x21); r < 0x7F; r++ {
			if _, fb := planText(string(r), lay); fb != 0 {
				t.Fatalf("%q fehlt im Layout", r)
			}
		}
	}
	// Deutsche Sonderzeichen im DE-Layout
	for _, r := range "äöüÄÖÜß€§°²³µ´áéíóúàèìòùâêîôûÁÉ" {
		if _, fb := planText(string(r), layoutDE); fb != 0 {
			t.Fatalf("%q fehlt im DE-Layout", r)
		}
	}
}

func TestHotkey(t *testing.T) {
	if !parseHotkey("Ctrl+Shift+F12") || !cfg.ctrl || !cfg.shift || cfg.alt || cfg.vk != 0x7B {
		t.Fatalf("hotkey: %+v", cfg)
	}
	if parseHotkey("ctrl+blub") {
		t.Fatal("ungueltiger Hotkey akzeptiert")
	}
}

func TestIsModifierVK(t *testing.T) {
	for _, vk := range []uint32{0x10, 0xA2, 0xA5, 0x5B, 0x14} { // Shift, LCtrl, RAlt(AltGr), LWin, CapsLock
		if !isModifierVK(vk) {
			t.Errorf("0x%X sollte Modifikator sein", vk)
		}
	}
	for _, vk := range []uint32{'A', 0x0D, 0x1B, 0x7B, 0x20} { // A, Enter, Esc, F12, Space
		if isModifierVK(vk) {
			t.Errorf("0x%X darf kein Modifikator sein (muss Abbruch ausloesen)", vk)
		}
	}
}

func TestMatches(t *testing.T) {
	c := cfg // Standardziele
	cases := []struct {
		exe, title string
		want       bool
	}{
		{"vmware.exe", "", true},
		{"vncviewer64.exe", "", true},
		{"msedge.exe", "esx01 - vmware esxi", true},
		{"msedge.exe", "srv-test01 und 15 weitere seiten - microsoft edge", false}, // nur per Hotkey-Ziel
		{"notepad.exe", "unbenannt - editor", false},
	}
	for _, k := range cases {
		if got := c.matches(k.exe, k.title); got != k.want {
			t.Errorf("matches(%q, %q) = %v, want %v", k.exe, k.title, got, k.want)
		}
	}
	c.everywhere = true
	if !c.matches("notepad.exe", "") {
		t.Error("match=* greift nicht")
	}
}
