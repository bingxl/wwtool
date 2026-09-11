package view

import (
	"sync"
	"time"

	"github.com/gogpu/ui/core/dialog"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/theme/material3"
	"github.com/gogpu/ui/widget"

	"wwtool/i18n"
	"wwtool/viewmodel"
)

// Root 应用根组件。
//
// Fyne 的组件自带可变状态（SetText / SetOptions / Refresh）可以直接原地更新，
// 而 gogpu/ui 是保留模式：组件通过函数式选项构造后属性基本不可变，动态数据
// 一般通过 state.Signal 绑定。
//
// 为了在不引入大量信号绑定的前提下保持原有 MVVM 写法，Root 在数据变化时
// 重建整棵组件树。重建总是发生在 UI 线程（Layout / Draw 中），因此不会与
// 输入事件竞争；未标记脏时不会重建，所以正在输入的表单不会被中途重置。
type Root struct {
	widget.WidgetBase

	mu    sync.Mutex
	build func() widget.Widget
	child widget.Widget
	dirty bool
	ctx   widget.Context

	// redraw 由宿主注入（gogpu.App.RequestRedraw），用于从后台 goroutine
	// 唤醒渲染循环
	redraw func()

	// 需要在若干秒后自动关闭的模态提示框
	timers []*autoCloseTimer
}

// autoCloseTimer 记录一个待自动关闭的对话框
type autoCloseTimer struct {
	dia      *dialog.Widget
	deadline time.Time
}

// NewRoot 创建根组件
func NewRoot(build func() widget.Widget) *Root {
	r := &Root{build: build, dirty: true}
	r.SetVisible(true)
	r.SetEnabled(true)
	return r
}

// Invalidate 标记 UI 需要重建。
//
// 线程安全，可以在任意 goroutine 中调用（例如网络请求完成后）。实际重建
// 发生在下一帧的 UI 线程里（Root.Draw 中）。
//
// 这里刻意不调用 MarkNeedsLayout()：它会向上遍历父链并触发 Window 的
// onLayoutDirty 回调，属于 UI 线程的操作，从后台 goroutine 调用会在
// RequestRedraw 里重入渲染循环。重建所需的重排由 Root.Draw 自己完成
// （layoutChild），根组件的尺寸始终等于窗口尺寸，不需要额外 layout pass。
func (r *Root) Invalidate() {
	r.mu.Lock()
	r.dirty = true
	ctx := r.ctx
	r.mu.Unlock()

	r.SetNeedsRedraw(true)
	if ctx != nil {
		// ctx.Invalidate() 会置窗口的 needsRedraw 并调用平台的 RequestRedraw，
		// 这是框架支持的「从任意 goroutine 唤醒渲染」路径
		ctx.Invalidate()
	}
}

// Context 返回 gogpu/ui 的组件上下文，首次 Layout/Draw 之后可用
func (r *Root) Context() widget.Context {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.ctx
}

// setCtx 记录上下文，并保证待自动关闭的提示框能被继续处理
func (r *Root) setCtx(ctx widget.Context) {
	r.mu.Lock()
	r.ctx = ctx
	r.mu.Unlock()
}

// ensureChild 返回当前子组件，必要时重建
//
// 返回值 rebuilt 表示本次是否发生了重建。
func (r *Root) ensureChild() (child widget.Widget, rebuilt bool) {
	r.mu.Lock()
	rebuild := r.dirty || r.child == nil
	r.dirty = false
	r.mu.Unlock()

	if !rebuild {
		r.mu.Lock()
		defer r.mu.Unlock()
		return r.child, false
	}

	// build 内部可能回调 Invalidate，因此不能在持锁状态下调用
	child = r.build()

	r.mu.Lock()
	r.child = child
	r.mu.Unlock()

	return child, true
}

// layoutChild 用给定约束布局子组件，并把子组件铺满自身
func (r *Root) layoutChild(ctx widget.Context, child widget.Widget, constraints geometry.Constraints) geometry.Size {
	if child == nil {
		return geometry.Size{}
	}
	got := child.Layout(ctx, constraints)
	if setter, ok := child.(interface{ SetBounds(geometry.Rect) }); ok {
		setter.SetBounds(geometry.NewRect(0, 0, got.Width, got.Height))
	}
	return got
}

// Layout 实现 widget.Widget
//
// 注意：Window 在首次布局时是先调用 Layout 再设置 root 的 Bounds，因此这里
// 必须使用传入的 constraints（而不是 r.Size()）来布局子组件，否则首帧会按
// 0x0 布局导致界面空白。
func (r *Root) Layout(ctx widget.Context, constraints geometry.Constraints) geometry.Size {
	r.setCtx(ctx)
	child, _ := r.ensureChild()
	if child == nil {
		return constraints.Constrain(geometry.Size{})
	}
	return constraints.Constrain(r.layoutChild(ctx, child, constraints))
}

// Draw 实现 widget.Widget
func (r *Root) Draw(ctx widget.Context, canvas widget.Canvas) {
	r.setCtx(ctx)
	child, rebuilt := r.ensureChild()
	if child == nil {
		return
	}
	// 正常情况下 Draw 之前 Frame 已经完成布局；只有在本帧内被标脏时才需要
	// 兜底布局一次（此时 Bounds 已经有效）。
	if rebuilt {
		r.layoutChild(ctx, child, geometry.Tight(r.Size()))
	}
	child.Draw(ctx, canvas)
	r.tickAutoClose(ctx)
}

