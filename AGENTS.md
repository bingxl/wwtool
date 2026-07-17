# AGENTS.md — WWTool Project

## Project Overview

WWTool is a multi-game launcher/helper desktop application built with **Go** and **Fyne v2.7.0** UI framework. It supports two games:

- **鸣潮 (Wuthering Waves)** — server switching, game launch, gacha link extraction, Kujiequ sign-in
- **原神 (Genshin Impact)** — server switching (official/Bilibili), config management

## Tech Stack

| Component | Technology |
|---|---|
| Language | Go 1.25.3 |
| UI Framework | Fyne v2.7.0 |
| Config | YAML (`gopkg.in/yaml.v3`), INI (`gopkg.in/ini.v1`) |
| i18n | `golang.org/x/text` |
| Build | `task` (taskfile.yml), `go build`, `fyne package` |
| Module | `wwtool` |

## Build & Run

```bash
# Build (uses taskfile.yml)
task build              # Auto-detects OS
task build:windows      # Windows only
task build:linux        # Linux only
task build:android      # Android (needs NDK)

# Direct go build
go build -ldflags="-s -w -H windowsgui" -o ./wwtool.exe .

# Run
go run .

# Test
go test ./...
```

## Architecture (MVVM)

```
main.go           → Entry point, creates Fyne app + window
model/            → Data structures, config, storage paths
  config.go         Config struct, load/save, default_config.yaml
  fyne_storage.go   Fyne storage root URI helpers
view/             → UI components (Fyne widgets)
  app_ui.go         Main app layout, tabs
  game_select_ui.go Game selection UI
  genshin_ui.go     Genshin-specific UI
  kujiequ_ui.go     Kujiequ sign-in UI
  third_tool_ui.go  Third-party tool management UI
  help_ui.go        Help page
  components_ui.go  Reusable UI components
viewmodel/        → Business logic, data binding
  app_vm.go         Main app viewmodel
  genshin_vm.go     Genshin logic
  kujiequ_vm.go     Kujiequ logic
  third_tool_vm.go  Third-party tool logic
  lifecycle.go      App lifecycle events
lib/              → Core utilities
  cmd.go            Command execution helpers
  pathlink.go       Symlink creation (server switching)
  pathlink_test.go  Tests for pathlink
  detach_linux.go   Linux process detach
  detach_windows.go Windows process detach
i18n/             → Internationalization
  catalog.go        Message catalog
  tool.go           T() translation function
  locales/          Language files
genshin/          → Genshin-specific logic
  lib.go            Server switching implementation
wuwa/             → Wuthering Waves submodule (independent)
  card/             Gacha record parsing
  cmd/              CLI tools (signin, getgachalink)
  kujiequ/          Kujiequ API (sign-in, user info)
  req/              HTTP request handling
  server/           Server switching (symlink-based)
cmd/              → CLI tools
  binary_search/    Binary search utility
  diff/             File diff utility
```

## Code Conventions

### General
- Follow standard Go conventions (`gofmt`, `go vet`)
- Chinese comments are acceptable and common in this project
- Package names: lowercase, single-word (`view`, `model`, `lib`)

### UI (Fyne)
- View files follow `*_ui.go` naming
- Viewmodel files follow `*_vm.go` naming
- Use `fyne.io/fyne/v2` for all widgets
- Layout: `container.NewVBox()`, `container.NewHBox()`, `container.NewGridWithColumns()`

### Config
- Default config embedded via Go embed (`model/default_config.yaml`)
- User config stored in Fyne app storage directory
- YAML for main app, INI for Genshin config.ini

### i18n
- Use `i18n.T("key")` for all user-facing strings
- Keys are in Chinese (source language)
- Add new keys to `i18n/locales/` files

### Server Switching
- Wuthering Waves: creates symlinks (requires admin on Windows)
- Genshin: modifies `config.ini` + manages `PCGameSDK.dll`

## Important Notes

1. **CGO dependency**: Fyne uses CGO; cross-compilation is limited
2. **Windows-focused**: Most features target Windows (symlinks, game paths)
3. **Wuwa submodule**: `wuwa/` is an independent module with its own `taskfile.yml`, `go.mod`, and build system
4. **Admin privileges**: Server switching needs admin for symlink creation
5. **Game paths**: Must point to game root directory, not launcher

## Testing

```bash
go test ./...                    # All tests
cd wuwa && go test ./...         # Wuwa submodule tests
go test -v ./lib/...             # Specific package
```
