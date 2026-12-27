package main

import (
	"os"
	"regexp"
	"strings"
	"testing"

	sdk "github.com/Automata-Harness/automata-plugin-sdk"
)

func manifestString(text, key string) (string, bool) {
	re := regexp.MustCompile(`(?m)^` + key + `\s*=\s*"([^"]+)"`)
	match := re.FindStringSubmatch(text)
	if len(match) != 2 || strings.TrimSpace(match[1]) == "" {
		return "", false
	}
	return match[1], true
}

func listCapabilities(text, header string) ([]string, bool) {
	re := regexp.MustCompile(`(?s)\[` + header + `]\s*\ncapabilities\s*=\s*\[([^\]]*)\]`)
	match := re.FindStringSubmatch(text)
	if len(match) != 2 {
		return nil, false
	}
	var capabilities []string
	for _, token := range regexp.MustCompile(`"([^"]+)"`).FindAllStringSubmatch(match[1], -1) {
		capabilities = append(capabilities, token[1])
	}
	return capabilities, true
}

func TestPluginManifestContract(t *testing.T) {
	data, err := os.ReadFile("plugin.toml")
	if err != nil {
		t.Fatalf("read plugin.toml: %v", err)
	}
	text := string(data)
	manifest := sdk.Manifest{ManifestVersion: sdk.ManifestVersionCurrent}
	for key, target := range map[string]*string{"name": &manifest.Name, "version": &manifest.Version, "entry": &manifest.Entry} {
		value, ok := manifestString(text, key)
		if !ok {
			t.Fatalf("plugin.toml is missing non-empty %s", key)
		}
		*target = value
	}
	if !regexp.MustCompile(`(?m)^manifest_version\s*=\s*2\s*$`).MatchString(text) {
		t.Fatalf("plugin.toml must declare manifest_version = 2")
	}
	if runtimeCapabilities, ok := listCapabilities(text, "runtime"); ok {
		manifest.Runtime = &sdk.RuntimeContribution{Capabilities: runtimeCapabilities}
	}
	ui := map[sdk.Target]sdk.UIContribution{}
	for _, surface := range []string{"tui", "web", "gui"} {
		capabilities, ok := listCapabilities(text, "ui."+surface)
		if !ok {
			t.Fatalf("plugin.toml must declare [ui.%s] capabilities", surface)
		}
		target, _ := sdk.ParseTarget(surface)
		ui[target] = sdk.UIContribution{Capabilities: capabilities}
	}
	manifest.UI = ui
	if err := sdk.ValidateManifest(manifest); err != nil {
		t.Fatalf("plugin.toml violates manifest v2 contract: %v", err)
	}
	if manifest.Name == "automata-ui" && manifest.Runtime == nil {
		t.Fatalf("automata-ui must declare a runtime part")
	}
}
