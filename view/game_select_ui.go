package view

import (
	"fmt"
	"strings"

	"github.com/gogpu/ui/core/collapsible"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/theme/material3"
	"github.com/gogpu/ui/widget"

	"wwtool/viewmodel"
)

// GameSelectorUI 游戏路径选择器 UI
func GameSelectorUI(win *Window, vm *viewmodel.AppViewModel) widget.Widget {
	names := vm.GetGameNames()

	selectWidget := newDropdown(names, vm.SelectedIndex(), func(index int, value string) {
		vm.SetSelectedIndex(index)
	})

	viewBtn := normalButton(T("查看"), func() {
		game, err := vm.GetCurrentSelectedGame()
		if err != nil {
			win.ShowInfoWithAutoClose(T("提示"), T("请先选择一个目录"))
			return
		}
		multiple := "✅"
		if !game.HasMultipleServer {
			multiple = "❌"
		}
		win.ShowInfo("info", fmt.Sprintf("%s: %s\n%s: %s",
			T("目录"), game.Path, T("多服"), multiple))
	})

	delBtn := dangerButton(T("删除"), func() {
		index := vm.SelectedIndex()
		if index < 0 || index >= len(names) {
			win.ShowInfoWithAutoClose(T("提示"), T("请先选择一个目录"))
			return
		}
		vm.RemoveGamePath(names[index])
		win.Invalidate()
	})

	runBtn := primaryButton(T("启动"), func() {
		if err := vm.RunSelected(); err != nil {
			win.ShowInfoWithAutoClose(T("启动失败"), err.Error())
			return
		}
		win.ShowInfoWithAutoClose(T("启动成功"), T("程序已启动"))
	})

	return primitives.VBox(
		addGameUI(win, vm),
		separator(),
		Title("选择与操作游戏"),
		// 选择框独占剩余宽度，避免较长的游戏别名撑破布局并与按钮重叠
		primitives.HBox(
			primitives.Expanded(selectWidget),
			delBtn,
			viewBtn,
			runBtn,
		).Gap(8).CrossAlign(primitives.CrossAxisCenter),
	).Gap(8).CrossAlign(primitives.CrossAxisStretch)
}

// addGameUI 添加游戏路径
func addGameUI(win *Window, vm *viewmodel.AppViewModel) widget.Widget {
	st := &win.State().addGame

	nameEntry := newEntry(T("请输入别名"), st.name, func(s string) { st.name = s })
	pathEntry := newEntry(T("点击右侧按钮选择游戏目录"), st.path, func(s string) { st.path = s })

	pathButton := outlinedButton(T("选择游戏目录"), func() {
		win.PickFolder(st.path, func(folder string) {
			st.path = folder
			win.Invalidate()
		})
	})

	hasMultiple := newCheckbox("", st.multi, func(checked bool) { st.multi = checked })

	submit := func() {
		switch {
		case strings.TrimSpace(st.name) == "":
			st.err = T("请输入别名")
		case strings.TrimSpace(st.path) == "":
			st.err = T("请选择游戏目录")
		default:
			st.err = ""
			vm.AddGamePath(st.name, st.path, st.multi)
			st.name, st.path, st.multi = "", "", false
			win.Invalidate()
			return
		}
		win.Invalidate()
	}

	rows := []widget.Widget{
		formRow(T("别名"), nameEntry),
		formRow(T("目录"), primitives.HBox(
			primitives.Expanded(pathEntry),
			pathButton,
		).Gap(8).CrossAlign(primitives.CrossAxisCenter)),
		formRow(T("多服"), hasMultiple),
	}
	if st.err != "" {
		rows = append(rows, primitives.Text(st.err).FontSize(12).Color(M3.Colors.Error))
	}
	rows = append(rows, buttonRow(primaryButton(T("添加游戏"), submit)))

	return collapsible.New(
		collapsible.Title(T("添加游戏目录")),
		collapsible.Content(primitives.VBox(rows...).Gap(10).Padding(8)),
		collapsible.Expanded(win.State().addGameExpanded),
		collapsible.OnToggle(func(expanded bool) {
			win.State().addGameExpanded = expanded
		}),
		collapsible.PainterOpt(material3.CollapsiblePainter{Theme: M3}),
	)
}
