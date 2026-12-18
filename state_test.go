package main

import (
	"os"
	"strings"
	"testing"
)

func TestStateRoundTrip(t *testing.T) {
	for _, o := range []options{
		{layout: "de", iso: false, trimNL: true},
		{layout: "us", iso: true, trimNL: false},
	} {
		var got options
		parseState(formatState(o), &got)
		if got != o {
			t.Errorf("roundtrip %+v -> %+v", o, got)
		}
	}
}

func TestStateIgnoresGarbage(t *testing.T) {
	o := options{layout: "de", iso: false, trimNL: true}
	parseState("layout=fr\r\nencoding=ebcdic\r\ntrim=vielleicht\r\nfoo=bar\r\nkaputt\r\n", &o)
	if o != (options{layout: "de", iso: false, trimNL: true}) {
		t.Fatalf("ungueltige Werte uebernommen: %+v", o)
	}
	parseState("# Kommentar\n LAYOUT = US \nEncoding=ISO\ntrim=0\n", &o)
	if o != (options{layout: "us", iso: true, trimNL: false}) {
		t.Fatalf("gueltige Werte nicht uebernommen: %+v", o)
	}
}

// Echter Datei-Roundtrip in einem Temp-Verzeichnis (nicht im echten %APPDATA%).
func TestSaveLoadState(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("APPDATA", tmp)         // Windows
	t.Setenv("XDG_CONFIG_HOME", tmp) // Linux
	t.Setenv("HOME", tmp)            // macOS
	if p := statePath(); !strings.HasPrefix(p, tmp) {
		t.Fatalf("statePath %q liegt nicht im Temp-Verzeichnis", p)
	}

	saved := cfg
	defer func() { cfg = saved }()
	cfg.remember = true
	cfg.opts = options{layout: "de", trimNL: true}

	if err := saveState(options{layout: "us", iso: true, trimNL: false}); err != nil {
		t.Fatal(err)
	}
	loadState()
	if cfg.opts != (options{layout: "us", iso: true, trimNL: false}) {
		t.Fatalf("geladen: %+v", cfg.opts)
	}
	if _, err := os.Stat(statePath() + ".tmp"); !os.IsNotExist(err) {
		t.Fatal("temporaere Datei liegengeblieben")
	}

	cfg.remember = false // remember=0: weder lesen noch schreiben
	cfg.opts = options{layout: "de"}
	loadState()
	if cfg.opts.layout != "de" {
		t.Fatal("remember=0 hat trotzdem geladen")
	}
}
