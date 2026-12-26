package main

import (
	"log/slog"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"wwtool/i18n"
	"wwtool/service"
)

// T 翻译函数
var T = i18n.T

// tab ID, 用于按语义定位 tab 而不是按下标定位
const (
	tabWuwa    = "wuwa"
	tabGacha   = "gacha"
	tabGenshin = "genshin"
	tabKujiequ = "kujiequ"
	tabTools   = "tools"
	tabHelp    = "help"
)

// tab 一个标签页的定义
//
// 标签与渲染函数绑定在一起, 避免"标签列表"与"下标 switch"两处各写一遍导致错位
type tab struct {
	id     string
	label  string
	render func(c *ui.Context)
}

// App 应用状态
//
// mygo 的视图是状态的函数: view 每帧读取这些字段重建界面,
// 事件处理中直接修改字段, 框架负责重绘。
// 各 tab 的表单/加载状态按页拆到对应的 state 结构体里, 避免一个结构体堆满所有页面。
//
// 桌面与手机两套界面共用的状态放在本结构体, 平台独有的状态(鸣潮/原神/工具/帮助
// 四个桌面 tab 的表单与进程轮询)放在 platformState 里, 由 app_desktop.go 与
// app_mobile.go 各自定义。
type App struct {
	win *mygo.Window
	svc *service.Services

	// 当前选中的 tab 下标
	tab int
	// tabs 当前平台可用的 tab 定义, 在 New 时构建一次
	tabs []tab

	// 库街区 tab 的界面状态(桌面与手机共用)
	kujiequ kujiequState

	// ---- 对话框状态 ----
	dialog dialogState

	// pendingToast 异步操作完成后待展示的 toast, 在视图构建时消费
	pendingToast string

	platformState
}

// dialogState 各平台共用的对话框状态
type dialogState struct {
	infoOpen    bool   // 信息对话框
	infoTitle   string // 信息对话框标题
	infoMessage string // 信息对话框内容
}

// NewApp 基于已装配好的业务服务创建应用
//
// 装配(创建存储/加载配置)是 main 的职责, 界面层不关心配置从哪来,
// 因此本包不依赖 model, 测试时也能直接注入 service 的替身
func NewApp(svc *service.Services) *App {
	app := &App{svc: svc}
	app.initPlatform()
	app.tabs = app.buildTabs()
	return app
}

// SaveAll 保存所有配置
func (a *App) SaveAll() error {
	return a.svc.Save()
}

// persist 在交互修改配置后立即落盘
//
// 桌面端还有 OnQuit 兜底, 但 Android 上切后台、被系统回收都不会触发 OnQuit,
// 若只等退出时保存, 用户输入的 token / devcode 会在下次启动时丢失。
// 因此所有写配置的交互都必须当场调用本方法, 失败要显式告知用户。
func (a *App) persist() {
	if err := a.SaveAll(); err != nil {
		slog.Error("保存配置失败", "err", err)
		a.showInfo(T("提示"), T("保存配置失败")+"："+err.Error())
	}
}

// tabLabels 返回 tab 标签文本, 顺序与 tabs 一致
func (a *App) tabLabels() []string {
	labels := make([]string, len(a.tabs))
	for i, t := range a.tabs {
		labels[i] = t.label
	}
	return labels
}

// TabIndex 返回指定 ID 的 tab 下标, 不存在返回 -1
func (a *App) TabIndex(id string) int {
	for i, t := range a.tabs {
		if t.id == id {
			return i
		}
	}
	return -1
}

// ---- 对话框辅助 ----

// showInfo 打开信息对话框(主线程调用)
func (a *App) showInfo(title, message string) {
	a.dialog.infoTitle = title
	a.dialog.infoMessage = message
	a.dialog.infoOpen = true
}

// showInfoAsync 从任意 goroutine 打开信息对话框
func (a *App) showInfoAsync(title, message string) {
	a.update(func() { a.showInfo(title, message) })
}

// toastAsync 从任意 goroutine 安排一条 toast
func (a *App) toastAsync(message string) {
	a.update(func() { a.pendingToast = message })
}

// update 把状态修改切回主线程执行, 窗口尚未创建时直接同步执行
func (a *App) update(fn func()) {
	if a.win == nil {
		fn()
		return
	}
	a.win.Update(fn)
}

// infoDialog 渲染共用的信息对话框
func (a *App) infoDialog(c *ui.Context) {
	ui.AlertDialog(c, &a.dialog.infoOpen, a.dialog.infoTitle, a.dialog.infoMessage, T("确定"))
}

// consumeToast 消费待展示的 toast(供 goroutine 中的异步结果使用)
func (a *App) consumeToast(c *ui.Context) {
	if a.pendingToast != "" {
		c.Toast(a.pendingToast)
		a.pendingToast = ""
	}
}
