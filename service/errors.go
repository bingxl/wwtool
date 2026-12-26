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
	// ErrEmptyGameName 游戏别名为空
	ErrEmptyGameName = errors.New("empty game name")
	// ErrEmptyGamePath 游戏目录为空
	ErrEmptyGamePath = errors.New("empty game path")
	// ErrProcessNotRunning 没有运行中的游戏进程
	ErrProcessNotRunning = errors.New("game process is not running")
	// ErrNoMultipleServer 当前游戏不支持多服切换
	ErrNoMultipleServer = errors.New("game does not support multiple servers")
	// ErrLinkTargetMissing 该服务器未配置软链接目标目录
	ErrLinkTargetMissing = errors.New("symlink target not configured")
	// ErrGenshinPathNotSet 未选择原神游戏本体文件
	ErrGenshinPathNotSet = errors.New("genshin game file not selected")
	// ErrUnsupportedServer 不支持的原神服务器
	ErrUnsupportedServer = errors.New("unsupported genshin server")
	// ErrTokenNotSelected 未选中库街区 token
	ErrTokenNotSelected = errors.New("no kujiequ token selected")
	// ErrToolNotFound 未找到指定的第三方工具
	ErrToolNotFound = errors.New("third-party tool not found")
	// ErrGachaLinkNotFound 游戏日志中未找到抽卡链接
	ErrGachaLinkNotFound = errors.New("gacha link not found")
	// ErrNoGachaAccount 本地没有可用的抽卡账号
	ErrNoGachaAccount = errors.New("no gacha account available")
	// ErrGachaDataNotFound 指定账号的抽卡记录不存在
	ErrGachaDataNotFound = errors.New("gacha data not found")
)
