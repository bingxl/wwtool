//go:build !android && !mobile

// 桌面端视图冒烟测试(手机端布局见 view_mobile_test.go)。
package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"wwtool/model"
	"wwtool/service"
)

// renderTab 渲染指定 tab 的视图一帧, 捕获视图代码的运行时 panic
func renderTab(t *testing.T, app *App, tab int) {
	t.Helper()
	if tab < 0 {
		t.Fatal("tab 不存在")
	}
	ui.Render(func(c *ui.Context) {
		app.tab = tab
		app.view(c)
	}, 690, 500, 1)
}

// TestViewAllTabs 渲染所有 tab, 验证视图代码无 panic
func TestViewAllTabs(t *testing.T) {
	app := setupTestApp(t)
	for i, label := range app.tabLabels() {
		t.Run(label, func(t *testing.T) {
			renderTab(t, app, i)
		})
	}
}

// TestViewWithDialogs 渲染对话框打开状态下的视图
func TestViewWithDialogs(t *testing.T) {
	app := setupTestApp(t)

	// 信息对话框
	app.showInfo("测试标题", "测试内容")
	renderTab(t, app, 0)

	// 查看游戏信息对话框(默认配置下有选中项)
	app.viewGameOpen = true
	renderTab(t, app, 0)
	app.viewGameOpen = false
}

// TestKujiequWidgetCards 覆盖库街区小组件卡片的各个渲染分支
func TestKujiequWidgetCards(t *testing.T) {
	app := setupTestApp(t)
	tab := app.TabIndex(tabKujiequ)
	if tab < 0 {
		t.Fatal("未找到库街区 tab")
	}

	// 空数据分支
	renderTab(t, app, tab)

	// 加载中分支
	app.kujiequ.loading = true
	renderTab(t, app, tab)

	// 错误分支
	app.kujiequ.loading = false
	app.kujiequ.err = "测试错误"
	renderTab(t, app, tab)

	// 数据卡片分支: 4 个鸣潮号 + 2 个战双号, 覆盖"一行多张卡片"的排布
	//
	// 界面只消费展示视图, 这里直接构造 WidgetView:
	// 原始响应 → 视图的转换规则由 service 的测试覆盖
	app.kujiequ.err = ""
	wuwaItems := []service.WidgetItemView{
		{Name: "结晶波片", Cur: 66, Total: 240},
		{Name: "活跃度", Cur: 100, Total: 100, Done: true},
		{Name: "结晶单质", Cur: 345, Total: 480},
		{Name: "深塔", Cur: 36, Total: 36, Done: true},
		{Name: "海墟", Cur: 3, Total: 3, Done: true},
		{Name: "终焉矩阵", Cur: 40490, Total: 0}, // 无上限项, 只显示当前值
		{Name: "战歌重奏", Cur: 3, Total: 3},
		{Name: "周度游历", Cur: 6000, Total: 6000, Done: true},
		{Name: "电台等级", Cur: 70, Total: 70, Done: true},
		{Name: "本周经验", Cur: 3000, Total: 12000},
	}
	pgrItems := []service.WidgetItemView{
		{Name: "血清", Cur: 30, Total: 120},
		{Name: "宿舍委托", Cur: 2, Total: 4},
		{Name: "每日活跃", Cur: 40, Total: 100},
		{Name: "副本挑战", Cur: 1, Total: 3},
	}
	for i, name := range []string{"可乐", "b1", "b2", "b3"} {
		app.kujiequ.widgets = append(app.kujiequ.widgets, service.WidgetView{
			ServerName: "鸣潮", RoleName: name, HasSignIn: i%2 == 0, Items: wuwaItems,
		})
	}
	for _, name := range []string{"角色A", "角色B"} {
		app.kujiequ.widgets = append(app.kujiequ.widgets, service.WidgetView{
			ServerName: "战双", RoleName: name, HasSignIn: true, Items: pgrItems,
		})
	}
	renderTab(t, app, tab)
}

