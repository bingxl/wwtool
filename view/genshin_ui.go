package view

import (
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"

	"wwtool/i18n"
)

// GenshinUI 创建原神游戏管理界面
func GenshinUI(win *Window) widget.Widget {
	vm := win.State().Genshin()
	// 选择游戏本体文件
	selectFileBtn := normalButton(i18n.T("点击选择原神游戏本体文件"), func() {
		win.PickFile(vm.GenshinPath, []string{".exe"}, func(path string) {
			vm.SetGenshinPath(path)
			win.Invalidate()
		})
	})

	runGenshinBtn := primaryButton(i18n.T("运行原神游戏"), func() {
		err := vm.RunGenshin()
		info := "已发送运行指令"
		if err != nil {
			info = "运行原神游戏失败: " + err.Error()
		}
		win.ShowInfoWithAutoClose("info", info)
	})

	// 服务器切换按钮
	changeServerBtn := func(serverName byte, serverDisplayName string) widget.Widget {
		return primaryButton(i18n.T("切换到%s", serverDisplayName), func() {
			if vm.GenshinPath == "" {
				win.ShowInfoWithAutoClose("warning", i18n.T("请先选择游戏文件路径"))
				return
			}
			vm.SwitchServer(serverName)
			win.ShowInfoWithAutoClose(
				i18n.T("切换成功"),
				i18n.T("已切换到%s服务器", serverDisplayName),
			)
		})
	}

	officialBtn := changeServerBtn('g', i18n.T("官服"))
	bilibiliBtn := changeServerBtn('b', i18n.T("B服"))

	// 布局
	fileSelectContainer := primitives.VBox(
		Title(i18n.T("原神游戏设置")),
		grid(2, selectFileBtn, runGenshinBtn),
		labelWeak(vm.GenshinPath),
		separator(),
	).Gap(8).CrossAlign(primitives.CrossAxisStretch)

	serverContainer := primitives.VBox(
		Title(i18n.T("服务器切换")),
		grid(2, officialBtn, bilibiliBtn),
		separator(),
	).Gap(8).CrossAlign(primitives.CrossAxisStretch)

	return primitives.VBox(
		fileSelectContainer,
		serverContainer,
	).Gap(10).Padding(12).CrossAlign(primitives.CrossAxisStretch)
}
