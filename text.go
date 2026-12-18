package main

import (
	"strings"
	"unicode"
	"unicode/utf16"
)

// ---------------------------------------------------------------- Bereinigung

// cleanText macht aus dem Clipboard-Inhalt robusten Klartext: einheitliche Zeilenenden,
// keine unsichtbaren Zeichen, Sonderleerzeichen -> Leerzeichen, keine Steuerzeichen (ausser Tab/LF).
func cleanText(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch {
		case r == '\n' || r == '\t':
			b.WriteRune(r)
		case r == 0x2028 || r == 0x2029 || r == 0x0B || r == 0x0C || r == 0x85:
			b.WriteByte('\n')
		case r < 0x20 || r == 0x7F || (r >= 0x80 && r <= 0x9F):
			// Steuerzeichen verwerfen
		case r == 0xA0 || r == 0x202F || r == 0x3000 || (r >= 0x2000 && r <= 0x200A):
			b.WriteByte(' ')
		case r == 0xAD || (r >= 0x200B && r <= 0x200F) || (r >= 0x202A && r <= 0x202E) ||
			r == 0x2060 || r == 0xFEFF:
			// unsichtbare Zeichen (Soft-Hyphen, Zero-Width, Bidi, BOM) verwerfen
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// prepare wendet die im Fenster gewaehlten Optionen auf den Text an.
func prepare(text string, o options) string {
	text = cleanText(text)
	if o.trimNL {
		text = strings.TrimRight(text, "\n")
	}
	if o.iso {
		text = toLatin1(text)
	}
	return text
}

var translit = buildTranslit()

func buildTranslit() map[rune]string {
	m := map[rune]string{}
	add := func(to, from string) {
		for _, r := range from {
			m[r] = to
		}
	}
	add("'", "‘’‚‛′`´")
	add("\"", "“”„‟″")
	add("-", "‐‑‒–—―−")
	add("...", "…")
	add("*", "•◦▪‣·")
	add("EUR", "€")
	add("->", "→⇒➔➜")
	add("<-", "←⇐")
	add("<=", "≤")
	add(">=", "≥")
	add("!=", "≠")
	add("~", "≈∼")
	add("(TM)", "™")
	add("OE", "Œ")
	add("oe", "œ")
	add("a", "āăąǎ")
	add("A", "ĀĂĄǍ")
	add("c", "ćĉċč")
	add("C", "ĆĈĊČ")
	add("d", "ďđ")
	add("D", "ĎĐ")
	add("e", "ēĕėęě")
	add("E", "ĒĔĖĘĚ")
	add("g", "ĝğġģ")
	add("G", "ĜĞĠĢ")
	add("h", "ĥħ")
	add("H", "ĤĦ")
	add("i", "ĩīĭįı")
	add("I", "ĨĪĬĮİ")
	add("j", "ĵ")
	add("J", "Ĵ")
	add("k", "ķ")
	add("K", "Ķ")
	add("l", "ĺļľŀł")
	add("L", "ĹĻĽĿŁ")
	add("n", "ńņňŉ")
	add("N", "ŃŅŇ")
	add("o", "ōŏő")
	add("O", "ŌŎŐ")
	add("r", "ŕŗř")
	add("R", "ŔŖŘ")
	add("s", "śŝşš")
	add("S", "ŚŜŞŠ")
	add("t", "ţťŧ")
	add("T", "ŢŤŦ")
	add("u", "ũūŭůűų")
	add("U", "ŨŪŬŮŰŲ")
	add("w", "ŵ")
	add("W", "Ŵ")
	add("y", "ŷ")
	add("Y", "ŶŸ")
	add("z", "źżž")
	add("Z", "ŹŻŽ")
	return m
}

// toLatin1 reduziert Text auf ISO-8859-1: bekannte Zeichen werden sinnvoll ersetzt, Rest -> '?'.
func toLatin1(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r <= 0xFF {
			b.WriteRune(r)
		} else if t, ok := translit[r]; ok {
			b.WriteString(t)
		} else {
			b.WriteByte('?')
		}
	}
	return b.String()
}

// ---------------------------------------------------------------- Tastaturlayouts

// Wir kennen Layouts selbst (Scancode je Zeichen) und sind damit unabhaengig vom Host-Layout.

type keyDef struct {
	sc    uint16
	shift bool
	altgr bool
}

type layoutT struct {
	keys map[rune]keyDef
	dead map[rune]bool    // Zeichen, die als Tote Taste ein Leerzeichen brauchen
	acc  map[rune][2]rune // zusammengesetzte Zeichen: {tote Taste, Basisbuchstabe}
}

type keyRow struct {
	sc      uint16
	n, s, a rune // normal, Shift, AltGr (0 = keins)
}

func scRange(from uint16, n int) []uint16 {
	r := make([]uint16, n)
	for i := range r {
		r[i] = from + uint16(i)
	}
	return r
}

func letterRows(scs []uint16, chars string) []keyRow {
	var rows []keyRow
	for i, c := range []rune(chars) {
		rows = append(rows, keyRow{scs[i], c, unicode.ToUpper(c), 0})
	}
	return rows
}

func buildLayout(rows []keyRow, dead string) *layoutT {
	l := &layoutT{keys: map[rune]keyDef{}, dead: map[rune]bool{}, acc: map[rune][2]rune{}}
	for _, d := range dead {
		l.dead[d] = true
	}
	for _, r := range rows {
		if r.n != 0 {
			l.keys[r.n] = keyDef{sc: r.sc}
		}
		if r.s != 0 {
			l.keys[r.s] = keyDef{sc: r.sc, shift: true}
		}
		if r.a != 0 {
			l.keys[r.a] = keyDef{sc: r.sc, altgr: true}
		}
	}
	return l
}

var layoutUS = func() *layoutT {
	rows := []keyRow{
		{0x29, '`', '~', 0}, {0x02, '1', '!', 0}, {0x03, '2', '@', 0}, {0x04, '3', '#', 0},
		{0x05, '4', '$', 0}, {0x06, '5', '%', 0}, {0x07, '6', '^', 0}, {0x08, '7', '&', 0},
		{0x09, '8', '*', 0}, {0x0A, '9', '(', 0}, {0x0B, '0', ')', 0}, {0x0C, '-', '_', 0},
		{0x0D, '=', '+', 0}, {0x1A, '[', '{', 0}, {0x1B, ']', '}', 0}, {0x27, ';', ':', 0},
		{0x28, '\'', '"', 0}, {0x2B, '\\', '|', 0}, {0x33, ',', '<', 0}, {0x34, '.', '>', 0},
		{0x35, '/', '?', 0},
	}
	rows = append(rows, letterRows(scRange(0x10, 10), "qwertyuiop")...)
	rows = append(rows, letterRows(scRange(0x1E, 9), "asdfghjkl")...)
	rows = append(rows, letterRows(scRange(0x2C, 7), "zxcvbnm")...)
	return buildLayout(rows, "")
}()

var layoutDE = func() *layoutT {
	rows := []keyRow{
		{0x29, '^', '°', 0}, {0x02, '1', '!', 0}, {0x03, '2', '"', '²'}, {0x04, '3', '§', '³'},
		{0x05, '4', '$', 0}, {0x06, '5', '%', 0}, {0x07, '6', '&', 0}, {0x08, '7', '/', '{'},
		{0x09, '8', '(', '['}, {0x0A, '9', ')', ']'}, {0x0B, '0', '=', '}'}, {0x0C, 'ß', '?', '\\'},
		{0x0D, '´', '`', 0}, {0x1A, 'ü', 'Ü', 0}, {0x1B, '+', '*', '~'}, {0x27, 'ö', 'Ö', 0},
		{0x28, 'ä', 'Ä', 0}, {0x2B, '#', '\'', 0}, {0x56, '<', '>', '|'}, {0x33, ',', ';', 0},
		{0x34, '.', ':', 0}, {0x35, '-', '_', 0},
		{0x10, 0, 0, '@'}, {0x12, 0, 0, '€'}, {0x32, 0, 0, 'µ'},
	}
	rows = append(rows, letterRows(scRange(0x10, 10), "qwertzuiop")...)
	rows = append(rows, letterRows(scRange(0x1E, 9), "asdfghjkl")...)
	rows = append(rows, letterRows(scRange(0x2C, 7), "yxcvbnm")...)
	l := buildLayout(rows, "^´`")

	// Akzentbuchstaben ueber Tote Tasten: Akzent, dann Basisbuchstabe
	for _, g := range []struct {
		dead    rune
		low, up string
	}{
		{'´', "áéíóú", "ÁÉÍÓÚ"},
		{'`', "àèìòù", "ÀÈÌÒÙ"},
		{'^', "âêîôû", "ÂÊÎÔÛ"},
	} {
		for i, r := range []rune(g.low) {
			l.acc[r] = [2]rune{g.dead, rune("aeiou"[i])}
		}
		for i, r := range []rune(g.up) {
			l.acc[r] = [2]rune{g.dead, rune("AEIOU"[i])}
		}
	}
	return l
}()

func layoutFor(name string) *layoutT {
	if name == "us" {
		return layoutUS
	}
	return layoutDE
}

// ---------------------------------------------------------------- Tastenplan

const (
	scEnter = 0x1C
	scTab   = 0x0F
	scSpace = 0x39
)

// step ist ein Tastendruck (Scancode, evtl. mit Shift/AltGr) oder, wenn sc == 0, ein Unicode-Zeichen.
type step struct {
	sc      uint16
	shift   bool
	altgr   bool
	unicode uint16
}

// planText wandelt Text in Tastendruecke fuer das Layout. fallback zaehlt Zeichen,
// die im Layout fehlen (diese werden als Unicode-Ereignis geschickt - klappt nicht in jeder Konsole).
func planText(text string, lay *layoutT) (steps []step, fallback int) {
	key := func(kd keyDef) step { return step{sc: kd.sc, shift: kd.shift, altgr: kd.altgr} }
	for _, r := range text {
		switch r {
		case '\n':
			steps = append(steps, step{sc: scEnter})
		case '\t':
			steps = append(steps, step{sc: scTab})
		case ' ':
			steps = append(steps, step{sc: scSpace})
		default:
			if kd, ok := lay.keys[r]; ok {
				steps = append(steps, key(kd))
				if lay.dead[r] {
					steps = append(steps, step{sc: scSpace}) // Tote Taste "aufloesen"
				}
			} else if ac, ok := lay.acc[r]; ok {
				steps = append(steps, key(lay.keys[ac[0]]), key(lay.keys[ac[1]]))
			} else {
				for _, u := range utf16.Encode([]rune{r}) {
					steps = append(steps, step{unicode: u})
				}
				fallback++
			}
		}
	}
	return steps, fallback
}
