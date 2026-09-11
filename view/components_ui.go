package view

import (
	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/core/checkbox"
	"github.com/gogpu/ui/core/collapsible"
	"github.com/gogpu/ui/core/dropdown"
	"github.com/gogpu/ui/core/scrollview"
	"github.com/gogpu/ui/core/textfield"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/theme/material3"
	"github.com/gogpu/ui/widget"
)

// Title
//
// 传入的 Title 会自动调用 T 翻译（保持原有行为）
func Title(title string) widget.Widget {
	return primitives.Text(T(title)).
		Bold().
		FontSize(15).
		Color(M3.Colors.OnSurface)
}

// label 普通说明文字
func label(text string) widget.Widget {
	return primitives.Text(text).FontSize(13).Color(M3.Colors.OnSurface)
}

// labelWeak 次要说明文字
func labelWeak(text string) widget.Widget {
	return primitives.Text(text).FontSize(12).Color(M3.Colors.OnSurfaceVariant)
}

// separator 水平分割线
//
// 替代 widget.NewSeparator()。Box 无子组件时高度由 Height 决定，
// 宽度在 VBox 的 CrossAxisStretch 下自动撑满。
func separator() widget.Widget {
	return primitives.Box().Height(1).Background(M3.Colors.OutlineVariant)
}

// spacer 占位（替代 layout.NewSpacer）
func spacer() widget.Widget {
	return primitives.Box().Height(8)
}

// primaryButton 主要操作按钮（对应 Fyne 的 HighImportance）
func primaryButton(text string, onClick func()) *button.Widget {
	return button.New(
		button.TextOpt(text),
		button.OnClick(onClick),
		button.VariantOpt(button.Filled),
		button.PainterOpt(material3.ButtonPainter{Theme: M3}),
	)
}

// normalButton 普通按钮（对应 Fyne 的 MediumImportance/默认样式）
func normalButton(text string, onClick func()) *button.Widget {
	return button.New(
		button.TextOpt(text),
		button.OnClick(onClick),
		button.VariantOpt(button.Tonal),
		button.PainterOpt(material3.ButtonPainter{Theme: M3}),
	)
}

// dangerButton 危险操作按钮（对应 Fyne 的 DangerImportance）
func dangerButton(text string, onClick func()) *button.Widget {
	return button.New(
		button.TextOpt(text),
		button.OnClick(onClick),
		button.VariantOpt(button.Filled),
		button.BackgroundOpt(M3.Colors.Error),
		button.PainterOpt(material3.ButtonPainter{Theme: M3}),
	)
}

// outlinedButton 次要操作按钮
func outlinedButton(text string, onClick func()) *button.Widget {
	return button.New(
		button.TextOpt(text),
		button.OnClick(onClick),
		button.VariantOpt(button.Outlined),
		button.PainterOpt(material3.ButtonPainter{Theme: M3}),
	)
}

// newEntry 创建单行输入框
func newEntry(placeholder, initial string, onChange func(string)) *textfield.Widget {
	opts := []textfield.Option{
		textfield.Placeholder(placeholder),
		textfield.InitialValue(initial),
		textfield.PainterOpt(material3.TextFieldPainter{Theme: M3}),
	}
	if onChange != nil {
		opts = append(opts, textfield.OnChange(onChange))
	}
	return textfield.New(opts...)
}

// newCheckbox 创建复选框
func newCheckbox(text string, checked bool, onToggle func(bool)) *checkbox.Widget {
	opts := []checkbox.Option{
		checkbox.LabelOpt(text),
		checkbox.Checked(checked),
		checkbox.PainterOpt(material3.CheckboxPainter{Theme: M3}),
	}
	if onToggle != nil {
		opts = append(opts, checkbox.OnToggle(onToggle))
	}
	return checkbox.New(opts...)
}

