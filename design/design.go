// Package design is the Go-owned design system for the Automata TUI and
// shared surfaces. Every skin is data: palette tokens, layout metrics, chrome
// recipes and glyph sets. The Rust renderer interprets this document and has
// no style names in it.
package design

import (
	"fmt"
	"strings"
)

// Style is the layout, chrome and glyph recipe of one skin.
type Style struct {
	Name            string `json:"name"`
	Label           string `json:"label"`
	Description     string `json:"description,omitempty"`
	Sidebar         bool   `json:"sidebar"`
	SidebarWidth    int    `json:"sidebar_width"`
	SidebarMinWidth int    `json:"sidebar_min_width"`
	FooterHints     bool   `json:"footer_hints"`
	Navigation      string `json:"navigation"`
	Inspector       bool   `json:"inspector"`
	InspectorWidth  int    `json:"inspector_width"`
	ContentWidth    int    `json:"content_width"`
	Header          string `json:"header"`
	Tabs            string `json:"tabs"`
	Divider         string `json:"divider"`
	SidebarStyle    string `json:"sidebar_style"`
	Composer        string `json:"composer"`
	Footer          string `json:"footer"`
	Density         string `json:"density"`
	GlyphSet        string `json:"glyph_set"`
	Bubble          string `json:"bubble"`
	CodeStyle       string `json:"code_style"`
	LineNumbers     bool   `json:"line_numbers"`
	UpperLabels     bool   `json:"upper_labels"`
}

// Theme is the palette of one skin. A theme either lists semantic token
// colours or a Base16 palette (base00..base0F), or both.
type Theme struct {
	Name        string            `json:"name"`
	Label       string            `json:"label"`
	Description string            `json:"description"`
	Dark        bool              `json:"dark"`
	Base        string            `json:"base,omitempty"`
	Tokens      map[string]string `json:"tokens,omitempty"`
	Syntax      map[string]string `json:"syntax,omitempty"`
	Base16      map[string]string `json:"base16,omitempty"`
}

// Catalog is the whole design system document returned by ui.control.
type Catalog struct {
	Version       int
	Label         string
	DefaultStyle  string
	DefaultTheme  string
	Styles        []Style
	Themes        []Theme
	KeyHints      []string
	Panels        []map[string]any
	SessionNaming map[string]any
	SessionTabs   map[string]any
	Sidebar       []map[string]any
	Regions       []map[string]any
}

func baseStyle(name, label, description string) Style {
	return Style{
		Name:            name,
		Label:           label,
		Description:     description,
		Sidebar:         true,
		SidebarWidth:    28,
		SidebarMinWidth: 100,
		FooterHints:     true,
		Navigation:      "top-tabs",
		InspectorWidth:  34,
		Header:          "bar",
		Tabs:            "inline",
		Divider:         "rule",
		SidebarStyle:    "panel",
		Composer:        "box",
		Footer:          "plain",
		Density:         "comfy",
		GlyphSet:        "geometric",
		Bubble:          "right",
		CodeStyle:       "ruled",
		UpperLabels:     true,
	}
}

func tokens(bg, surface, text, muted, faint, accent, success, warning, danger, border, diffAdd, diffRemove, selection, raised, focus, link string) map[string]string {
	return map[string]string{
		"bg": bg, "surface": surface, "text": text, "muted": muted, "faint": faint,
		"accent": accent, "success": success, "warning": warning, "danger": danger,
		"border": border, "diff_add": diffAdd, "diff_remove": diffRemove,
		"selection": selection, "surface_raised": raised, "focus": focus, "link": link,
	}
}

func darkTheme(name, label, description string, t map[string]string) Theme {
	return Theme{Name: name, Label: label, Description: description, Dark: true, Tokens: t}
}

func lightTheme(name, label, description string, t map[string]string) Theme {
	return Theme{Name: name, Label: label, Description: description, Dark: false, Tokens: t}
}

func syntax(keyword, str, comment, number, function, typeName, operator, constant, variable, punctuation string) map[string]string {
	return map[string]string{
		"keyword": keyword, "string": str, "comment": comment, "number": number,
		"function": function, "type_name": typeName, "operator": operator,
		"constant": constant, "variable": variable, "punctuation": punctuation,
	}
}

