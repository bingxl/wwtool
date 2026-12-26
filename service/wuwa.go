package service

import (
	"fmt"
	"log/slog"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"wwtool/model"
	"wwtool/sysutil"
)

// DefaultKrqlv 默认资源档位(高清)
const DefaultKrqlv = "hd"

// krqlvArgRe 匹配启动参数中的 -krqlv=xxx
//
// 第 1 组保留参数前导空白, 替换时不能把它吃掉, 否则相邻参数会粘连;
// 大小写不敏感, 值按非空白串读取
var krqlvArgRe = regexp.MustCompile(`(?i)(^|\s)-krqlv=(\S+)`)

// QualityOption 鸣潮客户端资源档位选项
type QualityOption struct {
	// Value 写入 -krqlv 的取值, 如 sd/hd/uhd
	Value string
	// Label 已翻译的展示名
	//
	// 有哪些档位是领域知识, 只有本包知道, 因此展示名由本包给出
	Label string
}

// Wuwa 鸣潮游戏管理
type Wuwa struct {
	cfg *model.Config

	// linkServers 软链接配置 {server:targetPath}
	linkServers map[string]string

	// selected 当前选中的游戏别名, 空字符串表示未选中
	selected string
}

func newWuwa(cfg *model.Config) *Wuwa {
	w := &Wuwa{cfg: cfg, linkServers: cfg.LinkServers}

	// 恢复上次选中的游戏
	if cfg.LastSelectedPath >= 0 && cfg.LastSelectedPath < len(cfg.GamePaths) {
		w.selected = cfg.GamePaths[cfg.LastSelectedPath].Name
	}
	return w
}

// syncConfig 把运行时状态写回 Config
func (w *Wuwa) syncConfig() {
	w.cfg.LastSelectedPath = w.IndexOf(w.selected)
	w.cfg.LinkServers = w.linkServers
}

// Selected 返回当前选中的游戏别名
func (w *Wuwa) Selected() string {
	return w.selected
}

// Select 选中指定别名的游戏
func (w *Wuwa) Select(name string) {
	w.selected = name
}

// Names 返回所有游戏别名
func (w *Wuwa) Names() []string {
	names := make([]string, len(w.cfg.GamePaths))
	for i, game := range w.cfg.GamePaths {
		names[i] = game.Name
	}
	return names
}

// IndexOf 通过游戏别名获取索引, 不存在返回 -1
func (w *Wuwa) IndexOf(name string) int {
	return slices.IndexFunc(w.cfg.GamePaths, func(game model.GamePath) bool {
		return game.Name == name
	})
}

// Add 添加游戏路径, 同名则替换
//
// 名称为空返回 ErrEmptyGameName, 路径为空返回 ErrEmptyGamePath
func (w *Wuwa) Add(name, path string, hasMultipleServer bool) error {
	if name == "" {
		return ErrEmptyGameName
	}
	if path == "" {
		return ErrEmptyGamePath
	}
	game := model.GamePath{
		Name:              name,
		Path:              path,
		HasMultipleServer: hasMultipleServer,
	}
	if i := w.IndexOf(name); i != -1 {
		w.cfg.GamePaths[i] = game
		return nil
	}
	w.cfg.GamePaths = append(w.cfg.GamePaths, game)
	return nil
}

// Remove 删除指定别名的游戏路径
func (w *Wuwa) Remove(name string) {
	w.cfg.GamePaths = slices.DeleteFunc(w.cfg.GamePaths, func(game model.GamePath) bool {
		return game.Name == name
	})
	if w.selected == name {
		w.selected = ""
	}
}

// Current 返回当前选中的游戏, 未选中时返回 ErrGameNotSelected
func (w *Wuwa) Current() (model.GamePath, error) {
	i := w.IndexOf(w.selected)
	if i < 0 {
		return model.GamePath{}, ErrGameNotSelected
	}
	return w.cfg.GamePaths[i], nil
}

// ValidSelected 当前是否有有效选中
func (w *Wuwa) ValidSelected() bool {
	return w.IndexOf(w.selected) >= 0
}

// Run 启动选中的游戏, 附带配置里的启动参数
func (w *Wuwa) Run() error {
	game, err := w.Current()
	if err != nil {
		return err
	}
	args := sysutil.SplitArgs(w.cfg.LaunchArgs)
	return sysutil.RunExe(filepath.Join(game.Path, w.cfg.ExeName), true, args...)
}

// IsGameRunning 返回配置中的游戏可执行文件是否正在运行
func (w *Wuwa) IsGameRunning() (bool, error) {
	return sysutil.IsProcessRunning(w.cfg.ExeName)
}

