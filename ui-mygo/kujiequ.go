package main

import (
	"slices"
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

	selected     string // 下拉框当前选中的 token
	lastSelected string // 上次生效的选中项, 用于检测下拉框切换

	widgets []service.WidgetView // 小组件展示数据
	err     string               // 加载错误
	loading bool                 // 是否加载中
}

// initKujiequ 用 service 当前选中项初始化界面状态
func (a *App) initKujiequ() {
	a.kujiequ.selected = a.svc.Kujiequ.Selected()
	a.kujiequ.lastSelected = a.kujiequ.selected
}

// syncKujiequSelection 把下拉框的选中变化提交给 service
func (a *App) syncKujiequSelection() {
	st := &a.kujiequ
	k := a.svc.Kujiequ
	if st.selected == st.lastSelected {
		return
	}
	if st.selected == "" || slices.Contains(k.Tokens(), st.selected) {
		k.Select(st.selected)
		st.lastSelected = st.selected
		return
	}
	st.selected = st.lastSelected
}

// kujiequView 库街区: token 管理, 签到, 小组件展示
func (a *App) kujiequView(c *ui.Context) {
	a.syncKujiequSelection()
	k := a.svc.Kujiequ
	state := &a.kujiequ
	t := c.Theme()

	ui.Column(c).Gap(12).Children(func() {
		// ---- 主操作卡: 账号选择、添加与签到 ----
		card(c, func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				cardTitle(c, T("库街区账号"))
				ui.Badge(c, strconv.Itoa(len(k.Tokens())))
				ui.Box(c).Grow(1)
				if ui.Button(c, T("添加Token")).Clicked() {
					state.addOpen = !state.addOpen
				}
			})

			// 添加 token 面板(一级折叠)
			if state.addOpen {
				ui.Column(c).Gap(8).Padding(10, 0, 0).Children(func() {
					ui.Row(c).Gap(8).Wrap().Children(func() {
						ui.TextInput(c, &state.addToken).
							Placeholder(T("输入token")).MinWidth(140).Grow(1)
						ui.TextInput(c, &state.addDevcode).
							Placeholder(T("devcode")).MinWidth(140).Grow(1)
					})
					ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
						if ui.PrimaryButton(c, T("添加")).Clicked() {
							a.addKujiequToken()
						}
					})
				})
			}

			a.kujiequActions(c, k, state)
		})

		// ---- 小组件 ----
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, T("小组件")).FontSize(15).Bold()
			if len(state.widgets) > 0 && !state.loading {
				ui.Badge(c, strconv.Itoa(len(state.widgets)))
			}
		})

		switch {
		case state.loading:
			card(c, func() {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Spinner(c)
					hintText(c, T("加载中..."))
				})
			})
		case state.err != "":
			card(c, func() {
				ui.Text(c, state.err).TextColor(t.Danger)
			})
		case len(state.widgets) == 0:
			card(c, func() {
				hintText(c, T("选择 token 后点击获取小组件"))
			})
		default:
			widgetCards(c, state.widgets)
		}
	})
}

// kujiequActionNarrowWidth 小于该宽度时 token 选择与操作按钮分两行
//
// 手机上(约 360~430dp)四个控件挤在一行会把按钮压得点不到,
// 桌面窗口最小宽度 560, 不会触发折行
const kujiequActionNarrowWidth = 520

// kujiequActions 选择 token 与签到/小组件操作
//
// 桌面窗口宽, 一行放完; 手机屏窄, token 选择独占一行, 按钮另起一行
func (a *App) kujiequActions(c *ui.Context, k *service.Kujiequ, state *kujiequState) {
	width, _ := c.Size()
	narrow := width < kujiequActionNarrowWidth

	selectToken := func() {
		ui.Select(c, &state.selected, k.Tokens()).Grow(1)
	}
	noToken := state.selected == ""
	buttons := func() {
		if ui.Button(c, T("删除")).Disabled(noToken).Clicked() {
			a.deleteKujiequToken()
		}
		if ui.Button(c, T("签到")).Disabled(noToken).Clicked() {
			a.kujiequSignin()
		}
		if ui.PrimaryButton(c, T("获取小组件")).
			Disabled(noToken || state.loading).Clicked() {
			a.fetchWidgets()
		}
	}

	if narrow {
		ui.Column(c).Gap(8).Children(func() {
			selectToken()
			ui.Row(c).Gap(8).Children(buttons)
		})
		return
	}

	ui.Row(c).Gap(8).Children(func() {
		selectToken()
		buttons()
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
	a.kujiequ.selected = token
	a.kujiequ.lastSelected = token
	// 立即落盘: Android 切后台/被回收不会触发 OnQuit, 等退出再存会丢数据
	a.persist()

	// 重置表单
	a.kujiequ.addToken = ""
	a.kujiequ.addDevcode = ""
	a.kujiequ.addOpen = false
}

// deleteKujiequToken 删除当前选中的 token
func (a *App) deleteKujiequToken() {
	selected := a.svc.Kujiequ.Selected()
	if selected == "" {
		a.showInfo(T("提示"), T("请先选择一个token"))
		return
	}
	a.svc.Kujiequ.DeleteToken(selected)
	a.kujiequ.selected = ""
	a.kujiequ.lastSelected = ""
	a.persist()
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
