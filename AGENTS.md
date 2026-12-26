# AGENTS.md — WWTool Project

## Project Overview

WWTool is a multi-game launcher/helper app built with **Go** and the [mygo](https://mygo.egoist.dev/) native UI framework: a Windows desktop app (pure Go, no CGO) plus an **Android** app packaged by the mygo CLI. Because the phone build only shows the Kujiequ page, the Android UI ships a single tab. The app covers two games:

- **鸣潮 (Wuthering Waves)** — server switching, game launch, gacha link extraction, Kujiequ sign-in
- **原神 (Genshin Impact)** — server switching (official/Bilibili), config management

## Tech Stack

| Component | Technology |
|---|---|
| Language | Go 1.26 (root module) / Go 1.27.3+ (ui-mygo module) |
| UI Framework | mygo v0.10.0 (native UI, GPU-drawn, no webview) |
| Config | YAML (`gopkg.in/yaml.v3`), INI (`gopkg.in/ini.v1`) |
| i18n | `golang.org/x/text` + `gotext` |
| Build | `task` (taskfile.yml), `go build`, `go tool mygo build`（Android） |
| Module | 根模块 `wwtool` + 独立 UI 模块 `wwtool/ui-mygo`（`go.work` 关联） |

## Build & Run

```bash
task build              # 构建 build/wwtool.exe (mygo UI, 纯 Go 无 cgo)
task test               # 根模块 + ui-mygo 测试（含 -tags mobile 的手机布局测试）
task vet                # go vet（桌面 + -tags mobile）
task fmt                # gofmt
task run                # go run ./ui-mygo/

task android:doctor     # 检查 Android 工具链（SDK / NDK / JDK / adb / 设备）
task android            # 打包 build/android/*.apk + *.aab（首次自动生成上传签名密钥）
task android:arm64      # 只打 arm64 一个 ABI，真机调试更快
task android:debug      # debug 包（Gradle 调试密钥签名）
task android:key        # 只生成上传签名密钥，幂等

# 直接构建/运行
go build -ldflags="-s -w -H windowsgui" -o ./build/wwtool.exe ./ui-mygo/
go run ./ui-mygo/

# wuwa 的命令行签到工具(已合并进根模块, 入口在 cmd/signin)
task wuwa:build
```

**产物约定**：所有 exe / syso / apk / aab 一律输出到 `build/`（已 gitignore），仓库根目录不放二进制。

## SmartScreen 自签名（作用于 wwtool.exe）

Windows 的签名校验链路（UAC、右键属性、SmartScreen）依据 exe 的 Authenticode 签名与版本元数据来决定显示"已验证发布者"还是"未知发布者"；本项目构建链自动完成这些工作：

1. `task versioninfo`：用 goversioninfo 生成 `ui-mygo/resource_windows_amd64.syso`（版本信息 + Icon.ico + app.manifest），go build 自动链接进 exe；该文件是生成物，已 gitignore。**文件名必须带 `_windows_amd64` 后缀**：带平台后缀的 syso 只在该目标下参与编译，否则 Android 构建会把这个 Windows COFF 对象交给 NDK 的 lld，报 `unknown file type`
2. `task cert`：生成自签名代码签名证书（`Cert:\CurrentUser\My`），PFX/CER 备份与随机密码落在 `build/signing/`（已 gitignore）
3. `task build` 末尾对 `build/wwtool.exe` 做 SHA256 Authenticode 签名（RFC3161 DigiCert 时间戳，失败则无时间戳重签）
4. `task trust`（一次性）：把证书装入 当前用户-受信任的根/受信任的人，本机 UAC/签名状态即视为 Valid

注意：

- 重新构建（改字节）会使签名失效 → `task build` 已自动重签；若手动 build，跑 `task sign`
- PFX + `build/signing/password.txt` 是签名私钥备份，不要提交、不要外发
- CI/其他机器导入：`Import-PfxCertificate build/signing/wwtool.pfx -CertStoreLocation Cert:\CurrentUser\My`，再 `task sign`
- 自签名只能消除"未知发布者"并让本机完全信任；SmartScreen 对陌生哈希仍有云端声誉弹窗（一键"仍要运行"），彻底消除需付费 EV/OV 证书积累声誉

## Android 打包

Android 版由 mygo CLI 打包（`task android` → `scripts/android.ps1`），与桌面构建链相互独立：

1. `ui-mygo/mygo.json` 是 mygo 的工程配置：`identifier: cn.bingx.wwtool`、`main: "."`、`out: "../build"`、`minSdk 26`、自适应图标与上传密钥路径
2. `ui-mygo/go.mod` 用 `tool github.com/egoist/mygo/cmd/mygo` 固定 CLI 版本，脚本执行 `go tool mygo build`（在 `ui-mygo/` 下运行）
3. Go 代码按 ABI（arm64-v8a / armeabi-v7a / x86_64）交叉编译成 **CGO 共享库**（NDK clang 链接），Gradle 宿主工程由 mygo 生成在 `ui-mygo/.mygo/android` 并产出 `.apk` / `.aab`
4. 签名：首次运行生成 `build/signing/android.jks`（alias `wwtool`）与随机口令 `build/signing/android-password.txt`，脚本导出 `MYGO_ANDROID_KEYSTORE_PASSWORD` / `MYGO_ANDROID_KEY_PASSWORD` 后打包；密钥缺失时才回退 debug 签名
5. 产物：正式包在 `build/android/`（`ww-tool-<version>.apk` + `.aab`，默认三 ABI；`task android:arm64` 只打 arm64，同名文件会覆盖正式包），debug 包在 `build/android-debug/android/`

注意：

- **Android 是唯一需要 CGO 的目标**：桌面端仍是纯 Go；打包必须装 Android SDK + NDK + JDK（`task android:doctor` 检查）
- 上传密钥是发布身份，`build/signing/` 不提交、不外发；丢失后无法用同一身份更新已安装的应用
- 手机配置落在 Android 宿主设置的 `HOME`/`XDG_CONFIG_HOME`（应用私有 `files/`）下，仍是 `fyne/wwtool/config.yaml` 相对路径，`model.DefaultFileStorage()` 无需特判
- `mygo.json` 只影响 Android（以及将来走 CLI 的桌面打包）；`task build` 的 exe 仍由 `go build` + syso + 自签名生成

### 打包链路上的两处变通（升级 mygo 后可复查）

1. **`gradlew.bat` 缺失**：mygo v0.10.0 在 Windows 下执行 `<.mygo/android>/gradlew.bat`，但它内嵌的 Gradle 宿主只带 `gradlew`（POSIX 脚本）。`scripts/android.ps1` 会在构建前预置一份最小 `gradlew.bat`（调用 `org.gradle.wrapper.GradleWrapperMain`）；mygo 只写它内嵌的文件，不会删除该文件。上游修好后这段是空操作。
2. **JDK 版本**：Gradle 8.14.3 只支持 JDK ≤ 24，而 AGP 要求 ≥ 17；本机若 `JAVA_HOME` 指向 JDK 25，会报 `Unsupported class file major version 69`。脚本会挑一个 17~24 的 JDK（`JAVA_HOME`、`Program Files\Java`、`Program Files\Microsoft`、Android Studio JBR、`build/toolchain/jdk-21`）只给本次打包用，找不到才从清华镜像取 Temurin 21 到 `build/toolchain/`（已 gitignore）。

另：Gradle 发行包从 services.gradle.org 下载常超时（国内网络）。包装器会读 `~/.gradle/wrapper/dists/gradle-8.14.3-bin/<hash>/gradle-8.14.3-bin.zip`，把腾讯云镜像（`https://mirrors.cloud.tencent.com/gradle/`）的同名 zip 放到该目录即可免下载。

## Architecture

分层自上而下是 **UI → service → 领域包**，依赖方向单向，不允许反向引用：

```
ui-mygo/          → mygo 原生 UI（独立 module，只做渲染与交互）
  main.go           入口 + 组合根: 装配 service, 交由平台代码开窗, 注册退出保存
  app.go            App 状态、tab 定义、对话框与主线程辅助（平台无关）
  app_desktop.go    桌面装配（!android && !mobile）: platformState、六个 tab、tab 栏视图、进程轮询
  app_mobile.go     手机装配（android || mobile）: 只有库街区一个页面、无 tab 栏、安全区留白
  home.go           鸣潮 tab（仅桌面）
  home_state.go     鸣潮 tab 的状态与下拉/启动参数同步逻辑（仅桌面）
  gacha.go          抽卡分析 tab 的状态、账号切换与异步操作（仅桌面）
  gacha_view.go     抽卡分析 tab 的渲染与格式化辅助函数（仅桌面）
  genshin.go        原神 tab（含 genshinState，仅桌面）
  kujiequ.go        库街区 tab 的状态、token 管理与异步操作（桌面与手机共用）
  kujiequ_widgets.go  小组件卡片布局与渲染（桌面与手机共用）
  third_tool.go     第三方工具 tab（含 toolsState，仅桌面）
  help.go           帮助 tab（含 helpState，仅桌面）
  components.go     共享 UI 组件（桌面与手机共用）
  components_desktop.go  文件/目录选择对话框（仅桌面）
  mygo.json         mygo 工程配置（Android 打包用）
  resources/        应用图标（icon.png 与自适应图标前景 icon-foreground.png）
  view_test.go      桌面端无头渲染冒烟测试（ui.Render）
  view_mobile_test.go  手机端布局测试（-tags mobile 在桌面主机上跑）
  testhelpers_test.go  两套测试共用的 App 装配
service/          → 业务层（根模块，与 UI 无关，可被 CLI 复用）
  service.go        Services 聚合 + 统一保存
  errors.go         业务错误哨兵值（不含用户文案）
  wuwa.go           鸣潮：安装目录、切服、启动参数
  gacha.go          抽卡记录：按选中游戏目录获取参数、data/<playerID>/ 存储、账号切换与分析视图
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
kurobbs/          → 库街区 API 客户端：角色查询、签到、小组件（与具体游戏领域解耦）
httpx/            → 通用 HTTP 客户端封装：统一超时、状态码检查
wuwa/             → 鸣潮领域逻辑
  card/             抽卡记录：日志解密与链接解析、13 类卡池查询、pool.json/data.json 读写、保底分析（对齐 leck995/WutheringWavesTool）
cmd/              → 命令行入口（每个子目录一个 main 包）
  signin/           库街区签到 / 小组件（复用 model.Store 配置与 kurobbs 客户端）
  getgachalink/     从游戏日志提取抽卡链接（-game 指定游戏根目录）
docs/             → 库街区接口样例与抓包记录
scripts/          → 构建辅助（sign.ps1 自签名、test.ps1 测试、android.ps1 Android 打包）
  cloudflare/       Cloudflare Worker 脚本
```

> 二进制入口统一放根 `cmd/`，不要塞进领域包（`wuwa/cmd` 已按此约定迁出）。

### 分层规则（务必遵守）

1. **业务逻辑一律放 `service/`**，不要写进 `ui-mygo/`。`ui-mygo` 只负责渲染、事件与界面状态。
2. **配置不使用全局单例**：`model.Store` 负责读写，`*model.Config` 由 `service.New` 注入后在各服务间共享。
3. **UI 状态按 tab 拆分**：每个 tab 的表单/加载状态放在对应的 `xxxState` 里，不要往 `App` 上堆字段。
4. **新增 tab 改两个 `buildTabs()`**：`app_desktop.go`（桌面六个 tab）与 `app_mobile.go`（手机只有库街区）各一处，不要另外维护"标签列表 + 下标 switch"。
5. 领域包（`genshin/`、`wuwa/`、`kurobbs/`）不依赖 `service/`、`model/`；基础设施包（`sysutil/`、`httpx/`）不依赖任何业务包。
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
- 鸣潮启动参数存 `Config.LaunchArgs` (`launch-args`, 默认 `-krqlv=hd`)：界面可编辑整串参数，`-krqlv` 档位 `sd`/`hd`/`uhd` 由 `service.Wuwa.QualityLevels()` 提供并以下拉切换；旧配置缺该字段时 `Store.Load` 补默认值，显式空串表示不传参数（`sysutil.SplitArgs` 负责切分 argv）

### i18n
- Use `i18n.T("key")` for all user-facing strings
- 源语言是简体中文，代码里直接写中文文案
- 新增可翻译文案后运行 `go generate ./i18n/`（gotext 会扫描 `ui-mygo`、`wuwa/card`、`service`、`kurobbs`）
  - 生成指令用 `go run golang.org/x/text/cmd/gotext@v0.44.0` 现场编译工具：全局 `gotext` 二进制若由旧版 Go 编译，在 Go 1.27 下解析标准库会失败，报 `encoding/json/v2 (invalid package name)` 之类的错
- `service` 只在"领域数据的展示名"处翻译（如服务器名称），错误与提示文案一律不在业务层翻译
- mygo 内置控件的文案由 `mygo.App.SetLanguages` 管理，不走本包

### Server Switching
- Wuthering Waves: creates symlinks (requires admin on Windows)
- Genshin: modifies `config.ini`

## Important Notes

1. **桌面端 Pure Go, no CGO**: 桌面 UI 用 `CGO_ENABLED=0` 构建，任意机器可交叉编译；**Android 例外**，Go 代码以 CGO 共享库链接，需要 SDK + NDK + JDK
2. **Windows-focused**: Some features target Windows (symlinks, game paths); 鸣潮/原神 tab 在非 Windows 下隐藏
3. **ui-mygo module**: `ui-mygo/` 是独立 module（Go 1.27.3+，跟随 mygo 要求），通过 `go.work` 与根模块关联；它依赖根模块的 `service`/`i18n`，只有 `main.go` 依赖 `model`
4. **Admin privileges**: Server switching needs admin for symlink creation (see `app.manifest`)
5. **Game paths**: Must point to game root directory, not launcher
6. **平台拆分靠构建标记**: 桌面代码 `!android && !mobile`，手机代码 `android || mobile`；`mobile` 标记让手机布局能在桌面主机上 `go test`。平台独有状态放 `platformState`（`app_desktop.go` / `app_mobile.go` 各自定义），共用状态留在 `App`

## Testing

```bash
task test                        # scripts/test.ps1：桌面 + -tags mobile 的手机布局测试
go test -v ./service/...         # 业务层测试
go test ./sysutil/...            # 软链接/进程测试
go test -tags mobile ./ui-mygo/  # 只跑手机端视图测试（桌面主机的替代方案）
```

- `service` 与 `model` 的测试用 `model.FileStorage` 指向 `t.TempDir()`，不依赖真实用户配置
- `kurobbs` 的部分测试需要 `k_token` 等环境变量，缺省时会跳过相关断言
- 环境变量模板在根目录 `.env.example`，本地凭据与抽卡数据不提交
- **坑**：`task build` 生成的 `ui-mygo/resource_windows_amd64.syso` 带 `requireAdministrator` 清单，会让 `ui-mygo` 的测试二进制也要求提权（`The requested operation requires elevation`）。
  `task test` 已通过 `scripts/test.ps1` 在测试期间临时移出该文件并复原；若直接 `go test wwtool/ui-mygo/...`，需自己在管理员终端跑或先移走它（它是生成物，`task build` 会重建）