// KillGame 关闭正在运行的游戏进程
//
// 没有运行中的进程时返回 ErrProcessNotRunning; 结束过程中进程可能已被
// 外部关闭, 此时视为成功而非失败
func (w *Wuwa) KillGame() error {
	running, err := w.IsGameRunning()
	if err != nil {
		return fmt.Errorf("查询游戏进程失败: %w", err)
	}
	if !running {
		return ErrProcessNotRunning
	}
	if err := sysutil.KillProcessByName(w.cfg.ExeName); err != nil {
		if running, _ := w.IsGameRunning(); !running {
			return nil
		}
		return fmt.Errorf("关闭游戏进程失败: %w", err)
	}
	return nil
}

// LaunchArgs 返回当前鸣潮启动参数
func (w *Wuwa) LaunchArgs() string {
	return w.cfg.LaunchArgs
}

// SetLaunchArgs 更新鸣潮启动参数
//
// 界面上的文本框可直接编辑整串参数; 退出保存时随 Config 一起落盘
func (w *Wuwa) SetLaunchArgs(args string) {
	w.cfg.LaunchArgs = args
}

// QualityLevels 返回可选的 -krqlv 资源档位
//
// 新版启动器按档位分包, 直接启动游戏本体 exe 时必须指定与已下载资源包
// 一致的档位: sd 流畅 / hd 高清(默认) / uhd 极致
func (w *Wuwa) QualityLevels() []QualityOption {
	return []QualityOption{
		{Value: "sd", Label: T("流畅 (sd)")},
		{Value: "hd", Label: T("高清 (hd)")},
		{Value: "uhd", Label: T("极致 (uhd)")},
	}
}

// Krqlv 返回当前启动参数中的 -krqlv 档位
//
// 参数中没有该选项时返回默认档位 hd; 手写了非标准值时原样返回(转小写),
// 由界面决定如何展示, 不擅自改写用户配置
func (w *Wuwa) Krqlv() string {
	m := krqlvArgRe.FindStringSubmatch(w.cfg.LaunchArgs)
	if m == nil {
		return DefaultKrqlv
	}
	return strings.ToLower(strings.Trim(m[2], "\"'"))
}

// SetKrqlv 把启动参数中的 -krqlv 设为指定档位
//
// 已有 -krqlv 时只替换取值, 其余参数原样保留; 没有时追加一个;
// 非标准档位忽略, 避免下拉框之外的值被悄悄改写
func (w *Wuwa) SetKrqlv(level string) {
	valid := false
	for _, opt := range w.QualityLevels() {
		if opt.Value == level {
			valid = true
			break
		}
	}
	if !valid {
		slog.Warn("忽略未知的资源档位", "level", level)
		return
	}

	args := w.cfg.LaunchArgs
	if krqlvArgRe.MatchString(args) {
		w.cfg.LaunchArgs = krqlvArgRe.ReplaceAllString(args, "${1}-krqlv="+level)
		return
	}
	w.cfg.LaunchArgs = strings.TrimSpace(args + " -krqlv=" + level)
}

// CanSwitchServer 当前选中的游戏是否支持多服切换
//
// 领域数据(model.GamePath)不暴露给界面, UI 用本方法决定切服按钮是否可用;
// 未选中时同样返回 false
func (w *Wuwa) CanSwitchServer() bool {
	game, err := w.Current()
	return err == nil && game.HasMultipleServer
}

// SwitchServer 创建软链接切换到指定服务器
//
// 未选中游戏返回 ErrGameNotSelected, 单服游戏返回 ErrNoMultipleServer,
// 该服务器未配置软链接目标返回 ErrLinkTargetMissing
func (w *Wuwa) SwitchServer(server string) error {
	game, err := w.Current()
	if err != nil {
		return err
	}
	if !game.HasMultipleServer {
		return ErrNoMultipleServer
	}
	targetPath, ok := w.linkServers[server]
	if !ok || targetPath == "" {
		return ErrLinkTargetMissing
	}

	src := filepath.Join(game.Path, w.cfg.LinkSrcPath)
	target := filepath.Join(model.CacheDir(), targetPath)
	if err := sysutil.CreateSymlink(src, target, true); err != nil {
		slog.Error("创建软链接失败", "server", server, "src", src, "target", target, "err", err)
		return err
	}
	slog.Info("已切换服务器", "server", server, "src", src, "target", target)
	return nil
}

// ServerNames 返回排序后的服务器名称(map 遍历顺序不稳定, 排序保证 UI 稳定)
func (w *Wuwa) ServerNames() []string {
	names := make([]string, 0, len(w.linkServers))
	for name := range w.linkServers {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

// ExeName 返回配置中的游戏可执行文件名
func (w *Wuwa) ExeName() string {
	return w.cfg.ExeName
}
