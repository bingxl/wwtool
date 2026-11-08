package model

import (
	"errors"
	"fmt"
	"log/slog"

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
	slog.Debug("已加载配置文件", "config", cfg)
	return cfg, nil
}

// Save 将配置写入存储后端
func (s *Store) Save(cfg *Config) error {
	if s.storage == nil {
		return errors.New("存储后端未初始化")
	}
	if cfg == nil {
		return errors.New("配置为 nil")
	}

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("序列化配置失败: %w", err)
	}
	if err := s.storage.Write(data); err != nil {
		return fmt.Errorf("写入配置文件失败: %w", err)
	}
	slog.Debug("已保存配置", "config", cfg)
	return nil
}
