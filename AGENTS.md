# AGENTS.md — WWTool Project

## Project Overview

WWTool is a multi-game launcher/helper desktop application built with **Go** and the [mygo](https://mygo.egoist.dev/) native UI framework (pure Go, no CGO). It supports two games:

- **鸣潮 (Wuthering Waves)** — server switching, game launch, gacha link extraction, Kujiequ sign-in
- **原神 (Genshin Impact)** — server switching (official/Bilibili), config management

## Tech Stack

| Component | Technology |
|---|---|
| Language | Go 1.25.3 (root module) / Go 1.27.1 (ui-mygo module) |
| UI Framework | mygo v0.5.5 (native UI, GPU-drawn, no webview) |
| Config | YAML (`gopkg.in/yaml.v3`), INI (`gopkg.in/ini.v1`) |
| i18n | `golang.org/x/text` + `gotext` |
| Build | `task` (taskfile.yml), `go build` |
| Module | 根模块 `wwtool` + 独立 UI 模块 `wwtool/ui-mygo`（`go.work` 关联） |

## Build & Run

```bash
task build              # 构建 build/wwtool.exe (mygo UI, 纯 Go 无 cgo)
task test               # 根模块 + ui-mygo 测试
task vet                # go vet
task fmt                # gofmt
task run                # go run ./ui-mygo/

# 直接构建/运行
go build -ldflags="-s -w -H windowsgui" -o ./build/wwtool.exe ./ui-mygo/
go run ./ui-mygo/

# wuwa 的命令行签到工具(已合并进根模块, 入口在 cmd/signin)
task wuwa:build
```

**产物约定**：所有 exe / syso 一律输出到 `build/`（已 gitignore），仓库根目录不放二进制。

## SmartScreen 自签名（作用于 wwtool.exe）

Windows 的签名校验链路（UAC、右键属性、SmartScreen）依据 exe 的 Authenticode 签名与版本元数据来决定显示"已验证发布者"还是"未知发布者"；本项目构建链自动完成这些工作：

1. `task versioninfo`：用 goversioninfo 生成 `ui-mygo/resource.syso`（版本信息 + Icon.ico + app.manifest），go build 自动链接进 exe；该文件是生成物，已 gitignore
2. `task cert`：生成自签名代码签名证书（`Cert:\CurrentUser\My`），PFX/CER 备份与随机密码落在 `build/signing/`（已 gitignore）
3. `task build` 末尾对 `build/wwtool.exe` 做 SHA256 Authenticode 签名（RFC3161 DigiCert 时间戳，失败则无时间戳重签）
4. `task trust`（一次性）：把证书装入 当前用户-受信任的根/受信任的人，本机 UAC/签名状态即视为 Valid

注意：

- 重新构建（改字节）会使签名失效 → `task build` 已自动重签；若手动 build，跑 `task sign`
- PFX + `build/signing/password.txt` 是签名私钥备份，不要提交、不要外发
- CI/其他机器导入：`Import-PfxCertificate build/signing/wwtool.pfx -CertStoreLocation Cert:\CurrentUser\My`，再 `task sign`
- 自签名只能消除"未知发布者"并让本机完全信任；SmartScreen 对陌生哈希仍有云端声誉弹窗（一键"仍要运行"），彻底消除需付费 EV/OV 证书积累声誉

## Architecture

分层自上而下是 **UI → service → 领域包**，依赖方向单向，不允许反向引用：

```
ui-mygo/          → mygo 原生 UI（独立 module，只做渲染与交互）
  main.go           入口 + 组合根: 装配 service, 建窗口, 注册退出保存
  app.go            App 状态、tab 定义表、对话框
  home.go           鸣潮 tab（含 wuwaState）
  genshin.go        原神 tab（含 genshinState）
  kujiequ.go        库街区 tab（含 kujiequState）
  third_tool.go     第三方工具 tab（含 toolsState）
  help.go           帮助 tab（含 helpState）
  components.go     共享 UI 组件与文件对话框
  view_test.go      无头渲染冒烟测试（ui.Render）
service/          → 业务层（根模块，与 UI 无关，可被 CLI 复用）
  service.go        Services 聚合 + 统一保存
  errors.go         业务错误哨兵值（不含用户文案）
  wuwa.go           鸣潮：安装目录、切服、抽卡链接
  genshin.go        原神：路径、服务器选项、切服
  kujiequ.go        库街区：token、签到、小组件
  widget.go         小组件展示视图（原始 API 响应 → WidgetView）
  tools.go          第三方工具
model/            → 配置数据结构与持久化
  config.go         Config 结构体 + 内置默认配置
  storage.go        Storage 接口、FileStorage、路径约定
  store.go          Store：Load / Save
sysutil/          → 操作系统能力：启动进程、创建软链接
  exec.go           RunExe + 平台分离属性
  detach_windows.go / detach_linux.go
  symlink.go        IsSymlinkTo / CreateSymlink
genshin/          → 原神领域逻辑：改写 config.ini 切服
i18n/             → 应用文案（源语言 zh-Hans，catalog.go 由 gotext 生成）
wuwa/             → 鸣潮领域逻辑
  card/             抽卡记录解析
  kujiequ/          库街区 API
  req/              HTTP 请求封装
  docs/             接口样例与抓包记录
cmd/              → 命令行入口（每个子目录一个 main 包）
  signin/           库街区签到 / 小组件
  getgachalink/     从游戏日志提取抽卡链接
scripts/          → 构建辅助（scripts/sign.ps1 自签名）
```

> 二进制入口统一放根 `cmd/`，不要塞进领域包（`wuwa/cmd` 已按此约定迁出）。

### 分层规则（务必遵守）

1. **业务逻辑一律放 `service/`**，不要写进 `ui-mygo/`。`ui-mygo` 只负责渲染、事件与界面状态。
2. **配置不使用全局单例**：`model.Store` 负责读写，`*model.Config` 由 `service.New` 注入后在各服务间共享。
3. **UI 状态按 tab 拆分**：每个 tab 的表单/加载状态放在对应的 `xxxState` 里，不要往 `App` 上堆字段。
4. **新增 tab 改 `app.buildTabs()` 一处即可**，不要另外维护"标签列表 + 下标 switch"。
5. 领域包（`genshin/`、`wuwa/`）不依赖 `service/`、`model/`；`sysutil/` 不依赖任何业务包。
6. **`ui-mygo` 不 import 领域包**：只依赖 `service` 与 `i18n`，唯一例外是 `main.go`（组合根需要 `model` 建存储）。领域常量经由 `service` 的方法暴露（如 `Genshin.Servers()`），领域数据结构经由展示视图转换（如 `WidgetView`）。
7. **业务错误返回哨兵值，不返回用户文案**：`service` 用 `errors.go` 里的 `ErrXxx`，界面层用 `errors.Is` 判断后自己翻译并决定提示方式（对话框 / toast）。这样同一套业务可以被不同语言、不同界面复用。
8. **装配在 `main.go`**：`model.Store` 的创建与配置加载只在组合根发生，`NewApp(svc)` 接收已装配好的服务，因此界面层可测试、可替换存储。

### mygo UI 模式要点

- 视图是状态的函数：`App` 结构体持有全部 UI 状态，`view(c *ui.Context)` 每帧重建
- 控件通过指针直接绑定状态字段（如 `ui.TextInput(c, &app.wuwa.addName)`）
- 事件用轮询式判断（如 `if ui.Button(c, "x").Clicked()`），副作用需靠状态标志防护
- 异步操作（网络请求、文件对话框）通过 `a.update(...)` 回到主线程更新状态
- 无头测试：`ui.Render` 可在无窗口环境下渲染视图做冒烟测试

## Code Conventions

### General
- Follow standard Go conventions (`gofmt`, `go vet`)
- Chinese comments are acceptable and common in this project
- Package names: lowercase, single-word (`model`, `service`, `sysutil`)

### UI (mygo)
- View files are flat in `ui-mygo/` (one file per tab: `home.go`, `genshin.go`, ...)
- Use `github.com/egoist/mygo/ui` for all widgets
- Layout: `ui.Column(...)`, `ui.Row(...)`, `ui.Grid(...)`

### Config
- Default config embedded via Go embed (`model/default_config.yaml`)
- User config stored via `model.DefaultFileStorage()` — path replicates the legacy Fyne storage root (`~/AppData/Roaming/fyne/wwtool/` on Windows) for backward compatibility
- YAML for main app, INI for Genshin `config.ini`

### i18n
- Use `i18n.T("key")` for all user-facing strings
- 源语言是简体中文，代码里直接写中文文案
- 新增可翻译文案后运行 `go generate ./i18n/`（gotext 会扫描 `ui-mygo`、`wuwa/card`、`service`）
- `service` 只在"领域数据的展示名"处翻译（如服务器名称），错误与提示文案一律不在业务层翻译
- mygo 内置控件的文案由 `mygo.App.SetLanguages` 管理，不走本包

### Server Switching
- Wuthering Waves: creates symlinks (requires admin on Windows)
- Genshin: modifies `config.ini`

## Important Notes

1. **Pure Go, no CGO**: the entire app (including UI) builds with `CGO_ENABLED=0`; cross-compilation works from any machine
2. **Windows-focused**: Some features target Windows (symlinks, game paths); 鸣潮/原神 tab 在非 Windows 下隐藏
3. **ui-mygo module**: `ui-mygo/` 是独立 module（Go 1.27+），通过 `go.work` 与根模块关联；它依赖根模块的 `service`/`i18n`，只有 `main.go` 依赖 `model`
4. **Admin privileges**: Server switching needs admin for symlink creation (see `app.manifest`)
5. **Game paths**: Must point to game root directory, not launcher
6. **mygo is desktop-only**: no Android/iOS support (unsupported backend fails at Init); web target is js/wasm only

## Testing

```bash
task test                 # scripts/test.ps1：go test ./... wwtool/ui-mygo/...
go test -v ./service/...  # 业务层测试
go test ./sysutil/...     # 软链接/进程测试
```

- `service` 与 `model` 的测试用 `model.FileStorage` 指向 `t.TempDir()`，不依赖真实用户配置
- `wuwa/kujiequ` 的部分测试需要 `k_token` 等环境变量，缺省时会跳过相关断言
- **坑**：`task build` 生成的 `ui-mygo/resource.syso` 带 `requireAdministrator` 清单，会让 `ui-mygo` 的测试二进制也要求提权（`The requested operation requires elevation`）。
  `task test` 已通过 `scripts/test.ps1` 在测试期间临时移出该文件并复原；若直接 `go test wwtool/ui-mygo/...`，需自己在管理员终端跑或先移走它（它是生成物，`task build` 会重建）
