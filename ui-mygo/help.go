//go:build !android && !mobile

// 桌面端页面(手机版只有库街区, 见 app_mobile.go)。
package main

import (
	"fmt"
	"strconv"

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

// helpView 帮助页面: 按主题分组的步骤卡片, 支持一键展开/收起
func (a *App) helpView(c *ui.Context) {
	t := c.Theme()
	allOpen := len(a.help.docs) > 0
	for i := range a.help.docs {
		if !a.help.docs[i].open {
			allOpen = false
			break
		}
	}

	ui.Column(c).Gap(10).Children(func() {
		card(c, func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				cardTitle(c, T("使用帮助"))
				ui.Badge(c, strconv.Itoa(len(a.help.docs)))
				ui.Box(c).Grow(1)
				if allOpen {
					if ui.Button(c, T("收起全部")).Clicked() {
						for i := range a.help.docs {
							a.help.docs[i].open = false
						}
					}
				} else if ui.Button(c, T("展开全部")).Clicked() {
					for i := range a.help.docs {
						a.help.docs[i].open = true
					}
				}
			})
		})

		for i := range a.help.docs {
			doc := &a.help.docs[i]
			card(c, func() {
				ui.Collapsible(c, fmt.Sprintf("%02d  %s", i+1, doc.title), &doc.open, func() {
					ui.Column(c).Gap(6).Padding(8, 0, 0).Children(func() {
						for j, line := range doc.content {
							ui.Row(c).Gap(8).AlignItems(ui.Start).Children(func() {
								ui.Text(c, strconv.Itoa(j+1)).FontSize(12).Bold().
									TextColor(t.Accent).Width(18)
								ui.Text(c, line).Grow(1)
							})
						}
					})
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
			title: T("启动参数"),
			content: []string{
				T("新版启动器按资源档位分包, 不经过启动器直接打开游戏本体时, 需要用 -krqlv 指定已下载的档位"),
				T("可选值: sd 流畅 / hd 高清(默认) / uhd 极致; 与已下载的资源包不一致时游戏会重新下载对应资源"),
				T("在`鸣潮`页的`启动参数`里可直接编辑整串参数, 也可以用下拉框切换档位, 退出程序时会自动保存"),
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
			title: T("抽卡分析"),
			content: []string{
				T("启动游戏并在游戏内打开抽卡历史，再在`抽卡分析`页点击`获取/更新`，会从`鸣潮`页当前选中的服务器目录读取抽卡链接并拉取全部卡池记录"),
				T("`复制链接`可单独复制抽卡链接，成功后自动复制到剪切板"),
				T("在`抽卡分析`页可切换账号查看各卡池的保底进度、五星明细与不歪率"),
				T("抽卡数据保存在配置文件同目录下的 data/账号ID/ 下，刷新功能需在链接有效期内使用，过期后请重新获取"),
			},
		},
	}
}
