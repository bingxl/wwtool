package viewmodel

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"sync"

	"github.com/gogpu/ui/widget"

	"wuwa/card"
	"wwtool/i18n"
	"wwtool/lib"
	"wwtool/model"
)

var T = i18n.T

// AppViewModel 主界面 viewmodel
//
// 原实现使用 fyne 的 binding.Int / binding.StringList 做数据绑定，
// 现在改为普通字段 + 读写锁。界面在数据变化后调用 view.Window.Invalidate()
// 触发重建。
type AppViewModel struct {
	mu sync.RWMutex

	// selectedIndex 当前选中的 gamePath 索引，-1 表示都没选中
	selectedIndex int

	LinkServers map[string]string // 软链接配置 {server:targetPath}

	// 配置项
	config *model.Config
}

func NewAppViewModel() (*AppViewModel, error) {
	config, err := model.LoadConfig()
	if err != nil {
		slog.Error("load config error", "config", config)
		return nil, err
	}
	slog.Info("config content", "config", config)

	vm := &AppViewModel{
		selectedIndex: config.LastSelectedPath,
		config:        config,
		LinkServers:   config.LinkServers,
	}
	if vm.LinkServers == nil {
		vm.LinkServers = map[string]string{}
	}

	RegisterEvent(Stopped, func() { _ = vm.SaveConfig() })

	return vm, nil
}

// SelectedIndex 返回当前选中的 gamePath 索引
func (vm *AppViewModel) SelectedIndex() int {
	vm.mu.RLock()
	defer vm.mu.RUnlock()
	return vm.selectedIndex
}

// SetSelectedIndex 设置当前选中的 gamePath 索引
func (vm *AppViewModel) SetSelectedIndex(index int) {
	vm.mu.Lock()
	vm.selectedIndex = index
	vm.mu.Unlock()
	_ = vm.SaveConfig()
}

// 添加游戏路径
//
// 如果name已存在则替换
func (vm *AppViewModel) AddGamePath(name, path string, hasMultipleServer bool) {
	if name == "" || path == "" {
		slog.Error("添加game 时 name与path都不能为空", "name", name, "path", path)
		return
	}
	vm.mu.Lock()
	game := model.GamePath{
		Name:              name,
		Path:              path,
		HasMultipleServer: hasMultipleServer,
	}
	if index := indexByGameName(vm.config.GamePaths, name); index != -1 {
		vm.config.GamePaths[index] = game
	} else {
		vm.config.GamePaths = append(vm.config.GamePaths, game)
	}
	vm.mu.Unlock()

	_ = vm.SaveConfig()
}

// 删除游戏路径
//
//	name - 游戏路径的自定义名称
func (vm *AppViewModel) RemoveGamePath(name string) {
	vm.mu.Lock()
	vm.config.GamePaths = slices.DeleteFunc(
		vm.config.GamePaths,
		func(e model.GamePath) bool {
			return e.Name == name
		},
	)
	// 删除后原来的选中索引可能越界，重置为未选中
	vm.selectedIndex = -1
	vm.mu.Unlock()

	_ = vm.SaveConfig()
}

// 返回由 gamePath.Name 组成的slice
func (vm *AppViewModel) GetGameNames() []string {
	vm.mu.RLock()
	defer vm.mu.RUnlock()
	names := make([]string, len(vm.config.GamePaths))
	for index, game := range vm.config.GamePaths {
		names[index] = game.Name
	}
	return names
}

func indexByGameName(games []model.GamePath, name string) int {
	return slices.IndexFunc(games, func(game model.GamePath) bool {
		return game.Name == name
	})
}

// 通过gamePath.name 获取索引
func (vm *AppViewModel) GetIndexByGameName(name string) int {
	vm.mu.RLock()
	defer vm.mu.RUnlock()
	return indexByGameName(vm.config.GamePaths, name)
}

