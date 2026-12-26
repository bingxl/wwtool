//go:build !android && !mobile

// 桌面端页面(手机版只有库街区, 见 app_mobile.go)。
package main

import (
	"errors"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"wwtool/service"
)

// homeView 鸣潮主页: 游戏启动与管理、服务器切换、启动参数
func (a *App) homeView(c *ui.Context) {
	a.syncWuwaSelection()
	a.syncWuwaLaunchArgs()
	wuwa := a.svc.Wuwa
	valid := wuwa.ValidSelected()
	game, gameErr := wuwa.Current()
	gamePath := ""
	if gameErr == nil {
		gamePath = game.Path
	}
	t := c.Theme()

	ui.Column(c).Gap(12).Children(func() {
		// ---- 主卡片: 选服、启动、进程状态、目录管理 ----
		card(c, func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				cardTitle(c, T("游戏启动"))
				if a.wuwa.processRunning {
					ui.Text(c, "● "+T("运行中")).FontSize(12).Bold().TextColor(t.Success)
				} else {
					ui.Text(c, "● "+T("未运行")).FontSize(12).TextColor(t.TextMuted)
				}
				ui.Box(c).Grow(1)
				if ui.Button(c, T("查看")).Disabled(!valid).Clicked() {
					a.viewGameOpen = true
				}
				if ui.Button(c, T("删除")).Disabled(!valid).Clicked() {
					a.removeGame()
				}
			})

			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Select(c, &a.wuwa.selected, wuwa.Names()).Grow(1)
				if ui.PrimaryButton(c, T("启动")).Disabled(!valid).Clicked() {
					a.runSelected(c)
				}
				if ui.Button(c, T("关闭进程")).
					Disabled(!a.wuwa.processRunning).Clicked() {
					a.closeGame(c)
				}
			})

			if gamePath != "" {
				hintText(c, gamePath).FontSize(11).
					Tooltip(T("注: 游戏本体的目录, 不是启动器的目录"))
			} else {
				hintText(c, T("注: 游戏本体的目录, 不是启动器的目录")).FontSize(11)
			}

			// 官服/b服切换: 仅多服目录显示, 避免单服场景出现无效按钮
			if wuwa.CanSwitchServer() {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Text(c, T("官服/b服切换")).FontSize(12).
						TextColor(t.TextMuted).Width(96)
					ui.Row(c).Gap(8).Wrap().Children(func() {
						for _, server := range wuwa.ServerNames() {
							name := server
							if ui.Button(c, T(name)).Clicked() {
								a.switchServer(c, name)
							}
						}
					})
				})
			}

			// 添加游戏目录(一级折叠, 不嵌套在多层面板里)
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
		})

		// ---- 启动参数(默认折叠) ----
		card(c, func() {
			ui.Collapsible(c, T("启动参数"), &a.wuwa.launchArgsOpen, func() {
				// 下拉只改 -krqlv 的取值, 可选档位与展示名都由 service 提供
				levels := wuwa.QualityLevels()
				labels := make([]string, 0, len(levels)+1)
				for _, lv := range levels {
					labels = append(labels, lv.Label)
				}

				ui.Field(c, T("参数"), func() {
					ui.TextInput(c, &a.wuwa.launchArgs).
						Placeholder(T("例如: -krqlv=hd -windowed")).
						Grow(1)
				})

				if !slices.Contains(labels, a.wuwa.krqlv) {
					// 参数串里手写了非标准档位: 保留它作为临时选项, 避免下拉显示空白
					labels = append(labels, a.wuwa.krqlv)
				}
				ui.Field(c, T("资源档位 (-krqlv)"), func() {
					ui.Select(c, &a.wuwa.krqlv, labels).Grow(1)
				})

				hintText(c, T("新版启动器按资源档位分包, -krqlv 需与本机已下载的资源包一致, 否则会重新下载资源")).FontSize(11)
			})
		})

		// ---- 抽卡分析入口(数据获取统一在抽卡分析页完成) ----
		card(c, func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				hintText(c, T("启动游戏并打开抽卡历史后, 可在「抽卡分析」页获取/更新记录")).Grow(1)
				if ui.Button(c, T("抽卡分析")).Clicked() {
					if idx := a.TabIndex(tabGacha); idx >= 0 {
						a.tab = idx
					}
				}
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

	if err := a.svc.Wuwa.Add(name, path, a.wuwa.addMultiple); err != nil {
		a.showInfo(T("提示"), T("添加游戏目录失败"))
		return
	}
	a.svc.Wuwa.Select(name)
	a.wuwa.selected = name
	a.wuwa.lastSelected = name
	a.persist()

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
	a.svc.Wuwa.Remove(a.svc.Wuwa.Selected())
	a.wuwa.selected = ""
	a.wuwa.lastSelected = ""
	a.persist()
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

// closeGame 关闭当前运行中的游戏进程
func (a *App) closeGame(c *ui.Context) {
	switch err := a.svc.Wuwa.KillGame(); {
	case err == nil:
		c.Toast(T("已关闭游戏进程"))
		// 立即刷新状态(轮询最快也要 2 秒后才会更新)
		a.refreshProcessStatus()
	case errors.Is(err, service.ErrProcessNotRunning):
		a.showInfo(T("提示"), T("当前没有运行中的游戏进程"))
	default:
		a.showInfo(T("关闭失败"), err.Error())
	}
}

// switchServer 切换服务器(创建软链接)
func (a *App) switchServer(c *ui.Context, server string) {
	switch err := a.svc.Wuwa.SwitchServer(server); {
	case err == nil:
		a.persist()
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
