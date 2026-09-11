package view

import (
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"
)

// FontCanvas 包装 widget.Canvas，把文本绘制重定向到系统中文字体。
//
// gogpu/ui 的 Canvas.DrawText / MeasureText 固定使用内置的 Inter 字体
// （不含 CJK 字形），而 material3 的各个 painter 都是通过这两个方法绘制文字的。
// 只有 Canvas.DrawStyledText / MeasureStyledText 会按 TextStyle.FontFamily 从
// 字体注册表里解析字体。
//
// FontCanvas 因此在保持 Canvas 其余行为不变的前提下，把普通文本绘制转发到
// 带字体族的绘制路径，这样按钮、标签页、对话框等所有组件都能正常显示中文。
type FontCanvas struct {
	widget.Canvas

	styled   widget.StyledTextDrawer
	textMode widget.TextModeController

	family     string
	boldFamily string
}

// WrapCanvas 用中文字体包装 canvas
//
// 未注册中文字体时原样返回。
func WrapCanvas(c widget.Canvas) widget.Canvas {
	if c == nil || cjkRegularFamily == "" {
		return c
	}
	fc := &FontCanvas{
		Canvas:     c,
		family:     cjkRegularFamily,
		boldFamily: cjkBoldFamily,
	}
	if fc.boldFamily == "" {
		fc.boldFamily = fc.family
	}
	if sd, ok := c.(widget.StyledTextDrawer); ok {
		fc.styled = sd
	} else {
		return c // 底层 canvas 不支持自定义字体，包装没有意义
	}
	if tm, ok := c.(widget.TextModeController); ok {
		fc.textMode = tm
	}
	return fc
}

// textStyle 构造使用中文字体的文本样式
//
// 注意 Bold 固定为 false：字体注册回调只登记了 Regular+Normal 字重，
// 传 Bold=true 会让注册表回退到内置的 Inter 粗体（中文又变成方框）。
// 粗体通过单独注册的粗体字体族实现。
func (f *FontCanvas) textStyle(fontSize float32, color widget.Color, bold bool, align widget.TextAlign) widget.TextStyle {
	family := f.family
	if bold && f.boldFamily != "" {
		family = f.boldFamily
	}
	return widget.TextStyle{
		FontFamily: family,
		FontSize:   fontSize,
		Bold:       false,
		Color:      color,
		Align:      align,
	}
}

// DrawText 实现 widget.Canvas，改用中文字体绘制
func (f *FontCanvas) DrawText(s string, bounds geometry.Rect, fontSize float32, color widget.Color, bold bool, align widget.TextAlign) {
	f.styled.DrawStyledText(s, bounds, f.textStyle(fontSize, color, bold, align))
}

// MeasureText 实现 widget.Canvas，按中文字体度量
func (f *FontCanvas) MeasureText(s string, fontSize float32, bold bool) float32 {
	return f.styled.MeasureStyledText(s, f.textStyle(fontSize, widget.ColorBlack, bold, widget.TextAlignLeft))
}

// DrawStyledText 实现 widget.StyledTextDrawer，未指定字体族时使用中文字体
func (f *FontCanvas) DrawStyledText(s string, bounds geometry.Rect, style widget.TextStyle) {
	if style.FontFamily == "" {
		style = f.textStyle(style.FontSize, style.Color, style.Bold, style.Align)
	}
	f.styled.DrawStyledText(s, bounds, style)
}

// MeasureStyledText 实现 widget.StyledTextDrawer
func (f *FontCanvas) MeasureStyledText(s string, style widget.TextStyle) float32 {
	if style.FontFamily == "" {
		style = f.textStyle(style.FontSize, style.Color, style.Bold, style.Align)
	}
	return f.styled.MeasureStyledText(s, style)
}

// SetTextMode 转发 TextModeController（LCD 次像素渲染模式）
func (f *FontCanvas) SetTextMode(mode widget.TextMode) {
	if f.textMode != nil {
		f.textMode.SetTextMode(mode)
	}
}

// TextMode 转发 TextModeController
func (f *FontCanvas) TextMode() widget.TextMode {
	if f.textMode != nil {
		return f.textMode.TextMode()
	}
	return widget.TextModeAuto
}

// 编译期校验
var (
	_ widget.Canvas             = (*FontCanvas)(nil)
	_ widget.StyledTextDrawer   = (*FontCanvas)(nil)
	_ widget.TextModeController = (*FontCanvas)(nil)
)

// InstallSceneFontAdapter 让「重绘边界」(RepaintBoundary) 录制场景时也使用中文字体。
//
// gogpu/ui 把根组件以及 overlay 内容都当作 RepaintBoundary：绘制时先把整棵子树
// 录制到内部的 SceneCanvas，再通过 canvas.ReplayScene 回放。SceneCanvas 的
// DrawText/MeasureText 和普通 Canvas 一样固定使用内置的 Inter 字体，
// 因此只包装外层 canvas 是不够的——根组件和下拉菜单/对话框的文字依然会是方框。
//
// widget.RegisterSceneRecorder 是 app 层注入「录制画布」的公开扩展点
// （app 包在 init 中注册了自己的实现）。这里在原有工厂之上再包一层中文字体画布，
// 使录制出来的文字使用中文字形。
//
// 必须在 RegisterUIFonts 之后调用。
func InstallSceneFontAdapter() {
	prev := widget.GetSceneRecorderFactory()
	if prev == nil || cjkRegularFamily == "" {
		return
	}
	widget.RegisterSceneRecorder(func(s widget.SceneCache, width, height int) (widget.Canvas, func()) {
		recorder, cleanup := prev(s, width, height)
		return WrapCanvas(recorder), cleanup
	})
}
