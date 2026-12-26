//go:build !android && !mobile

// 桌面端(Windows/Linux/macOS)的界面装配。
//
// 桌面版保留全部 tab: 鸣潮、抽卡分析、原神、库街区、工具、帮助。
// 手机版只有库街区一个 tab, 见 app_mobile.go。
package main

import (
	"context"
	"log/slog"
	"runtime"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// platformState 桌面端独有的界面状态
type platformState struct {
	wuwa    wuwaState
	gacha   gachaState
	genshin genshinState
	tools   toolsState
	help    helpState

	// viewGameOpen 查看游戏信息对话框
	viewGameOpen bool

	// pollCancel 进程状态轮询 goroutine 的取消函数, 退出时调用
	pollCancel context.CancelFunc
}

// initPlatform 桌面端的启动初始化
func (a *App) initPlatform() {
	a.help.docs = helpDocs()
	if len(a.help.docs) > 0 {
		a.help.docs[0].open = true
	}
	// 启动参数文本框与游戏选中项的初值来自配置, 之后由 homeView 在每帧开头同步回 service
	a.wuwa.launchArgs = a.svc.Wuwa.LaunchArgs()
	a.wuwa.selected = a.svc.Wuwa.Selected()
	a.wuwa.lastSelected = a.wuwa.selected
	a.initKujiequ()
	// 首次使用尚未配置目录时, 直接展开添加面板
	a.wuwa.addOpen = len(a.svc.Wuwa.Names()) == 0
	a.tools.addOpen = len(a.svc.Tools.Names()) == 0
	a.initGacha()
}

// buildTabs 构造桌面端可用的 tab 定义
//
// 鸣潮与原神依赖 Windows 特性(符号链接 / config.ini), 其他系统上隐藏
func (a *App) buildTabs() []tab {
	all := []tab{
		{id: tabWuwa, label: T("鸣潮"), render: a.homeView},
		{id: tabGacha, label: T("抽卡分析"), render: a.gachaView},
		{id: tabGenshin, label: T("原神"), render: a.genshinView},
		{id: tabKujiequ, label: T("库街区"), render: a.kujiequView},
		{id: tabTools, label: T("工具"), render: a.thirdToolView},
		{id: tabHelp, label: T("帮助"), render: a.helpView},
	}

	tabs := make([]tab, 0, len(all))
	for _, t := range all {
		if runtime.GOOS != "windows" && (t.id == tabWuwa || t.id == tabGacha || t.id == tabGenshin) {
			continue
		}
		tabs = append(tabs, t)
	}
	return tabs
}

// openWindows 创建桌面窗口
func (a *App) openWindows() {
	a.win = mygo.NewWindow(mygo.WindowOptions{
		Title:     "ww tool",
		Width:     690,
		Height:    500,
		MinWidth:  560,
		MinHeight: 420,
		Content:   ui.View(a.view),
	})
	// 启动游戏进程状态轮询(仅真实窗口运行时)
	a.startProcessPoller()
}

// shutdown 退出前的清理
func (a *App) shutdown() {
	a.stopProcessPoller()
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
	a.infoDialog(c)

	// 查看游戏信息对话框
	a.viewGameDialog(c)

	a.consumeToast(c)
}

// viewGameDialog 查看游戏信息对话框
func (a *App) viewGameDialog(c *ui.Context) {
	ui.Modal(c, &a.viewGameOpen, func() {
		game, err := a.svc.Wuwa.Current()
		if err != nil {
			// 无有效选中时直接关闭
			a.viewGameOpen = false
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
					a.viewGameOpen = false
				}
			})
		})
	})
}

// ---- 进程状态轮询 ----

// startProcessPoller 启动后台轮询, 定期刷新鸣潮游戏进程状态
//
// 视图每帧都会重建, 不应在渲染过程中直接查进程(会频繁起子进程);
// 这里用独立 goroutine 每 2 秒查一次, 结果经 update 回到主线程写入 wuwaState
func (a *App) startProcessPoller() {
	a.stopProcessPoller()
	ctx, cancel := context.WithCancel(context.Background())
	a.pollCancel = cancel
	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		a.refreshProcessStatus()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				a.refreshProcessStatus()
			}
		}
	}()
}

// stopProcessPoller 停止进程状态轮询
func (a *App) stopProcessPoller() {
	if a.pollCancel != nil {
		a.pollCancel()
		a.pollCancel = nil
	}
}

// refreshProcessStatus 查询一次游戏进程状态并写回界面状态
func (a *App) refreshProcessStatus() {
	running, err := a.svc.Wuwa.IsGameRunning()
	if err != nil {
		slog.Warn("查询游戏进程状态失败", "err", err)
		running = false
	}
	a.update(func() { a.wuwa.processRunning = running })
}
