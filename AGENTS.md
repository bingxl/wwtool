# AGENTS.md — WWTool Project

## Project Overview

WWTool is a multi-game launcher/helper desktop application built with **Go** and the
**gogpu/ui** UI framework (pure Go, no CGO). It supports two games:

- **鸣潮 (Wuthering Waves)** — server switching, game launch, gacha link extraction, Kujiequ sign-in
- **原神 (Genshin Impact)** — server switching (official/Bilibili), config management

> **Migration note:** the UI was migrated from Fyne v2.7.0 to gogpu/ui. Fyne is no
> longer a dependency anywhere in the project. Everything that used to be a Fyne
> concept now has a gogpu/ui counterpart (see "UI (gogpu/ui)" below).
> `model.SetAppStorageRoot` still migrates an existing config from the legacy
> Fyne location (`<UserConfigDir>/fyne/<uniqueID>`) once.

## Tech Stack

| Component | Technology |
|---|---|
| Language | Go 1.25.3 |
| UI Framework | gogpu/ui v0.1.54 (+ gogpu v0.53.0, gg v0.52.3) |
| Theming | Material 3 painters (`github.com/gogpu/ui/theme/material3`) |
| Fonts | System CJK font registered at startup (see "CJK text rendering") |
| Config | YAML (`gopkg.in/yaml.v3`), INI (`gopkg.in/ini.v1`) |
| i18n | `golang.org/x/text` |
| Build | `task` (taskfile.yml), `go build` |
| Module | `wwtool` |

## Build & Run

```bash
# Build (uses taskfile.yml)
task build              # Auto-detects OS
task build:windows      # Windows only
task build:linux        # Linux only

# Direct go build
go build -ldflags="-s -w -H windowsgui" -o ./wwtool.exe .

# Run
go run .   # or: task run

# Test / deps
go test ./...   # or: task test
go mod tidy      # or: task tidy
```

## Architecture (MVVM)

