package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"wwtool/service"
)

// kujiequState 库街区 tab 的界面状态
type kujiequState struct {
	addToken   string // 添加 token 表单
	addDevcode string // 添加 devcode 表单
	addOpen    bool   // 添加面板是否展开

	widgets []service.WidgetView // 小组件展示数据
	err     string               // 加载错误
	loading bool                 // 是否加载中
}

// kujiequView 库街区: token 管理, 签到, 小组件展示
func (a *App) kujiequView(c *ui.Context) {
	k := a.svc.Kujiequ
	state := &a.kujiequ

	ui.Column(c).Gap(16).Children(func() {
		// token 管理
		card(c, func() {
			cardTitle(c, T("选择token"))

			// 添加 token(折叠面板)
			ui.Collapsible(c, T("添加Token"), &state.addOpen, func() {
				ui.Column(c).Gap(8).Padding(10, 0, 0).Children(func() {
					ui.Row(c).Gap(8).Children(func() {
						ui.TextInput(c, &state.addToken).
							Placeholder(T("输入token")).Grow(1)
						ui.TextInput(c, &state.addDevcode).
							Placeholder(T("devcode")).Grow(1)
					})
					ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
						if ui.PrimaryButton(c, T("添加")).Clicked() {
							a.addKujiequToken()
						}
					})
				})
			})

			// 选择与操作
			ui.Row(c).Gap(8).Children(func() {
				ui.Select(c, &k.SelectedToken, k.Tokens()).Grow(1)
				if ui.Button(c, T("删除")).
					Disabled(k.SelectedToken == "").Clicked() {
					a.deleteKujiequToken()
				}
				if ui.Button(c, T("签到")).
					Disabled(k.SelectedToken == "").Clicked() {
					a.kujiequSignin()
				}
				if ui.PrimaryButton(c, T("获取小组件")).
					Disabled(k.SelectedToken == "" || state.loading).Clicked() {
					a.fetchWidgets()
				}
			})
		})

		// 小组件展示
		card(c, func() {
			cardTitle(c, T("小组件"))
			switch {
			case state.loading:
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Spinner(c)
					hintText(c, T("加载中..."))
				})
			case state.err != "":
				ui.Text(c, state.err).TextColor(c.Theme().Text)
			case len(state.widgets) == 0:
				hintText(c, T("选择 token 后点击获取小组件"))
			default:
				widgetCards(c, state.widgets)
			}
		})
	})
}

// addKujiequToken 添加 token
func (a *App) addKujiequToken() {
	token := strings.TrimSpace(a.kujiequ.addToken)
	devcode := strings.TrimSpace(a.kujiequ.addDevcode)
	if token == "" {
		a.showInfo(T("提示"), T("请输入token"))
		return
	}

	a.svc.Kujiequ.AddToken(token, devcode)
	a.svc.Kujiequ.Select(token)

	// 重置表单
	a.kujiequ.addToken = ""
	a.kujiequ.addDevcode = ""
	a.kujiequ.addOpen = false
}

// deleteKujiequToken 删除当前选中的 token
func (a *App) deleteKujiequToken() {
	if a.svc.Kujiequ.SelectedToken == "" {
		a.showInfo(T("提示"), T("请先选择一个token"))
		return
	}
	a.svc.Kujiequ.DeleteToken(a.svc.Kujiequ.SelectedToken)
}

// kujiequSignin 签到(异步网络请求)
func (a *App) kujiequSignin() {
	go func() {
		result, err := a.svc.Kujiequ.Signin()
		if err != nil {
			a.showInfoAsync(T("签到失败"), err.Error())
			return
		}
		if result == "" {
			result = T("未获取到签到结果")
		}
		a.showInfoAsync(T("签到结果"), result)
	}()
}

// fetchWidgets 获取小组件(异步网络请求)
func (a *App) fetchWidgets() {
	a.kujiequ.loading = true
	a.kujiequ.err = ""
	go func() {
		widgets, err := a.svc.Kujiequ.Widgets()
		a.update(func() {
			a.kujiequ.loading = false
			if err != nil {
				a.kujiequ.err = err.Error()
				a.kujiequ.widgets = nil
				return
			}
			a.kujiequ.widgets = widgets
			a.kujiequ.err = ""
		})
	}()
}

