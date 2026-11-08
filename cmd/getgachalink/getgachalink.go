package main

import (
	"log/slog"

	"wwtool/wuwa/card"
)

// 从游戏日志中提取抽卡链接的命令行工具
func main() {
	gamePath := `C:\program\games\Wuthering Waves\Wuthering Waves Game`
	link, err := card.GetLinkFromLog(gamePath)
	if err != nil {
		slog.Error("获取抽卡链接失败", "err", err)
		return
	}
	slog.Info("抽卡链接", "link", link)
}