// TestWidgetItemValue 数值文案: 有上限显示 当前值/上限, 无上限只显示当前值
func TestWidgetItemValue(t *testing.T) {
	tests := []struct {
		item service.WidgetItemView
		want string
	}{
		{service.WidgetItemView{Name: "结晶波片", Cur: 70, Total: 240}, "70/240"},
		{service.WidgetItemView{Name: "终焉矩阵", Cur: 40490, Total: 0}, "40490"},
		// 电台等级的 70 级上限由 service 补上, 满级显示 70/70
		{service.WidgetItemView{Name: "电台等级", Cur: 70, Total: 70}, "70/70"},
	}
	for _, tt := range tests {
		if got := widgetItemValue(tt.item); got != tt.want {
			t.Errorf("widgetItemValue(%+v) = %q, want %q", tt.item, got, tt.want)
		}
	}
}

// TestWidgetLayout 卡片列数随窗口宽度变化, 号多时排多列, 窄窗口退回单列
func TestWidgetLayout(t *testing.T) {
	tests := []struct {
		width     float32
		wantCols  int
		wantCardW float32
		wantDense bool
	}{
		// 默认窗口 690: 一行两张卡片, 卡片偏窄, 数据项排一列
		{width: 690, wantCols: 2, wantCardW: 304, wantDense: false},
		// 最小窗口 560: 只能放一张, 卡片很宽, 数据项排两列
		{width: 560, wantCols: 1, wantCardW: 488, wantDense: true},
		// 1024: 三张一行的临界, 卡片仍偏窄
		{width: 1024, wantCols: 3, wantCardW: (952 - 20) / 3.0, wantDense: false},
		// 1300: 三张一行且卡片够宽
		{width: 1300, wantCols: 3, wantCardW: (1228 - 20) / 3.0, wantDense: true},
	}
	for _, tt := range tests {
		cols, cardWidth := widgetLayout(tt.width)
		if cols != tt.wantCols || cardWidth < tt.wantCardW-0.5 || cardWidth > tt.wantCardW+0.5 {
			t.Errorf("widgetLayout(%v) = (%d, %v), want (%d, %v)",
				tt.width, cols, cardWidth, tt.wantCols, tt.wantCardW)
		}
		if dense := cardWidth >= widgetDenseWidth; dense != tt.wantDense {
			t.Errorf("widgetLayout(%v) 卡片宽 %v 时 dense = %v, want %v",
				tt.width, cardWidth, dense, tt.wantDense)
		}
	}
}

// TestWidgetItemColor 进度项未满黄色/已满绿色; 资源项相反(未满绿/已满黄)
func TestWidgetItemColor(t *testing.T) {
	theme := ui.LightTheme()
	sameColor := func(a, b ui.Color) bool {
		return a.R == b.R && a.G == b.G && a.B == b.B && a.A == b.A
	}

	// 与主题色区分开, 否则下面的断言形同虚设
	if sameColor(theme.Warning, theme.Success) {
		t.Fatal("主题的 Warning 与 Success 不应是同一个颜色")
	}

	// 进度项: 未满黄、已满绿
	if got := widgetItemColor(theme, service.WidgetItemView{Name: "活跃度", Cur: 40, Total: 100}); !sameColor(got, theme.Warning) {
		t.Errorf("进度项未满应用黄色(Warning), got %+v", got)
	}
	if got := widgetItemColor(theme, service.WidgetItemView{Name: "活跃度", Cur: 100, Total: 100, Done: true}); !sameColor(got, theme.Success) {
		t.Errorf("进度项已满应用绿色(Success), got %+v", got)
	}

	// 资源项: 未满绿(正常)、已满黄(溢出浪费)
	if got := widgetItemColor(theme, service.WidgetItemView{Name: "结晶波片", Cur: 70, Total: 240, Resource: true}); !sameColor(got, theme.Success) {
		t.Errorf("资源项未满应用绿色(Success), got %+v", got)
	}
	if got := widgetItemColor(theme, service.WidgetItemView{Name: "结晶单质", Cur: 480, Total: 480, Done: true, Resource: true}); !sameColor(got, theme.Warning) {
		t.Errorf("资源项已满应用黄色(Warning), got %+v", got)
	}
}

