package main

import (
	"flag"
	"log/slog"
	"os"
	"path/filepath"

	"wwtool/wuwa"
	"wwtool/wuwa/kujiequ"
)

// 库街区签到命令行工具
//
// 用法:
//
//	go run ./cmd/signin -cmd=signin -config="./config.json"
//	go run ./cmd/signin -cmd=widget -config="./config.json"
func main() {
	configFile := flag.String("config", "", "配置文件")
	command := flag.String("cmd", "signin", "运行的指令: signin | widget")
	flag.Parse()

	if *configFile == "" {
		dir, err := os.Executable()
		if err != nil {
			slog.Error("获取可执行文件目录失败", "err", err)
			dir = "."
		}
		*configFile = filepath.Join(filepath.Dir(dir), "config.json")
	}

	config, err := wuwa.LoadConfig(*configFile)
	if err != nil {
		slog.Error("加载配置失败", "err", err)
		return
	}
	if len(config.Tokens) == 0 {
		slog.Error("配置中不存在 token")
		return
	}

	switch *command {
	case "signin":
		result := kujiequ.StartSign(config.Tokens, config.KujiequHeaders)
		slog.Info("签到结果", "result", result)
	case "widget":
		getWidgets(config)
	}
}

// getWidgets 获取所有 token 下所有角色的小组件信息
func getWidgets(config wuwa.Config) {
	for _, token := range config.Tokens {
		k := kujiequ.NewKujiequ(token, config.KujiequHeaders)

		roles, err := k.FindAllRoles()
		if err != nil {
			slog.Error("获取角色信息失败", "err", err)
			continue
		}
		for _, role := range roles {
			widget, err := k.GetWidget(role)
			if err != nil {
				slog.Error("获取小组件失败", "角色名", role.RoleName, "err", err)
				continue
			}
			slog.Info("小组件信息", "角色名", role.RoleName, "widget", widget)
		}
	}
}
