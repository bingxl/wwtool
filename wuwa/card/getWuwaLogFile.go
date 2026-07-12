package card

import (
	"fmt"
	"io"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"wuwa/i18n"
)

// startCardRecodeRequest 开始抽卡记录请求
//
// 参数:
//
//	gamePath string 游戏本体目录, 以Wuthering Waves Game 结尾
func StartCardRecodeRequest(gamePath ...string) {
	// 鸣潮log文件， 位于游戏本体目录下
	gameFold := "C://program/games/Wuthering Waves/Wuthering Waves Game"
	wuwaLogFile := "Client/Saved/Logs/Client.log"
	if len(gamePath) != 0 {
		gameFold = gamePath[0]
	}

	gachaUrl, err := GetLinkFromLog(filepath.Join(gameFold, wuwaLogFile))
	slog.Info("抽卡链接：" + gachaUrl)

	if err == nil && gachaUrl != "" {
		// 从抽卡链接中提取参数
		u, err := url.ParseQuery(strings.Split(gachaUrl, "?")[1])
		if err != nil {
			slog.Info(err.Error())
			return
		}
		slog.Info("抽卡链接参数", "params", u)
		// u.Get("") record_id  resources_id  svr_id  player_id
		// lang  gacha_id  gacha_type  svr_area
		cardPool := NewCardPool(u)
		slog.Info(cardPool.Country_URL())
	}
}

// 判断文件是否存在
func IsExists(filenameOrDir string) bool {
	_, err := os.Stat(filenameOrDir)
	return err == nil
}

// 从log文件中获取抽卡链接
func GetLinkFromLog(file string) (string, error) {
	pattern := regexp.MustCompile(`https://.*aki/gacha/index\.html#\/record[?=&\w\-]+`)
	wuwaLogFile := "Client/Saved/Logs/Client.log"
	if !strings.Contains(file, wuwaLogFile) {
		file = filepath.Join(file, wuwaLogFile)
	}

	fileContent, err := GetDecryptedClientLogContent(file)
	if err != nil {
		slog.Info(i18n.Printer.Sprintf("读取文件失败：%v", err.Error()))
		return "", err
	}
	matches := pattern.FindAllString(fileContent, -1)
	if len(matches) > 0 {
		return matches[len(matches)-1], nil // 返回最后一个匹配的链接
	}
	return "", fmt.Errorf("未找到抽卡链接")

}

// ReadSharedFileBytes reads the entire file into a byte slice
func ReadSharedFileBytes(path string) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	// Read the entire file
	data, err := io.ReadAll(file)
	if err != nil {
		return nil, err
	}

	return data, nil
}

// GetDecryptedClientLogContent decrypts the file content
func GetDecryptedClientLogContent(path string) (string, error) {
	// Read the file bytes
	bytes, err := ReadSharedFileBytes(path)
	if err != nil {
		return "", fmt.Errorf("failed to read file: %w", err)
	}

	// Process each byte
	for i := 0; i < len(bytes); i++ {
		// Decrypt the byte
		byteVal := int(bytes[i])
		if (byteVal&0x0F)%2 == 1 {
			bytes[i] = byte(byteVal ^ 0xA5)
		} else {
			bytes[i] = byte(byteVal ^ 0xEF)
		}
	}

	// Convert to UTF-8 string
	return string(bytes), nil
}