func withSyntax(theme Theme, syn map[string]string) Theme {
	theme.Syntax = syn
	return theme
}

// Styles returns every skin in cycle order.
func Styles() []Style {
	ayu := baseStyle("ayu-slate", "Ayu Slate", "Ink-blue cockpit with cyan tabs and amber syntax")

	paper := baseStyle("paper-editorial", "Paper Editorial", "Warm paper reading room with terracotta accent")
	paper.Sidebar = false
	paper.SidebarStyle = "none"
	paper.ContentWidth = 104
	paper.Header = "editorial"
	paper.Tabs = "underline"
	paper.Divider = "hairline"
	paper.Composer = "rule"
	paper.GlyphSet = "minimal"
	paper.CodeStyle = "bare"

	phosphor := baseStyle("phosphor-lab", "Phosphor Lab", "Green CRT instrument with line-numbered log")
	phosphor.SidebarStyle = "log"
	phosphor.Header = "instrument"
	phosphor.Tabs = "numbered"
	phosphor.Divider = "double"
	phosphor.Composer = "rule"
	phosphor.Density = "compact"
	phosphor.Bubble = "left"
	phosphor.LineNumbers = true

	orchid := baseStyle("orchid-blueprint", "Orchid Blueprint", "Violet rail, persistent inspector, mint focus")
	orchid.Navigation = "left-rail"
	orchid.Tabs = "rail"
	orchid.Header = "fields"
	orchid.Inspector = true
	orchid.InspectorWidth = 36
	orchid.SidebarStyle = "rail"

	nord := baseStyle("nord-fjord", "Nord Fjord", "Airy arctic blue with hairline dividers")
	nord.SidebarWidth = 26
	nord.Header = "bar"
	nord.Tabs = "underline"
	nord.Divider = "hairline"
	nord.Composer = "rule"
	nord.Footer = "bar"
	nord.Density = "spacious"
	nord.GlyphSet = "minimal"
	nord.Bubble = "left"
	nord.CodeStyle = "bare"

	gruvbox := baseStyle("gruvbox-cabin", "Gruvbox Cabin", "Warm retro cabin with ASCII chrome")
	gruvbox.SidebarWidth = 30
	gruvbox.SidebarMinWidth = 94
	gruvbox.Tabs = "inline"
	gruvbox.Divider = "ascii"
	gruvbox.Composer = "box"
	gruvbox.Footer = "bar"
	gruvbox.GlyphSet = "ascii"

	solarized := baseStyle("solarized-daylight", "Solarized Daylight", "Soft daylight reading surface with low glare")
	solarized.Sidebar = false
	solarized.SidebarStyle = "none"
	solarized.ContentWidth = 108
	solarized.Header = "editorial"
	solarized.Tabs = "underline"
	solarized.Divider = "hairline"
	solarized.Composer = "rule"
	solarized.GlyphSet = "minimal"
	solarized.CodeStyle = "bare"

	tokyo := baseStyle("tokyo-signal", "Tokyo Signal", "Neon indigo night with pill tabs")
	tokyo.Tabs = "pills"
	tokyo.Divider = "none"
	tokyo.Composer = "box"
	tokyo.GlyphSet = "geometric"

	mono := baseStyle("mono-press", "Mono Press", "Colourless press with braille markers and reverse selection")
	mono.Sidebar = false
	mono.SidebarStyle = "none"
	mono.ContentWidth = 104
	mono.Tabs = "underline"
	mono.Divider = "hairline"
	mono.Composer = "rule"
	mono.Footer = "bar"
	mono.Density = "compact"
	mono.GlyphSet = "braille"
	mono.Bubble = "left"

	ember := baseStyle("ember-atelier", "Ember Atelier", "Single ember accent, whitespace instead of dividers")
	ember.Sidebar = false
	ember.SidebarStyle = "none"
	ember.ContentWidth = 110
	ember.Header = "fields"
	ember.Divider = "none"
	ember.Composer = "plain"
	ember.Density = "spacious"
	ember.GlyphSet = "minimal"
	ember.CodeStyle = "bare"

	cobalt := baseStyle("cobalt-ledger", "Cobalt Ledger", "Dense ruled ledger with double rules and tabular figures")
	cobalt.SidebarWidth = 24
	cobalt.SidebarMinWidth = 96
	cobalt.Tabs = "inline"
	cobalt.Divider = "double"
	cobalt.Footer = "bar"
	cobalt.Density = "compact"
	cobalt.GlyphSet = "minimal"

	rose := baseStyle("rose-dusk", "Rose Dusk", "Soft mauve dusk with pill tabs and low chroma")
	rose.Tabs = "pills"
	rose.Divider = "hairline"
	rose.Composer = "box"

	verdant := baseStyle("verdant-field", "Verdant Field", "Modern green field with generous spacing")
	verdant.Tabs = "underline"
	verdant.Divider = "hairline"
	verdant.Footer = "bar"
	verdant.Density = "spacious"
	verdant.Bubble = "left"

	base16 := baseStyle("base16-tomorrow", "Base16 Tomorrow", "Pass-through Base16 scheme on the standard layout")
	base16.Tabs = "inline"

	atrium := baseStyle("atrium", "Atrium", "Daylight studio: cool paper, pill tabs and open margins")
	atrium.SidebarWidth = 24
	atrium.SidebarMinWidth = 96
	atrium.InspectorWidth = 32
	atrium.Header = "bar"
	atrium.Tabs = "pills"
	atrium.Divider = "hairline"
	atrium.SidebarStyle = "plain"
	atrium.Composer = "rule"
	atrium.Footer = "bar"
	atrium.Density = "spacious"
	atrium.GlyphSet = "minimal"
	atrium.Bubble = "left"
	atrium.CodeStyle = "bare"
	atrium.UpperLabels = false

	foundry := baseStyle("foundry", "Foundry", "Warm graphite workshop: left rail, compact log, numbered tabs")
	foundry.SidebarWidth = 24
	foundry.SidebarMinWidth = 100
	foundry.Navigation = "left-rail"
	foundry.Inspector = true
	foundry.InspectorWidth = 32
	foundry.Header = "fields"
	foundry.Tabs = "rail"
	foundry.Divider = "dashed"
	foundry.SidebarStyle = "rail"
	foundry.Composer = "box"
	foundry.Footer = "bar"
	foundry.Density = "compact"
	foundry.GlyphSet = "ascii"
	foundry.Bubble = "left"
	foundry.CodeStyle = "ruled"
	foundry.LineNumbers = true

	nocturne := baseStyle("nocturne", "Nocturne", "Plum dusk reading room: centered column, soft pills and quiet rules")
	nocturne.Sidebar = false
	nocturne.SidebarWidth = 28
	nocturne.SidebarMinWidth = 100
	nocturne.FooterHints = false
	nocturne.Navigation = "top-tabs"
	nocturne.Inspector = false
	nocturne.InspectorWidth = 34
	nocturne.ContentWidth = 108
	nocturne.Header = "bar"
	nocturne.Tabs = "pills"
	nocturne.Divider = "hairline"
	nocturne.SidebarStyle = "none"
	nocturne.Composer = "rule"
	nocturne.Footer = "plain"
	nocturne.Density = "spacious"
	nocturne.GlyphSet = "minimal"
	nocturne.Bubble = "left"
	nocturne.CodeStyle = "bare"
	nocturne.UpperLabels = false

	return []Style{ayu, paper, phosphor, orchid, nord, gruvbox, solarized, tokyo, mono, ember, cobalt, rose, verdant, base16, atrium, foundry, nocturne}
}

