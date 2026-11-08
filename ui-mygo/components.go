package main

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// ---- 通用组件 ----

// card 卡片容器: 圆角边框背景, 用于组织各个功能区块
func card(c *ui.Context, fn func()) {
	t := c.Theme()
	ui.Column(c).Fill().Padding(14).Gap(10).Radius(10).
		Background(t.Surface).Border(1, t.Border).Children(fn)
}

// cardTitle 卡片标题
func cardTitle(c *ui.Context, text string) {
	ui.Text(c, text).FontSize(15).Bold()
}

// infoRow 信息行: 左侧标签 + 右侧内容
func infoRow(c *ui.Context, label, value string) {
	ui.Row(c).Gap(12).AlignItems(ui.Start).Children(func() {
		ui.Text(c, label).TextColor(c.Theme().TextMuted).Width(56)
		ui.Text(c, value).Grow(1)
	})
}

// hintText 次要提示文本
func hintText(c *ui.Context, text string) {
	ui.Text(c, text).TextColor(c.Theme().TextMuted)
}

// ---- 文件对话框辅助 ----

// pickFolder 异步打开文件夹选择对话框, 结果写入 target
func (a *App) pickFolder(target *string) {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:    a.win,
			Directory: true,
			Title:     T("选择目录"),
		})
		if err != nil || len(paths) == 0 {
			return
		}
		a.update(func() { *target = paths[0] })
	}()
}

// pickFile 异步打开文件选择对话框, 结果写入 target
//
// onPick 不为 nil 时在写入 target 之后回调(用于把结果同步进配置)
func (a *App) pickFile(target *string, title string, filters []mygo.FileFilter, onPick func(string)) {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:  a.win,
			Title:   title,
			Filters: filters,
		})
		if err != nil || len(paths) == 0 {
			return
		}
		a.update(func() {
			*target = paths[0]
			if onPick != nil {
				onPick(paths[0])
			}
		})
	}()
}

// exeFilters 可执行文件过滤器
func exeFilters() []mygo.FileFilter {
	return []mygo.FileFilter{
		{Name: T("可执行文件"), Extensions: []string{"exe"}},
	}
}
