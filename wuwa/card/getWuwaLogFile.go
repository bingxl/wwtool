package card

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// wuwaLogRelPath 鸣潮日志文件相对于游戏目录的路径
const wuwaLogRelPath = "Client/Saved/Logs/Client.log"

// gachaLinkPattern 抽卡链接的正则模式
var gachaLinkPattern = regexp.MustCompile(`https://.*aki/gacha/index\.html#\/record[?=&\w\-]+`)

// GetLinkFromLog 从游戏日志中提取抽卡链接
//
// file 可以是游戏目录或日志文件的完整路径
func GetLinkFromLog(file string) (string, error) {
	if !strings.HasSuffix(file, wuwaLogRelPath) {
		file = filepath.Join(file, wuwaLogRelPath)
	}

	content, err := os.ReadFile(file)
	if err != nil {
		slog.Info("读取日志文件失败", "file", file, "err", err)
		return "", err
	}

	// 日志内容经过简单异或加密, 逐字节解密
	decrypted := decryptLog(content)

	matches := gachaLinkPattern.FindAllString(decrypted, -1)
	if len(matches) == 0 {
		return "", fmt.Errorf("未找到抽卡链接")
	}
	return matches[len(matches)-1], nil // 返回最后一个匹配的链接
}

// decryptLog 解密鸣潮日志内容
//
// 加密规则: 字节低4位为奇数时异或 0xA5, 否则异或 0xEF
func decryptLog(data []byte) string {
	for i := range data {
		if (data[i]&0x0F)%2 == 1 {
			data[i] ^= 0xA5
		} else {
			data[i] ^= 0xEF
		}
	}
	return string(data)
}
