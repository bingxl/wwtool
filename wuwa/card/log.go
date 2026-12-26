package card

import (
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// wuwaLogRelPath 鸣潮日志文件相对于游戏目录的路径
const wuwaLogRelPath = "Client/Saved/Logs/Client.log"

// gachaLinkPattern 抽卡链接的正则模式
var gachaLinkPattern = regexp.MustCompile(`https?://[^"'\s]*aki/gacha/index\.html#/record[^"'\s]+`)

// unicodeEscapePattern 匹配 \uXXXX 转义序列
var unicodeEscapePattern = regexp.MustCompile(`\\u([0-9A-Fa-f]{4})`)

// ErrLinkNotFound 日志中未找到抽卡链接
var ErrLinkNotFound = errors.New("gacha link not found in log")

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
		return "", ErrLinkNotFound
	}
	link := matches[len(matches)-1] // 返回最后一个匹配的链接
	return decodeUnicodeEscapes(link), nil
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

// decodeUnicodeEscapes 解码 URL 中可能出现的 \uXXXX 转义序列(如 \u0026 -> &)
func decodeUnicodeEscapes(s string) string {
	return unicodeEscapePattern.ReplaceAllStringFunc(s, func(m string) string {
		v, err := strconv.ParseUint(m[2:], 16, 16)
		if err != nil {
			return m
		}
		return string(rune(v))
	})
}

// RecordParams 抽卡记录请求参数(与游戏日志链接、data.json 中的键一致)
type RecordParams struct {
	PlayerID     string `json:"playerId"`
	RecordID     string `json:"recordId"`
	CardPoolID   string `json:"cardPoolId"`
	CardPoolType string `json:"cardPoolType"`
	ServerID     string `json:"serverId"`
	LanguageCode string `json:"languageCode"`
}

// ParseParams 从抽卡链接中解析请求参数
func ParseParams(link string) (RecordParams, error) {
	idx := strings.Index(link, "?")
	if idx < 0 {
		return RecordParams{}, fmt.Errorf("抽卡链接缺少参数: %s", link)
	}

	var p RecordParams
	for _, part := range strings.Split(link[idx+1:], "&") {
		kv := strings.SplitN(part, "=", 2)
		if len(kv) != 2 {
			continue
		}
		val, err := url.QueryUnescape(decodeUnicodeEscapes(kv[1]))
		if err != nil {
			val = kv[1]
		}
		switch kv[0] {
		case "player_id":
			p.PlayerID = val
		case "record_id":
			p.RecordID = val
		case "resources_id":
			p.CardPoolID = val
		case "gacha_type":
			p.CardPoolType = val
		case "svr_id":
			p.ServerID = val
		case "lang":
			p.LanguageCode = val
		}
	}
	if p.PlayerID == "" {
		return RecordParams{}, ErrEmptyPlayerID
	}
	return p, nil
}
