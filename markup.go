package main

// Entfernen von Markdown- bzw. HTML-Auszeichnung, damit reiner Text getippt wird.
// Plattformunabhaengig (Tests laufen auf jedem OS). Wird nur auf Knopfdruck angewendet,
// nie automatisch: In Shell-Skripten sieht "# Kommentar" aus wie eine Markdown-Ueberschrift.

import (
	"html"
	"regexp"
	"strings"
)

// stripMarkup erkennt HTML oder Markdown und liefert den reinen Text samt Art ("HTML", "Markdown").
// kind ist "", wenn sich nichts geaendert hat.
func stripMarkup(s string) (out, kind string) {
	s = strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
	if looksLikeHTML(s) {
		out, kind = stripHTML(s), "HTML"
	} else {
		out, kind = stripMarkdown(s), "Markdown"
	}
	if out == s {
		return s, ""
	}
	return out, kind
}

// ---------------------------------------------------------------- HTML

var (
	reHTMLTag      = regexp.MustCompile(`(?i)</?(html|head|body|div|p|br|hr|span|a|b|i|u|em|strong|code|pre|ul|ol|li|table|thead|tbody|tr|td|th|h[1-6]|img|meta|link|script|style|blockquote|section|article|header|footer|nav|font|center|sup|sub|small|label|input|form|button|title)\b[^>]*>`)
	reHTMLComment  = regexp.MustCompile(`(?s)<!--.*?-->`)
	reHTMLDrop     = regexp.MustCompile(`(?is)<(script|style|head|title)\b[^>]*>.*?</(script|style|head|title)\s*>`)
	reHTMLPre      = regexp.MustCompile(`(?is)<pre\b[^>]*>(.*?)</pre\s*>`)
	reHTMLBr       = regexp.MustCompile(`(?i)<br\s*/?>`)
	reHTMLBlockEnd = regexp.MustCompile(`(?i)</(p|div|h[1-6]|table|ul|ol|blockquote|section|article|header|footer|nav|form)\s*>|<(hr|p|div|h[1-6]|table|ul|ol|blockquote)\b[^>]*>`)
	reHTMLLi       = regexp.MustCompile(`(?i)<li\b[^>]*>`)
	reHTMLCell     = regexp.MustCompile(`(?i)</t[dh]\s*>`)
	reHTMLRowEnd   = regexp.MustCompile(`(?i)</tr\s*>`) // Tabellenzeilen ohne Leerzeile dazwischen
	reHTMLAnyTag   = regexp.MustCompile(`(?s)<[a-zA-Z!/][^>]*>`)
	reSpaces       = regexp.MustCompile(`[ \t\n]+`)
	reBlankRuns    = regexp.MustCompile(`\n{3,}`)
	reLineSpaces   = regexp.MustCompile(` *\n *`)
)

// looksLikeHTML: mindestens zwei bekannte HTML-Tags (ein einzelnes <br> in Markdown zaehlt nicht).
func looksLikeHTML(s string) bool {
	return len(reHTMLTag.FindAllStringIndex(s, 2)) >= 2
}

func stripHTML(s string) string {
	s = reHTMLComment.ReplaceAllString(s, "")
	s = reHTMLDrop.ReplaceAllString(s, "")

	// <pre>-Inhalt behaelt seine Leerzeichen/Zeilen: vorher herausnehmen, spaeter wieder einsetzen
	var pres []string
	s = reHTMLPre.ReplaceAllStringFunc(s, func(m string) string {
		inner := reHTMLPre.FindStringSubmatch(m)[1]
		inner = html.UnescapeString(reHTMLAnyTag.ReplaceAllString(inner, ""))
		pres = append(pres, strings.Trim(inner, "\n"))
		return "\x00" + string(rune(0xE000+len(pres)-1)) + "\x00"
	})

	s = reSpaces.ReplaceAllString(s, " ") // Quelltext-Umbrueche zaehlen in HTML nicht
	s = reHTMLBr.ReplaceAllString(s, "\n")
	s = reHTMLLi.ReplaceAllString(s, "\n- ")
	s = reHTMLCell.ReplaceAllString(s, "\t")
	s = reHTMLRowEnd.ReplaceAllString(s, "\n")
	s = reHTMLBlockEnd.ReplaceAllString(s, "\n\n")
	s = reHTMLAnyTag.ReplaceAllString(s, "")
	s = html.UnescapeString(s)
	s = strings.ReplaceAll(s, "\u00A0", " ")
	s = reLineSpaces.ReplaceAllString(s, "\n")
	s = strings.ReplaceAll(s, "\t\n", "\n")

	for i, p := range pres {
		s = strings.ReplaceAll(s, "\x00"+string(rune(0xE000+i))+"\x00", "\n\n"+p+"\n\n")
	}
	s = reBlankRuns.ReplaceAllString(s, "\n\n")
	return strings.Trim(s, "\n ")
}

// ---------------------------------------------------------------- Markdown

