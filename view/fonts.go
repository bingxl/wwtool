package view

import (
	"log/slog"
	"os"
	"path/filepath"
	"runtime"

	"github.com/gogpu/ui/plugin"
)

// gogpu/ui 内置的默认字体是 Inter，只包含拉丁字形，中文会渲染成方框(豆腐块)。
// gg 的字体解析器本身支持 CJK，但需要把字体数据注册到 gogpu/ui 的字体注册表，
// 并且只有 primitives.Text 会走带字体族名的绘制路径（material3 的 painter 使用的
// 是 canvas.DrawText，它固定使用内置字体）。
//
// 因此这里做两件事：
//  1. 把系统中文字体注册到字体注册表（本文件）；
//  2. 用 FontCanvas 包装 canvas，把 DrawText/MeasureText 重定向到带字体族的
//     绘制接口（见 canvas.go），让所有组件（按钮/标签页/对话框等）都能显示中文。

// 注册到 gogpu/ui 字体注册表的字体族名。
//
// plugin.MemoryAssetLoader 的注册回调固定使用 Regular+Normal 字重，因此粗体
// 需要单独注册成另一个字体族（用粗体字体文件）。
const (
	FontFamilyCJK     = "WWToolCJK"
	FontFamilyCJKBold = "WWToolCJKBold"
)

// fontPair 一组（常规, 粗体）字体文件路径
type fontPair struct {
	regular string
	bold    string
}

// cjkFontCandidates 候选中文字体，按优先级排列
//
// 优先选择 TTF（gg 对 TTF 支持最直接），TTC 字体集合放在后面。
var cjkFontCandidates = []fontPair{
	// Windows：等线
	{`C:\Windows\Fonts\Deng.ttf`, `C:\Windows\Fonts\Dengb.ttf`},
	// Windows：黑体
	{`C:\Windows\Fonts\simhei.ttf`, `C:\Windows\Fonts\simhei.ttf`},
	// Windows：微软雅黑（TTC）
	{`C:\Windows\Fonts\msyh.ttc`, `C:\Windows\Fonts\msyhbd.ttc`},
	// macOS：苹方
	{`/System/Library/Fonts/PingFang.ttc`, `/System/Library/Fonts/PingFang.ttc`},
	// Linux：Noto Sans CJK
	{`/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc`, `/usr/share/fonts/opentype/noto/NotoSansCJK-Bold.ttc`},
	{`/usr/share/fonts/truetype/noto/NotoSansCJK-Regular.ttc`, `/usr/share/fonts/truetype/noto/NotoSansCJK-Bold.ttc`},
	// Linux：文泉驿
	{`/usr/share/fonts/truetype/wqy/wqy-microhei.ttc`, `/usr/share/fonts/truetype/wqy/wqy-microhei.ttc`},
}

var (
	// 注册成功后的字体族名，空字符串表示未注册（回退到内置字体）
	cjkRegularFamily string
	cjkBoldFamily    string
)

// RegisteredCJKFont 返回可用时注册的常规中文字体族名
func RegisteredCJKFont() string { return cjkRegularFamily }

// RegisterUIFonts 注册系统中文字体
//
// 可通过环境变量覆盖：WWTOOL_FONT（常规字体文件）、WWTOOL_FONT_BOLD（粗体字体文件）。
// 找不到可用字体时会记录警告并继续使用内置字体（中文会显示为方框）。
func RegisterUIFonts() {
	// 先尝试环境变量指定的字体
	if custom := os.Getenv("WWTOOL_FONT"); custom != "" {
		bold := os.Getenv("WWTOOL_FONT_BOLD")
		if bold == "" {
			bold = custom
		}
		if registerPair(fontPair{regular: custom, bold: bold}) {
			return
		}
		slog.Warn("WWTOOL_FONT 指定的字体不可用，回退到系统字体", "font", custom)
	}

	for _, pair := range cjkFontCandidates {
		if registerPair(pair) {
			return
		}
	}

	slog.Warn("未找到可用的中文字体，界面中文可能显示为方框；"+
		"可通过环境变量 WWTOOL_FONT 指定字体文件", "os", runtime.GOOS)
}

// registerPair 注册一组字体，全部成功返回 true
func registerPair(pair fontPair) bool {
	regular, err := os.ReadFile(pair.regular)
	if err != nil {
		return false
	}

	// plugin.NewDefaultPluginContext 的 Assets 已把 LoadFont 桥接到
	// gogpu/ui 的字体注册表（ui/internal/render.GlobalFontRegistry）
	assets := plugin.NewDefaultPluginContext().Assets
	if err := assets.LoadFont(FontFamilyCJK, regular); err != nil {
		slog.Debug("注册中文字体失败", "font", pair.regular, "err", err)
		return false
	}
	cjkRegularFamily = FontFamilyCJK

	// 粗体：优先使用单独的粗体文件，否则复用常规字体
	if pair.bold != "" && pair.bold != pair.regular {
		if bold, err := os.ReadFile(pair.bold); err == nil {
			if err := assets.LoadFont(FontFamilyCJKBold, bold); err == nil {
				cjkBoldFamily = FontFamilyCJKBold
			}
		}
	}
	if cjkBoldFamily == "" {
		cjkBoldFamily = FontFamilyCJK
	}

	slog.Info("已注册中文字体",
		"family", cjkRegularFamily,
		"file", filepath.Base(pair.regular),
		"boldFile", filepath.Base(pair.bold))
	return true
}
