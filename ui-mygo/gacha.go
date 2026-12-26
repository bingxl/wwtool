//go:build !android && !mobile

// 桌面端「抽卡分析」页: 账号切换、数据获取与保底统计(无角色/武器图标)
package main

import (
	"errors"
	"slices"

	"github.com/egoist/mygo/ui"

	"wwtool/service"
)

const (
	ssrPityMax = 80 // 五星保底上限
	srPityMax  = 10 // 四星保底上限
)

// gachaState 抽卡分析页的界面状态
type gachaState struct {
	accounts     []string        // 本地已有抽卡记录的账号 ID
	selected     string          // 当前下拉框选中的账号 ID
	lastSelected string          // 上次生效的账号 ID, 用于检测下拉框切换
	skipFirstSSR bool            // 是否忽视最旧的一次五星
	lastSkip     bool            // 上次生效的 skipFirstSSR
	detailOpen   map[string]bool // 卡池出货明细展开状态, key = 账号ID|卡池名
	timelineOpen bool            // 全局五星时间线是否展开
	loading      bool            // 正在获取/刷新抽卡记录
	err          string          // 操作错误提示
	analysis     service.GachaAnalysisView
	hasData      bool
}

func (a *App) initGacha() {
	g := a.svc.Gacha
	a.gacha.accounts = g.Accounts()
	a.gacha.selected = g.Selected()
	a.gacha.lastSelected = a.gacha.selected
	a.gacha.detailOpen = make(map[string]bool)
	if a.gacha.selected == "" && len(a.gacha.accounts) > 0 {
		a.gacha.selected = a.gacha.accounts[len(a.gacha.accounts)-1]
		a.gacha.lastSelected = a.gacha.selected
		g.Select(a.gacha.selected)
	}
	a.refreshGachaAnalysis()
}

// refreshGachaAnalysis 从当前选中账号重新计算分析视图
func (a *App) refreshGachaAnalysis() {
	view, err := a.svc.Gacha.Analysis(a.gacha.skipFirstSSR)
	if err != nil {
		a.gacha.hasData = false
		a.gacha.analysis = service.GachaAnalysisView{}
		return
	}
	a.gacha.analysis = view
	a.gacha.hasData = true
}

// gachaView 抽卡分析页
func (a *App) gachaView(c *ui.Context) {
	// 每次渲染时重新扫描账号目录, 使程序运行时外部同步的抽卡数据无需重启即可出现在下拉框
	accounts := a.svc.Gacha.Accounts()
	if !slices.Equal(a.gacha.accounts, accounts) {
		a.gacha.accounts = accounts
		if len(accounts) > 0 && !slices.Contains(accounts, a.gacha.selected) {
			a.gacha.selected = accounts[len(accounts)-1]
			a.gacha.lastSelected = a.gacha.selected
			a.svc.Gacha.Select(a.gacha.selected)
			a.refreshGachaAnalysis()
			a.persist()
		}
	}

	// 检测账号下拉框切换(与启动参数下拉的联动方式一致: mygo 在视图构建结束后写回指针)
	if a.gacha.selected != a.gacha.lastSelected {
		if slices.Contains(a.gacha.accounts, a.gacha.selected) {
			a.gacha.lastSelected = a.gacha.selected
			a.svc.Gacha.Select(a.gacha.selected)
			a.gacha.err = ""
			a.refreshGachaAnalysis()
			a.persist()
		} else {
			a.gacha.selected = a.gacha.lastSelected
		}
	}
	if a.gacha.skipFirstSSR != a.gacha.lastSkip {
		a.gacha.lastSkip = a.gacha.skipFirstSSR
		a.refreshGachaAnalysis()
	}
	if a.gacha.detailOpen == nil {
		a.gacha.detailOpen = make(map[string]bool)
	}

	game, gameErr := a.svc.Wuwa.Current()
	gameLabel := T("未选择游戏服务器")
	gameDetail := ""
	if gameErr == nil {
		gameLabel = game.Name
		gameDetail = game.Path
	}

	ui.Column(c).Gap(12).Children(func() {
		// ---- 紧凑工具栏: 账号切换 + 数据操作 ----
		ui.Row(c).Gap(8).Wrap().AlignItems(ui.Center).Children(func() {
			if len(a.gacha.accounts) == 0 {
				placeholder := T("暂无账号")
				ui.Select(c, &placeholder, []string{placeholder}).Width(160).Grow(1).MaxWidth(220)
			} else {
				ui.Select(c, &a.gacha.selected, a.gacha.accounts).Width(160).Grow(1).MaxWidth(220)
			}
			if ui.PrimaryButton(c, T("获取/更新")).
				Disabled(!a.svc.Wuwa.ValidSelected() || a.gacha.loading).Clicked() {
				a.fetchGacha()
			}
			if ui.Button(c, T("刷新")).
				Disabled(a.gacha.selected == "" || a.gacha.loading).Clicked() {
				a.refreshGacha()
			}
			if ui.Button(c, T("复制链接")).
				Tooltip(T("获取抽卡记录前需先启动游戏并在游戏内打开抽卡历史; 参数取自上方选中的服务器目录")).
				Disabled(!a.svc.Wuwa.ValidSelected() || a.gacha.loading).Clicked() {
				a.copyGachaLink(c)
			}
		})
		ui.Row(c).Gap(16).Wrap().AlignItems(ui.Center).Children(func() {
			ui.Checkbox(c, &a.gacha.skipFirstSSR, T("忽视首个五星"))
			ui.Box(c).Grow(1)
			hintText(c, T("当前游戏服务器")+"："+gameLabel).
				Tooltip(gameDetail + "\n" + T("数据目录") + "：" + a.svc.Gacha.DataDir())
		})

		if a.gacha.loading {
			ui.Text(c, T("正在获取抽卡记录...")).TextColor(c.Theme().Accent).Bold()
		}
		if a.gacha.err != "" {
			ui.Text(c, a.gacha.err).TextColor(c.Theme().Danger)
		}

		if !a.gacha.hasData {
			card(c, func() {
				hintText(c, T("暂无抽卡记录，请先点击「获取/更新」"))
			})
			return
		}

		a.gachaOverview(c)
		a.gachaTimeline(c)

		ui.Text(c, T("卡池保底")).FontSize(15).Bold()
		for _, pool := range a.gacha.analysis.Pools {
			if pool.Empty {
				continue
			}
			a.gachaPoolCard(c, pool)
		}
	})
}

