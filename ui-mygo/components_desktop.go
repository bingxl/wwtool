//go:build !android && !mobile

// 桌面端的文件选择对话框辅助。
//
// 手机版没有这些入口: 原神/工具两个 tab 只在桌面端出现, 手机端也不需要选目录。
package main

import (
	"github.com/egoist/mygo"
)

// pickFolder 异步打开文件夹选择对话框, 结果写入 target
func (a *App) pickFolder(target *string) {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:    a.win,
			Directory: true,
			Title:     T("选择目录"),
		})
		if err != nil || len(paths) == 0 {
			return
		}
		a.update(func() { *target = paths[0] })
	}()
}

// pickFile 异步打开文件选择对话框, 结果写入 target
//
// onPick 不为 nil 时在写入 target 之后回调(用于把结果同步进配置)
func (a *App) pickFile(target *string, title string, filters []mygo.FileFilter, onPick func(string)) {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:  a.win,
			Title:   title,
			Filters: filters,
		})
		if err != nil || len(paths) == 0 {
			return
		}
		a.update(func() {
			*target = paths[0]
			if onPick != nil {
				onPick(paths[0])
			}
		})
	}()
}

// exeFilters 可执行文件过滤器
func exeFilters() []mygo.FileFilter {
	return []mygo.FileFilter{
		{Name: T("可执行文件"), Extensions: []string{"exe"}},
	}
}