// Event 实现 widget.Widget
func (r *Root) Event(ctx widget.Context, e event.Event) bool {
	r.setCtx(ctx)
	r.mu.Lock()
	child := r.child
	r.mu.Unlock()
	if child == nil {
		return false
	}
	return child.Event(ctx, e)
}

// Children 实现 widget.Widget
func (r *Root) Children() []widget.Widget {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.child == nil {
		return nil
	}
	return []widget.Widget{r.child}
}

// ---------- 自动关闭的提示框 ----------

// showAutoClose 弹出一个 duration 后自动关闭的模态提示框
func (r *Root) showAutoClose(title, message string, duration time.Duration) {
	r.show(title, message, duration)
}

// show 弹出模态提示框；duration > 0 时自动关闭
func (r *Root) show(title, message string, duration time.Duration) {
	ctx := r.Context()
	if ctx == nil {
		return
	}

	dia := dialog.New(
		dialog.Title(title),
		dialog.Content(primitives.Text(message).FontSize(14)),
		dialog.Actions(dialog.Action{
			Label:   i18n.T("确定"),
			Variant: dialog.VariantFilled,
			Default: true,
		}),
		dialog.PainterOpt(material3.DialogPainter{Theme: M3}),
	)
	dia.Show(ctx)

	if duration > 0 {
		timer := &autoCloseTimer{dia: dia, deadline: time.Now().Add(duration)}
		r.mu.Lock()
		r.timers = append(r.timers, timer)
		r.mu.Unlock()

		// 到点后唤醒渲染循环，由 UI 线程上的 tickAutoClose 关闭对话框。
		// 不要在这里每帧 Invalidate：那会让整个组件树在提示框显示的这段时间里
		// 以 60fps 全量重绘，界面明显发卡。
		time.AfterFunc(duration, r.wakeRenderLoop)
	}

	ctx.Invalidate()
}

// wakeRenderLoop 唤醒渲染循环，让 Root.Draw 再跑一次
//
// 必须把根组件标脏：Window.DrawTo 只在 needsRedraw 时重新录制根组件场景，
// 否则会直接回放缓存的场景，Root.Draw 不会被调用，到期的提示框也就关不掉。
// （根组件是 RepaintBoundary，SetNeedsRedraw 会顺带把自己的场景置为脏。）
func (r *Root) wakeRenderLoop() {
	r.SetNeedsRedraw(true)
	if ctx := r.Context(); ctx != nil {
		ctx.Invalidate()
	}
	r.requestRedraw()
}

// requestRedraw 请求渲染循环再画一帧（宿主注入的平台回调）
func (r *Root) requestRedraw() {
	r.mu.Lock()
	fn := r.redraw
	r.mu.Unlock()
	if fn != nil {
		fn()
	}
}

// tickAutoClose 在 UI 线程上关闭到期的提示框
//
// 由 Root.Draw 调用，保证 Close 发生在 UI 线程，避免与事件分发竞争。
func (r *Root) tickAutoClose(ctx widget.Context) {
	now := ctx.Now()

	r.mu.Lock()
	keep := r.timers[:0]
	var expired []*autoCloseTimer
	for _, t := range r.timers {
		if now.After(t.deadline) {
			expired = append(expired, t)
			continue
		}
		keep = append(keep, t)
	}
	r.timers = keep
	r.mu.Unlock()

	for _, t := range expired {
		t.dia.Close(ctx)
	}

	// 关闭后需要再画一帧把提示框擦掉
	if len(expired) > 0 {
		ctx.Invalidate()
	}
}

// ---------- Window: 视图层窗口抽象（替代 fyne.Window） ----------

// Window 视图层窗口，对应原来的 fyne.Window
type Window struct {
	root  *Root
	state *uiState
}

// NewWindow 创建视图层窗口
func NewWindow(build func() widget.Widget) *Window {
	return &Window{root: NewRoot(build), state: newUIState()}
}

// SetRedrawRequester 注入「唤醒渲染循环」的回调
//
// 通常传入 gogpu.App.RequestRedraw。后台 goroutine 完成任务后需要主动触发
// 一帧重绘（例如自动关闭的提示框、异步网络请求），走平台层的 RequestRedraw
// 比从其他 goroutine 直接改 window 内部状态更安全。
func (w *Window) SetRedrawRequester(fn func()) {
	w.root.mu.Lock()
	w.root.redraw = fn
	w.root.mu.Unlock()
}

// SelectTab 切换主界面标签页
func (w *Window) SelectTab(index int) {
	w.state.tabIndex = index
	w.Invalidate()
}

// NewAppWindow 创建绑定了主界面构建函数的窗口
func NewAppWindow(vm *viewmodel.AppViewModel) *Window {
	var win *Window
	win = NewWindow(func() widget.Widget { return BuildUI(win, vm) })
	return win
}

// State 返回跨组件树重建保留的界面状态
func (w *Window) State() *uiState { return w.state }

// Root 返回根组件
func (w *Window) Root() *Root { return w.root }

// Invalidate 数据变化后调用，触发 UI 重建
func (w *Window) Invalidate() { w.root.Invalidate() }

// Context 返回组件上下文
func (w *Window) Context() widget.Context { return w.root.Context() }

// ShowInfoWithAutoClose 展示会自动关闭的提示框（保持原有交互）
func (w *Window) ShowInfoWithAutoClose(title, message string) {
	w.root.showAutoClose(title, message, 2*time.Second)
}

// ShowInfo 展示需要手动关闭的信息框
func (w *Window) ShowInfo(title, message string) {
	w.root.show(title, message, 0)
}