// ---- 异步操作 ----

// fetchGacha 从当前选中的游戏服务器目录读取抽卡链接并拉取全部卡池
func (a *App) fetchGacha() {
	a.gacha.loading = true
	a.gacha.err = ""
	go func() {
		id, err := a.svc.Gacha.FetchFromGame()
		a.update(func() {
			a.gacha.loading = false
			if err != nil {
				a.gacha.err = gachaErrorText(err)
				return
			}
			a.gacha.accounts = a.svc.Gacha.Accounts()
			a.gacha.selected = id
			a.gacha.lastSelected = id
			a.refreshGachaAnalysis()
			a.persist()
			a.pendingToast = T("抽卡记录已更新") + " (" + id + ")"
		})
	}()
}

// refreshGacha 用已保存的请求参数刷新当前账号
func (a *App) refreshGacha() {
	a.gacha.loading = true
	a.gacha.err = ""
	go func() {
		_, err := a.svc.Gacha.Refresh()
		a.update(func() {
			a.gacha.loading = false
			if err != nil {
				a.gacha.err = gachaErrorText(err)
				return
			}
			a.refreshGachaAnalysis()
			a.pendingToast = T("抽卡记录已更新")
		})
	}()
}

// copyGachaLink 复制当前选中游戏服务器的抽卡链接
func (a *App) copyGachaLink(c *ui.Context) {
	link, err := a.svc.Gacha.GachaLink()
	if err != nil {
		a.showInfo(T("提示"), gachaErrorText(err))
		return
	}
	c.WriteClipboard(link)
	c.Toast(T("链接已复制到剪切板"))
}

// gachaErrorText 将哨兵错误翻译为用户提示
func gachaErrorText(err error) string {
	switch {
	case errors.Is(err, service.ErrGameNotSelected):
		return T("请先选择一个目录")
	case errors.Is(err, service.ErrGachaLinkNotFound):
		return T("未获取到链接，请先在游戏里打开抽卡记录")
	case errors.Is(err, service.ErrNoGachaAccount):
		return T("暂无抽卡账号，请先点击「获取/更新」")
	case errors.Is(err, service.ErrGachaDataNotFound):
		return T("当前账号的抽卡记录不存在")
	default:
		return err.Error()
	}
}
