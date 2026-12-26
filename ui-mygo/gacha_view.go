//go:build !android && !mobile

package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"wwtool/service"
)

// gachaOverview 账号总览: 大号数字 + 次级信息, 突出核心指标
func (a *App) gachaOverview(c *ui.Context) {
	v := a.gacha.analysis
	t := c.Theme()
	card(c, func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, T("总览")).FontSize(15).Bold().Grow(1)
			ui.Badge(c, v.PlayerID)
			hintText(c, gachaDate(v.StartDate)+" ~ "+gachaDate(v.EndDate)).FontSize(11)
		})
		ui.Row(c).Gap(10).Wrap().Children(func() {
			gachaKPI(c, T("总抽数"), strconv.Itoa(v.TotalPulls),
				strconv.FormatInt(v.TotalStones, 10)+" "+T("星声"), t.Text)
			gachaKPI(c, T("五星"), strconv.Itoa(v.SSRCount),
				fmt.Sprintf("%s %.1f", T("5☆平均"), v.SSRAvg), t.Warning)
			gachaKPI(c, T("四星"), strconv.Itoa(v.SRCount), "", t.Accent)
			gachaKPI(c, T("5☆不歪率"), percentText(v.NonBannerRate),
				fmt.Sprintf("%s %d", T("5☆UP数量"), v.UpSSRCount), t.Success)
		})
	})
}

// gachaTimeline 全局五星出货时间线(默认折叠)
func (a *App) gachaTimeline(c *ui.Context) {
	type entry struct {
		item service.GachaPullView
		pool string
	}
	var items []entry
	for _, p := range a.gacha.analysis.Pools {
		for _, it := range p.SSRItems {
			items = append(items, entry{it, p.PoolName})
		}
	}
	if len(items) == 0 {
		return
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].item.Date > items[j].item.Date })
	card(c, func() {
		ui.Collapsible(c, T("五星时间线")+fmt.Sprintf(" (%d)", len(items)), &a.gacha.timelineOpen, func() {
			for _, e := range items {
				gachaTimelineRow(c, e.item, e.pool)
			}
		})
	})
}

// gachaPoolCard 单个卡池: 保底进度可视化 + 关键指标 + 折叠明细
func (a *App) gachaPoolCard(c *ui.Context, p service.GachaPoolView) {
	t := c.Theme()
	card(c, func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, p.PoolName).FontSize(14).Bold().Grow(1)
			hintText(c, strconv.Itoa(p.TotalCount)+T("抽")).FontSize(12)
			hintText(c, gachaDate(p.StartDate)+" ~ "+gachaDate(p.EndDate)).FontSize(11)
		})

		gachaPityBar(c, T("5☆已垫"), p.NoUpSSRPulls, ssrPityMax, t.Warning)
		gachaPityBar(c, T("4☆已垫"), p.NoUpSRPulls, srPityMax, t.Accent)

		ui.Row(c).Gap(14).Wrap().Children(func() {
			gachaStat(c, T("5☆平均"), fmt.Sprintf("%.1f", p.SSRAvg))
			gachaStat(c, T("5☆UP平均"), fmt.Sprintf("%.1f", p.UpSSRAvg))
			gachaStat(c, T("5☆不歪率"), percentText(p.NonBannerRate))
			gachaStat(c, T("5☆统计"), fmt.Sprintf("%d (%s)", p.SSRCount, percentText(ratio(p.SSRCount, p.TotalCount))))
			gachaStat(c, T("4☆统计"), fmt.Sprintf("%d (%s)", p.SRCount, percentText(ratio(p.SRCount, p.TotalCount))))
			gachaStat(c, T("5☆最多/最少"), fmt.Sprintf("%d / %d", p.SSRMax, p.SSRMin))
		})

		if len(p.SSRItems) > 0 || len(p.SRItems) > 0 {
			key := a.gacha.analysis.PlayerID + "|" + p.PoolName
			open := a.gacha.detailOpen[key]
			ui.Collapsible(c, T("出货明细"), &open, func() {
				if len(p.SSRItems) > 0 {
					ui.Text(c, T("五星出货明细")).FontSize(12).Bold().TextColor(t.Warning)
					for _, item := range p.SSRItems {
						gachaPullRow(c, item)
					}
				}
				if len(p.SRItems) > 0 {
					ui.Text(c, T("四星出货明细")).FontSize(12).Bold().TextColor(t.Accent)
					for _, item := range p.SRItems {
						gachaPullRow(c, item)
					}
				}
			})
			a.gacha.detailOpen[key] = open
		}
	})
}

