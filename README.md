# wwtool

面向 `鸣潮` / `原神` 的多游戏启动助手，UI 使用 [mygo](https://mygo.egoist.dev/)（原生 UI，无 webview）：Windows 桌面版纯 Go 无 cgo，另有 Android 手机版（由 mygo CLI 打包，手机端只保留「库街区」一页）。

已实现的功能：

- 鸣潮：b服/官服 切换、启动游戏（可自定义启动参数与 `-krqlv` 资源档位）、获取抽卡链接、库街区签到与小组件展示
- 原神：官服/b服 切换（改写 `config.ini`）、配置管理
- 库街区（桌面与手机通用）：token 管理、签到、小组件展示

详细操作方法见软件内的帮助页。

# 代码结构

```
ui-mygo/    mygo 原生 UI（独立 module，只做渲染与交互）
service/    业务层（与 UI 无关，可被命令行复用）
model/      配置数据结构与持久化
sysutil/    启动进程、软链接等系统能力
genshin/    原神切服（改写 config.ini）
wuwa/       鸣潮领域逻辑（抽卡记录）
  card/     抽卡日志解析、卡池查询、本地存储与分析
kurobbs/    库街区 API 客户端（签到、角色、小组件）
httpx/      通用 HTTP 客户端封装（超时与状态码检查）
i18n/       应用文案（源语言 zh-Hans）
cmd/        命令行入口（signin 签到 / getgachalink 抽卡链接）
docs/       接口样例与抓包记录
scripts/    构建辅助脚本（自签名、测试、Android 打包、Cloudflare Worker）
```

依赖方向是单向的：`ui-mygo` → `service` → 领域包，`ui-mygo/` 之外的代码都不依赖 UI 框架。

# 构建

需要 Go 1.27.3+（mygo v0.10.0 的要求，见 `ui-mygo/go.mod`）。

```bash
task build     # 构建 build/wwtool.exe（自动生成版本信息/图标/manifest，并自签名）
task run       # 直接运行源码

task android:doctor   # 检查 Android 工具链（SDK / NDK / JDK / adb）
task android          # 打包 build/android/*.apk 与 *.aab（首次自动生成上传签名密钥）
```

不经 task 手动构建：

```bash
go run github.com/josephspurrier/goversioninfo/cmd/goversioninfo@v1.4.1 -64 \
  -icon Icon.ico -manifest app.manifest -o ui-mygo/resource_windows_amd64.syso versioninfo.json
go build -ldflags="-s -w -H windowsgui" -o build/wwtool.exe ./ui-mygo/
```

`ui-mygo/resource_windows_amd64.syso` 是**生成物**（已 gitignore），提供 exe 的图标、版本信息与「需要管理员权限」清单，由 `task build` 自动重建。
文件名必须带 `_windows_amd64` 后缀：Go 只把带平台后缀的 syso 用于对应目标，无后缀的会被 Android 构建一并交给 NDK 链接器，报 `unknown file type`。

# 目录约定

- **所有产物只落 `build/`**（含自签名证书备份、Android 上传密钥 `build/signing/`），仓库根目录不放 exe。
- 本机配置与凭据不提交：程序配置在 `%USERPROFILE%/AppData/Roaming/fyne/wwtool/config.yaml`（沿用旧版 fyne 路径），
  命令行与测试的环境变量模板见根目录 `.env.example`（复制为 `.env`，已 gitignore）。

# 其它命令

```bash
task test          # 根模块 + ui-mygo 测试（含手机布局；库街区测试需 k_token 等环境变量，缺失会跳过）
task vet           # go vet（桌面 + -tags mobile）
task fmt           # gofmt -w
task wuwa:build    # 构建库街区签到命令行 build/kurobbsautosignin.exe
```

自签名（消除「未知发布者」）：

```bash
task cert      # 生成自签名代码签名证书并备份到 build/signing/
task trust     # 把证书装入「当前用户-受信任的根/受信任的人」（一次性）
task sign      # 重新签名 build/wwtool.exe（改代码后 task build 会自动调用）
```