// Themes returns the matching palette for every skin.
func Themes() []Theme {
	return []Theme{
		withSyntax(darkTheme("ayu-slate", "Ayu Slate", "Ink-blue cockpit with cyan tabs and amber syntax", tokens(
			"#0b0e14", "#0c1119", "#d4deec", "#8fa1ba", "#6f8099", "#59c2ff", "#7fd962", "#ffb454", "#f07178",
			"#1f2e44", "#7fd962", "#f07178", "#1a2a40", "#101a28", "#59c2ff", "#ffd173")),
			syntax("#ff8f70", "#a5e075", "#60728a", "#ffd173", "#ffd173", "#ffd173", "#9fb0c9", "#ffd173", "#d4deec", "#7a8aa3")),
		withSyntax(lightTheme("paper-editorial", "Paper Editorial", "Warm paper reading room with terracotta accent", tokens(
			"#f3eee5", "#fbf8f1", "#2d2822", "#6f6252", "#8a7c69", "#b4552d", "#356e4d", "#8a5a12", "#a6463a",
			"#d8cdbc", "#356e4d", "#a6463a", "#eadfce", "#fffdf8", "#b4552d", "#1f5f8f")),
			syntax("#a54524", "#46723d", "#8b7c68", "#72590a", "#72590a", "#72590a", "#6b5e4e", "#72590a", "#2d2822", "#756957")),
		withSyntax(darkTheme("phosphor-lab", "Phosphor Lab", "Green CRT instrument with line-numbered log", tokens(
			"#07100c", "#0a1a12", "#cdebd8", "#7fae94", "#55836a", "#72f29b", "#72f29b", "#ffd166", "#ff7b72",
			"#24563e", "#72f29b", "#ff7b72", "#1a3a2a", "#0c2117", "#72f29b", "#ffd166")),
			syntax("#ff9f6e", "#8be28b", "#507d65", "#ffd166", "#ffd166", "#ffd166", "#86b49b", "#ffd166", "#cdebd8", "#7fae94")),
		withSyntax(darkTheme("orchid-blueprint", "Orchid Blueprint", "Violet rail, persistent inspector, mint focus", tokens(
			"#0d0f1e", "#0a0c18", "#d8dcf7", "#838bb8", "#6f77a6", "#b18cff", "#6ee7a8", "#ffc66d", "#ff7a90",
			"#2a315b", "#6ee7a8", "#ff7a90", "#25204a", "#171b36", "#b18cff", "#4fe3c1")),
			syntax("#ff8fa3", "#7de3bd", "#6770a2", "#ffd28a", "#ffd28a", "#ffd28a", "#9aa2d2", "#ffd28a", "#d8dcf7", "#838bb8")),
		darkTheme("nord-fjord", "Nord Fjord", "Airy arctic blue with hairline dividers", tokens(
			"#2e3440", "#343b49", "#eceff4", "#a3adbf", "#7b869c", "#88c0d0", "#a3be8c", "#ebcb8b", "#bf616a",
			"#4c566a", "#a3be8c", "#bf616a", "#434c5e", "#3b4252", "#88c0d0", "#81a1c1")),
		darkTheme("gruvbox-cabin", "Gruvbox Cabin", "Warm retro cabin with ASCII chrome", tokens(
			"#1d2021", "#282828", "#ebdbb2", "#bdae93", "#928374", "#fabd2f", "#b8bb26", "#fe8019", "#fb4934",
			"#504945", "#b8bb26", "#fb4934", "#3c3836", "#32302f", "#fabd2f", "#83a598")),
		lightTheme("solarized-daylight", "Solarized Daylight", "Soft daylight reading surface with low glare", tokens(
			"#fdf6e3", "#eee8d5", "#4a5e63", "#586e75", "#839496", "#1a6fa8", "#5f6f00", "#8a6700", "#b3261e",
			"#ded4bc", "#5f6f00", "#b3261e", "#e6dfc8", "#fffaf0", "#1a6fa8", "#1f7a82")),
		darkTheme("tokyo-signal", "Tokyo Signal", "Neon indigo night with pill tabs", tokens(
			"#1a1b26", "#1f2335", "#c0caf5", "#9aa5ce", "#737aa2", "#7aa2f7", "#9ece6a", "#e0af68", "#f7768e",
			"#3b4261", "#9ece6a", "#f7768e", "#292e42", "#24283b", "#bb9af7", "#7dcfff")),
		darkTheme("mono-press", "Mono Press", "Colourless press with braille markers and reverse selection", tokens(
			"#0a0a0a", "#121212", "#f2f2f2", "#c8c8c8", "#8a8a8a", "#ffffff", "#ffffff", "#ffffff", "#ffffff",
			"#3a3a3a", "#ffffff", "#ffffff", "#3a3a3a", "#1a1a1a", "#ffffff", "#ffffff")),
		darkTheme("ember-atelier", "Ember Atelier", "Single ember accent, whitespace instead of dividers", tokens(
			"#17110e", "#211813", "#e8ddd4", "#8a776a", "#6d5d52", "#ff9d5c", "#9ccf7a", "#f6c177", "#ef6f6c",
			"#33241d", "#9ccf7a", "#ef6f6c", "#5a3f3a", "#2a1d17", "#ff9d5c", "#7dcfff")),
		darkTheme("cobalt-ledger", "Cobalt Ledger", "Dense ruled ledger with double rules and tabular figures", tokens(
			"#0b1220", "#101a2c", "#dbe6f5", "#93a4bd", "#64748b", "#4da3ff", "#4ade80", "#fbbf24", "#f87171",
			"#1f3350", "#4ade80", "#f87171", "#19304f", "#14213a", "#60a5fa", "#67e8f9")),
		darkTheme("rose-dusk", "Rose Dusk", "Soft mauve dusk with pill tabs and low chroma", tokens(
			"#191724", "#1f1d2e", "#e0def4", "#908caa", "#6e6a86", "#c4a7e7", "#9ccfd8", "#f6c177", "#eb6f92",
			"#403d52", "#9ccfd8", "#eb6f92", "#2a273f", "#26233a", "#ebbcba", "#9ccfd8")),
		darkTheme("verdant-field", "Verdant Field", "Modern green field with generous spacing", tokens(
			"#0e1712", "#13201a", "#d7e8dd", "#92ad9e", "#648274", "#4fd18b", "#6ee7a8", "#facc15", "#f87171",
			"#244536", "#6ee7a8", "#f87171", "#1d3a2c", "#182a22", "#4fd18b", "#7dd3fc")),
		{
			Name:        "base16-tomorrow",
			Label:       "Base16 Tomorrow",
			Description: "Pass-through Base16 scheme on the standard layout",
			Dark:        true,
			Base16: map[string]string{
				"base00": "#1d1f21", "base01": "#282a2e", "base02": "#373b41", "base03": "#969896",
				"base04": "#b4b7b4", "base05": "#c5c8c6", "base06": "#e0e0e0", "base07": "#ffffff",
				"base08": "#cc6666", "base09": "#de935f", "base0A": "#f0c674", "base0B": "#b5bd68",
				"base0C": "#8abeb7", "base0D": "#81a2be", "base0E": "#b294bb", "base0F": "#a3685a",
			},
		},
		lightTheme("catppuccin-latte", "Catppuccin Latte", "Soft pastel daylight", tokens(
			"#eff1f5", "#e6e9ef", "#4c4f69", "#6c6f85", "#9ca0b0", "#1e66f5", "#2e7d1f", "#9a5b00", "#d20f39",
			"#ccd0da", "#2e7d1f", "#d20f39", "#bcc0cc", "#ffffff", "#1e66f5", "#186e7f")),
		darkTheme("ember", "Ember", "Warm charcoal and ember accent", tokens(
			"#17110e", "#211813", "#e8ddd4", "#8a776a", "#6d5d52", "#ff9d5c", "#9ccf7a", "#f6c177", "#ef6f6c",
			"#33241d", "#9ccf7a", "#ef6f6c", "#5a3f3a", "#2a1d17", "#ff9d5c", "#7dcfff")),
		darkTheme("rose-pine", "Rose Pine", "Muted botanical twilight", tokens(
			"#191724", "#1f1d2e", "#e0def4", "#908caa", "#6e6a86", "#c4a7e7", "#9ccfd8", "#f6c177", "#eb6f92",
			"#26233a", "#9ccfd8", "#eb6f92", "#403d52", "#21202e", "#c4a7e7", "#31748f")),
	}
}

