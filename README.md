# 简介
wwtool 是一个用于 `鸣潮` 的小工具

实现的功能有
- b服/官服 切换
- 启动游戏
- 获取抽卡链接

详细操作方法见软件的帮助页

# 添加manifest
安装rsrc `go get github.com/akavel/rsrc`

使用 rsrc 操作 `rsrc -manifest app.manifest -ico icon.icon -o resource.syso`

# 打包
1. 使用go直接打包 `go build -ldflags="-s -w -H windowsgui" .`
2. 或使用 task `task build`

> UI 已从 Fyne 迁移到 [gogpu/ui](https://github.com/gogpu/ui)（纯 Go，无 cgo），
> 因此不再需要 `fyne` 命令行工具；`fyne package` 的安卓打包任务也已移除。