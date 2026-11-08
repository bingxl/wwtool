// Package i18n 应用文案的翻译入口
//
// 源语言为简体中文, 代码里直接写中文文案; catalog.go 由 gotext 生成,
// 未翻译的条目自动回退到源语言
//
// 注意: mygo 内置控件(菜单/文件对话框等)的字符串由 mygo 自己管理,
// 见 mygo.App.SetLanguages, 与本包互不干扰
package i18n

//go:generate gotext -srclang=zh-Hans -dir=locales update -out=catalog.go -lang=en,zh-Hans ../ui-mygo ../wuwa/card ../service

import (
	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

// lang 当前语言, 默认简体中文
var lang = language.SimplifiedChinese

// printer 按当前语言输出文案
var printer = message.NewPrinter(lang)

// T 翻译字符串, 参数与 fmt.Sprintf 一致
func T(msgId string, options ...any) string {
	return printer.Sprintf(msgId, options...)
}

// SetLang 设置全局默认语言
func SetLang(tag language.Tag) {
	if tag == lang {
		return
	}
	lang = tag
	printer = message.NewPrinter(tag)
}

// Lang 返回当前语言
func Lang() language.Tag {
	return lang
}