// 通过名称设置当前选中的gamePath 索引
func (vm *AppViewModel) SetSelectedByName(name string) {
	vm.SetSelectedIndex(vm.GetIndexByGameName(name))
}

func (vm *AppViewModel) GetCurrentSelectedGame() (game model.GamePath, err error) {
	vm.mu.RLock()
	defer vm.mu.RUnlock()
	index := vm.selectedIndex
	if index >= 0 && index < len(vm.config.GamePaths) {
		game = vm.config.GamePaths[index]
	} else {
		err = fmt.Errorf("GameSelectedIndex 越界")
	}
	return
}

func (vm *AppViewModel) SetLinkServer(name string, path string) {
	vm.mu.Lock()
	if vm.LinkServers == nil {
		vm.LinkServers = make(map[string]string)
	}
	if path == "" {
		delete(vm.LinkServers, name)
	}
	vm.LinkServers[name] = path
	vm.mu.Unlock()
}

// 保存配置文件
func (vm *AppViewModel) SaveConfig() error {
	vm.mu.RLock()
	vm.config.LastSelectedPath = vm.selectedIndex
	vm.config.LinkServers = vm.LinkServers
	vm.mu.RUnlock()

	slog.Info("保存配置文件")
	return model.SaveConfig()
}

// 启动选中的程序
func (vm *AppViewModel) RunSelected() error {
	if !vm.ValidSelectedID() {
		return errors.New(T("请先选择一个目录"))
	}
	game, err := vm.GetCurrentSelectedGame()
	if err != nil {
		return err
	}

	exe := filepath.Join(game.Path, vm.config.ExeName)
	_, err = lib.RunExe(exe, true)
	return err
}

// 判断选中的索引是否有效
func (vm *AppViewModel) ValidSelectedID() bool {
	vm.mu.RLock()
	defer vm.mu.RUnlock()
	index := vm.selectedIndex
	if index < 0 || index >= len(vm.config.GamePaths) {
		slog.Error("无效的选中ID", "id", index, "config.GamePaths", len(vm.config.GamePaths))
		return false
	}
	return true
}

// 创建软链接到软件缓存路径下
//
// 将游戏的src 目录软链接到 userCacheDir/uniqueID/serverPath 目录
func (vm *AppViewModel) CreateLinkToServer(server string) error {
	if !vm.ValidSelectedID() {
		return errors.New(T("游戏索引无效"))
	}
	game, err := vm.GetCurrentSelectedGame()
	if err != nil {
		return err
	}
	if !game.HasMultipleServer {
		return errors.New(T("当前游戏不支持多个服"))
	}

	targetPath, ok := vm.LinkServers[server]
	if !ok || targetPath == "" {
		return errors.New(T("未配置软链接目标目录"))
	}
	src := filepath.Join(game.Path, vm.config.LinkSrcPath)

	// target 不存在时创建
	err = lib.CreateSymlink(src, filepath.Join(vm.GetCacheDirWithAppID(), targetPath), true)
	slog.Info("创建软链接", "server", server, "src", src, "targetPath", targetPath, "err", err)
	return err
}

// 获取软件缓存目录
//
// Windows 下为 %AppData%/Local/%UniqueID%
func (vm *AppViewModel) GetCacheDirWithAppID() string {
	dir, _ := os.UserCacheDir()
	return filepath.Join(dir, model.UniqueID())
}

// 获取游戏抽卡链接
func (vm *AppViewModel) GetGachaLink() string {
	if !vm.ValidSelectedID() {
		return ""
	}
	game, err := vm.GetCurrentSelectedGame()
	if err != nil {
		return ""
	}
	link, err := card.GetLinkFromLog(game.Path)
	vm.Clipboard(link)
	slog.Info("获取游戏抽卡链接", "link", link, "err", err)
	return link
}

// 复制content 到剪切板
//
// gogpu/ui 通过 desktop.Run 注册了平台剪切板实现
func (vm *AppViewModel) Clipboard(content string) {
	widget.ClipboardWrite(content)
}