```
main.go           → Entry point: gogpu.App (window/GPU) + ui/app.App (widget tree)
model/            → Data structures, config, storage paths
  config.go         Config struct, load/save, default_config.yaml
  storage.go        Config dir resolution + legacy Fyne config migration
view/             → UI components (gogpu/ui widgets)
  root_ui.go        Root widget (rebuild-on-change) + Window abstraction
  state.go          UI state that survives tree rebuilds (form values, sub-vms)
  theme.go          Material 3 theme shared by all widgets
  app_ui.go         Main app layout, tabs
  game_select_ui.go Game selection UI
  genshin_ui.go     Genshin-specific UI
  kujiequ_ui.go     Kujiequ sign-in UI
  third_tool_ui.go  Third-party tool management UI
  help_ui.go        Help page
  components_ui.go  Reusable UI components and widget factories
  filepick_ui.go    In-app file/folder picker (gogpu/ui has no native file dialog)
  fonts.go          Registers a system CJK font with the gogpu/ui font registry
  canvas.go         FontCanvas: routes text drawing through the CJK font
viewmodel/        → Business logic (plain fields + mutex, no UI framework types)
  app_vm.go         Main app viewmodel
  genshin_vm.go     Genshin logic
  kujiequ_vm.go     Kujiequ logic
  third_tool_vm.go  Third-party tool logic
  lifecycle.go      App lifecycle events (mapped onto gogpu.App hooks)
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

### UI (gogpu/ui)
- View files follow `*_ui.go` naming; viewmodel files follow `*_vm.go` naming
- `view` is the only package that imports `github.com/gogpu/ui/*`
- All imports must be framework-free in `model` and `viewmodel`
- Use `github.com/gogpu/ui` for all widgets; never add another UI toolkit

**Retained mode vs. Fyne's immediate updates.** gogpu/ui widgets are built with
functional options and are largely immutable afterwards, so the old
`SetOptions`/`SetText`/`Refresh` pattern does not apply. WWTool handles this with
`view.Root`, which **rebuilds the whole widget tree** when a viewmodel changes:

```go
win.Invalidate()   // mark the tree dirty (safe from any goroutine)
```

- Rebuilds happen on the UI thread (in `Layout`/`Draw`), only when marked dirty,
  so typing in a form is never interrupted.
- Form values that must survive a rebuild live in `view/uiState`
  (`addGameForm`, `addTokenForm`, `addToolForm`) and are fed back with
  `textfield.InitialValue` / `checkbox.Checked`.
- Sub-page viewmodels (Genshin/Kujiequ/ThirdTools) are cached in `uiState` so
  fetched data survives rebuilds.

**Widget construction helpers** are in `view/components_ui.go`
(`primaryButton`, `dangerButton`, `newEntry`, `newCheckbox`, `newDropdown`,
`grid`, `scrollPage`, `collapsibleWidget`, `card`, `separator`). Prefer them over
building widgets inline so theming and layout stay consistent.

**Fyne → gogpu/ui mapping used in this project:**

| Fyne | gogpu/ui |
|---|---|
| `container.NewVBox/HBox` | `primitives.VBox/HBox(...).Gap(n)` |
| `container.NewGridWithColumns(n, …)` | `grid(n, …)` helper (`view/components_ui.go`) |
| `container.NewAppTabs` | `tabview.New([]tabview.Tab{…})` |
| `container.NewVScroll` | `scrollview.New(content)` |
| `widget.NewLabel` | `primitives.Text(...)` |
| `widget.NewButton` | `button.New(button.TextOpt(...), button.OnClick(...))` |
| `widget.NewEntry` | `textfield.New(textfield.InitialValue(...), textfield.OnChange(...))` |
| `widget.NewCheck` | `checkbox.New(checkbox.Checked(...), checkbox.OnToggle(...))` |
| `widget.NewSelect` | `dropdown.New(dropdown.Items(…), dropdown.OnChange(…))` |
| `widget.NewAccordion` | `collapsible.New(collapsible.Title(...), collapsible.Content(...))` |
| `widget.NewSeparator` | `separator()` helper (1px `primitives.Box`) |
| `dialog.ShowInformation/ShowForm` | `dialog.New(dialog.Title/Content/Actions)` |
| `dialog.ShowFolderOpen/ShowFileOpen` | `window.PickFolder` / `window.PickFile` |
| `fyne.Do` | UI-thread work is done in `Root.Draw`/`Root.Layout` (e.g. auto-close timers) |
| `a.Clipboard().SetContent(s)` | `widget.ClipboardWrite(s)` |
| `binding.Int/String/StringList` | plain fields + `sync.RWMutex` in the viewmodel |

Note: `core/dialog`'s `Alert`/`Confirm` helpers do not render their `message`
argument in v0.1.54 — build dialogs with `dialog.Content(primitives.Text(...))`.

### CJK text rendering (important)

gogpu/ui v0.1.54 ships only the embedded **Inter** font (no CJK glyphs), and
`Canvas.DrawText`/`MeasureText` — which every material3 painter uses — always
resolve to it. `Canvas.DrawStyledText`/`MeasureStyledText` are the only
font-family-aware paths. WWTool handles this with **three** pieces — all three are
required:

1. `view.RegisterUIFonts()` (`view/fonts.go`) reads a system CJK font and
   registers it in the gogpu/ui font registry via
   `plugin.NewDefaultPluginContext().Assets.LoadFont(...)`. Bold is registered as
   a *separate family* using a bold font file, because the loader's registerer
   only ever registers Regular+Normal.
   Override with `WWTOOL_FONT` / `WWTOOL_FONT_BOLD`.
2. `view.WrapCanvas` (`view/canvas.go`) wraps the render canvas and redirects
   `DrawText`/`MeasureText` to the CJK family.
3. `view.InstallSceneFontAdapter()` (`view/canvas.go`) wraps the **scene
   recorder**. This one is easy to miss, and it was the cause of "Chinese still
   shows as boxes" after (1) and (2) were already in place: `Window.SetRoot`
   marks the root as a `RepaintBoundary`, so `widget.DrawTree` records the whole
   subtree into an internal `SceneCanvas` and replays it — bypassing the outer
   canvas entirely. Overlay content (dropdown popup, dialogs) is promoted the same
   way. `widget.RegisterSceneRecorder` is the public DI hook the `app` package
   registers in its `init`; WWTool re-registers it on top of
   `widget.GetSceneRecorderFactory()`. Must run **after** `RegisterUIFonts`.

Because of (2), `main.go` **drives its own render loop** instead of calling
`ui/desktop.Run`: `desktop.Run` owns its canvases, so a wrapped canvas cannot be
injected there. The loop in `run()` follows the documented minimal-app pattern
(`uiApp.Frame()` →
`canvas.Draw(cc => Window().DrawTo(WrapCanvas(render.NewCanvas(cc, …))))` →
`canvas.Render(dc.RenderTarget())`), plus clipboard registration, device-scale
sync, and `gg.CloseAccelerator()` on close.

**Regression check:** `offscreen.NewRenderer(...).Render(root)` goes through
`Window.DrawTo`, so it exercises the boundary/scene path — render it to a PNG and
look at it; Chinese must be legible, not boxes. Calling
`root.Draw(mockCtx, WrapCanvas(&uitest.MockCanvas{}))` bypasses the scene path and
will *not* catch a regression in (3).

### Performance & threading (learned the hard way)

The UI must never block on I/O, and the render loop must not be woken every frame.

1. **Never do network I/O on the UI thread.** All Kujiequ requests
   (`FetchWidgets`, `Signin`) run in a goroutine and refresh with
   `win.Invalidate()` when done; the page shows an explicit 加载中 placeholder.
   A synchronous request used to freeze the whole window — this was the main
   cause of "界面特别卡".
2. **`req.Client` in `wuwa/req` has a 15s timeout.** It was an unbounded
   `http.Client`, so a stalled server froze the caller forever. Keep the timeout.
3. **Auto-fetch only once per token.** `KujiequViewModel.BeginFetch(force)` guards
   with `attemptedToken`; without it a failed fetch would loop
   (失败 → Invalidate → 重建 → 再请求 → 再失败) and hammer the network. The
   "获取小组件" button passes `force=true` to retry manually.
4. **Auto-closing dialogs use a one-shot timer, not per-frame invalidation.**
   `Root.show()` schedules `time.AfterFunc(duration, r.wakeRenderLoop)`. The old
   version called `ctx.Invalidate()` from `Root.Draw` while a dialog was pending,
   which forced a full tree redraw at ~60fps for 2 seconds after *every* info
   dialog. `tickAutoClose` now only invalidates when it actually closed something.
5. **`Root.Invalidate()` must not call `MarkNeedsLayout()`.** It walks the parent
   chain and fires the Window's `onLayoutDirty` callback, which calls
   `RequestRedraw` — from a background goroutine that re-enters the render loop.
   Rebuilds are done by `Root.Draw` (which lays the new child out itself); the
   root's size is always the window size, so no extra layout pass is needed.
6. **Waking the loop needs the root marked dirty.** `Window.DrawTo` only
   re-records the root scene when `needsRedraw` is set; otherwise it *replays the
   cached scene* and `Root.Draw` never runs (→ the timer would never fire).
   `Root.wakeRenderLoop()` therefore calls `SetNeedsRedraw(true)` +
   `ctx.Invalidate()` + the injected `RequestRedraw`.

> Debugging tip: a stale-looking UI after a state change usually means the root
> scene was replayed instead of re-recorded. Check `needsRedraw`/`IsSceneDirty()`
> before suspecting the widget tree — and note that harnesses running headless
> (`app.New()` with no `WindowProvider`) clear `needsRedraw` in `Frame()`, so they
> replay stale scenes. Pass a `WindowProvider` stub when testing draw behaviour.

### Config
- Default config embedded via Go embed (`model/default_config.yaml`)
- User config lives in `<UserConfigDir>/<uniqueID>` (Windows: `%AppData%\wwtool`)
- Legacy configs are migrated from `<UserConfigDir>/fyne/<uniqueID>` on first run
- YAML for main app, INI for Genshin config.ini

### i18n
- Use `i18n.T("key")` for all user-facing strings
- Keys are in Chinese (source language)
- Add new keys to `i18n/locales/` files

### Server Switching
- Wuthering Waves: creates symlinks (requires admin on Windows)
- Genshin: modifies `config.ini` + manages `PCGameSDK.dll`

## Important Notes

1. **No CGO**: gogpu/ui is pure Go, so cross-compilation is no longer blocked
2. **GPU required**: rendering goes through gogpu/gg (Vulkan/Metal/DX12/GL);
   a GPU or software Vulkan (lavapipe) must be available
3. **CJK font is required**: see "CJK text rendering" above — without a system
   Chinese font, all Chinese text renders as tofu boxes
4. **Windows-focused**: Most features target Windows (symlinks, game paths)
5. **Wuwa submodule**: `wuwa/` is an independent module with its own `taskfile.yml`, `go.mod`, and build system
6. **Admin privileges**: Server switching needs admin for symlink creation
7. **Game paths**: Must point to game root directory, not launcher

## Testing

```bash
go test ./...                    # All tests
cd wuwa && go test ./...         # Wuwa submodule tests
go test -v ./lib/...             # Specific package
```
