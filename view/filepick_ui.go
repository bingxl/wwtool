package view

import (
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"
)

// gogpu/ui 目前没有系统原生的文件/目录选择对话框（只有 Alert / Confirm），
// 因此这里用 gogpu/ui 组件体系实现一个应用内的选择器：作为模态 overlay 弹出，
// 支持目录浏览、上一级、滚轮滚动、键盘 Esc/Enter。
//
// 选中结果通过回调返回，不阻塞 UI 线程（Fyne 的 dialog.ShowFolderOpen 是回调式，
// 但原实现用 channel 把它包装成阻塞调用，这在 gogpu/ui 的 UI 线程里会死锁）。

type pickMode int

const (
	pickFolder pickMode = iota // 选择目录
	pickExe                    // 选择可执行文件
)

// 选择器配色（浅色）
var (
	pickBackdrop  = widget.RGBA8(0, 0, 0, 90)
	pickPanelBG   = widget.RGBA8(0xFF, 0xFF, 0xFF, 0xFF)
	pickBorder    = widget.RGBA8(0xDA, 0xDC, 0xE0, 0xFF)
	pickText      = widget.RGBA8(0x20, 0x21, 0x24, 0xFF)
	pickTextWeak  = widget.RGBA8(0x5F, 0x63, 0x68, 0xFF)
	pickDirText   = widget.RGBA8(0x0B, 0x57, 0xD0, 0xFF)
	pickRowHover  = widget.RGBA8(0xD3, 0xE3, 0xFD, 0xFF)
	pickButtonBG  = widget.RGBA8(0xE8, 0xEA, 0xED, 0xFF)
	pickPrimaryBG = widget.RGBA8(0x0B, 0x57, 0xD0, 0xFF)
	pickOnPrimary = widget.RGBA8(0xFF, 0xFF, 0xFF, 0xFF)
)

const (
	pickPanelW  float32 = 620
	pickPanelH  float32 = 460
	pickTitleH  float32 = 46
	pickPathH   float32 = 30
	pickButtonH float32 = 54
	pickRowH    float32 = 26
	pickPad     float32 = 14
)

// pickEntry 列表中的一项
type pickEntry struct {
	name  string
	path  string
	isDir bool
}

// filePicker 应用内文件/目录选择器（作为 overlay 使用）
type filePicker struct {
	widget.WidgetBase

	mode   pickMode
	dir    string
	exts   []string
	onsel  func(path string)
	cancel func()

	entries []pickEntry
	sel     int
	offset  float32
	message string
	done    bool

	// 上一次布局计算出的命中区域，供 Draw/Event 共用
	rows    []geometry.Rect
	buttons []pickButton
}

type pickButton struct {
	rect  geometry.Rect
	label string
	kind  int // 0 = 普通, 1 = 主按钮, 2 = 取消
}

// newFilePicker 创建选择器
//
// onSel 在用户确认选择后回调（目录模式返回目录，文件模式返回文件路径）。
func newFilePicker(mode pickMode, dir string, exts []string, onSel func(string), onCancel func()) *filePicker {
	p := &filePicker{
		mode:   mode,
		dir:    dir,
		exts:   exts,
		onsel:  onSel,
		cancel: onCancel,
		sel:    -1,
	}
	p.SetVisible(true)
	p.SetEnabled(true)
	p.SetID("file-picker")
	if p.dir == "" {
		p.dir = defaultPickDir()
	}
	p.reload()
	return p
}

// defaultPickDir 返回选择器的默认起始目录
func defaultPickDir() string {
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return home
	}
	if wd, err := os.Getwd(); err == nil {
		return wd
	}
	return "."
}

// reload 重新读取当前目录内容
func (p *filePicker) reload() {
	p.entries = p.entries[:0]
	p.sel = -1
	p.offset = 0
	p.message = ""

	if p.dir == "" {
		p.entries = append(p.entries, listDrives()...)
		if len(p.entries) == 0 {
			p.message = T("没有可用的驱动器")
		}
		return
	}

	items, err := os.ReadDir(p.dir)
	if err != nil {
		p.message = T("无法读取目录: %s", err.Error())
		return
	}

	var dirs, files []pickEntry
	for _, it := range items {
		name := it.Name()
		full := filepath.Join(p.dir, name)
		if it.IsDir() {
			dirs = append(dirs, pickEntry{name: name, path: full, isDir: true})
			continue
		}
		if p.mode == pickFolder {
			continue // 目录模式只列目录
		}
		if !matchExt(name, p.exts) {
			continue
		}
		files = append(files, pickEntry{name: name, path: full})
	}

	sort.Slice(dirs, func(i, j int) bool { return strings.ToLower(dirs[i].name) < strings.ToLower(dirs[j].name) })
	sort.Slice(files, func(i, j int) bool { return strings.ToLower(files[i].name) < strings.ToLower(files[j].name) })

	p.entries = append(p.entries, dirs...)
	p.entries = append(p.entries, files...)
	if len(p.entries) == 0 {
		p.message = T("目录为空")
	}
}