// TestViewWithFormState 渲染表单填写状态下的视图(添加游戏/添加token/添加工具)
func TestViewWithFormState(t *testing.T) {
	app := setupTestApp(t)

	// 展开并填写添加游戏表单
	app.wuwa.addOpen = true
	app.wuwa.addName = "测试游戏"
	app.wuwa.addPath = "D:/Games/Test"
	app.wuwa.addMultiple = true
	renderTab(t, app, app.TabIndex(tabWuwa))

	// 展开并填写添加 token 表单
	app.kujiequ.addOpen = true
	app.kujiequ.addToken = "test-token"
	app.kujiequ.addDevcode = "test-devcode"
	renderTab(t, app, app.TabIndex(tabKujiequ))

	// 展开并填写添加工具表单
	app.tools.addOpen = true
	app.tools.addPath = "D:/Tools/test.exe"
	app.tools.selected = "test.exe"
	renderTab(t, app, app.TabIndex(tabTools))

	// 帮助文档全部展开
	for i := range app.help.docs {
		app.help.docs[i].open = true
	}
	renderTab(t, app, app.TabIndex(tabHelp))
}

// TestWuwaLaunchArgsView 启动参数文本框与 -krqlv 档位下拉的渲染与联动
func TestWuwaLaunchArgsView(t *testing.T) {
	app := setupTestApp(t)
	// 启动参数卡片默认折叠, 测试需先展开才会渲染其内部控件与联动逻辑
	app.wuwa.launchArgsOpen = true
	tab := app.TabIndex(tabWuwa)
	if tab < 0 {
		t.Fatal("未找到鸣潮 tab")
	}

	// 默认参数来自配置
	if app.wuwa.launchArgs != "-krqlv=hd" {
		t.Fatalf("初始 launchArgs = %q, want %q", app.wuwa.launchArgs, "-krqlv=hd")
	}
	renderTab(t, app, tab)
	if want := qualityLabel(app.svc.Wuwa.QualityLevels(), "hd"); app.wuwa.krqlv != want {
		t.Fatalf("默认档位下拉 = %q, want %q", app.wuwa.krqlv, want)
	}

	// 手改参数串后应同步进 service, 下拉跟着变
	app.wuwa.launchArgs = "-krqlv=uhd -windowed"
	renderTab(t, app, tab)
	if got := app.svc.Wuwa.LaunchArgs(); got != "-krqlv=uhd -windowed" {
		t.Fatalf("同步后的配置参数 = %q", got)
	}
	if got := app.svc.Wuwa.Krqlv(); got != "uhd" {
		t.Fatalf("Krqlv() = %q, want uhd", got)
	}

	// 非标准档位也不应让下拉渲染崩掉或显示空白
	app.wuwa.launchArgs = "-krqlv=custom"
	renderTab(t, app, tab)
	if app.wuwa.krqlv != "custom" {
		t.Fatalf("非标准档位下拉 = %q, want custom", app.wuwa.krqlv)
	}

	// 模拟下拉里选了 uhd: mygo 在视图构建结束后才写回绑定值,
	// 紧接着重跑的那一遍 view 必须把它同步进参数串, 而不是覆盖回旧值
	levels := app.svc.Wuwa.QualityLevels()
	app.wuwa.launchArgs = "-krqlv=hd -windowed"
	renderTab(t, app, tab)
	app.wuwa.krqlv = qualityLabel(levels, "uhd")
	renderTab(t, app, tab)
	if got, want := app.svc.Wuwa.LaunchArgs(), "-krqlv=uhd -windowed"; got != want {
		t.Fatalf("下拉选档后 LaunchArgs() = %q, want %q", got, want)
	}
	if got := app.wuwa.launchArgs; got != "-krqlv=uhd -windowed" {
		t.Fatalf("下拉选档后文本框 = %q", got)
	}

	// 参数清空也要能正常渲染
	app.wuwa.launchArgs = ""
	renderTab(t, app, tab)
}

