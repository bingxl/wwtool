// Package genshin 原神相关逻辑
//
// 服务器切换通过改写游戏目录下的 config.ini 实现
package genshin

import (
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"

	"gopkg.in/ini.v1"
)

// 服务器类型
const (
	ServerOfficial byte = 'g' // 官服
	ServerBilibili byte = 'b' // B服
)

// 领域错误哨兵
var (
	// ErrUnsupportedServer 不支持的服务器标识
	ErrUnsupportedServer = errors.New("unsupported genshin server")
)

// serverConfig 某个服务器在 config.ini 中的取值
type serverConfig struct {
	channel    string
	cps        string
	subChannel string
}

// serverConfigs 各服务器的 config.ini 配置值
var serverConfigs = map[byte]serverConfig{
	ServerOfficial: {channel: "1", cps: "pcweb", subChannel: "1"},
	ServerBilibili: {channel: "14", cps: "bilibili", subChannel: "0"},
}

// SwitchServer 把 gameFile 所在目录下的 config.ini 切换到指定服务器
//
// gameFile 为游戏可执行文件完整路径, server 取 ServerOfficial / ServerBilibili
func SwitchServer(gameFile string, server byte) error {
	if gameFile == "" {
		return errors.New("原神游戏文件路径为空")
	}
	cfg, ok := serverConfigs[server]
	if !ok {
		return fmt.Errorf("%w: %c", ErrUnsupportedServer, server)
	}

	configPath := filepath.Join(filepath.Dir(gameFile), "config.ini")
	iniFile, err := ini.Load(configPath)
	if err != nil {
		return fmt.Errorf("读取游戏配置文件失败: %w", err)
	}

	section := iniFile.Section("General")
	changes := map[string]string{
		"channel":            cfg.channel,
		"cps":                cfg.cps,
		"sub_channel":        cfg.subChannel,
		"plugin_sdk_version": "5.0.4", // B服 SDK 版本, 官服也可存在(不使用)
	}

	changed := false
	for key, value := range changes {
		if section.Key(key).String() != value {
			changed = true
		}
		section.Key(key).SetValue(value)
	}
	if !changed {
		slog.Info("游戏配置文件无需更新", "file", configPath)
		return nil
	}

	if err := iniFile.SaveTo(configPath); err != nil {
		return fmt.Errorf("保存游戏配置文件失败: %w", err)
	}
	slog.Info("已更新游戏配置文件", "file", configPath, "server", server)
	return nil
}
