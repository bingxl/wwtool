package main

import (
	"runtime"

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
	tabGenshin = "genshin"
	tabKujiequ = "kujiequ"
	tabTools   = "tools"
	tabHelp    = "help"
)

// tab 一个标签页的定义
//
// 标签与渲染函数绑定在一起, 避免"标签列表"与"下标 switch"两处各写一遍导致错位
type tab struct {
	id          string
	label       string
	windowsOnly bool // 依赖 Windows 特性(符号链接/config.ini)的 tab
	render      func(c *ui.Context)
}

// App 应用状态
//
// mygo 的视图是状态的函数: view 每帧读取这些字段重建界面,
// 事件处理中直接修改字段, 框架负责重绘。
// 各 tab 的表单/加载状态按页拆到对应的 state 结构体里, 避免一个结构体堆满所有页面
type App struct {
	win *mygo.Window
	svc *service.Services

	// 当前选中的 tab 下标
	tab int
	// tabs 当前平台可用的 tab 定义, 在 New 时构建一次
	tabs []tab

	// ---- 各 tab 的界面状态 ----
	wuwa    wuwaState
	genshin genshinState
	kujiequ kujiequState
	tools   toolsState
	help    helpState

	// ---- 对话框状态 ----
	dialog dialogState

	// pendingToast 异步操作完成后待展示的 toast, 在视图构建时消费
	pendingToast string
}

// dialogState 对话框状态
type dialogState struct {
	infoOpen     bool   // 信息对话框
	infoTitle    string // 信息对话框标题
	infoMessage  string // 信息对话框内容
	viewGameOpen bool   // 查看游戏信息对话框
}

// NewApp 基于已装配好的业务服务创建应用
//
// 装配(创建存储/加载配置)是 main 的职责, 界面层不关心配置从哪来,
// 因此本包不依赖 model, 测试时也能直接注入 service 的替身
func NewApp(svc *service.Services) *App {
	app := &App{svc: svc}
	app.tabs = app.buildTabs()
	app.help.docs = helpDocs()
	return app
}

// SaveAll 保存所有配置
func (a *App) SaveAll() error {
	return a.svc.Save()
}

// buildTabs 构造当前平台可用的 tab 定义
func (a *App) buildTabs() []tab {
	all := []tab{
		{id: tabWuwa, label: T("鸣潮"), windowsOnly: true, render: a.homeView},
		{id: tabGenshin, label: T("原神"), windowsOnly: true, render: a.genshinView},
		{id: tabKujiequ, label: T("库街区"), render: a.kujiequView},
		{id: tabTools, label: T("工具"), render: a.thirdToolView},
		{id: tabHelp, label: T("帮助"), render: a.helpView},
	}

	tabs := make([]tab, 0, len(all))
	for _, t := range all {
		if t.windowsOnly && runtime.GOOS != "windows" {
			continue
		}
		tabs = append(tabs, t)
	}
	return tabs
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

// ---- 主视图 ----

// view 主视图: tab 栏 + 当前 tab 内容 + 对话框
func (a *App) view(c *ui.Context) {
	ui.Column(c).Fill().Children(func() {
		// tab 栏
		ui.Tabs(c, &a.tab, a.tabLabels()...)

		// tab 内容(可滚动, 适配小窗口)
		ui.Scroll(c).Grow(1).Fill().Padding(16).Gap(16).Children(func() {
			if a.tab >= 0 && a.tab < len(a.tabs) {
				a.tabs[a.tab].render(c)
			}
		})
	})

	// 信息对话框(AlertDialog 自带开合管理)
	ui.AlertDialog(c, &a.dialog.infoOpen, a.dialog.infoTitle, a.dialog.infoMessage, T("确定"))

	// 查看游戏信息对话框
	a.viewGameDialog(c)

	// 消费待展示的 toast(供 goroutine 中的异步结果使用)
	if a.pendingToast != "" {
		c.Toast(a.pendingToast)
		a.pendingToast = ""
	}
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

// viewGameDialog 查看游戏信息对话框
func (a *App) viewGameDialog(c *ui.Context) {
	ui.Modal(c, &a.dialog.viewGameOpen, func() {
		game, err := a.svc.Wuwa.Current()
		if err != nil {
			// 无有效选中时直接关闭
			a.dialog.viewGameOpen = false
			return
		}
		multiple := "❌"
		if game.HasMultipleServer {
			multiple = "✅"
		}
		ui.Column(c).Gap(12).Children(func() {
			ui.Text(c, T("游戏信息")).FontSize(16).Bold()
			infoRow(c, T("目录"), game.Path)
			infoRow(c, T("多服"), multiple)
			ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
				if ui.PrimaryButton(c, T("关闭")).Clicked() {
					a.dialog.viewGameOpen = false
				}
			})
		})
	})
}