// 卡片布局参数
const (
	widgetGridGap      = 10  // 卡片之间的间距
	widgetChromeWidth  = 72  // 窗口两侧被占掉的宽度: 滚动容器内边距 + 卡片内边距 + 滚动条
	widgetMinCardWidth = 300 // 卡片最小宽度, 决定一行能放几张
	widgetDenseWidth   = 360 // 卡片够宽时数据项排两列, 窄卡片排一列
	widgetMaxColumns   = 3   // 最多几列, 再多每张卡片就太窄了
)

// widgetLayout 按窗口宽度算出卡片列数与每张卡片的宽度
//
// 号多时(如 4 个鸣潮号)排成多列, 号少或窗口窄时自动退回单列, 不写死列数。
// 宽度按像素算而不是用百分比: 卡片在滚动容器里, 百分比会退化成"由内容撑开",
// 名称与数值就会被挤出卡片
func widgetLayout(width float32) (cols int, cardWidth float32) {
	usable := width - widgetChromeWidth
	cols = min(max(int(usable/widgetMinCardWidth), 1), widgetMaxColumns)
	return cols, (usable - float32(cols-1)*widgetGridGap) / float32(cols)
}

// widgetCards 多个角色的小组件按卡片网格排布
func widgetCards(c *ui.Context, widgets []service.WidgetView) {
	width, _ := c.Size()
	cols, cardWidth := widgetLayout(width)
	tracks := make([]ui.Track, cols)
	for i := range tracks {
		tracks[i] = ui.Fixed(cardWidth)
	}
	ui.Grid(c).ColumnTracks(tracks...).Gap(widgetGridGap).Children(func() {
		for _, w := range widgets {
			widgetCard(c, w, cardWidth)
		}
	})
}

// widgetItemValue 单项数值文案
//
// Total 为 0 表示该项没有上限(积分, 如 终焉矩阵), 此时只显示当前值,
// 不拼成 "40490/0"
func widgetItemValue(item service.WidgetItemView) string {
	if item.Total > 0 {
		return fmt.Sprintf("%d/%d", item.Cur, item.Total)
	}
	return strconv.Itoa(item.Cur)
}

// widgetItemColor 单项颜色
//
// 进度项: 已达标(满了)用绿色, 还没满用黄色提醒
// 资源项(结晶波片/结晶单质): 满了意味着溢出浪费, 用黄色; 未满才是正常状态, 用绿色
func widgetItemColor(t *ui.Theme, item service.WidgetItemView) ui.Color {
	good := item.Done
	if item.Resource {
		good = !good
	}
	if good {
		return t.Success
	}
	return t.Warning
}

// widgetCard 单个角色的小组件卡片
//
// 展示用的数据项已经在 service 层挑好并换算完毕, 这里只负责排版:
// 卡片窄时用"名称 …… 数值"的单列(左右对齐, 免得挤在一起),
// 卡片宽时用两列网格, 一屏能看到更多角色
func widgetCard(c *ui.Context, w service.WidgetView, cardWidth float32) {
	t := c.Theme()
	ui.Column(c).Width(cardWidth).Padding(12).Gap(8).Radius(10).
		Background(t.Background).Border(1, t.Border).Children(func() {
		// 标题行: 服务器--角色 + 签到状态
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, w.ServerName+" -- "+w.RoleName).Bold().Grow(1)
			signinTxt := T("未签到")
			if w.HasSignIn {
				signinTxt = T("已签到")
			}
			ui.Text(c, signinTxt).TextColor(t.TextMuted)
		})

		if cardWidth >= widgetDenseWidth {
			// 卡片够宽: 数据项排两列, 名称用次要色, 数值按达成状态着色
			ui.Grid(c).Columns(2).Gap(4).Children(func() {
				for _, item := range w.Items {
					ui.RichText(c,
						ui.Span{Text: item.Name + ": ", Color: t.TextMuted},
						ui.Span{Text: widgetItemValue(item), Color: widgetItemColor(t, item)},
					)
				}
			})
			return
		}

		// 卡片偏窄: 数据项排一列, 名称靠左数值靠右
		ui.Column(c).Gap(4).Children(func() {
			for _, item := range w.Items {
				ui.Row(c).Gap(8).Children(func() {
					ui.Text(c, item.Name).TextColor(t.TextMuted).Grow(1)
					ui.Text(c, widgetItemValue(item)).TextColor(widgetItemColor(t, item))
				})
			}
		})
	})
}
