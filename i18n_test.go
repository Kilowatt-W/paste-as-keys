package main

import (
	"regexp"
	"slices"
	"testing"
)

var rePlaceholder = regexp.MustCompile(`%[-+# 0]*\d*[a-z%]`)

// Jeder Text muss in beiden Sprachen existieren und dieselben Platzhalter in derselben
// Reihenfolge haben (sonst Sprintf-Murks nur in einer Sprache).
func TestTexts(t *testing.T) {
	for id := msgID(0); id < msgCount; id++ {
		de, en := texts[id][langDE], texts[id][langEN]
		if de == "" || en == "" {
			t.Errorf("Text %d unvollstaendig: de=%q en=%q", id, de, en)
			continue
		}
		pd, pe := rePlaceholder.FindAllString(de, -1), rePlaceholder.FindAllString(en, -1)
		if !slices.Equal(pd, pe) {
			t.Errorf("Text %d: Platzhalter verschieden: de=%v en=%v", id, pd, pe)
		}
	}
}

func TestPickLang(t *testing.T) {
	cases := []struct {
		setting string
		sys     uint16
		want    int
	}{
		{"", 0x07, langDE},     // auto, Windows deutsch
		{"auto", 0x09, langEN}, // auto, Windows englisch
		{"auto", 0x0C, langEN}, // auto, Windows franzoesisch -> Englisch
		{"de", 0x09, langDE},   // ini erzwingt Deutsch
		{"EN", 0x07, langEN},   // ini erzwingt Englisch
	}
	for _, c := range cases {
		if got := pickLang(c.setting, c.sys); got != c.want {
			t.Errorf("pickLang(%q, 0x%X) = %d, want %d", c.setting, c.sys, got, c.want)
		}
	}
}
