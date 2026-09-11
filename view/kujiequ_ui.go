package view

import (
	"fmt"
	"log/slog"

	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/widget"

	"wuwa/kujiequ"
	"wwtool/viewmodel"
)

// KujiequUI 库街区签到与小组件界面
func KujiequUI(win *Window) widget.Widget {
	vm := win.State().Kujiequ()
	tokens := vm.GetTokens()
	selected := vm.SelectedToken()

	initSelected := 0
	if idx := indexOfToken(tokens, selected); idx >= 0 {
		initSelected = idx
	}

	selectWidget := newDropdownItems(tokenItems(tokens), initSelected, func(index int, value string) {
		vm.SetSelectedToken(value)
		slog.Info("选中的token", "token", shortToken(value))
		// 换 token 后自动加载新账号的小组件
		startKujiequFetch(win, vm, false)
	})

	delBtn := dangerButton(T("删除"), func() {
		token := selectWidget.SelectedValue()
		if token == "" {
			win.ShowInfoWithAutoClose(T("提示"), T("请先选择一个token"))
			return
		}
		vm.DeleteToken(token)
		win.Invalidate()
	})

	signinBtn := normalButton(T("签到"), func() {
		if selectWidget.SelectedValue() == "" {
			win.ShowInfoWithAutoClose(T("提示"), T("请先选择一个token"))
			return
		}
		// 网络请求放到后台执行，避免卡住界面
		go func() {
			vm.Signin()
			win.Invalidate()
			win.ShowInfoWithAutoClose(T("签到结果"), vm.SigninResult())
		}()
	})

	runBtn := primaryButton(T("获取小组件"), func() {
		if selectWidget.SelectedValue() == "" {
			win.ShowInfoWithAutoClose(T("提示"), T("请先选择一个token"))
			return
		}
		vm.SetSelectedToken(selectWidget.SelectedValue())
		startKujiequFetch(win, vm, true)
	})

	// 选择框独占一行，避免长 token 撑破布局、和按钮重叠
	toolbar := primitives.HBox(
		primitives.Expanded(selectWidget),
		signinBtn,
		runBtn,
		delBtn,
	).Gap(8).CrossAlign(primitives.CrossAxisCenter)

	top := primitives.VBox(
		addTokenUI(win, vm),
		separator(),
		Title("选择token"),
		toolbar,
	).Gap(8).Padding(12).CrossAlign(primitives.CrossAxisStretch)

	// 进入页面时如果已有 token 且还没加载过，自动在后台加载一次
	startKujiequFetch(win, vm, false)

	return primitives.VBox(
		top,
		separator(),
		primitives.Expanded(scrollPage(widgetGridObj(win, vm))),
	).CrossAlign(primitives.CrossAxisStretch)
}

// startKujiequFetch 在后台加载小组件
//
// BeginFetch 保证同一个 token 不会被重复请求；加载完成后调用 Invalidate 刷新界面。
// 本函数会在构建组件的过程中被调用，因此这里不再调用 Invalidate（否则会多一次无谓重建）。
func startKujiequFetch(win *Window, vm *viewmodel.KujiequViewModel, force bool) {
	if !vm.BeginFetch(force) {
		return
	}
	go func() {
		vm.FetchWidgets()
		win.Invalidate()
	}()
}

func indexOfToken(tokens []string, token string) int {
	for i, t := range tokens {
		if t == token {
			return i
		}
	}
	return -1
}

// shortToken 缩短 token 的显示长度
//
// token 是 JWT，很长且无意义；下拉框不裁剪文本，必须显示短标签，
// 否则会溢出盖住旁边的按钮（返回值仍然是完整 token）。
func shortToken(token string) string {
	const head, tail = 10, 6
	runes := []rune(token)
	if len(runes) <= head+tail+1 {
		return token
	}
	return string(runes[:head]) + "…" + string(runes[len(runes)-tail:])
}

// tokenItems 构造 token 下拉项（显示短标签、取值用完整 token）
func tokenItems(tokens []string) []dropdownItem {
	items := make([]dropdownItem, len(tokens))
	for i, t := range tokens {
		items[i] = dropdownItem{value: t, label: shortToken(t)}
	}
	return items
}