// TestWuwaServerButtonsView 单服/多服选中项下切服按钮分支都能正常渲染
func TestWuwaServerButtonsView(t *testing.T) {
	app := setupTestApp(t)
	tab := app.TabIndex(tabWuwa)
	if tab < 0 {
		t.Fatal("未找到鸣潮 tab")
	}
	app.svc.Wuwa.Add("单服", "D:/Games/Single", false)

	app.svc.Wuwa.Select("单服")
	renderTab(t, app, tab)
	if app.svc.Wuwa.CanSwitchServer() {
		t.Fatal("单服选中项下 CanSwitchServer 应为 false")
	}

	// 默认配置自带的「国服」是多服项, 切换后按钮应重新可用
	app.svc.Wuwa.Select("国服")
	renderTab(t, app, tab)
	if !app.svc.Wuwa.CanSwitchServer() {
		t.Fatal("多服选中项下 CanSwitchServer 应为 true")
	}

	app.svc.Wuwa.Select("")
	renderTab(t, app, tab)
}

// TestQualityLabelRoundtrip 档位取值与下拉展示名的相互转换
func TestQualityLabelRoundtrip(t *testing.T) {
	app := setupTestApp(t)
	levels := app.svc.Wuwa.QualityLevels()
	for _, lv := range levels {
		if got := qualityLabel(levels, lv.Value); got != lv.Label {
			t.Errorf("qualityLabel(%q) = %q, want %q", lv.Value, got, lv.Label)
		}
		if got := qualityValue(levels, lv.Label); got != lv.Value {
			t.Errorf("qualityValue(%q) = %q, want %q", lv.Label, got, lv.Value)
		}
	}
	if got := qualityLabel(levels, "custom"); got != "custom" {
		t.Errorf("未知取值应原样返回, got %q", got)
	}
	if got := qualityValue(levels, "未知选项"); got != "" {
		t.Errorf("未知选项应返回空串, got %q", got)
	}
}

