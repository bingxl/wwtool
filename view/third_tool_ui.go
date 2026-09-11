package view

import (
	"log/slog"

	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"

	"wwtool/viewmodel"
)

// ThirdToolSelectorUI 第三方工具管理界面
func ThirdToolSelectorUI(win *Window) widget.Widget {
	vm := win.State().ThirdTools()

	names := vm.GetThirdToolsName()
	selectWidget := newDropdown(names, -1, func(index int, value string) {
		slog.Info("选中第三方工具", "name", value, "index", index)
	})

	delBtn := dangerButton(T("删除"), func() {
		index := selectWidget.SelectedIndex()
		if index < 0 || index >= len(names) {
			win.ShowInfoWithAutoClose(T("提示"), T("请先选择一个目录"))
			return
		}
		vm.RemoveThirdTools(index)
		win.Invalidate()
	})

	runBtn := primaryButton(T("启动"), func() {
		index := selectWidget.SelectedIndex()
		if index >= 0 {
			vm.RunExe(index)
		}
		win.ShowInfoWithAutoClose(T("已发送启动命令"), T("已发送启动命令"))
	})

	return primitives.VBox(
		addThirdToolUI(win, vm),
		separator(),
		Title("选择与操作工具"),
		// 选择框独占剩余宽度，避免较长的文件名撑破布局并与按钮重叠
		primitives.HBox(
			primitives.Expanded(selectWidget),
			delBtn,
			runBtn,
		).Gap(8).CrossAlign(primitives.CrossAxisCenter),
	).Gap(8).Padding(12).CrossAlign(primitives.CrossAxisStretch)
}

// addThirdToolUI 添加第三方可执行文件
func addThirdToolUI(win *Window, vm *viewmodel.ThirdToolsViewModel) widget.Widget {
	st := &win.State().addTool

	pathEntry := newEntry(T("点击右侧按钮选择可执行文件"), st.path, func(s string) { st.path = s })

	pathButton := outlinedButton(T("选择可执行文件"), func() {
		win.PickFile(st.path, []string{".exe"}, func(path string) {
			st.path = path
			win.Invalidate()
		})
	})

	submit := func() {
		if st.path == "" {
			st.err = T("请选择可执行文件")
			win.Invalidate()
			return
		}
		st.err = ""
		vm.AddThirdTools(st.path)
		st.path = ""
		win.Invalidate()
	}

	rows := []widget.Widget{
		formRow(T("路径"), primitives.HBox(
			primitives.Expanded(pathEntry),
			pathButton,
		).Gap(8).CrossAlign(primitives.CrossAxisCenter)),
	}
	if st.err != "" {
		rows = append(rows, primitives.Text(st.err).FontSize(12).Color(M3.Colors.Error))
	}
	rows = append(rows, buttonRow(primaryButton(T("添加"), submit)))

	return collapsibleWidget(T("添加可执行文件"), win.State().addToolExpanded, func(expanded bool) {
		win.State().addToolExpanded = expanded
	}, primitives.VBox(rows...).Gap(10).Padding(8))
}
