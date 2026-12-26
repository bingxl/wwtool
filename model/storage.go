package model

import (
	"os"
	"path/filepath"
	"runtime"
)

// AppID 应用唯一 ID, 用于确定配置与缓存目录
//
// 与旧版(fyne)保持一致, 避免已有用户的配置失效
const AppID = "wwtool"

// ConfigFileName 配置文件名
const ConfigFileName = "config.yaml"

// Storage 配置文件存储后端接口
//
// FileStorage 是基于文件系统的实现, 无 UI 框架依赖
type Storage interface {
	// Exists 配置文件是否存在
	Exists() bool
	// Read 读取配置文件内容
	Read() ([]byte, error)
	// Write 写入配置文件内容
	Write(data []byte) error
}

// FileStorage 基于文件系统的配置存储
type FileStorage struct {
	// Path 配置文件的完整路径
	Path string
}

// ConfigPath 返回配置文件的完整路径
func (s FileStorage) ConfigPath() string {
	return s.Path
}

func (s FileStorage) Exists() bool {
	info, err := os.Stat(s.Path)
	return err == nil && !info.IsDir()
}

func (s FileStorage) Read() ([]byte, error) {
	return os.ReadFile(s.Path)
}

func (s FileStorage) Write(data []byte) error {
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(s.Path, data, 0o644)
}

// DefaultFileStorage 返回默认的文件存储
//
// 路径与旧版(fyne)的应用存储根目录保持一致, 兼容已有用户的配置:
//   - Windows: %USERPROFILE%/AppData/Roaming/fyne/wwtool/config.yaml
//   - 其他平台: <UserConfigDir>/fyne/wwtool/config.yaml
func DefaultFileStorage() FileStorage {
	return FileStorage{Path: filepath.Join(storageRoot(), AppID, ConfigFileName)}
}

// CacheDir 返回软件缓存目录
//
// Windows 下为 %LocalAppData%/wwtool, 其他平台为 <UserCacheDir>/wwtool
func CacheDir() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, AppID)
}

// storageRoot 返回应用存储的根目录(fyne 兼容路径)
func storageRoot() string {
	if runtime.GOOS == "windows" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "."
		}
		return filepath.Join(home, "AppData", "Roaming", "fyne")
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "."
	}
	return filepath.Join(dir, "fyne")
}
