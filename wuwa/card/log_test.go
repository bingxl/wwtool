package card_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"wwtool/wuwa/card"
)

// encryptLog 与 card.decryptLog 使用同一自反异或规则, 用于构造测试日志
func encryptLog(s string) []byte {
	b := []byte(s)
	for i := range b {
		if (b[i]&0x0F)%2 == 1 {
			b[i] ^= 0xEF
		} else {
			b[i] ^= 0xA5
		}
	}
	return b
}

func writeLog(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "Client", "Saved", "Logs", "Client.log")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, encryptLog(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestGetLinkFromLog(t *testing.T) {
	const link = "https://aki-gm-resources.aki-game.com/aki/gacha/index.html#/record?svr_id=76402e5b20be2c39f095a152090afddc&player_id=101959760&lang=zh-Hans&gacha_type=1&record_id=abc&resources_id=def"

	t.Run("无链接", func(t *testing.T) {
		dir := writeLog(t, "some plain log without gacha link\n")
		_, err := card.GetLinkFromLog(dir)
		if !errors.Is(err, card.ErrLinkNotFound) {
			t.Fatalf("期望 ErrLinkNotFound, 实际 %v", err)
		}
	})

	t.Run("提取链接与参数", func(t *testing.T) {
		dir := writeLog(t, "prefix\n"+link+"\n")
		got, err := card.GetLinkFromLog(dir)
		if err != nil {
			t.Fatalf("GetLinkFromLog 失败: %v", err)
		}
		if got != link {
			t.Fatalf("链接不匹配: got %q", got)
		}
		p, err := card.ParseParams(got)
		if err != nil {
			t.Fatalf("ParseParams 失败: %v", err)
		}
		if p.PlayerID != "101959760" || p.RecordID != "abc" || p.CardPoolID != "def" {
			t.Fatalf("参数解析错误: %+v", p)
		}
	})

	t.Run("Unicode转义解码", func(t *testing.T) {
		escaped := strings.ReplaceAll(link, "&", `\u0026`)
		dir := writeLog(t, escaped)
		got, err := card.GetLinkFromLog(dir)
		if err != nil {
			t.Fatalf("GetLinkFromLog 失败: %v", err)
		}
		if got != link {
			t.Fatalf("转义解码后不匹配: got %q", got)
		}
	})
}
