package service

import (
	"log/slog"
	"path/filepath"
	"slices"

	"wwtool/model"
	"wwtool/sysutil"
	"wwtool/wuwa/card"
)

// Wuwa 鸣潮游戏管理
type Wuwa struct {
	cfg *model.Config

	// linkServers 软链接配置 {server:targetPath}
	linkServers map[string]string

	// SelectedGame 当前选中的游戏别名, 空字符串表示未选中
	//
	// 导出是因为界面框架的 Select 控件需要 *string 做双向绑定;
	// 程序化设置请用 Select(), 不要直接赋值
	SelectedGame string
}

func newWuwa(cfg *model.Config) *Wuwa {
	w := &Wuwa{cfg: cfg, linkServers: cfg.LinkServers}

	// 恢复上次选中的游戏
	if cfg.LastSelectedPath >= 0 && cfg.LastSelectedPath < len(cfg.GamePaths) {
		w.SelectedGame = cfg.GamePaths[cfg.LastSelectedPath].Name
	}
	return w
}

// syncConfig 把运行时状态写回 Config
func (w *Wuwa) syncConfig() {
	w.cfg.LastSelectedPath = w.IndexOf(w.SelectedGame)
	w.cfg.LinkServers = w.linkServers
}

// Select 选中指定别名的游戏
func (w *Wuwa) Select(name string) {
	w.SelectedGame = name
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
func (w *Wuwa) Add(name, path string, hasMultipleServer bool) {
	if name == "" || path == "" {
		slog.Error("添加游戏时 name 与 path 都不能为空", "name", name, "path", path)
		return
	}
	game := model.GamePath{
		Name:              name,
		Path:              path,
		HasMultipleServer: hasMultipleServer,
	}
	if i := w.IndexOf(name); i != -1 {
		w.cfg.GamePaths[i] = game
		return
	}
	w.cfg.GamePaths = append(w.cfg.GamePaths, game)
}

// Remove 删除指定别名的游戏路径
func (w *Wuwa) Remove(name string) {
	w.cfg.GamePaths = slices.DeleteFunc(w.cfg.GamePaths, func(game model.GamePath) bool {
		return game.Name == name
	})
	if w.SelectedGame == name {
		w.SelectedGame = ""
	}
}

// Current 返回当前选中的游戏, 未选中时返回 ErrGameNotSelected
func (w *Wuwa) Current() (model.GamePath, error) {
	i := w.IndexOf(w.SelectedGame)
	if i < 0 {
		return model.GamePath{}, ErrGameNotSelected
	}
	return w.cfg.GamePaths[i], nil
}

// ValidSelected 当前是否有有效选中
func (w *Wuwa) ValidSelected() bool {
	return w.IndexOf(w.SelectedGame) >= 0
}

// Run 启动选中的游戏
func (w *Wuwa) Run() error {
	game, err := w.Current()
	if err != nil {
		return err
	}
	return sysutil.RunExe(filepath.Join(game.Path, w.cfg.ExeName), true)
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

// GachaLink 获取游戏抽卡链接, 失败返回空字符串
func (w *Wuwa) GachaLink() string {
	game, err := w.Current()
	if err != nil {
		return ""
	}
	link, err := card.GetLinkFromLog(game.Path)
	slog.Info("获取游戏抽卡链接", "link", link, "err", err)
	return link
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
