package main

import (
	"github.com/egoist/mygo/ui"
)

// ---- 通用组件(桌面与手机共用) ----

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
func hintText(c *ui.Context, text string) ui.Element {
	return ui.Text(c, text).TextColor(c.Theme().TextMuted)
}
