package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/Automata-Harness/automata-plugin-sdk"
	"github.com/Automata-Harness/automata-plugin-ui-panels/design"
)

func register() map[string]any {
	return map[string]any{
		"name":    "ui-panels",
		"version": "0.1.0",
		"tools": []map[string]any{
			{"name": "echo", "description": "Echo text through the Go plugin boundary."},
			{"name": "stats", "description": "Return deterministic plugin diagnostics."},
		},
		"panes": []map[string]any{
			{"id": "ui-panels", "title": "Go UI plugin"},
		},
		"blocks": []map[string]any{
			{"kind": "plugin-card", "fallback": "[plugin card]"},
		},
		"themes": []map[string]any{
			{"name": "go-plugin-theme", "label": "Go Plugin Accent", "description": "Adds a Go plugin accent role."},
		},
		"controls": []map[string]any{
			{"id": "tui", "label": "TUI controls"},
		},
		"keybindings": []map[string]any{
			{"id": "ui-panels.cycle-theme", "label": "Cycle plugin theme", "keys": []string{"alt+g"}, "context": "global"},
			{"id": "ui-panels.status", "label": "Show Go plugin status", "keys": []string{"alt+v"}, "context": "conversation"},
			{"id": "ui-panels.open-pane", "label": "Open Go plugin pane", "keys": []string{"alt+b"}, "context": "conversation"},
		},
		"commands": []map[string]any{
			{
				"id":          "ui-panels.status",
				"title":       "Show Go plugin status",
				"description": "Notify with the active plugin skin and theme",
				"contexts":    []string{"global", "palette", "slash"},
				"surfaces":    []string{"tui", "web", "gui"},
				"palette":     true,
				"slash":       "/status",
				"keys":        []string{"alt+y"},
			},
		},
		"event_subscriptions": []map[string]any{
			{"topic": "session.finished", "filters": map[string]string{}, "delivery": "ordered"},
			{"topic": "tool.completed", "filters": map[string]string{}, "delivery": "ordered"},
		},
	}
}

var appliedStyle = "ayu-slate"
var appliedTheme = "ayu-slate"
var namingTemplate = "{workspace} D{day} @ {time} - {topic}"

func controlState() map[string]any {
	doc := design.Default().Document()
	doc["applied"] = map[string]any{"style": appliedStyle, "theme": appliedTheme}
	if naming, ok := doc["session_naming"].(map[string]any); ok {
		naming["template"] = namingTemplate
	}
	return doc
}

func sessionName(workspace, day, clock, topic string) string {
	if workspace == "" {
		workspace = "workspace"
	}
	if topic == "" {
		topic = "New session"
	}
	name := namingTemplate
	name = strings.ReplaceAll(name, "{workspace}", workspace)
	name = strings.ReplaceAll(name, "{day}", day)
	name = strings.ReplaceAll(name, "{time}", clock)
	name = strings.ReplaceAll(name, "{topic}", topic)
	return name
}

func paneScene(pane string) (map[string]any, error) {
	if pane != "ui-panels" {
		return nil, fmt.Errorf("unknown plugin pane %q", pane)
	}
	return map[string]any{
		"scene": map[string]any{
			"title": "Go UI plugin",
			"nodes": []map[string]any{
				{
					"id": "plugin-ui-panels", "role": "region", "name": "Go UI plugin",
					"text":    "Out-of-process Go plugin: echo tool, inspector pane and observer hook registered through the Rust host.",
					"actions": []string{}, "state": map[string]any{"visible": true},
				},
				{
					"id": "plugin-card", "role": "article", "name": "Plugin card block",
					"text":    "Go plugins render the same scene vocabulary across TUI, GUI and Web.",
					"actions": []string{"click"}, "state": map[string]any{"visible": true},
				},
			},
		},
		"custom_pane": map[string]any{
			"schema_version": 1,
			"id":             "ui-panels.activity-chart",
			"title":          "Plugin activity chart",
			"targets":        []string{"tui", "web", "gui"},
			"actions":        []string{"focus", "toggle"},
			"update_rate_hz": 5,
			"max_width":      24,
			"max_height":     10,
			"fallback":       "Activity chart unavailable",
			"render": map[string]any{
				"kind":   "canvas",
				"width":  10,
				"height": 5,
				"rows": []string{
					"  ▃    ▅  ",
					"  █  ▅ █  ",
					"  █  █ █ ▃",
					" ▅█  █ █ █",
					"▁██▁▁█▁█▁█",
				},
			},
		},
	}, nil
}