// TestGachaView 抽卡分析页的空数据/有数据/加载/错误/账号切换分支
func TestGachaView(t *testing.T) {
	app := setupTestApp(t)
	tab := app.TabIndex(tabGacha)
	if tab < 0 {
		t.Fatal("未找到抽卡分析 tab")
	}

	// 空数据分支
	renderTab(t, app, tab)

	// 写入两个账号的样例数据
	poolJSON := `{"角色活动唤取":[{"cardPoolType":"1","resourceId":9999,"qualityLevel":5,"resourceType":"角色","name":"限定角色","count":1,"time":"2026-05-01 12:00:00"},{"cardPoolType":"1","resourceId":1602,"qualityLevel":4,"resourceType":"角色","name":"四星角色","count":1,"time":"2026-04-20 12:00:00"}]}`
	for _, id := range []string{"111111111", "222222222"} {
		p := filepath.Join(app.svc.Gacha.DataDir(), id)
		if err := os.MkdirAll(p, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(p, "pool.json"), []byte(poolJSON), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	app.initGacha()
	if app.gacha.selected != "222222222" || !app.gacha.hasData {
		t.Fatalf("initGacha 应默认选中最后一个账号, 状态 = %+v", app.gacha)
	}
	renderTab(t, app, tab)

	// 加载中 / 错误提示
	app.gacha.loading = true
	renderTab(t, app, tab)
	app.gacha.loading = false
	app.gacha.err = "测试错误"
	renderTab(t, app, tab)
	app.gacha.err = ""

	// 展开卡池明细、勾选忽视首个五星
	app.gacha.detailOpen["222222222|角色活动唤取"] = true
	app.gacha.timelineOpen = true
	app.gacha.skipFirstSSR = true
	renderTab(t, app, tab)
	if app.gacha.lastSkip != true {
		t.Fatal("skipFirstSSR 变化未同步")
	}

	// 切换账号下拉框
	app.gacha.selected = "111111111"
	renderTab(t, app, tab)
	if app.svc.Gacha.Selected() != "111111111" {
		t.Fatalf("切换后 service 选中账号 = %q", app.svc.Gacha.Selected())
	}

	// 运行时外部新增账号目录, 无需重启即可出现在下拉列表
	p3 := filepath.Join(app.svc.Gacha.DataDir(), "333333333")
	if err := os.MkdirAll(p3, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(p3, "pool.json"), []byte(poolJSON), 0o644); err != nil {
		t.Fatal(err)
	}
	renderTab(t, app, tab)
	found := false
	for _, id := range app.gacha.accounts {
		if id == "333333333" {
			found = true
		}
	}
	if !found {
		t.Fatalf("运行时新增的账号未出现在下拉列表: %v", app.gacha.accounts)
	}
}

// TestGachaFormatHelpers 分析页格式化辅助函数
func TestGachaFormatHelpers(t *testing.T) {
	if got := percentText(0.505); got != "50.5%" {
		t.Errorf("percentText(0.505) = %q", got)
	}
	if got := ratio(1, 4); got != 0.25 {
		t.Errorf("ratio(1,4) = %v", got)
	}
	if got := ratio(1, 0); got != 0 {
		t.Errorf("ratio(1,0) = %v", got)
	}
	if got := gachaDate("2026-05-01 12:00:00"); got != "2026-05-01" {
		t.Errorf("gachaDate = %q", got)
	}
}

// TestWuwaEmptyConfigAddPanelOpen 首次使用无游戏目录时自动展开添加面板
func TestWuwaEmptyConfigAddPanelOpen(t *testing.T) {
	cfg, err := model.DefaultConfig()
	if err != nil {
		t.Fatal(err)
	}
	cfg.GamePaths = nil
	cfg.LastSelectedPath = -1
	store := model.NewStore(model.FileStorage{
		Path: filepath.Join(t.TempDir(), "config.yaml"),
	})
	app := NewApp(service.New(store, cfg))
	if !app.wuwa.addOpen {
		t.Fatal("无游戏目录时应默认展开添加面板")
	}
	renderTab(t, app, app.TabIndex(tabWuwa))
}

// TestKujiequWidgetStates 库街区小组件的加载/错误/空数据/全部达成分支
func TestKujiequWidgetStates(t *testing.T) {
	app := setupTestApp(t)
	tab := app.TabIndex(tabKujiequ)

	app.kujiequ.loading = true
	renderTab(t, app, tab)
	app.kujiequ.loading = false
	app.kujiequ.err = "网络错误"
	renderTab(t, app, tab)
	app.kujiequ.err = ""
	renderTab(t, app, tab)

	// 全部达成 + 无上限资源项, 覆盖进度条满值与窄/宽两种卡片布局
	app.kujiequ.widgets = []service.WidgetView{
		{ServerName: "鸣潮", RoleName: "A", HasSignIn: true, Items: []service.WidgetItemView{
			{Name: "活跃度", Cur: 100, Total: 100, Done: true},
			{Name: "结晶波片", Cur: 120, Total: 240},
		}},
	}
	renderTab(t, app, tab)
}

// TestToolsViewWithSelection 已选工具时展示完整路径并可渲染添加面板
func TestToolsViewWithSelection(t *testing.T) {
	app := setupTestApp(t)
	tab := app.TabIndex(tabTools)
	app.svc.Tools.Add("D:/Tools/demo.exe")
	app.tools.selected = "demo.exe"
	app.tools.addOpen = true
	renderTab(t, app, tab)
	if got := app.svc.Tools.Path(app.tools.selected); got != "D:/Tools/demo.exe" {
		t.Fatalf("Path = %q", got)
	}
}

// TestHelpViewAllCollapsed 帮助页全折叠态也能正常渲染
func TestHelpViewAllCollapsed(t *testing.T) {
	app := setupTestApp(t)
	for i := range app.help.docs {
		app.help.docs[i].open = false
	}
	renderTab(t, app, app.TabIndex(tabHelp))
}

// TestTabIndex 验证 tab 定义表与标签列表一一对应
func TestTabIndex(t *testing.T) {
	app := setupTestApp(t)
	labels := app.tabLabels()
	if len(labels) == 0 {
		t.Fatal("没有可用的 tab")
	}
	for i, id := range []string{tabWuwa, tabGacha, tabGenshin, tabKujiequ, tabTools, tabHelp} {
		idx := app.TabIndex(id)
		if idx >= 0 && idx >= len(labels) {
			t.Fatalf("tab %s 的下标 %d 越界", id, idx)
		}
		if i < len(labels) && idx >= 0 && labels[idx] == "" {
			t.Fatalf("tab %s 的标签为空", id)
		}
	}
}
