package wuwa

import (
	"encoding/json"
	"log/slog"
	"os"

	"wwtool/wuwa/kujiequ"
)

// Config 库街区签到工具的配置
type Config struct {
	Tokens         []kujiequ.Token   `json:"tokens"`         // 库街区token列表
	WuwaGamePath   []string          `json:"wuwaGamePath"`   // 鸣潮游戏路径
	KujiequHeaders map[string]string `json:"kujiequHeaders"` // 库街区请求头
}

// LoadConfig 从 JSON 文件加载配置
//
// 可选参数 args 指定配置文件位置, 缺省使用当前目录下的 config.json
func LoadConfig(args ...string) (Config, error) {
	configFile := "config.json"
	if len(args) != 0 {
		configFile = args[0]
	}

	data, err := os.ReadFile(configFile)
	if err != nil {
		slog.Error("读取配置文件失败", "file", configFile, "err", err)
		return Config{}, err
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		slog.Error("解析配置文件失败", "file", configFile, "err", err)
		return Config{}, err
	}
	return config, nil
}