// Regions returns the default definitions for every non-protected displayed
// region. Protected authority regions are host-owned and intentionally absent.
func Regions() []map[string]any {
	type regionDef struct {
		id       string
		kind     string
		title    string
		text     string
		fallback string
	}
	defs := []regionDef{
		{"header", "box", "Header", "Header region", "Header"},
		{"session_tabs", "tab-strip", "Session tabs", "Session tabs region", "Sessions"},
		{"session_tab_hover", "hover-card", "Session details", "Session tab hover region", "Session details"},
		{"sidebar", "list", "Sidebar", "Sidebar region", "No sessions"},
		{"sidebar_panel", "card", "Sidebar panel", "Sidebar panel region", "Panel unavailable"},
		{"transcript", "stack", "Transcript", "Conversation transcript region", "No messages"},
		{"view_tabs", "tab-strip", "View tabs", "View tabs region", "Views"},
		{"composer", "box", "Composer", "Composer region", "Message composer unavailable"},
		{"footer", "text", "Footer", "Footer region", "Footer"},
		{"modal", "modal", "Modal", "Modal region", "Modal unavailable"},
		{"picker", "list", "Picker", "Picker region", "Picker unavailable"},
		{"palette", "list", "Command palette", "Palette region", "No commands"},
		{"toasts", "toast", "Toasts", "Toast region", "No notices"},
	}
	out := make([]map[string]any, 0, len(defs))
	for _, def := range defs {
		out = append(out, map[string]any{
			"id":       def.id,
			"kind":     def.kind,
			"title":    def.title,
			"text":     def.text,
			"fallback": def.fallback,
			"hints": map[string]any{
				"plugin.owner":   "automata-ui",
				"web.aria-label": def.title,
				"gui.aria-label": def.title,
				"tui.region":     def.id,
			},
		})
	}
	return out
}

