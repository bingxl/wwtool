package model

import (
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Store 配置的持久化入口
//
// 替代原先的全局单例: 读写哪个文件由 Store 自己决定,
// 读出来的 *Config 交给调用方持有, 不再隐式共享
type Store struct {
	storage Storage
}

// NewStore 使用指定存储后端创建 Store
func NewStore(storage Storage) *Store {
	return &Store{storage: storage}
}

// DefaultStore 使用默认文件存储(fyne 兼容路径)创建 Store
func DefaultStore() *Store {
	return NewStore(DefaultFileStorage())
}

// DataDir 返回配置文件同目录下的 data 目录, 用于存放抽卡数据等附带文件
//
// 若存储后端不是文件系统实现, 回退到当前工作目录下的 data
func (s *Store) DataDir() string {
	if fs, ok := s.storage.(interface{ ConfigPath() string }); ok {
		return filepath.Join(filepath.Dir(fs.ConfigPath()), "data")
	}
	return filepath.Join(".", "data")
}

// Load 读取配置
//
// 配置文件不存在时返回内置默认配置; 读取或解析失败时返回错误,
// 由调用方决定是回退默认配置还是中止启动
func (s *Store) Load() (*Config, error) {
	if s.storage == nil {
		return nil, errors.New("存储后端未初始化")
	}

	if !s.storage.Exists() {
		cfg, err := DefaultConfig()
		if err != nil {
			return nil, err
		}
		slog.Debug("配置文件不存在, 使用默认配置")
		return cfg, nil
	}

	data, err := s.storage.Read()
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}
	cfg := &Config{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}

	// 兼容旧配置: 早期版本没有 launch-args 字段, 直接解析会得到空串,
	// 而新版客户端不带 -krqlv 启动会失败, 因此补上默认参数。
	migrateLaunchArgs(data, cfg)

	slog.Debug("已加载配置文件", "config", cfg)
	return cfg, nil
}

// migrateLaunchArgs 为旧配置补齐默认启动参数
//
// 用指针探查字段是否存在, 以区分"字段缺失"和"用户主动清空参数"——
// 后者是合法配置, 不能每次启动都被重置回默认值。
func migrateLaunchArgs(data []byte, cfg *Config) {
	var probe struct {
		LaunchArgs *string `yaml:"launch-args"`
	}
	if err := yaml.Unmarshal(data, &probe); err == nil && probe.LaunchArgs == nil {
		cfg.LaunchArgs = DefaultLaunchArgs
		slog.Debug("旧配置缺少 launch-args, 已补上默认启动参数", "args", DefaultLaunchArgs)
	}
}

// Save 将配置写入存储后端
func (s *Store) Save(cfg *Config) error {
	if s.storage == nil {
		return errors.New("存储后端未初始化")
	}
	if cfg == nil {
		return errors.New("配置为 nil")
	}

	sum, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("序列化配置失败: %w", err)
	}
	if err := s.storage.Write(sum); err != nil {
		return fmt.Errorf("写入配置文件失败: %w", err)
	}
	slog.Debug("已保存配置", "config", cfg)
	return nil
}
