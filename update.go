package main

// Update-Pruefung gegen die oeffentlichen Releases in Kilowatt-W/kw-releases.
// Plattformunabhaengig (testbar): JSON-Auswertung, Versionsvergleich, Validierung.
// Der Netzwerkzugriff selbst steht in update_windows.go.
//
// Wichtig: NICHT /releases/latest benutzen - in kw-releases liegen mehrere Tools, "latest"
// gehoert einem anderen. Stattdessen alle Releases lesen und nach dem Tag-Praefix filtern.
// Die Antwort der API sind Daten: nur Tags der Form paste-as-keys-vX.Y.Z und Links auf
// github.com/Kilowatt-W/kw-releases/ werden akzeptiert.

import (
	"encoding/json"
	"strconv"
	"strings"
)

const (
	updateHost      = "api.github.com"
	updatePath      = "/repos/Kilowatt-W/kw-releases/releases?per_page=100"
	updateTagPrefix = "paste-as-keys-v"
	updateURLPrefix = "https://github.com/Kilowatt-W/kw-releases/"
	updateMaxBody   = 2 << 20 // mehr als 2 MiB Antwort wird verworfen
)

type releaseInfo struct {
	version string // "1.9.0"
	url     string // Release-Seite im Browser
}

type ghRelease struct {
	TagName    string `json:"tag_name"`
	HTMLURL    string `json:"html_url"`
	Draft      bool   `json:"draft"`
	Prerelease bool   `json:"prerelease"`
}

// parseVersion liest "X.Y.Z" (genau drei Zahlen, ohne Vorzeichen, Praefix/Suffix nicht erlaubt).
func parseVersion(s string) ([3]int, bool) {
	var v [3]int
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return v, false
	}
	for i, p := range parts {
		if p == "" || len(p) > 6 {
			return v, false
		}
		for _, r := range p {
			if r < '0' || r > '9' {
				return v, false
			}
		}
		n, err := strconv.Atoi(p)
		if err != nil {
			return v, false
		}
		v[i] = n
	}
	return v, true
}

// compareVersions: -1, 0, 1 wie strings.Compare.
func compareVersions(a, b [3]int) int {
	for i := range a {
		if a[i] < b[i] {
			return -1
		}
		if a[i] > b[i] {
			return 1
		}
	}
	return 0
}

// isNewer meldet, ob latest echt neuer als cur ist. Unlesbare Versionen -> false.
func isNewer(latest, cur string) bool {
	l, ok1 := parseVersion(latest)
	c, ok2 := parseVersion(cur)
	return ok1 && ok2 && compareVersions(l, c) > 0
}

// newestRelease waehlt aus der GitHub-Antwort (JSON-Array) das hoechste Paste-as-Keys-Release.
// Entwuerfe, Vorabversionen, fremde Tags und Links ausserhalb von kw-releases werden ignoriert.
func newestRelease(data []byte) (releaseInfo, bool) {
	var list []ghRelease
	if len(data) > updateMaxBody || json.Unmarshal(data, &list) != nil {
		return releaseInfo{}, false
	}
	var best releaseInfo
	var bestV [3]int
	found := false
	for _, r := range list {
		if r.Draft || r.Prerelease || !strings.HasPrefix(r.TagName, updateTagPrefix) {
			continue
		}
		ver := strings.TrimPrefix(r.TagName, updateTagPrefix)
		v, ok := parseVersion(ver)
		if !ok || !strings.HasPrefix(r.HTMLURL, updateURLPrefix) || strings.ContainsAny(r.HTMLURL, " \t\r\n\"<>") {
			continue
		}
		if !found || compareVersions(v, bestV) > 0 {
			best, bestV, found = releaseInfo{version: ver, url: r.HTMLURL}, v, true
		}
	}
	return best, found
}