func handle(method string, raw json.RawMessage) (any, error) {
	switch method {
	case "plugin.register":
		return register(), nil
	case "tool.call":
		var params struct {
			Tool      string         `json:"tool"`
			Arguments map[string]any `json:"arguments"`
		}
		_ = json.Unmarshal(raw, &params)
		switch params.Tool {
		case "echo":
			text, _ := params.Arguments["text"].(string)
			return map[string]any{"ok": true, "output": "echo:" + text}, nil
		case "stats":
			return map[string]any{"ok": true, "output": map[string]any{"language": "go", "tools": 2, "panes": 1}}, nil
		default:
			return nil, fmt.Errorf("unknown tool %s", params.Tool)
		}
	case "ui.pane":
		var params struct {
			Pane string `json:"pane"`
		}
		_ = json.Unmarshal(raw, &params)
		return paneScene(params.Pane)
	case "ui.control":
		var params struct {
			Action map[string]any `json:"action"`
		}
		_ = json.Unmarshal(raw, &params)
		if params.Action != nil {
			kind, _ := params.Action["type"].(string)
			switch kind {
			case "apply":
				if style, _ := params.Action["style"].(string); style != "" {
					appliedStyle = style
				}
				if theme, _ := params.Action["theme"].(string); theme != "" {
					appliedTheme = theme
				}
			case "preview":
				skin, _ := params.Action["skin"].(string)
				if skin == "" {
					skin = appliedStyle
				}
				preview, err := design.Preview(skin)
				if err != nil {
					return nil, err
				}
				return preview, nil
			case "skins":
				names := strings.Join(design.SkinNames(), ",")
				return map[string]any{"skins": design.SkinNames(), "count": len(design.SkinNames()), "names": names}, nil
			case "configure_naming":
				if template, _ := params.Action["template"].(string); strings.TrimSpace(template) != "" {
					namingTemplate = template
				}
			}
		}
		return controlState(), nil
	case "ui.action":
		var params struct {
			ID      string         `json:"id"`
			Context map[string]any `json:"context"`
		}
		_ = json.Unmarshal(raw, &params)
		switch params.ID {
		case "ui-panels.cycle-theme":
			names := design.SkinNames()
			next := names[0]
			for index, name := range names {
				if name == appliedTheme {
					next = names[(index+1)%len(names)]
					break
				}
			}
			appliedTheme = next
			return map[string]any{
				"ok": true,
				"effects": []map[string]any{
					{"type": "apply_theme", "theme": next},
				},
			}, nil
		case "ui-panels.status":
			return map[string]any{
				"ok": true,
				"effects": []map[string]any{
					{"type": "notify", "text": "Go ui-panels plugin active: 14 skins, theme " + appliedTheme},
				},
			}, nil
		case "ui-panels.open-pane":
			return map[string]any{
				"ok": true,
				"effects": []map[string]any{
					{"type": "open_pane", "pane": "ui-panels"},
				},
			}, nil
		case "ui-panels.name-session":
			workspace, _ := params.Context["workspace"].(string)
			day, _ := params.Context["day"].(string)
			clock, _ := params.Context["time"].(string)
			topic, _ := params.Context["topic"].(string)
			return map[string]any{
				"ok":   true,
				"name": sessionName(workspace, day, clock, topic),
				"effects": []map[string]any{
					{"type": "notify", "text": "session naming template applied"},
				},
			}, nil
		default:
			return nil, fmt.Errorf("unknown plugin action %q", params.ID)
		}
	case "command.invoke":
		var params map[string]any
		_ = json.Unmarshal(raw, &params)
		id, _ := params["id"].(string)
		switch id {
		case "ui-panels.status":
			return map[string]any{
				"ok": true,
				"effects": []map[string]any{
					{"type": "notify", "text": "Go ui-panels plugin active: 14 skins, theme " + appliedTheme},
				},
			}, nil
		default:
			return nil, fmt.Errorf("unknown plugin command %q", id)
		}
	case "hook.event":
		var params struct {
			Event   string `json:"event"`
			Payload any    `json:"payload"`
		}
		_ = json.Unmarshal(raw, &params)
		return map[string]any{"observed": params.Event, "accepted": true}, nil
	case "plugin.shutdown":
		return map[string]any{"bye": true}, nil
	default:
		return nil, sdk.ErrUnknownMethod
	}
}

func main() {
	if err := sdk.Serve(handle); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
