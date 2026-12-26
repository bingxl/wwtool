//go:build android || mobile

// 手机端(Android)的界面装配。
//
// 手机版只保留库街区一个 tab: 鸣潮/原神依赖 Windows 的符号链接与 config.ini,
// 工具与帮助是桌面端的配套页面, 都不进手机版。因此没有 tab 栏, 直接把库街区
// 作为唯一页面铺满窗口。
//
// 构建标记同时接受 android 与 mobile: android 由 mygo 打包时自动设置,
// mobile 便于在桌面主机上 `go test -tags mobile` 跑手机布局的冒烟测试。
package main

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// platformState 手机端没有桌面独有的界面状态
type platformState struct{}

// initPlatform 手机端的启动初始化
func (a *App) initPlatform() {
	a.initKujiequ()
}

// buildTabs 手机端只有库街区一个页面
func (a *App) buildTabs() []tab {
	return []tab{
		{id: tabKujiequ, label: T("库街区"), render: a.kujiequView},
	}
}

// openWindows 创建手机窗口
//
// 手机上窗口即屏幕, 不设宽高与最小宽高; 标题给系统任务列表用
func (a *App) openWindows() {
	a.win = mygo.NewWindow(mygo.WindowOptions{
		Title:   "ww tool",
		Content: ui.View(a.view),
	})
}

// shutdown 手机端没有后台轮询, 无需清理
func (a *App) shutdown() {}

// ---- 主视图 ----

// view 手机主视图: 页面标题 + 库街区内容 + 对话框
//
// 内容区按系统安全区(刘海/挖孔/手势条)留白, 并整体可滚动,
// 软键盘弹出时靠 Scroll 保证输入框可见。
func (a *App) view(c *ui.Context) {
	top, right, bottom, left := c.SafeArea()

	ui.Column(c).Fill().Padding(top+12, right+16, bottom+12, left+16).Children(func() {
		ui.Text(c, T("库街区")).FontSize(22).Bold().Padding(0, 0, 12, 0)

		ui.Scroll(c).Grow(1).Fill().Gap(16).Children(func() {
			if a.tab >= 0 && a.tab < len(a.tabs) {
				a.tabs[a.tab].render(c)
			}
		})
	})

	a.infoDialog(c)

	a.consumeToast(c)
}