// matchExt 判断文件名是否匹配扩展名过滤
func matchExt(name string, exts []string) bool {
	if len(exts) == 0 {
		return true
	}
	lower := strings.ToLower(name)
	for _, e := range exts {
		if strings.HasSuffix(lower, strings.ToLower(e)) {
			return true
		}
	}
	return false
}

// listDrives 列出 Windows 盘符（其他系统返回空）
func listDrives() []pickEntry {
	if runtime.GOOS != "windows" {
		return nil
	}
	var out []pickEntry
	for c := 'A'; c <= 'Z'; c++ {
		root := string(c) + ":\\"
		if _, err := os.Stat(root); err == nil {
			out = append(out, pickEntry{name: root, path: root, isDir: true})
		}
	}
	return out
}

// ---------- 布局计算 ----------

// panelRect 返回选择器面板矩形
func (p *filePicker) panelRect(ctx widget.Context) geometry.Rect {
	win := ctx.WindowSize()
	w := min32(pickPanelW, win.Width-40)
	h := min32(pickPanelH, win.Height-40)
	if w < 240 {
		w = win.Width
	}
	if h < 200 {
		h = win.Height
	}
	return geometry.NewRect((win.Width-w)/2, (win.Height-h)/2, w, h)
}

// listRect 返回可滚动列表区域
func (p *filePicker) listRect(panel geometry.Rect) geometry.Rect {
	return geometry.NewRect(
		panel.Min.X+pickPad,
		panel.Min.Y+pickTitleH+pickPathH,
		panel.Width()-2*pickPad,
		panel.Height()-pickTitleH-pickPathH-pickButtonH,
	)
}

// visibleRows 返回列表可见行数
func (p *filePicker) visibleRows(list geometry.Rect) int {
	n := int(list.Height() / pickRowH)
	if n < 1 {
		n = 1
	}
	return n
}

// rebuildHitAreas 计算列表行与按钮的位置
func (p *filePicker) rebuildHitAreas(ctx widget.Context) geometry.Rect {
	panel := p.panelRect(ctx)
	list := p.listRect(panel)

	p.rows = p.rows[:0]
	rows := p.visibleRows(list)
	for i := 0; i < rows; i++ {
		y := list.Min.Y + float32(i)*pickRowH
		p.rows = append(p.rows, geometry.NewRect(list.Min.X, y, list.Width(), pickRowH))
	}

	// 底部按钮
	btnY := panel.Max.Y - pickButtonH + pickPad
	btnH := pickButtonH - 2*pickPad
	var labels []pickButton
	if p.dir != "" {
		labels = append(labels, pickButton{label: T("上级目录"), kind: 0})
	}
	if p.mode == pickFolder {
		labels = append(labels, pickButton{label: T("选择当前目录"), kind: 1})
	} else {
		labels = append(labels, pickButton{label: T("确定"), kind: 1})
	}
	labels = append(labels, pickButton{label: T("取消"), kind: 2})

	x := panel.Max.X - pickPad
	p.buttons = p.buttons[:0]
	for i := len(labels) - 1; i >= 0; i-- {
		b := labels[i]
		w := float32(len([]rune(b.label)))*13 + 28
		x -= w
		b.rect = geometry.NewRect(x, btnY, w, btnH)
		p.buttons = append([]pickButton{b}, p.buttons...)
		x -= 10
	}

	return panel
}

func min32(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}

// ---------- widget.Widget ----------

// Layout 填满整个窗口（overlay 内容）
func (p *filePicker) Layout(ctx widget.Context, constraints geometry.Constraints) geometry.Size {
	size := constraints.Constrain(ctx.WindowSize())
	p.SetBounds(geometry.NewRect(0, 0, size.Width, size.Height))
	return size
}