// Default returns the complete design system document.
func Default() Catalog {
	return Catalog{
		Version:      2,
		Label:        "Automata UI",
		DefaultStyle: "ayu-slate",
		DefaultTheme: "ayu-slate",
		Styles:       Styles(),
		Themes:       Themes(),
		KeyHints: []string{
			"Alt-1..6 switch tabs",
			"Alt-C plugin controls",
			"Ctrl-P palette: plugin styles/themes",
		},
		Panels: []map[string]any{
			{
				"id": "ui-panels", "title": "Automata UI",
				"controls": []map[string]any{
					{"id": "focus", "label": "Ayu Slate layout"},
				},
			},
		},
		SessionNaming: map[string]any{
			"enabled":           true,
			"template":          "{workspace} - {topic}",
			"topic_max_words":   6,
			"fallback_topic":    "New session",
			"workspace_default": "workspace",
		},
		SessionTabs: map[string]any{
			"width":          22,
			"gap":            1,
			"show_index":     false,
			"show_status":    false,
			"title_template": "{title}",
			"order":          "canonical",
			"selection":      "preserve",
			"hover_card": map[string]any{
				"enabled":   true,
				"max_width": 60,
				"fields": []string{
					"id", "status", "workspace", "branch", "model", "agent", "cells", "context",
				},
			},
		},
		Sidebar: []map[string]any{
			{"id": "plugin.activity", "title": "Plugins", "items": []string{"automata-tui-panel"}},
			{"id": "subagents", "title": "Subagents", "source": "snapshot.subagents", "empty": "No subagents running"},
		},
		Regions: Regions(),
	}
}

