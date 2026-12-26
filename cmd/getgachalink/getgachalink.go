package main

import (
	"flag"
	"log/slog"

	"wwtool/wuwa/card"
)

// 从游戏日志中提取抽卡链接的命令行工具。
//
// 用法: go run ./cmd/getgachalink -game="D:/Games/Wuthering Waves/Wuthering Waves Game"
func main() {
	gameDir := flag.String("game", "", "鸣潮游戏根目录(包含 Client 子目录)")
	flag.Parse()
	if *gameDir == "" {
		slog.Error("必须通过 -game 指定游戏根目录")
		return
	}

	link, err := card.GetLinkFromLog(*gameDir)
	if err != nil {
		slog.Error("获取抽卡链接失败", "err", err)
		return
	}
	slog.Info("抽卡链接", "link", link)
}
