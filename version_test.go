package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// Version/Copyright im Code muessen zu den Windows-Ressourcen (exe-Eigenschaften) passen.
func TestVersionMatchesWinres(t *testing.T) {
	raw, err := os.ReadFile("winres/winres.json")
	if err != nil {
		t.Fatal(err)
	}
	var res struct {
		Version map[string]map[string]struct {
			Fixed struct {
				FileVersion    string `json:"file_version"`
				ProductVersion string `json:"product_version"`
			} `json:"fixed"`
			Info map[string]map[string]string `json:"info"`
		} `json:"RT_VERSION"`
		Manifest map[string]map[string]struct {
			Identity struct {
				Version string `json:"version"`
			} `json:"identity"`
		} `json:"RT_MANIFEST"`
	}
	if err := json.Unmarshal(raw, &res); err != nil {
		t.Fatal(err)
	}
	v := res.Version["#1"]["0000"]
	info := v.Info["0409"]
	for name, got := range map[string]string{
		"fixed.file_version":    strings.TrimSuffix(v.Fixed.FileVersion, ".0"),
		"fixed.product_version": strings.TrimSuffix(v.Fixed.ProductVersion, ".0"),
		"FileVersion":           info["FileVersion"],
		"ProductVersion":        info["ProductVersion"],
		"manifest identity":     strings.TrimSuffix(res.Manifest["#1"]["0409"].Identity.Version, ".0"),
	} {
		if got != appVersion {
			t.Errorf("winres.json %s = %q, appVersion = %q", name, got, appVersion)
		}
	}
	if info["LegalCopyright"] != appCopyright {
		t.Errorf("winres.json LegalCopyright = %q, appCopyright = %q", info["LegalCopyright"], appCopyright)
	}
}
