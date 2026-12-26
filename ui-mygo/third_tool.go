//go:build !android && !mobile

// 桌面端页面(手机版只有库街区, 见 app_mobile.go)。
package main

import (
	"errors"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"wwtool/service"
)

// toolsState 第三方工具 tab 的界面状态
type toolsState struct {
	addPath  string // 添加工具: 路径
	addOpen  bool   // 添加面板是否展开
	selected string // 当前选中的工具名称(basename)
}

// thirdToolView 第三方工具管理
func (a *App) thirdToolView(c *ui.Context) {
	tools := a.svc.Tools
	selectedPath := tools.Path(a.tools.selected)

	ui.Column(c).Gap(12).Children(func() {
		card(c, func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				cardTitle(c, T("第三方工具"))
				ui.Badge(c, strconv.Itoa(len(tools.Names())))
				ui.Box(c).Grow(1)
				if ui.Button(c, T("删除")).
					Disabled(selectedPath == "").Clicked() {
					a.removeThirdTool()
				}
				if ui.PrimaryButton(c, T("启动")).
					Disabled(selectedPath == "").Clicked() {
					a.runThirdTool(c)
				}
			})

			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Select(c, &a.tools.selected, tools.Names()).Grow(1)
			})

			if selectedPath != "" {
				hintText(c, selectedPath).FontSize(11).
					Tooltip(selectedPath)
			} else {
				hintText(c, T("尚未添加工具")).FontSize(11)
			}

			// 添加可执行文件(一级折叠)
			ui.Collapsible(c, T("添加可执行文件"), &a.tools.addOpen, func() {
				ui.Row(c).Gap(8).Padding(10, 0, 0).Children(func() {
					ui.TextInput(c, &a.tools.addPath).
						Placeholder(T("点击右侧按钮选择可执行文件")).
						Grow(1)
					if ui.Button(c, T("选择可执行文件")).Clicked() {
						a.pickFile(&a.tools.addPath,
							T("选择可执行文件"), exeFilters(), nil)
					}
					if ui.PrimaryButton(c, T("添加")).Clicked() {
						a.addThirdTool()
					}
				})
			})
		})
	})
}

// addThirdTool 添加第三方工具
func (a *App) addThirdTool() {
	path := strings.TrimSpace(a.tools.addPath)
	if path == "" {
		a.showInfo(T("提示"), T("请选择可执行文件"))
		return
	}

	a.svc.Tools.Add(path)
	a.tools.selected = service.NameOfTool(path)
	a.persist()

	// 重置表单
	a.tools.addPath = ""
	a.tools.addOpen = false
}

// removeThirdTool 删除当前选中的工具
func (a *App) removeThirdTool() {
	if a.tools.selected == "" {
		a.showInfo(T("提示"), T("请先选择一个工具"))
		return
	}
	if err := a.svc.Tools.Remove(a.tools.selected); err != nil {
		if errors.Is(err, service.ErrToolNotFound) {
			a.showInfo(T("删除失败"), T("未找到该工具"))
		} else {
			a.showInfo(T("删除失败"), err.Error())
		}
		return
	}
	a.tools.selected = ""
	a.persist()
}

// runThirdTool 启动当前选中的工具
func (a *App) runThirdTool(c *ui.Context) {
	if err := a.svc.Tools.Run(a.tools.selected); err != nil {
		if errors.Is(err, service.ErrToolNotFound) {
			a.showInfo(T("启动失败"), T("未找到该工具"))
		} else {
			a.showInfo(T("启动失败"), err.Error())
		}
		return
	}
	c.Toast(T("已发送启动命令"))
}