// Document returns the JSON control document for ui.control.
func (c Catalog) Document() map[string]any {
	styles := make([]any, 0, len(c.Styles))
	for _, style := range c.Styles {
		styles = append(styles, style)
	}
	themes := make([]any, 0, len(c.Themes))
	for _, theme := range c.Themes {
		themes = append(themes, theme)
	}
	return map[string]any{
		"version":        c.Version,
		"label":          c.Label,
		"default_style":  c.DefaultStyle,
		"default_theme":  c.DefaultTheme,
		"styles":         styles,
		"themes":         themes,
		"key_hints":      c.KeyHints,
		"panels":         c.Panels,
		"session_naming": c.SessionNaming,
		"session_tabs":   c.SessionTabs,
		"sidebar":        c.Sidebar,
		"regions":        c.Regions,
	}
}

// Find returns the style and theme for a skin name.
func (c Catalog) Find(name string) (Style, Theme, error) {
	var style Style
	foundStyle := false
	for _, item := range c.Styles {
		if item.Name == name {
			style = item
			foundStyle = true
			break
		}
	}
	if !foundStyle {
		return Style{}, Theme{}, fmt.Errorf("unknown skin %q", name)
	}
	themeName := styleThemeName(name)
	for _, theme := range c.Themes {
		if theme.Name == themeName {
			return style, theme, nil
		}
	}
	return Style{}, Theme{}, fmt.Errorf("skin %q has no theme", name)
}