// Draw 绘制遮罩、面板、目录列表和按钮
func (p *filePicker) Draw(ctx widget.Context, canvas widget.Canvas) {
	if canvas == nil {
		return
	}
	win := ctx.WindowSize()
	canvas.DrawRect(geometry.NewRect(0, 0, win.Width, win.Height), pickBackdrop)

	panel := p.rebuildHitAreas(ctx)
	canvas.DrawRoundRect(panel, pickPanelBG, 12)
	canvas.StrokeRoundRect(panel, pickBorder, 12, 1)

	// 标题
	title := T("选择游戏目录")
	if p.mode == pickExe {
		title = T("选择可执行文件")
	}
	canvas.DrawText(title,
		geometry.NewRect(panel.Min.X+pickPad, panel.Min.Y+8, panel.Width()-2*pickPad, pickTitleH-8),
		16, pickText, true, widget.TextAlignLeft)

	// 当前路径
	cur := p.dir
	if cur == "" {
		cur = T("我的电脑")
	}
	canvas.DrawText(cur,
		geometry.NewRect(panel.Min.X+pickPad, panel.Min.Y+pickTitleH, panel.Width()-2*pickPad, pickPathH),
		12, pickTextWeak, false, widget.TextAlignLeft)

	// 列表
	list := p.listRect(panel)
	canvas.PushClip(list)
	defer canvas.PopClip()

	rows := len(p.rows)
	start := int(p.offset)
	if start < 0 {
		start = 0
	}
	for i := 0; i < rows; i++ {
		idx := start + i
		if idx >= len(p.entries) {
			break
		}
		e := p.entries[idx]
		r := p.rows[i]
		if idx == p.sel {
			canvas.DrawRoundRect(geometry.NewRect(r.Min.X, r.Min.Y, r.Width()-6, r.Height()), pickRowHover, 4)
		}
		color := pickText
		prefix := "  "
		if e.isDir {
			color = pickDirText
			prefix = "▸ "
		}
		canvas.DrawText(prefix+e.name, r, 13, color, false, widget.TextAlignLeft)
	}

	if len(p.entries) == 0 && p.message != "" {
		canvas.DrawText(p.message,
			geometry.NewRect(list.Min.X, list.Min.Y+8, list.Width(), pickRowH),
			13, pickTextWeak, false, widget.TextAlignLeft)
	}

	if p.dir != "" && len(p.entries) > 0 {
		hint := T("共 %d 项", len(p.entries))
		canvas.DrawText(hint,
			geometry.NewRect(list.Min.X, list.Max.Y-18, list.Width(), 18),
			11, pickTextWeak, false, widget.TextAlignRight)
	}

	// 按钮
	for _, b := range p.buttons {
		switch b.kind {
		case 1:
			canvas.DrawRoundRect(b.rect, pickPrimaryBG, 8)
			canvas.DrawText(b.label, b.rect, 13, pickOnPrimary, true, widget.TextAlignCenter)
		default:
			canvas.DrawRoundRect(b.rect, pickButtonBG, 8)
			canvas.DrawText(b.label, b.rect, 13, pickText, false, widget.TextAlignCenter)
		}
	}
}

// Event 处理鼠标/键盘事件
func (p *filePicker) Event(ctx widget.Context, e event.Event) bool {
	switch ev := e.(type) {
	case *event.KeyEvent:
		return p.handleKey(ctx, ev)
	case *event.MouseEvent:
		return p.handleMouse(ctx, ev)
	case *event.WheelEvent:
		p.scroll(ctx, -ev.Delta.Y*3)
		return true
	default:
		return true // 模态：吞掉所有事件
	}
}

func (p *filePicker) handleKey(ctx widget.Context, e *event.KeyEvent) bool {
	if e.KeyType != event.KeyPress && e.KeyType != event.KeyRepeat {
		return true
	}
	switch e.Key {
	case event.KeyEscape:
		p.cancelPick(ctx)
	case event.KeyEnter, event.KeySpace:
		p.confirm(ctx)
	case event.KeyUp:
		p.move(ctx, -1)
	case event.KeyDown:
		p.move(ctx, 1)
	}
	return true
}

func (p *filePicker) handleMouse(ctx widget.Context, e *event.MouseEvent) bool {
	if e.MouseType != event.MousePress {
		return true
	}
	panel := p.rebuildHitAreas(ctx)

	// 点击面板外 = 取消
	if !panel.Contains(e.Position) {
		p.cancelPick(ctx)
		return true
	}

	for _, b := range p.buttons {
		if b.rect.Contains(e.Position) {
			switch b.kind {
			case 1:
				p.confirm(ctx)
			case 2:
				p.cancelPick(ctx)
			default:
				p.goUp(ctx)
			}
			return true
		}
	}

	start := int(p.offset)
	for i, r := range p.rows {
		if !r.Contains(e.Position) {
			continue
		}
		idx := start + i
		if idx < 0 || idx >= len(p.entries) {
			return true
		}
		entry := p.entries[idx]
		if entry.isDir {
			// 目录：单击进入
			p.enterDir(ctx, entry.path)
			return true
		}
		p.sel = idx
		if e.ClickCount >= 2 {
			p.confirm(ctx)
			return true
		}
		p.redraw(ctx)
		return true
	}
	return true
}

