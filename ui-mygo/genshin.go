//go:build !android && !mobile

// 桌面端页面(手机版只有库街区, 见 app_mobile.go)。
package main

import (
	"errors"

	"github.com/egoist/mygo/ui"

	"wwtool/service"
)

// genshinState 原神 tab 的界面状态
type genshinState struct {
	// path 文件选择对话框回填的路径; 真正生效的值始终以 service 为准,
	// 这里只作为对话框的写入目标
	path string
}

// genshinView 原神管理: 游戏文件选择, 运行, 服务器切换
func (a *App) genshinView(c *ui.Context) {
	g := a.svc.Genshin
	path := g.Path()

	ui.Column(c).Gap(16).Children(func() {
		// 游戏设置
		card(c, func() {
			cardTitle(c, T("原神游戏设置"))
			ui.Row(c).Gap(8).Children(func() {
				if ui.Button(c, T("点击选择原神游戏本体文件")).Clicked() {
					// 选中后经 SetPath 同步进配置, 否则只在内存里生效
					a.pickFile(&a.genshin.path,
						T("选择原神游戏本体文件"), exeFilters(), g.SetPath)
				}
				if ui.PrimaryButton(c, T("运行原神游戏")).
					Disabled(path == "").Clicked() {
					a.runGenshin(c)
				}
			})
			if path != "" {
				hintText(c, path)
			}
		})

		// 服务器切换(服务器列表由 service 给出, 界面不关心具体取值)
		card(c, func() {
			cardTitle(c, T("服务器切换"))
			ui.Row(c).Gap(8).Children(func() {
				for _, s := range g.Servers() {
					opt := s
					if ui.Button(c, T("切换到%s", opt.Label)).
						Disabled(path == "").Clicked() {
						a.switchGenshinServer(c, opt.Value, opt.Label)
					}
				}
			})
			hintText(c, T("切换服务器会修改游戏目录下的 config.ini"))
		})
	})
}

// runGenshin 运行原神
func (a *App) runGenshin(c *ui.Context) {
	switch err := a.svc.Genshin.Run(); {
	case err == nil:
		c.Toast(T("已发送运行指令"))
	case errors.Is(err, service.ErrGenshinPathNotSet):
		a.showInfo(T("运行失败"), T("请先选择原神游戏文件"))
	default:
		a.showInfo(T("运行失败"), T("运行原神游戏失败: ")+err.Error())
	}
}

// switchGenshinServer 切换原神服务器
func (a *App) switchGenshinServer(c *ui.Context, server byte, label string) {
	switch err := a.svc.Genshin.SwitchServer(server); {
	case err == nil:
		a.persist()
		a.showInfo(T("切换成功"), T("已切换到%s服务器", label))
	case errors.Is(err, service.ErrGenshinPathNotSet):
		a.showInfo(T("切换失败"), T("请先选择原神游戏文件"))
	default:
		a.showInfo(T("切换失败"), err.Error())
	}
}
