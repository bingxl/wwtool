package main

import (
	"errors"
	"strings"

	"github.com/egoist/mygo/ui"

	"wwtool/service"
)

// wuwaState 鸣潮 tab 的界面状态(添加表单)
type wuwaState struct {
	addName     string // 别名
	addPath     string // 游戏目录
	addMultiple bool   // 是否多服
	addOpen     bool   // 添加面板是否展开
}

// homeView 鸣潮主页: 游戏管理, 服务器切换, 抽卡链接
func (a *App) homeView(c *ui.Context) {
	wuwa := a.svc.Wuwa

	ui.Column(c).Gap(16).Children(func() {
		// 游戏管理
		card(c, func() {
			cardTitle(c, T("选择与操作游戏"))

			// 添加游戏目录(折叠面板)
			ui.Collapsible(c, T("添加游戏目录"), &a.wuwa.addOpen, func() {
				ui.Column(c).Gap(8).Padding(10, 0, 0).Children(func() {
					ui.Field(c, T("别名"), func() {
						ui.TextInput(c, &a.wuwa.addName).
							Placeholder(T("游戏别名, 如: 国服")).
							Grow(1)
					})
					ui.Row(c).Gap(8).Children(func() {
						ui.TextInput(c, &a.wuwa.addPath).
							Placeholder(T("点击右侧按钮选择游戏目录")).
							Grow(1)
						if ui.Button(c, T("选择游戏目录")).Clicked() {
							a.pickFolder(&a.wuwa.addPath)
						}
					})
					ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
						ui.Checkbox(c, &a.wuwa.addMultiple, T("多服(支持官服/b服切换)")).Grow(1)
						if ui.PrimaryButton(c, T("添加游戏")).Clicked() {
							a.addGame()
						}
					})
				})
			})

			// 选择与操作
			ui.Row(c).Gap(8).Children(func() {
				ui.Select(c, &wuwa.SelectedGame, wuwa.Names()).Grow(1)
				if ui.Button(c, T("删除")).
					Disabled(!wuwa.ValidSelected()).Clicked() {
					a.removeGame()
				}
				if ui.Button(c, T("查看")).
					Disabled(!wuwa.ValidSelected()).Clicked() {
					a.dialog.viewGameOpen = true
				}
				if ui.PrimaryButton(c, T("启动")).
					Disabled(!wuwa.ValidSelected()).Clicked() {
					a.runSelected(c)
				}
			})
			hintText(c, T("注: 游戏本体的目录, 不是启动器的目录"))
		})

		// 服务器切换
		card(c, func() {
			cardTitle(c, T("官服/b服切换"))
			servers := wuwa.ServerNames()
			if len(servers) == 0 {
				hintText(c, T("未配置服务器"))
			}
			ui.Row(c).Gap(8).Wrap().Children(func() {
				for _, server := range servers {
					name := server
					if ui.Button(c, T(name)).
						Disabled(!wuwa.ValidSelected()).Clicked() {
						a.switchServer(c, name)
					}
				}
			})
		})

		// 抽卡链接
		card(c, func() {
			cardTitle(c, T("抽卡链接"))
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				if ui.Button(c, T("点击获取抽卡链接")).
					Disabled(!wuwa.ValidSelected()).Clicked() {
					a.getGachaLink(c)
				}
				hintText(c, T("成功获取到抽卡链接后会自动复制到剪切板"))
			})
		})
	})
}

// addGame 添加游戏
func (a *App) addGame() {
	name := strings.TrimSpace(a.wuwa.addName)
	path := strings.TrimSpace(a.wuwa.addPath)
	if name == "" {
		a.showInfo(T("提示"), T("请输入别名"))
		return
	}
	if path == "" {
		a.showInfo(T("提示"), T("请选择游戏目录"))
		return
	}

	a.svc.Wuwa.Add(name, path, a.wuwa.addMultiple)
	a.svc.Wuwa.Select(name)

	// 重置表单
	a.wuwa.addName = ""
	a.wuwa.addPath = ""
	a.wuwa.addMultiple = false
	a.wuwa.addOpen = false
}

// removeGame 删除当前选中的游戏
func (a *App) removeGame() {
	if !a.svc.Wuwa.ValidSelected() {
		a.showInfo(T("提示"), T("请先选择一个目录"))
		return
	}
	a.svc.Wuwa.Remove(a.svc.Wuwa.SelectedGame)
}

// runSelected 启动当前选中的游戏
func (a *App) runSelected(c *ui.Context) {
	switch err := a.svc.Wuwa.Run(); {
	case err == nil:
		c.Toast(T("程序已启动"))
	case errors.Is(err, service.ErrGameNotSelected):
		a.showInfo(T("启动失败"), T("请先选择一个目录"))
	default:
		a.showInfo(T("启动失败"), err.Error())
	}
}

// switchServer 切换服务器(创建软链接)
func (a *App) switchServer(c *ui.Context, server string) {
	switch err := a.svc.Wuwa.SwitchServer(server); {
	case err == nil:
		c.Toast(T("成功切换到") + server)
	case errors.Is(err, service.ErrGameNotSelected):
		c.Toast(T("请先选择一个目录"))
	case errors.Is(err, service.ErrNoMultipleServer):
		c.Toast(T("当前游戏不支持多个服"))
	case errors.Is(err, service.ErrLinkTargetMissing):
		c.Toast(T("未配置软链接目标目录"))
	default:
		c.Toast(T("切换到 %s 失败, %s", server, err.Error()))
	}
}

// getGachaLink 获取抽卡链接并复制到剪切板
func (a *App) getGachaLink(c *ui.Context) {
	link := a.svc.Wuwa.GachaLink()
	if link == "" {
		a.showInfo(T("提示"), T("未获取到链接，请先在游戏里打开抽卡记录"))
		return
	}
	c.WriteClipboard(link)
	a.showInfo(T("抽卡链接"), link+"\n\n"+T("链接已复制到剪切板"))
}
