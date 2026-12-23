package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestPluginManifestContract(t *testing.T) {
	data, err := os.ReadFile("plugin.toml")
	if err != nil {
		t.Fatalf("read plugin.toml: %v", err)
	}
	text := string(data)
	for _, key := range []string{"name", "version", "entry"} {
		re := regexp.MustCompile(`(?m)^` + key + `\s*=\s*"([^"]+)"`)
		match := re.FindStringSubmatch(text)
		if len(match) != 2 || strings.TrimSpace(match[1]) == "" {
			t.Fatalf("plugin.toml is missing non-empty %s", key)
		}
	}
	targets := regexp.MustCompile(`(?m)^targets\s*=\s*(.+)$`).FindStringSubmatch(text)
	if len(targets) != 2 {
		t.Fatalf("plugin.toml must declare targets")
	}
	allowed := map[string]bool{"tui": true, "web": true, "gui": true}
	seen := map[string]bool{}
	for _, token := range regexp.MustCompile(`"([^"]+)"`).FindAllStringSubmatch(targets[1], -1) {
		if !allowed[token[1]] {
			t.Fatalf("unknown plugin target %q", token[1])
		}
		if seen[token[1]] {
			t.Fatalf("duplicate plugin target %q", token[1])
		}
		seen[token[1]] = true
	}
	if len(seen) == 0 {
		t.Fatalf("plugin.toml must name at least one target")
	}
}
