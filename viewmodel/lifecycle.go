package viewmodel

import (
	"github.com/gogpu/gogpu"
)

// 应用生命周期事件处理函数
//
// Fyne 版本使用 fyne.App.Lifecycle() 的四个回调；gogpu.App 提供的能力与之
// 对应关系如下：
//
//	Started           -> OnSurfaceAvailable（首帧渲染表面就绪）
//	EnteredForeground -> OnResumed
//	ExitedForeground  -> OnSuspended
//	Stopped           -> OnAnyWindowClosed（主窗口关闭时触发）
//
// 注意：gogpu 的 OnClose 会被 desktop.Run 覆盖，因此这里使用
// OnAnyWindowClosed 来捕获应用退出。此外各 viewmodel 在写入配置后都会立即
// 落盘，退出时不会丢失数据。

type EventName string

const (
	EnteredForeground EventName = "onEnteredForeground"
	ExitedForeground  EventName = "onExitedForeground"
	Started           EventName = "onStarted"
	Stopped           EventName = "onStopped"
)

var (
	events = map[EventName]([]func()){}
)

func runEvent(event EventName) {
	for _, fn := range events[event] {
		fn()
	}
}

// SetLifecycle 设置应用的生命周期事件处理函数
func SetLifecycle(app *gogpu.App) {
	if app == nil {
		return
	}

	app.OnSurfaceAvailable(func() { runEvent(Started) })
	app.OnResumed(func() { runEvent(EnteredForeground) })
	app.OnSuspended(func() { runEvent(ExitedForeground) })
	app.OnAnyWindowClosed(func(gogpu.WindowID) { runEvent(Stopped) })
}

// RegisterEvent 注册一个生命周期事件处理函数
func RegisterEvent(event EventName, fn func()) bool {
	if _, ok := events[event]; !ok {
		events[event] = []func(){}
	}
	events[event] = append(events[event], fn)
	return true
}

// RemoveEvent 注销一个生命周期事件处理函数
func RemoveEvent(event EventName, fn func()) {
	list, ok := events[event]
	if !ok {
		return
	}
	for i, f := range list {
		if &f == &fn {
			events[event] = append(list[:i], list[i+1:]...)
			break
		}
	}
}