// widgetGridObj 渲染库街区小组件区域
func widgetGridObj(win *Window, vm *viewmodel.KujiequViewModel) widget.Widget {
	tokens := vm.GetTokens()
	widgets, loading, lastErr := vm.WidgetsState()

	// 各种状态都要给出明确提示，避免看起来「一片空白」
	switch {
	case len(tokens) == 0:
		return placeholderCard(
			T("还没有添加 token"),
			T("展开上方的“添加Token”，填入库街区的 token 后即可查看角色数据"),
		)
	case loading && len(widgets) == 0:
		return placeholderCard(T("正在获取小组件…"), T("正在从库街区加载角色数据，请稍候"))
	case lastErr != "" && len(widgets) == 0:
		return placeholderCard(T("获取小组件失败"), lastErr+T("（可点击“获取小组件”重试）"))
	case len(widgets) == 0:
		return placeholderCard(
			T("暂无数据"),
			T("点击“获取小组件”加载当前 token 对应的角色数据"),
		)
	}

	cards := make([]widget.Widget, 0, len(widgets))
	for _, resp := range widgets {
		cards = append(cards, kujiequCard(resp))
	}

	body := []widget.Widget{grid(2, cards...)}
	if loading {
		body = append(body, labelWeak(T("正在刷新…")))
	}
	if lastErr != "" {
		body = append(body, primitives.Text(T("刷新失败: ")+lastErr).FontSize(12).Color(M3.Colors.Error))
	}
	return primitives.VBox(body...).Gap(8).Padding(12).CrossAlign(primitives.CrossAxisStretch)
}

// placeholderCard 空状态 / 加载状态提示卡片
func placeholderCard(title, detail string) widget.Widget {
	return primitives.VBox(
		primitives.Text(title).FontSize(15).Bold().Color(M3.Colors.OnSurface),
		primitives.Text(detail).FontSize(13).Color(M3.Colors.OnSurfaceVariant),
	).Gap(6).Padding(24).CrossAlign(primitives.CrossAxisStretch)
}

// kujiequCard 渲染单个角色的签到/进度卡片
func kujiequCard(resp kujiequ.WidgetResponseData) widget.Widget {
	nameAlias := func(name string) string {
		alias := map[string]string{
			"逆境深塔·深境区":   "深塔",
			"冥歌海墟·禁忌海域":  "海墟",
			"冥歌海墟·再生-湍渊": "湍渊",
			"千道门扉的异想":    "千道门扉",
		}
		if aliasName, ok := alias[name]; ok {
			return aliasName
		}
		return name
	}

	var renderItems []kujiequ.WidgetItemData
	switch resp.GameId {
	case 2: // 战双
		renderItems = []kujiequ.WidgetItemData{resp.ActionData, resp.DormData, resp.ActionData}
		renderItems = append(renderItems, resp.BossData...)
	case 3: // 鸣潮
		renderItems = []kujiequ.WidgetItemData{
			resp.EnergyData, resp.LivenessData, resp.StoreEnergyData,
			resp.TowerData, resp.SlashTowerData, resp.WeeklyData,
			resp.WeeklyRougeData,
		}
		renderItems = append(renderItems, resp.BattlePassData...)
	}

	cells := []widget.Widget{
		label(resp.ServerName + "--" + resp.RoleName),
		label(T("签到") + ": " + signinText(resp.HasSignIn)),
	}
	for _, item := range renderItems {
		cur := item.Cur
		if item.Name == "战歌重奏" {
			// 战歌重奏 特例处理
			cur = item.Total - item.Cur
		}
		cells = append(cells, labelWeak(
			fmt.Sprintf("%s: %d/%d", nameAlias(item.Name), cur, item.Total),
		))
	}

	return card(grid(2, cells...))
}

func signinText(hasSignIn bool) string {
	if hasSignIn {
		return T("已签到")
	}
	return T("未签到")
}

// addTokenUI 添加库街区 token
func addTokenUI(win *Window, vm *viewmodel.KujiequViewModel) widget.Widget {
	st := &win.State().addToken

	tokenEntry := newEntry(T("输入token"), st.token, func(s string) { st.token = s })
	devcodeEntry := newEntry(T("devcode"), st.devcode, func(s string) { st.devcode = s })

	submit := func() {
		if st.token == "" {
			st.err = T("请输入token")
			win.Invalidate()
			return
		}
		st.err = ""
		vm.AddToken(st.token, st.devcode)
		st.token, st.devcode = "", ""
		win.Invalidate()
	}

	rows := []widget.Widget{
		formRow(T("Token"), primitives.HBox(
			primitives.Expanded(tokenEntry),
			primitives.Expanded(devcodeEntry),
		).Gap(8).CrossAlign(primitives.CrossAxisCenter)),
	}
	if st.err != "" {
		rows = append(rows, primitives.Text(st.err).FontSize(12).Color(M3.Colors.Error))
	}
	rows = append(rows, buttonRow(primaryButton(T("添加"), submit)))

	return collapsibleWidget(T("添加Token"), win.State().addTokenExpanded, func(expanded bool) {
		win.State().addTokenExpanded = expanded
	}, primitives.VBox(rows...).Gap(10).Padding(8))
}
