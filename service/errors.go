package service

import "errors"

// 业务错误哨兵值
//
// service 只回答"出了什么错", 不回答"该怎么告诉用户":
// 错误里不含面向用户的文案, 界面层(UI/CLI)用 errors.Is 判断类型后
// 自行决定提示文本与翻译, 这样同一套业务可以适配不同语言与不同界面
var (
	// ErrGameNotSelected 未选中游戏目录
	ErrGameNotSelected = errors.New("no game selected")
	// ErrNoMultipleServer 当前游戏不支持多服切换
	ErrNoMultipleServer = errors.New("game does not support multiple servers")
	// ErrLinkTargetMissing 该服务器未配置软链接目标目录
	ErrLinkTargetMissing = errors.New("symlink target not configured")
	// ErrGenshinPathNotSet 未选择原神游戏本体文件
	ErrGenshinPathNotSet = errors.New("genshin game file not selected")
	// ErrTokenNotSelected 未选中库街区 token
	ErrTokenNotSelected = errors.New("no kujiequ token selected")
)
