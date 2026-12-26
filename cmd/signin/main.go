package main

import (
	"flag"
	"log/slog"
	"os"

	"wwtool/kurobbs"
	"wwtool/model"
)

// 库街区签到命令行工具
//
// 配置复用应用的 YAML 配置文件(model.Store), 也可用 -token/-devcode 或环境变量
// k_token/k_devcode 直接指定单账号凭据。
//
// 用法:
//
//	go run ./cmd/signin -cmd=signin -config="./config.yaml"
//	go run ./cmd/signin -cmd=widget -config="./config.yaml"
func main() {
	configFile := flag.String("config", "", "配置文件路径(默认使用应用配置路径)")
	command := flag.String("cmd", "signin", "运行的指令: signin | widget")
	token := flag.String("token", os.Getenv("k_token"), "库街区 token(可选, 优先于配置文件)")
	devcode := flag.String("devcode", os.Getenv("k_devcode"), "库街区 devcode(可选)")
	flag.Parse()

	tokens := loadTokens(*configFile)
	if *token != "" {
		tokens = append(tokens, kurobbs.Token{Token: *token, Devcode: *devcode})
	}
	if len(tokens) == 0 {
		slog.Error("配置文件和环境变量中都没有可用 token")
		os.Exit(1)
	}

	switch *command {
	case "signin":
		result := kurobbs.StartSign(tokens, nil)
		slog.Info("签到结果", "result", result)
	case "widget":
		getWidgets(tokens)
	default:
		slog.Error("不支持的指令", "cmd", *command)
		os.Exit(1)
	}
}

// loadTokens 从应用配置加载 token 列表
func loadTokens(configFile string) []kurobbs.Token {
	var store *model.Store
	if configFile == "" {
		store = model.DefaultStore()
	} else {
		store = model.NewStore(model.FileStorage{Path: configFile})
	}
	cfg, err := store.Load()
	if err != nil {
		slog.Warn("加载配置失败", "err", err)
		return nil
	}
	tokens := make([]kurobbs.Token, 0, len(cfg.Tokens))
	for _, t := range cfg.Tokens {
		tokens = append(tokens, kurobbs.Token{Token: t.Token, Devcode: t.Devcode})
	}
	return tokens
}

// getWidgets 获取所有 token 下所有角色的小组件信息
func getWidgets(tokens []kurobbs.Token) {
	for _, token := range tokens {
		client := kurobbs.NewClient(token, nil)
		roles, err := client.FindAllRoles()
		if err != nil {
			slog.Error("获取角色信息失败", "err", err)
			continue
		}
		for _, role := range roles {
			widget, err := client.GetWidget(role)
			if err != nil {
				slog.Error("获取小组件失败", "角色名", role.RoleName, "err", err)
				continue
			}
			slog.Info("小组件信息", "角色名", role.RoleName, "widget", widget)
		}
	}
}
