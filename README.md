# automata-plugin-ui-panels

Automata UI Go plugin adding the `echo` and `stats` tools, an inspector pane, a card block, a theme and skin catalog, a `/status` command and session naming behavior.

## Status

Pre-1.0, source-only. The plugin is distributed as source and local builds, not through a package registry. `dev` is the default integration branch and `main` is release-only. Feature and fix PRs target `dev` and are squash-merged; release PRs target `main` from `dev` with a merge commit. GitHub Actions workflows are currently disabled; run the local gates.

## Build and install

Prerequisites: Go 1.22. From a fresh clone:

```sh
bash scripts/bootstrap-dev.sh
go test ./...
go build -o /tmp/automata-plugin-ui-panels .
```

`bootstrap-dev.sh` clones the pinned `automata-plugin-sdk` sibling listed in `deps.toml` and installs the commit hook.

## Package layout

| Path                                                 | Contents                                                                                                                                                                              |
| ---------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `main.go`                                            | Plugin entrypoint; registers tools, pane, block, themes, controls, keybindings, `/status` command, event subscriptions and session naming; serves the plugin loop through `sdk.Serve` |
| `design/`                                            | Bundled design system: skin catalog, previews, theme roles and default UI document                                                                                                    |
| `cmd/emit/main.go`                                   | Command that prints the bundled design document as JSON                                                                                                                               |
| `plugin.toml`                                        | Manifest v2 declaring runtime capabilities and TUI, Web and GUI contributions                                                                                                         |
| `manifest_contract_test.go`, `design/design_test.go` | Manifest contract and design catalog tests                                                                                                                                            |
| `deps.toml`                                          | Pinned `automata-plugin-sdk` commit used by bootstrap                                                                                                                                 |

## Quickstart

Build the plugin, place it and its manifest in a workspace layer, and validate it:

```sh
go build -o /tmp/automata-plugin-ui-panels .
mkdir -p .automata/plugins/automata-ui
cp plugin.toml /tmp/automata-plugin-ui-panels .automata/plugins/automata-ui/
automata extensions plugins validate --root .
```

Print the bundled design document with:

```sh
go run ./cmd/emit
```

## Documentation

- Plugin contract and implementation: [plugin.toml](plugin.toml), [main.go](main.go)
- Design system: [design/design.go](design/design.go), [cmd/emit/main.go](cmd/emit/main.go)
- Umbrella docs: [plugin authoring](../automata/docs/plugin-authoring.md), [extensions](../automata/docs/extensions.md), [install](../automata/docs/install.md), [tui](../automata/docs/tui.md)

## Contributing

Use Angular commit messages with a DCO `Signed-off-by:` trailer (`git commit -s`), and open PRs against `dev`. See [CONTRIBUTING.md](CONTRIBUTING.md), [GOVERNANCE.md](GOVERNANCE.md) and [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).

Install hooks with `bash scripts/install-hooks.sh`. Run `bash scripts/ci/gates.sh`, `bash scripts/gates/config.sh` and `python3 scripts/ci/hygiene.py` before review; a missing tool is exit 2, never green. GitHub Actions workflows are currently disabled.

## Security

Follow [SECURITY.md](SECURITY.md) to report vulnerabilities; do not open a public issue for an exploitable defect.

## License

Licensed under MIT OR Apache-2.0. See [LICENSE-MIT](LICENSE-MIT) and [LICENSE-APACHE](LICENSE-APACHE).
