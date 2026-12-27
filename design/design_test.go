package design

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

func TestCatalogContainsSeventeenUniqueSkins(t *testing.T) {
	catalog := Default()
	if len(catalog.Styles) != 17 || len(catalog.Themes) != 17 {
		t.Fatalf("expected 17 styles and themes, got %d/%d", len(catalog.Styles), len(catalog.Themes))
	}
	seen := map[string]bool{}
	for _, style := range catalog.Styles {
		if seen[style.Name] {
			t.Fatalf("duplicate skin %s", style.Name)
		}
		seen[style.Name] = true
		if _, _, err := catalog.Find(style.Name); err != nil {
			t.Fatalf("skin %s: %v", style.Name, err)
		}
		if style.Header == "" || style.Tabs == "" || style.Composer == "" || style.GlyphSet == "" {
			t.Fatalf("skin %s has incomplete chrome: %+v", style.Name, style)
		}
	}
}

func TestNewStylesPairWithDaylightEmberAndRosePine(t *testing.T) {
	for style, wantTheme := range map[string]string{
		"atrium": "catppuccin-latte", "foundry": "ember", "nocturne": "rose-pine",
	} {
		preview, err := Preview(style)
		if err != nil {
			t.Fatalf("preview %s: %v", style, err)
		}
		theme, ok := preview["theme"].(Theme)
		if !ok || theme.Name != wantTheme {
			t.Fatalf("style %s paired with %#v, want %s", style, preview["theme"], wantTheme)
		}
	}
}

func TestPreviewReturnsSwatchAndSample(t *testing.T) {
	preview, err := Preview("orchid-blueprint")
	if err != nil {
		t.Fatal(err)
	}
	if preview["skin"] != "orchid-blueprint" {
		t.Fatalf("unexpected skin: %v", preview["skin"])
	}
	swatch, ok := preview["swatch"].([]map[string]string)
	if !ok || len(swatch) == 0 {
		t.Fatalf("missing swatch: %#v", preview["swatch"])
	}
	if _, err := Preview("missing"); err == nil {
		t.Fatal("expected error for unknown skin")
	}
}

func TestStyledThemesCarrySyntaxPalettes(t *testing.T) {
	want := map[string]string{
		"ayu-slate":        "#ff8f70",
		"paper-editorial":  "#a54524",
		"phosphor-lab":     "#ff9f6e",
		"orchid-blueprint": "#ff8fa3",
	}
	for _, theme := range Default().Themes {
		keyword, expected := want[theme.Name]
		if !expected {
			continue
		}
		if theme.Syntax["keyword"] != keyword || len(theme.Syntax) != 10 {
			t.Fatalf("theme %s syntax palette missing or wrong: %#v", theme.Name, theme.Syntax)
		}
	}
}

func TestBase16ThemeResolvesRoles(t *testing.T) {
	tokens := tokensFromBase16(map[string]string{
		"base00": "#1d1f21", "base05": "#c5c8c6", "base0D": "#81a2be",
	})
	if tokens["bg"] != "#1d1f21" || tokens["text"] != "#c5c8c6" || tokens["accent"] != "#81a2be" {
		t.Fatalf("unexpected base16 mapping: %#v", tokens)
	}
}

func TestDefaultDocumentCarriesSessionTabPolicy(t *testing.T) {
	doc := Default().Document()
	tabs, ok := doc["session_tabs"].(map[string]any)
	if !ok {
		t.Fatalf("document has no session_tabs policy: %#v", doc["session_tabs"])
	}
	if tabs["width"] != 22 || tabs["order"] != "canonical" || tabs["selection"] != "preserve" {
		t.Fatalf("unexpected session_tabs policy: %#v", tabs)
	}
	hover, ok := tabs["hover_card"].(map[string]any)
	if !ok || hover["enabled"] != true || hover["max_width"] != 60 {
		t.Fatalf("unexpected hover_card policy: %#v", tabs["hover_card"])
	}
	fields, ok := hover["fields"].([]string)
	if !ok || len(fields) != 8 || fields[0] != "id" || fields[7] != "context" {
		t.Fatalf("unexpected hover_card fields: %#v", hover["fields"])
	}
}

func TestBundledSkinFileMatchesCatalog(t *testing.T) {
	path := "testdata/bundled_skins.json"
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read bundled skins: %v", err)
	}
	var want any
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatalf("parse bundled skins: %v", err)
	}
	doc := Default().Document()
	doc["applied"] = map[string]any{"style": Default().DefaultStyle, "theme": Default().DefaultTheme}
	encoded, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	var got any
	if err := json.Unmarshal(encoded, &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("bundled_skins.json is stale: regenerate with `go run ./cmd/emit > design/testdata/bundled_skins.json`")
	}
}

func TestDefaultDocumentCarriesEveryDisplayedRegionDefinition(t *testing.T) {
	doc := Default().Document()
	regions, ok := doc["regions"].([]map[string]any)
	if !ok || len(regions) != 13 {
		t.Fatalf("expected 13 region definitions, got %#v", doc["regions"])
	}
	seen := map[string]bool{}
	for _, region := range regions {
		id, _ := region["id"].(string)
		seen[id] = true
		hints, _ := region["hints"].(map[string]any)
		if hints["plugin.owner"] != "automata-ui" || hints["tui.region"] != id {
			t.Fatalf("region %s missing stable hints: %#v", id, hints)
		}
		if region["fallback"] == "" {
			t.Fatalf("region %s missing fallback", id)
		}
	}
	for _, id := range []string{"header", "session_tabs", "session_tab_hover", "sidebar", "sidebar_panel", "transcript", "view_tabs", "composer", "footer", "modal", "picker", "palette", "toasts"} {
		if !seen[id] {
			t.Fatalf("missing region definition %s", id)
		}
	}
	for _, protected := range []string{"permission.prompt", "trust.request", "auth.prompt", "policy.denial", "audit.warning", "plugin.consent"} {
		if seen[protected] {
			t.Fatalf("protected region %s must not be plugin-defined", protected)
		}
	}
}