// styleThemeName maps one layout style to its paired palette theme.
func styleThemeName(style string) string {
	switch style {
	case "atrium":
		return "catppuccin-latte"
	case "foundry":
		return "ember"
	case "nocturne":
		return "rose-pine"
	default:
		return style
	}
}

// SkinNames returns the skin names in catalog order.
func SkinNames() []string {
	styles := Styles()
	names := make([]string, 0, len(styles))
	for _, style := range styles {
		names = append(names, style.Name)
	}
	return names
}

// Preview returns a miniature resolved swatch and sample render for a skin.
func Preview(name string) (map[string]any, error) {
	catalog := Default()
	style, theme, err := catalog.Find(name)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"skin":   style.Name,
		"label":  style.Label,
		"layout": style,
		"theme":  theme,
		"swatch": Swatch(theme),
		"sample": Sample(style),
		"ansi":   ansiSample(style, theme),
	}, nil
}

// Swatch returns role/colour pairs for a theme, resolving Base16 when needed.
func Swatch(theme Theme) []map[string]string {
	resolved := ThemeTokens(theme)
	roles := []string{"bg", "surface", "surface_raised", "text", "muted", "faint", "accent", "success", "warning", "danger", "border", "selection", "focus", "link"}
	out := make([]map[string]string, 0, len(roles))
	for _, role := range roles {
		if hex, ok := resolved[role]; ok {
			out = append(out, map[string]string{"role": role, "hex": hex})
		}
	}
	return out
}

// Sample returns a tiny plain-text description of the chrome recipe.
func Sample(style Style) []string {
	return []string{
		strings.ToUpper(style.Label),
		"header=" + style.Header + " tabs=" + style.Tabs,
		"composer=" + style.Composer + " density=" + style.Density,
	}
}

// ThemeTokens resolves Base16 slots for a theme that uses them.
func ThemeTokens(theme Theme) map[string]string {
	if len(theme.Base16) > 0 {
		return tokensFromBase16(theme.Base16)
	}
	return theme.Tokens
}

func tokensFromBase16(slots map[string]string) map[string]string {
	get := func(key string) string {
		if value, ok := slots[key]; ok {
			return value
		}
		return "#000000"
	}
	return tokens(
		get("base00"), get("base01"), get("base05"), get("base04"), get("base03"),
		get("base0D"), get("base0B"), get("base0A"), get("base08"), get("base02"),
		get("base0B"), get("base08"), get("base02"), get("base02"), get("base0D"), get("base0C"))
}

func ansiSample(style Style, theme Theme) string {
	resolved := ThemeTokens(theme)
	hex := func(role, fallback string) string {
		if value, ok := resolved[role]; ok {
			return value
		}
		return fallback
	}
	rgb := func(value string) string {
		value = strings.TrimPrefix(value, "#")
		if len(value) != 6 {
			return "255;255;255"
		}
		var r, g, b int
		_, _ = fmt.Sscanf(value, "%02x%02x%02x", &r, &g, &b)
		return fmt.Sprintf("%d;%d;%d", r, g, b)
	}
	bg := rgb(hex("bg", "#000000"))
	text := rgb(hex("text", "#ffffff"))
	accent := rgb(hex("accent", "#ffffff"))
	title := strings.ToUpper(style.Label)
	var out strings.Builder
	fmt.Fprintf(&out, "\x1b[48;2;%sm\x1b[0m\n", bg)
	fmt.Fprintf(&out, "\x1b[48;2;%sm\x1b[38;2;%sm %-22s\x1b[0m\n", bg, accent, title)
	fmt.Fprintf(&out, "\x1b[48;2;%sm\x1b[38;2;%sm %-22s\x1b[0m\n", bg, text, "Aa 0123 ─│┌┐")
	fmt.Fprintf(&out, "\x1b[48;2;%sm\x1b[38;2;%sm %-22s\x1b[0m\n", bg, accent, style.Header+"/"+style.Tabs)
	fmt.Fprintf(&out, "\x1b[48;2;%sm\x1b[0m\n", bg)
	return strings.TrimSuffix(out.String(), "\n")
}
