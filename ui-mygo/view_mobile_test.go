//go:build android || mobile

// 手机端视图测试。
//
// android 平台的测试无法在桌面主机上运行, 因此在桌面用 `go test -tags mobile`
// 跑同一份代码: mobile 标记同时被 app_mobile.go 接受, 于是这里渲染的就是
// 手机版的真实布局。

package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestMobileOnlyKujiequTab 手机版只有库街区一个 tab
func TestMobileOnlyKujiequTab(t *testing.T) {
	app := setupTestApp(t)

	if got := len(app.tabs); got != 1 {
		t.Fatalf("手机版 tab 数量 = %d, 期望 1", got)
	}
	if idx := app.TabIndex(tabKujiequ); idx != 0 {
		t.Fatalf("库街区 tab 下标 = %d, 期望 0", idx)
	}
	for _, id := range []string{tabWuwa, tabGenshin, tabTools, tabHelp} {
		if idx := app.TabIndex(id); idx != -1 {
			t.Errorf("手机版不应包含 tab %q, 实际下标 %d", id, idx)
		}
	}
}

// TestMobileView 在手机尺寸下渲染主视图(含安全区), 验证无 panic
func TestMobileView(t *testing.T) {
	app := setupTestApp(t)
	ui.Render(func(c *ui.Context) {
		app.view(c)
	}, 400, 800, 1)
}

// TestMobileKujiequNarrowActions 窄屏下 token 选择与按钮分两行渲染
func TestMobileKujiequNarrowActions(t *testing.T) {
	app := setupTestApp(t)
	app.kujiequ.addOpen = true
	ui.Render(func(c *ui.Context) {
		app.kujiequView(c)
	}, 400, 800, 1)
}