var (
	reMdFence    = regexp.MustCompile("^\\s*(```|~~~)")
	reMdHeading  = regexp.MustCompile(`^(\s{0,3})#{1,6}\s+(.*?)(\s+#+)?\s*$`)
	reMdQuote    = regexp.MustCompile(`^(\s*)>\s?`)
	reMdRule     = regexp.MustCompile(`^\s*((\*\s*){3,}|(-\s*){3,}|(_\s*){3,}|={3,}\s*)$`) // auch Setext-"==="
	reMdBullet   = regexp.MustCompile(`^(\s*)[-*+]\s+`)
	reMdTableSep = regexp.MustCompile(`^\s*\|?\s*:?-{3,}:?\s*(\|\s*:?-{3,}:?\s*)*\|?\s*$`)
	reMdCode     = regexp.MustCompile("``\\s?(.+?)\\s?``|`([^`]+)`")
	reMdImage    = regexp.MustCompile(`!\[([^\]]*)\]\([^)]*\)`)
	reMdLink     = regexp.MustCompile(`\[([^\]]+)\]\(([^)\s]+)(?:\s+"[^"]*")?\)`)
	reMdRefLink  = regexp.MustCompile(`\[([^\]]+)\]\[[^\]]*\]`)
	reMdAutoLink = regexp.MustCompile(`<((?:https?|ftp|mailto):[^>\s]+)>`)
	reMdBold     = regexp.MustCompile(`\*\*(\S(?:.*?\S)?)\*\*|__(\S(?:.*?\S)?)__`)
	reMdStrike   = regexp.MustCompile(`~~(\S(?:.*?\S)?)~~`)
	reMdItalStar = regexp.MustCompile(`\*(\S(?:[^*]*?\S)?)\*`)
	reMdItalUnd  = regexp.MustCompile(`(^|[^\w])_(\S(?:[^_]*?\S)?)_([^\w]|$)`)
	// Escapes wie \* \_ \#; bewusst ohne \\ - UNC-Pfade (\\server\share) muessen ganz bleiben
	reMdEscape = regexp.MustCompile("\\\\([`*_{}\\[\\]()#+\\-.!|~>])")
)

// stripMarkdown entfernt Markdown-Auszeichnung. Codebloecke (``` / ~~~) bleiben Zeichen fuer Zeichen
// erhalten, nur die Zaun-Zeilen verschwinden; Inline-Code verliert nur die Backticks.
func stripMarkdown(s string) string {
	lines := strings.Split(s, "\n")
	out := make([]string, 0, len(lines))
	inFence := false
	for _, ln := range lines {
		if reMdFence.MatchString(ln) {
			inFence = !inFence
			continue
		}
		if inFence {
			out = append(out, ln)
			continue
		}
		if reMdRule.MatchString(ln) || reMdTableSep.MatchString(ln) {
			continue
		}
		for reMdQuote.MatchString(ln) {
			ln = reMdQuote.ReplaceAllString(ln, "$1")
		}
		if m := reMdHeading.FindStringSubmatch(ln); m != nil {
			ln = m[1] + m[2]
		}
		ln = reMdBullet.ReplaceAllString(ln, "$1")
		if t := strings.TrimSpace(ln); strings.HasPrefix(t, "|") && strings.HasSuffix(t, "|") && len(t) > 1 {
			ln = strings.TrimSpace(t[1 : len(t)-1]) // Tabellenzeile: aeussere Pipes weg
		}
		out = append(out, mdInline(ln))
	}
	return strings.Join(out, "\n")
}

// mdInline bearbeitet eine Zeile; Inline-Code-Spans bleiben unangetastet (nur Backticks weg).
func mdInline(ln string) string {
	var b strings.Builder
	last := 0
	for _, m := range reMdCode.FindAllStringSubmatchIndex(ln, -1) {
		b.WriteString(mdText(ln[last:m[0]]))
		if m[2] >= 0 {
			b.WriteString(ln[m[2]:m[3]])
		} else {
			b.WriteString(ln[m[4]:m[5]])
		}
		last = m[1]
	}
	b.WriteString(mdText(ln[last:]))
	return b.String()
}

// Escapes (\*, \_ ...) werden vor allen Regeln in Platzhalter (Private-Use-Bereich) verwandelt,
// damit z. B. \*kein\* nicht als Kursivschrift gilt, und am Ende als nacktes Zeichen eingesetzt.
const escBase = 0xF000

func mdText(t string) string {
	t = reMdEscape.ReplaceAllStringFunc(t, func(m string) string { return string(rune(escBase + int(m[1]))) })
	t = reMdImage.ReplaceAllString(t, "$1")
	t = reMdLink.ReplaceAllStringFunc(t, func(m string) string {
		p := reMdLink.FindStringSubmatch(m)
		if p[1] == p[2] {
			return p[2]
		}
		return p[1] + " (" + p[2] + ")"
	})
	t = reMdRefLink.ReplaceAllString(t, "$1")
	t = reMdAutoLink.ReplaceAllString(t, "$1")
	t = reMdBold.ReplaceAllString(t, "$1$2")
	t = reMdStrike.ReplaceAllString(t, "$1")
	t = reMdItalStar.ReplaceAllString(t, "$1")
	t = reMdItalUnd.ReplaceAllString(t, "$1$2$3")
	return strings.Map(func(r rune) rune {
		if r >= escBase && r < escBase+0x80 {
			return r - escBase
		}
		return r
	}, t)
}
