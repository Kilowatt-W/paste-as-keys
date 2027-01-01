package main

import "testing"

func TestParseVersion(t *testing.T) {
	good := map[string][3]int{"1.9.0": {1, 9, 0}, "10.20.30": {10, 20, 30}, "0.0.1": {0, 0, 1}}
	for s, want := range good {
		if got, ok := parseVersion(s); !ok || got != want {
			t.Errorf("parseVersion(%q) = %v,%v", s, got, ok)
		}
	}
	for _, s := range []string{"", "1.9", "1.9.0.1", "v1.9.0", "1.9.x", "1..0", "-1.0.0", "1.9.0-rc1", "1.9.0 ", "1234567.0.0"} {
		if _, ok := parseVersion(s); ok {
			t.Errorf("parseVersion(%q) sollte scheitern", s)
		}
	}
}

func TestIsNewer(t *testing.T) {
	cases := []struct {
		latest, cur string
		want        bool
	}{
		{"1.9.0", "1.8.0", true},
		{"1.10.0", "1.9.0", true}, // numerisch, nicht lexikalisch
		{"2.0.0", "1.99.99", true},
		{"1.8.0", "1.8.0", false},
		{"1.7.9", "1.8.0", false},
		{"kaputt", "1.8.0", false},
		{"1.9.0", "kaputt", false},
	}
	for _, c := range cases {
		if got := isNewer(c.latest, c.cur); got != c.want {
			t.Errorf("isNewer(%q,%q) = %v, want %v", c.latest, c.cur, got, c.want)
		}
	}
}

const base = "https://github.com/Kilowatt-W/kw-releases/releases/tag/"

func TestNewestRelease(t *testing.T) {
	js := `[
	 {"tag_name":"openboox-v0.2.23","html_url":"` + base + `openboox-v0.2.23"},
	 {"tag_name":"paste-as-keys-v1.8.0","html_url":"` + base + `paste-as-keys-v1.8.0"},
	 {"tag_name":"paste-as-keys-v1.10.0","html_url":"` + base + `paste-as-keys-v1.10.0"},
	 {"tag_name":"paste-as-keys-v1.9.0","html_url":"` + base + `paste-as-keys-v1.9.0"},
	 {"tag_name":"paste-as-keys-v9.0.0","draft":true,"html_url":"` + base + `paste-as-keys-v9.0.0"},
	 {"tag_name":"paste-as-keys-v8.0.0","prerelease":true,"html_url":"` + base + `paste-as-keys-v8.0.0"},
	 {"tag_name":"paste-as-keys-v7.0.0","html_url":"https://evil.example/x"},
	 {"tag_name":"paste-as-keys-v6.0.0-rc1","html_url":"` + base + `x"}
	]`
	got, ok := newestRelease([]byte(js))
	if !ok || got.version != "1.10.0" || got.url != base+"paste-as-keys-v1.10.0" {
		t.Errorf("newestRelease = %+v, %v", got, ok)
	}
}

func TestNewestReleaseNone(t *testing.T) {
	for _, js := range []string{``, `{}`, `[]`, `nicht json`,
		`[{"tag_name":"openboox-v1.0.0","html_url":"` + base + `x"}]`,
		`[{"tag_name":"paste-as-keys-v1.0.0","html_url":"` + base + `a b"}]`,
	} {
		if r, ok := newestRelease([]byte(js)); ok {
			t.Errorf("newestRelease(%q) = %+v, sollte leer sein", js, r)
		}
	}
}
