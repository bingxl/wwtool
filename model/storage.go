package model

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
)

// 应用配置文件存放目录 (纯 os 路径实现，不再依赖 UI 框架的存储抽象)
//
// 目录规则:
//   - Windows: %AppData%/<uniqueID>
//   - Linux:   $XDG_CONFIG_HOME/<uniqueID> 或 ~/.config/<uniqueID>
//   - macOS:   ~/Library/Application Support/<uniqueID>
//
// 旧版本使用 Fyne 的 storage root，位于 <UserConfigDir>/fyne/<uniqueID>。
// 首次运行新版本时会自动迁移旧配置文件。

var (
	configFileName = "config.yaml"

	storageMu      sync.RWMutex
	appStorageRoot string
	configFilePath string
)

// legacyStorageRoot 返回旧版本(Fyne)使用的配置目录
func legacyStorageRoot(uid string) string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "fyne", uid)
}

// defaultStorageRoot 返回当前版本使用的默认配置目录
func defaultStorageRoot(uid string) string {
	dir, err := os.UserConfigDir()
	if err != nil {
		slog.Error("获取用户配置目录失败", "err", err)
		return uid
	}
	return filepath.Join(dir, uid)
}

// SetAppStorageRoot 设置应用配置目录
//
// 目录不存在时会被创建。如果目录内还没有配置文件，会尝试从旧版本(Fyne)的
// 配置目录迁移一次。
func SetAppStorageRoot(root string) {
	if root == "" {
		root = defaultStorageRoot(UniqueID())
	}
	root = filepath.Clean(root)

	storageMu.Lock()
	appStorageRoot = root
	configFilePath = filepath.Join(root, configFileName)
	storageMu.Unlock()

	if err := os.MkdirAll(root, 0o755); err != nil {
		slog.Error("创建配置目录失败", "dir", root, "err", err)
	}
	migrateLegacyConfig(root)
}

// AppStorageRoot 返回当前应用配置目录
func AppStorageRoot() string {
	storageMu.RLock()
	defer storageMu.RUnlock()
	return appStorageRoot
}

// ConfigPath 返回配置文件的完整路径
func ConfigPath() string {
	storageMu.RLock()
	defer storageMu.RUnlock()
	if configFilePath != "" {
		return configFilePath
	}
	return filepath.Join(defaultStorageRoot(UniqueID()), configFileName)
}

// migrateLegacyConfig 将旧版本(Fyne)目录下的配置文件复制到新目录
func migrateLegacyConfig(newRoot string) {
	target := filepath.Join(newRoot, configFileName)
	if _, err := os.Stat(target); err == nil {
		return // 已经有了，不需要迁移
	}

	legacy := filepath.Join(legacyStorageRoot(UniqueID()), configFileName)
	if legacy == target {
		return
	}
	data, err := os.ReadFile(legacy)
	if err != nil {
		return // 旧配置不存在，正常情况
	}
	if err := os.WriteFile(target, data, 0o644); err != nil {
		slog.Error("迁移旧配置文件失败", "from", legacy, "to", target, "err", err)
		return
	}
	slog.Info("已迁移旧配置文件", "from", legacy, "to", target)
}

// ConfigFileIsExists 判断配置文件是否存在
func ConfigFileIsExists() bool {
	info, err := os.Stat(ConfigPath())
	if err != nil {
		slog.Debug("配置文件不存在", "path", ConfigPath())
		return false
	}
	return !info.IsDir()
}

// ReadConfigFile 读取配置文件内容
func ReadConfigFile() (data []byte, err error) {
	path := ConfigPath()
	slog.Debug("读取配置文件", "path", path, "dir", filepath.Dir(path))

	if !ConfigFileIsExists() {
		return nil, fmt.Errorf("配置文件不存在，或者不能读取")
	}

	data, err = os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}
	return data, nil
}

// WriteConfigToStorage 写入配置文件内容
//
// 文件不存在时会被创建。
func WriteConfigToStorage(data []byte) (err error) {
	path := ConfigPath()
	if dir := filepath.Dir(path); dir != "" {
		if err = os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("创建配置目录失败: %w", err)
		}
	}
	if err = os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("写入配置文件失败: %w", err)
	}
	return nil
}
