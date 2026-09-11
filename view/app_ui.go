package view

import (
	"runtime"
	"sort"

	"github.com/gogpu/ui/core/tabview"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/theme/material3"
	"github.com/gogpu/ui/widget"

	"wwtool/viewmodel"
)

// BuildUI 构建主界面（对应原来的 container.NewAppTabs）
func BuildUI(win *Window, vm *viewmodel.AppViewModel) widget.Widget {
	tabs := make([]tabview.Tab, 0, 5)
	if runtime.GOOS == "windows" {
		tabs = append(tabs,
			tabview.Tab{Label: T("鸣潮"), Content: scrollPage(HomeUI(win, vm))},
			tabview.Tab{Label: T("原神"), Content: scrollPage(GenshinUI(win))},
		)
	}
	tabs = append(tabs,
		tabview.Tab{Label: T("库街区"), Content: KujiequUI(win)},
		tabview.Tab{Label: T("工具"), Content: scrollPage(ThirdToolSelectorUI(win))},
		tabview.Tab{Label: T("帮助"), Content: scrollPage(HelpUI())},
	)

	return tabview.New(tabs,
		tabview.PositionOpt(tabview.Top),
		tabview.SelectedIndex(win.State().tabIndex),
		tabview.OnSelect(func(index int) { win.State().tabIndex = index }),
		tabview.PainterOpt(material3.TabViewPainter{Theme: M3}),
	)
}

// HomeUI 鸣潮主界面
func HomeUI(win *Window, vm *viewmodel.AppViewModel) widget.Widget {
	return primitives.VBox(
		GameSelectorUI(win, vm),
		separator(),
		changeServerUI(win, vm),
		separator(),
		getGachaLinkUI(win, vm),
	).Gap(10).Padding(12).CrossAlign(primitives.CrossAxisStretch)
}

// changeServerUI 创建软链接服务器管理界面
//
// 提供添加、删除软链接的功能；软链接格式为 {name: path}，name 是服务器简称，
// path 是软链接路径。选中某个服务器后，可以删除或修改其软链接路径。
func changeServerUI(win *Window, vm *viewmodel.AppViewModel) widget.Widget {
	change := func(serverName string) {
		err := vm.CreateLinkToServer(serverName)
		info := ""
		if err != nil {
			info = T("切换到 %s 失败, %s", serverName, err.Error())
		} else {
			info = T("成功切换到") + serverName
		}
		win.ShowInfoWithAutoClose(T("切服结果"), info)
	}

	// map 遍历顺序随机，排序让按钮顺序保持稳定
	names := make([]string, 0, len(vm.LinkServers))
	for serverName := range vm.LinkServers {
		names = append(names, serverName)
	}
	sort.Strings(names)

	items := make([]widget.Widget, 0, len(names))
	for _, serverName := range names {
		name := serverName
		items = append(items, primaryButton(T(name), func() { change(name) }))
	}

	body := widget.Widget(primitives.Box())
	if len(items) > 0 {
		body = grid(3, items...)
	}

	return primitives.VBox(
		Title("官服/b服切换"),
		body,
	).Gap(8).CrossAlign(primitives.CrossAxisStretch)
}

// getGachaLinkUI 获取抽卡链接 UI
func getGachaLinkUI(win *Window, vm *viewmodel.AppViewModel) widget.Widget {
	btn := primaryButton(T("点击获取抽卡链接"), func() {
		link := vm.GetGachaLink()
		if link == "" {
			link = T("未获取到链接，请先在游戏里打开抽卡记录")
		} else {
			link = link + "\n" + T("链接已复制到剪切板")
		}
		win.ShowInfoWithAutoClose("info", link)
	})

	return primitives.HBox(
		btn,
		primitives.Expanded(labelWeak(T("成功获取到抽卡链接后会自动复制到剪切板"))),
	).Gap(10).CrossAlign(primitives.CrossAxisCenter)
}
