package main

import (
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"wwtool/model"
	"wwtool/service"
)

// setupTestApp 创建测试用的 App(使用临时配置文件, 不依赖真实环境)
func setupTestApp(t *testing.T) *App {
	t.Helper()
	cfg, err := model.DefaultConfig()
	if err != nil {
		t.Fatalf("DefaultConfig: %v", err)
	}
	store := model.NewStore(model.FileStorage{
		Path: filepath.Join(t.TempDir(), "config.yaml"),
	})
	return NewApp(service.New(store, cfg))
}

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
	app.dialog.viewGameOpen = true
	renderTab(t, app, 0)
	app.dialog.viewGameOpen = false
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

// TestTabIndex 验证 tab 定义表与标签列表一一对应
func TestTabIndex(t *testing.T) {
	app := setupTestApp(t)
	labels := app.tabLabels()
	if len(labels) == 0 {
		t.Fatal("没有可用的 tab")
	}
	for i, id := range []string{tabWuwa, tabGenshin, tabKujiequ, tabTools, tabHelp} {
		idx := app.TabIndex(id)
		if idx >= 0 && idx >= len(labels) {
			t.Fatalf("tab %s 的下标 %d 越界", id, idx)
		}
		if i < len(labels) && idx >= 0 && labels[idx] == "" {
			t.Fatalf("tab %s 的标签为空", id)
		}
	}
}
