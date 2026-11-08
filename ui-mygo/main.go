// ww tool 的 mygo 原生 UI 入口
//
// 使用 github.com/egoist/mygo 的纯 Go 原生 UI:
//   - 无 CGO 依赖, 跨平台编译
//   - 视图是状态的函数, 每帧重建
//   - 配置文件路径与旧版(fyne)一致, 兼容已有配置(model.DefaultFileStorage)
//
// 业务逻辑全部在 wwtool/service, 本目录只负责渲染与交互
package main

import (
	"log"
	"log/slog"
	"os"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	// 注册 mygo 内置控件的简体中文字符串
	_ "github.com/egoist/mygo/locales/zh-Hans"

	"wwtool/model"
	"wwtool/service"
)

func main() {
	// 调试日志: WWTOOL_DEBUG=1 开启
	if os.Getenv("WWTOOL_DEBUG") != "" {
		slog.SetLogLoggerLevel(slog.LevelDebug)
	}

	// mygo 内置控件字符串使用简体中文
	mygo.App.SetLanguages("zh-Hans")

	app, err := newApp()
	if err != nil {
		log.Fatal(err)
	}

	mygo.App.WhenReady(func() {
		app.win = mygo.NewWindow(mygo.WindowOptions{
			Title:     "ww tool",
			Width:     690,
			Height:    500,
			MinWidth:  560,
			MinHeight: 420,
			Content:   ui.View(app.view),
		})
	})

	// 退出时保存配置
	mygo.App.OnQuit(func() {
		if err := app.SaveAll(); err != nil {
			slog.Error("保存配置失败", "err", err)
		}
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

// newApp 组合根: 加载配置, 装配业务服务, 再交给界面层
//
// 存储与配置的创建只在这里发生, App 本身不依赖 model
func newApp() (*App, error) {
	store := model.DefaultStore()
	cfg, err := store.Load()
	if err != nil {
		// 配置文件损坏时不阻断启动, 回退到内置默认配置
		slog.Error("加载配置失败, 回退到默认配置", "err", err)
		if cfg, err = model.DefaultConfig(); err != nil {
			return nil, err
		}
	}
	return NewApp(service.New(store, cfg)), nil
}
