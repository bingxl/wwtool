package main

import (
	"github.com/egoist/mygo/ui"
)

// helpDoc 帮助文档条目
type helpDoc struct {
	title   string
	content []string
	open    bool
}

// helpState 帮助 tab 的界面状态
type helpState struct {
	docs []helpDoc
}

// helpView 帮助页面: 可折叠的帮助文档
func (a *App) helpView(c *ui.Context) {
	ui.Column(c).Gap(8).Children(func() {
		for i := range a.help.docs {
			doc := &a.help.docs[i]
			ui.Collapsible(c, doc.title, &doc.open, func() {
				ui.Column(c).Gap(4).Padding(10, 0, 0).Children(func() {
					for _, line := range doc.content {
						ui.Text(c, line)
					}
				})
			})
		}
	})
}

// helpDocs 帮助文档内容
func helpDocs() []helpDoc {
	return []helpDoc{
		{
			title: T("启动游戏"),
			content: []string{
				T("如果游戏不是安装在默认目录上`C:/Program Files/Wuthering Waves/Wuthering Waves Game`"),
				T("则点击`添加游戏目录`后选择游戏目录添加（注: 游戏本体的目录，不是启动器的目录）"),
				T("下拉框中选择正确的游戏目录后点击启动"),
			},
		},
		{
			title: T("B服官服切换"),
			content: []string{
				T("首次运行时点击切换到官服，运行官方启动器，修复游戏；修复完成后点击切换到bilibili服，运行b服启动器，修复游戏"),
				T("之后的切换只需要点击对应的服就可以"),
			},
		},
		{
			title: T("抽卡链接获取"),
			content: []string{
				T("启动游戏，游戏里打开抽卡记录后点击`获取抽卡链接`， 获取成功后会自动复制到剪切板里"),
			},
		},
	}
}
