package service

import (
	"errors"

	"wwtool/genshin"
	"wwtool/model"
	"wwtool/sysutil"
)

// Genshin 原神游戏管理
type Genshin struct {
	cfg *model.Config

	// path 原神游戏可执行文件完整路径
	//
	// 私有: 路径必须经 SetPath 写入才能同步进配置,
	// 由 Path() 读取, 避免调用方直接改内存而漏掉持久化
	path string
}

func newGenshin(cfg *model.Config) *Genshin {
	return &Genshin{cfg: cfg, path: cfg.GenshinPath}
}

// Path 返回原神游戏可执行文件完整路径
func (g *Genshin) Path() string {
	return g.path
}

// SetPath 设置原神游戏路径(空值忽略), 同时写入配置
func (g *Genshin) SetPath(path string) {
	if path == "" {
		return
	}
	g.path = path
	g.cfg.GenshinPath = path
}

// ServerOption 可选的服务器
type ServerOption struct {
	// Value 传给 SwitchServer 的服务器标识
	Value byte
	// Label 已翻译的服务器展示名
	//
	// 有哪些服务器是领域知识, 只有本包知道, 因此展示名由本包给出;
	// 与提示/错误文案不同 —— 后者一律不在此翻译(见 errors.go)
	Label string
}

// Servers 返回原神可选的服务器列表
//
// 界面层遍历本方法的结果渲染按钮, 不必知道服务器的具体取值
func (g *Genshin) Servers() []ServerOption {
	return []ServerOption{
		{Value: genshin.ServerOfficial, Label: T("官服")},
		{Value: genshin.ServerBilibili, Label: T("B服")},
	}
}

// SwitchServer 切换原神服务器, 修改游戏目录下的 config.ini
//
// server 取 Servers() 返回的 ServerOption.Value;
// 未选择游戏文件时返回 ErrGenshinPathNotSet, 非法服务器返回 ErrUnsupportedServer
func (g *Genshin) SwitchServer(server byte) error {
	if g.path == "" {
		return ErrGenshinPathNotSet
	}
	if err := genshin.SwitchServer(g.path, server); err != nil {
		if errors.Is(err, genshin.ErrUnsupportedServer) {
			return ErrUnsupportedServer
		}
		return err
	}
	return nil
}

// Run 启动原神
//
// 未选择游戏文件时返回 ErrGenshinPathNotSet
func (g *Genshin) Run() error {
	if g.path == "" {
		return ErrGenshinPathNotSet
	}
	return sysutil.RunExe(g.path, true)
}
