package view

import (
	"github.com/gogpu/ui/theme"
	"github.com/gogpu/ui/theme/material3"
	"github.com/gogpu/ui/widget"
)

// M3 应用统一主题（Material 3），替代 Fyne 的默认主题
var M3 = material3.New(widget.Hex(0x6750A4))

// AppTheme 返回给 app.WithTheme 使用的主题
func AppTheme() *theme.Theme { return M3.AsTheme() }
