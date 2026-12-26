package main

import (
	"fmt"
	"strconv"

	"github.com/egoist/mygo/ui"

	"wwtool/service"
)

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

// widgetItemGood 单项是否处于"达成/正常"状态
func widgetItemGood(item service.WidgetItemView) bool {
	if item.Resource {
		return !item.Done
	}
	return item.Done
}

// widgetItemColor 单项颜色
//
// 进度项: 已达标(满了)用绿色, 还没满用黄色提醒
// 资源项(结晶波片/结晶单质): 满了意味着溢出浪费, 用黄色; 未满才是正常状态, 用绿色
func widgetItemColor(t *ui.Theme, item service.WidgetItemView) ui.Color {
	if widgetItemGood(item) {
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
	done := 0
	for _, item := range w.Items {
		if widgetItemGood(item) {
			done++
		}
	}
	pct := 0.0
	if len(w.Items) > 0 {
		pct = float64(done) / float64(len(w.Items))
	}
	barColor := t.Accent
	if done == len(w.Items) {
		barColor = t.Success
	}

	ui.Column(c).Width(cardWidth).Padding(12).Gap(8).Radius(10).
		Background(t.Surface).Border(1, t.Border).Children(func() {
		// 标题行: 服务器标签 + 角色名 + 签到状态
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Badge(c, w.ServerName)
			ui.Text(c, w.RoleName).Bold().Grow(1)
			signinTxt := T("未签到")
			signinColor := t.TextMuted
			if w.HasSignIn {
				signinTxt = T("已签到")
				signinColor = t.Success
			}
			ui.Text(c, signinTxt).FontSize(11).TextColor(signinColor)
		})

		// 达成进度总览
		if len(w.Items) > 0 {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, fmt.Sprintf("%s %d/%d", T("达成"), done, len(w.Items))).
					FontSize(11).TextColor(t.TextMuted).Width(72)
				ui.Progress(c, pct).TextColor(barColor).Grow(1)
			})
		}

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