// newDropdown 创建下拉选择框
func newDropdown(items []string, selected int, onChange func(index int, value string)) *dropdown.Widget {
	opts := []dropdown.Option{
		dropdown.Items(items...),
		dropdown.Placeholder(T("请选择")),
		dropdown.PainterOpt(material3.DropdownPainter{Theme: M3}),
	}
	if selected >= 0 && selected < len(items) {
		opts = append(opts, dropdown.Selected(selected))
	}
	if onChange != nil {
		opts = append(opts, dropdown.OnChange(onChange))
	}
	return dropdown.New(opts...)
}

// dropdownItem 下拉项：显示文本和内部取值可以不同
type dropdownItem struct {
	value string // OnChange / SelectedValue 返回的值
	label string // 界面上显示的文本
}

// newDropdownItems 创建「显示文本与取值不同」的下拉框
//
// gogpu/ui 的下拉框不会裁剪过长的文本：把很长的字符串（例如 token）直接作为
// 选项会溢出并盖住旁边的组件，因此需要单独的短标签。
func newDropdownItems(items []dropdownItem, selected int, onChange func(index int, value string)) *dropdown.Widget {
	defs := make([]dropdown.ItemDef, len(items))
	for i, it := range items {
		defs[i] = dropdown.ItemDef{Value: it.value, Label: it.label}
	}

	opts := []dropdown.Option{
		dropdown.ItemDefs(defs),
		dropdown.Placeholder(T("请选择")),
		dropdown.PainterOpt(material3.DropdownPainter{Theme: M3}),
	}
	if selected >= 0 && selected < len(items) {
		opts = append(opts, dropdown.Selected(selected))
	}
	if onChange != nil {
		opts = append(opts, dropdown.OnChange(onChange))
	}
	return dropdown.New(opts...)
}

// formRow 表单行：左侧标签 + 右侧内容
func formRow(name string, content widget.Widget) widget.Widget {
	return primitives.HBox(
		primitives.Box(label(name)).Width(72),
		primitives.Expanded(content),
	).CrossAlign(primitives.CrossAxisCenter).Gap(8)
}

// buttonRow 按钮行
func buttonRow(buttons ...widget.Widget) widget.Widget {
	children := make([]widget.Widget, 0, len(buttons))
	for _, b := range buttons {
		children = append(children, b)
	}
	return primitives.HBox(children...).Gap(8)
}

// grid 将组件按固定列数排列（替代 container.NewGridWithColumns）
//
// 不足一行时用空 Box 补齐，保证列宽一致。
func grid(columns int, items ...widget.Widget) widget.Widget {
	if columns <= 1 {
		return primitives.VBox(items...).Gap(8)
	}

	var rows []widget.Widget
	for i := 0; i < len(items); i += columns {
		end := min(i+columns, len(items))
		cells := make([]widget.Widget, 0, columns)
		for _, it := range items[i:end] {
			cells = append(cells, primitives.Expanded(it))
		}
		for len(cells) < columns {
			cells = append(cells, primitives.Expanded(primitives.Box()))
		}
		rows = append(rows, primitives.HBox(cells...).Gap(8))
	}
	return primitives.VBox(rows...).Gap(8)
}

// scrollPage 为页面内容加上垂直滚动
func scrollPage(content widget.Widget) widget.Widget {
	return scrollview.New(content,
		scrollview.PainterOpt(material3.ScrollbarPainter{Theme: M3}),
	)
}

// collapsibleWidget 折叠面板（替代 widget.NewAccordion / AccordionItem）
func collapsibleWidget(title string, expanded bool, onToggle func(bool), content widget.Widget) widget.Widget {
	opts := []collapsible.Option{
		collapsible.Title(title),
		collapsible.Content(content),
		collapsible.Expanded(expanded),
		collapsible.PainterOpt(material3.CollapsiblePainter{Theme: M3}),
	}
	if onToggle != nil {
		opts = append(opts, collapsible.OnToggle(onToggle))
	}
	return collapsible.New(opts...)
}

// card 带边框圆角的内容卡片
func card(children ...widget.Widget) widget.Widget {
	return primitives.Box(children...).
		Gap(6).
		Padding(10).
		Rounded(8).
		BorderStyle(1, M3.Colors.OutlineVariant)
}
