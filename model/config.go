// Package model 定义应用配置的数据结构与持久化
//
// 配置本身是纯数据: Config 实例由调用方显式持有并传递, 不使用包级全局变量;
// 读取与保存统一由 Store 负责
package model

import (
	"embed"
	"fmt"

	"gopkg.in/yaml.v3"
)

// 默认配置文件
//
//go:embed default_config.yaml
var defaultConfigFS embed.FS

// DefaultLaunchArgs 鸣潮默认启动参数
//
// 新版启动器按资源档位分包, 直接启动游戏本体 exe 时必须用 -krqlv 指定
// 已下载的档位; 旧配置文件里没有 launch-args 字段时也用它补齐
const DefaultLaunchArgs = "-krqlv=hd"

// KujiequToken 库街区凭据
type KujiequToken struct {
	Token   string `yaml:"token"`
	Devcode string `yaml:"devcode"`
}

// GamePath 一个游戏安装目录
type GamePath struct {
	Name              string `yaml:"name"`                // 自定义的名称
	Path              string `yaml:"path"`                // 游戏所在目录
	HasMultipleServer bool   `yaml:"has-multiple-server"` // 游戏本体是否能用于大陆官服/b服
}

// Config 应用配置
type Config struct {
	GamePaths        []GamePath        `yaml:"game-paths"`         // 游戏路径列表, 存放游戏根目录路径，不是启动器路径
	ExeName          string            `yaml:"exe-name"`           // 游戏可执行文件名
	LaunchArgs       string            `yaml:"launch-args"`        // 鸣潮启动参数, 空格分隔(默认 -krqlv=hd)
	LinkServers      map[string]string `yaml:"link-servers"`       // 软链接配置 {server:targetPath}
	LastSelectedPath int               `yaml:"last-selected-path"` // 上次选中的路径索引
	LinkSrcPath      string            `yaml:"link-src-path"`      // 软链接源路径,相对于游戏跟目录
	ThirdTools       []string          `yaml:"third-tools"`        // 小工具
	Tokens           []KujiequToken    `yaml:"tokens"`             // 库街区token
	GachaPlayerID    string            `yaml:"gacha-player-id"`    // 抽卡分析当前查看的游戏账号 ID

	GenshinPath string `yaml:"genshin-path"` // 原神游戏路径
}

// DefaultConfig 返回内置的默认配置, 每次调用返回独立实例
func DefaultConfig() (*Config, error) {
	data, err := defaultConfigFS.ReadFile("default_config.yaml")
	if err != nil {
		return nil, fmt.Errorf("读取内置默认配置失败: %w", err)
	}
	cfg := &Config{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("解析内置默认配置失败: %w", err)
	}
	return cfg, nil
}
