package main

import (
	"log"
	"log/slog"

	"github.com/gogpu/gg"
	_ "github.com/gogpu/gg/gpu"
	"github.com/gogpu/gg/integration/ggcanvas"
	"github.com/gogpu/gogpu"
	"github.com/gogpu/ui/app"
	"github.com/gogpu/ui/render"
	"github.com/gogpu/ui/widget"

	"wwtool/model"
	"wwtool/view"
	"wwtool/viewmodel"
)

const (
	appID        = "wwtool"
	debug        = true
	windowWidth  = 690
	windowHeight = 500
)

func main() {
	// 访问 查看内存分析 http://localhost:6060/debug/pprof/heap
	// go func() {
	// 	http.ListenAndServe("localhost:6060", nil)
	// }()

	// 设置多语言
	// langs := i18n.GetSupportLang()
	// slog.Info("support langs", "langs", langs)
	// i18n.SetLang(langs[1])

	if debug {
		slog.SetLogLoggerLevel(slog.LevelDebug)
	}

	// 初始化配置目录（首次创建），并把旧版本(Fyne)目录下的配置迁移过来
	model.SetUniqueID(appID)
	slog.Debug("使用配置目录", "dir", model.AppStorageRoot(), "config", model.ConfigPath())

	// 注册系统中文字体（gogpu/ui 内置字体不含中文字形）
	view.RegisterUIFonts()
	// 让重绘边界(RepaintBoundary)录制场景时也使用中文字体
	view.InstallSceneFontAdapter()

	// gogpu 应用：窗口 + GPU 上下文，替代 fyne.App
	a := gogpu.NewApp(gogpu.DefaultConfig().
		WithTitle("ww tool").
		WithSize(windowWidth, windowHeight).
		WithAppName(appID))

	// 设置应用的生命周期事件处理函数
	viewmodel.SetLifecycle(a)

	vm, err := viewmodel.NewAppViewModel()
	if err != nil {
		log.Fatal(err)
	}

	// 视图层窗口（内部是 gogpu/ui 的根组件）
	win := view.NewAppWindow(vm)
	// 后台任务/定时器完成后用它唤醒渲染循环
	win.SetRedrawRequester(a.RequestRedraw)

	// gogpu/ui 应用：管理组件树
	uiApp := app.New(
		app.WithWindowProvider(a),
		app.WithPlatformProvider(a),
		app.WithEventSource(a.EventSource()),
		app.WithTheme(view.AppTheme()),
	)
	uiApp.SetRoot(win.Root())

	if err := run(a, uiApp); err != nil {
		log.Fatal(err)
	}
}

// run 渲染循环
//
// 这里没有直接使用 ui/desktop.Run：它会把组件树录制到内部 SceneCanvas 再回放，
// 而 SceneCanvas 的普通文本绘制同样固定使用内置字体，无法注入中文字体。
// 自己驱动 DrawTo 时可以传入 view.FontCanvas 包装后的 canvas，从而让所有组件
// （含 material3 的 painter）都能渲染中文。
func run(a *gogpu.App, uiApp *app.App) error {

	// 让 widget.ClipboardWrite/Read 走系统剪切板
	widget.RegisterClipboardProvider(a)

	var canvas *ggcanvas.Canvas

	a.OnDraw(func(dc *gogpu.Context) {
		w, h := dc.Width(), dc.Height()
		if w <= 0 || h <= 0 {
			return
		}

		if canvas == nil {
			provider := a.GPUContextProvider()
			if provider == nil {
				return
			}
			c, err := ggcanvas.New(provider, w, h)
			if err != nil {
				log.Printf("ggcanvas: %v", err)
				return
			}
			canvas = c
		}

		// 处理布局、信号、动画
		uiApp.Frame()

		// 显示缩放（多显示器/高 DPI）
		if scale := dc.ScaleFactor(); scale > 0 && canvas.DeviceScale() != scale {
			canvas.SetDeviceScale(scale)
			uiApp.Window().HandleScaleChange(scale)
		}

		cw, ch := canvas.Size()
		if cw != w || ch != h {
			if err := canvas.Resize(w, h); err != nil {
				log.Printf("resize: %v", err)
				return
			}
			cw, ch = w, h
		}

		sv := dc.RenderTarget()

		if err := canvas.Draw(func(cc *gg.Context) {
			// host-managed 模式：背景由宿主绘制
			bg := uiApp.Window().ThemeBackground()
			cc.SetRGBA(float64(bg.R), float64(bg.G), float64(bg.B), float64(bg.A))
			cc.DrawRectangle(0, 0, float64(cw), float64(ch))
			_ = cc.Fill()

			// 用中文字体包装 canvas 后再绘制组件树
			widgetCanvas := view.WrapCanvas(render.NewCanvas(cc, cw, ch))
			uiApp.Window().DrawTo(widgetCanvas)
		}); err != nil {
			log.Printf("draw: %v", err)
			return
		}

		if err := canvas.Render(sv); err != nil {
			log.Printf("render: %v", err)
		}
	})

	a.OnClose(func() {
		uiApp.Window().Close()
		gg.CloseAccelerator()
		if canvas != nil {
			_ = canvas.Close()
		}
	})

	return a.Run()
}