// move 上下移动高亮项
func (p *filePicker) move(ctx widget.Context, delta int) {
	if len(p.entries) == 0 {
		return
	}
	idx := p.sel + delta
	if idx < 0 {
		idx = 0
	}
	if idx >= len(p.entries) {
		idx = len(p.entries) - 1
	}
	p.sel = idx
	p.ensureVisible(ctx)
	p.redraw(ctx)
}

// ensureVisible 保证选中项在可视区域内
func (p *filePicker) ensureVisible(ctx widget.Context) {
	rows := p.visibleRows(p.listRect(p.panelRect(ctx)))
	if rows <= 0 {
		return
	}
	start := int(p.offset)
	if p.sel < start {
		p.offset = float32(p.sel)
	}
	if p.sel >= start+rows {
		p.offset = float32(p.sel - rows + 1)
	}
}

// scroll 滚轮滚动
func (p *filePicker) scroll(ctx widget.Context, delta float32) {
	maxOffset := len(p.entries) - p.visibleRows(p.listRect(p.panelRect(ctx)))
	if maxOffset < 0 {
		maxOffset = 0
	}
	p.offset += delta
	if p.offset < 0 {
		p.offset = 0
	}
	if p.offset > float32(maxOffset) {
		p.offset = float32(maxOffset)
	}
	p.redraw(ctx)
}

// goUp 进入上一级目录
func (p *filePicker) goUp(ctx widget.Context) {
	if p.dir == "" {
		return
	}
	parent := filepath.Dir(p.dir)
	if parent == p.dir {
		// 已到根，退回盘符列表
		if runtime.GOOS == "windows" {
			p.dir = ""
		}
	} else {
		p.dir = parent
	}
	p.reload()
	p.redraw(ctx)
}

// enterDir 进入目录
func (p *filePicker) enterDir(ctx widget.Context, dir string) {
	p.dir = dir
	p.reload()
	p.redraw(ctx)
}

// confirm 确认当前选择
func (p *filePicker) confirm(ctx widget.Context) {
	if p.done {
		return
	}
	path := ""
	switch {
	case p.mode == pickFolder:
		path = p.dir
	case p.sel >= 0 && p.sel < len(p.entries) && !p.entries[p.sel].isDir:
		path = p.entries[p.sel].path
	default:
		p.message = T("请先选择一个文件")
		p.redraw(ctx)
		return
	}
	if path == "" {
		p.message = T("请先选择一个目录")
		p.redraw(ctx)
		return
	}
	p.finish(ctx, path)
}

// cancelPick 取消选择
func (p *filePicker) cancelPick(ctx widget.Context) {
	if p.done {
		return
	}
	p.done = true
	p.remove(ctx)
	if p.cancel != nil {
		p.cancel()
	}
}

// finish 完成选择
func (p *filePicker) finish(ctx widget.Context, path string) {
	p.done = true
	p.remove(ctx)
	if p.onsel != nil {
		p.onsel(path)
	}
}

func (p *filePicker) remove(ctx widget.Context) {
	om := ctx.OverlayManager()
	if om != nil {
		om.RemoveOverlay(p)
	}
}

func (p *filePicker) redraw(ctx widget.Context) {
	p.SetNeedsRedraw(true)
	ctx.Invalidate()
}

// Dismiss 实现 overlay.Overlay：外部请求关闭时视为取消
func (p *filePicker) Dismiss() {
	p.done = true
	if p.cancel != nil {
		p.cancel()
	}
}

// Modal 实现 overlay.Overlay：始终阻塞下层交互
func (p *filePicker) Modal() bool { return true }

// ---------- Window 提供的选择入口 ----------

// PickFolder 弹出目录选择器，选中后回调 onPick
func (w *Window) PickFolder(startDir string, onPick func(path string)) {
	w.showPicker(pickFolder, startDir, nil, onPick)
}

// PickFile 弹出文件选择器，选中后回调 onPick
//
// exts 为扩展名过滤（例如 []string{".exe"}），为空表示不过滤。
func (w *Window) PickFile(startDir string, exts []string, onPick func(path string)) {
	w.showPicker(pickExe, startDir, exts, onPick)
}

func (w *Window) showPicker(mode pickMode, startDir string, exts []string, onPick func(string)) {
	ctx := w.root.Context()
	if ctx == nil {
		return
	}
	om := ctx.OverlayManager()
	if om == nil {
		return
	}
	if startDir == "" {
		startDir = w.State().lastPickDir
	}
	if startDir == "" {
		startDir = defaultPickDir()
	}

	p := newFilePicker(mode, startDir, exts, func(path string) {
		w.State().lastPickDir = filepath.Dir(path)
		onPick(path)
	}, nil)
	om.PushOverlay(p, func() { p.done = true })
	ctx.Invalidate()
}
