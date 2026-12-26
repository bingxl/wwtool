// Package i18n 应用文案的翻译入口
//
// 源语言为简体中文, 代码里直接写中文文案; catalog.go 由 gotext 生成,
// 未翻译的条目自动回退到源语言
//
// 注意: mygo 内置控件(菜单/文件对话框等)的字符串由 mygo 自己管理,
// 见 mygo.App.SetLanguages, 与本包互不干扰
package i18n

// 用 go run 按版本现场编译 gotext: 全局装好的 gotext 二进制可能是旧版 Go
// 编译的, 在 Go 1.27 下解析不了标准库(encoding/json/v2 等)导致生成失败
//go:generate go run golang.org/x/text/cmd/gotext@v0.44.0 -srclang=zh-Hans -dir=locales update -out=catalog.go -lang=en,zh-Hans ../ui-mygo ../wuwa/card ../service ../kurobbs

import (
	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

// printer 按源语言输出文案
var printer = message.NewPrinter(language.SimplifiedChinese)

// T 翻译字符串, 参数与 fmt.Sprintf 一致
func T(msgId string, options ...any) string {
	return printer.Sprintf(msgId, options...)
}