// gachaKPI 总览指标卡: 标签 / 大号数值 / 次级说明
func gachaKPI(c *ui.Context, label, value, sub string, color ui.Color) {
	t := c.Theme()
	ui.Column(c).Gap(2).Padding(10).Radius(8).MinWidth(130).Grow(1).
		Background(t.Surface).Border(1, t.Border).Children(func() {
		ui.Text(c, label).FontSize(11).TextColor(t.TextMuted)
		ui.Text(c, value).FontSize(22).Bold().TextColor(color)
		if sub != "" {
			ui.Text(c, sub).FontSize(11).TextColor(t.TextMuted)
		}
	})
}

// gachaPityBar 保底进度条: 固定宽度标签 + 进度条
func gachaPityBar(c *ui.Context, label string, current, max int, color ui.Color) {
	pct := 0.0
	if max > 0 {
		pct = float64(current) / float64(max)
	}
	if pct < 0 {
		pct = 0
	}
	if pct > 1 {
		pct = 1
	}
	ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Text(c, fmt.Sprintf("%s %d/%d", label, current, max)).
			FontSize(11).TextColor(c.Theme().TextMuted).Width(108)
		ui.Progress(c, pct).TextColor(color).Grow(1)
	})
}

// gachaTimelineRow 全局时间线的一行五星
func gachaTimelineRow(c *ui.Context, item service.GachaPullView, pool string) {
	t := c.Theme()
	ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
		gachaTag(c, item.Featured)
		ui.Text(c, item.Name).Grow(1)
		ui.Text(c, pool).FontSize(11).TextColor(t.TextMuted).MaxWidth(160)
		ui.Text(c, fmt.Sprintf("%d%s", item.Count, T("抽"))).TextColor(t.TextMuted).Width(52)
		ui.Text(c, gachaDate(item.Date)).FontSize(11).TextColor(t.TextMuted).Width(84)
	})
}

// gachaPullRow 单条出货明细(纯文本, 无图标)
func gachaPullRow(c *ui.Context, item service.GachaPullView) {
	t := c.Theme()
	ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
		gachaTag(c, item.Featured)
		ui.Text(c, item.Name).Grow(1)
		ui.Text(c, fmt.Sprintf("%d%s", item.Count, T("抽"))).TextColor(t.TextMuted).Width(52)
		ui.Text(c, gachaDate(item.Date)).FontSize(11).TextColor(t.TextMuted).Width(84)
	})
}

// gachaTag 限定/常驻标记
func gachaTag(c *ui.Context, featured bool) {
	if featured {
		ui.Text(c, T("限定")).FontSize(11).Bold().TextColor(c.Theme().Warning).Width(32)
	} else {
		ui.Text(c, T("常驻")).FontSize(11).TextColor(c.Theme().TextMuted).Width(32)
	}
}

// gachaStat 一项统计(标签 + 数值)
func gachaStat(c *ui.Context, label, value string) {
	ui.Row(c).Gap(5).Children(func() {
		ui.Text(c, label).FontSize(12).TextColor(c.Theme().TextMuted)
		ui.Text(c, value).FontSize(12).Bold()
	})
}

func percentText(v float64) string {
	return fmt.Sprintf("%.1f%%", v*100)
}

func ratio(part, total int) float64 {
	if total == 0 {
		return 0
	}
	return float64(part) / float64(total)
}

func gachaDate(t string) string {
	if i := strings.Index(t, " "); i > 0 {
		return t[:i]
	}
	return t
}
