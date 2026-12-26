package service

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"wwtool/wuwa/card"
)

// encryptLog 构造加密的 Client.log(与 card.decryptLog 互逆)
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

func writeTestLog(t *testing.T, gameDir, playerID string) {
	t.Helper()
	logDir := filepath.Join(gameDir, "Client", "Saved", "Logs")
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		t.Fatal(err)
	}
	link := "https://gmserver-api.aki-game2.com/aki/gacha/index.html#/record?player_id=" + playerID + "&record_id=R1&svr_id=1&lang=zh-CN"
	if err := os.WriteFile(filepath.Join(logDir, "Client.log"), encryptLog(link), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestGachaDataDir(t *testing.T) {
	svc, _, store := newTestServices(t)
	want := filepath.Join(filepath.Dir(store.DataDir()), "data")
	if svc.Gacha.DataDir() != want {
		t.Fatalf("DataDir() = %q, want %q", svc.Gacha.DataDir(), want)
	}
	if filepath.Base(svc.Gacha.DataDir()) != "data" {
		t.Fatalf("数据目录名应为 data, got %q", svc.Gacha.DataDir())
	}
}

func TestGachaAccountsSelectAndAnalysis(t *testing.T) {
	svc, _, store := newTestServices(t)
	dir := svc.Gacha.DataDir()

	poolJSON := `{"角色活动唤取":[{"cardPoolType":"1","resourceId":9999,"qualityLevel":5,"resourceType":"角色","name":"限定角色","count":1,"time":"2026-05-01 12:00:00"}]}`
	for _, id := range []string{"111111111", "222222222"} {
		p := filepath.Join(dir, id)
		if err := os.MkdirAll(p, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(p, "pool.json"), []byte(poolJSON), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	accounts := svc.Gacha.Accounts()
	if len(accounts) != 2 || accounts[0] != "111111111" || accounts[1] != "222222222" {
		t.Fatalf("Accounts() = %v", accounts)
	}

	svc.Gacha.Select("222222222")
	view, err := svc.Gacha.Analysis(false)
	if err != nil {
		t.Fatalf("Analysis: %v", err)
	}
	if view.PlayerID != "222222222" || view.TotalPulls != 1 || view.SSRCount != 1 {
		t.Fatalf("分析结果 = %+v", view)
	}
	if len(view.Pools) != len(card.PoolNames()) {
		t.Fatalf("卡池数 = %d, want %d", len(view.Pools), len(card.PoolNames()))
	}
	if view.Pools[0].PoolName != "角色活动唤取" || view.Pools[0].SSRItems[0].Name != "限定角色" {
		t.Fatalf("首卡池分析结果 = %+v", view.Pools[0])
	}

	// 选中账号应随配置持久化
	if err := svc.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}
	cfg, err := store.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.GachaPlayerID != "222222222" {
		t.Fatalf("GachaPlayerID = %q", cfg.GachaPlayerID)
	}
	restored := New(store, cfg)
	if restored.Gacha.Selected() != "222222222" {
		t.Fatalf("恢复后的选中账号 = %q", restored.Gacha.Selected())
	}
}

func TestGachaLinkUsesSelectedGame(t *testing.T) {
	svc, _, _ := newTestServices(t)
	dirA, dirB := t.TempDir(), t.TempDir()
	writeTestLog(t, dirA, "111111111")
	writeTestLog(t, dirB, "222222222")

	svc.Wuwa.Add("服务器A", dirA, false)
	svc.Wuwa.Add("服务器B", dirB, false)

	svc.Wuwa.Select("服务器A")
	link, err := svc.Gacha.GachaLink()
	if err != nil {
		t.Fatalf("GachaLink(A): %v", err)
	}
	p, err := card.ParseParams(link)
	if err != nil || p.PlayerID != "111111111" {
		t.Fatalf("选中服务器 A 时解析到 %+v, %v", p, err)
	}

	svc.Wuwa.Select("服务器B")
	link, err = svc.Gacha.GachaLink()
	if err != nil {
		t.Fatalf("GachaLink(B): %v", err)
	}
	p, err = card.ParseParams(link)
	if err != nil || p.PlayerID != "222222222" {
		t.Fatalf("选中服务器 B 时解析到 %+v, %v", p, err)
	}

	svc.Wuwa.Select("不存在的服务器")
	if _, err := svc.Gacha.GachaLink(); !errors.Is(err, ErrGameNotSelected) {
		t.Fatalf("未选中游戏时 err = %v, want ErrGameNotSelected", err)
	}
}

func TestGachaAnalysisWithoutAccount(t *testing.T) {
	svc, _, _ := newTestServices(t)
	if _, err := svc.Gacha.Analysis(false); !errors.Is(err, ErrNoGachaAccount) {
		t.Fatalf("Analysis err = %v, want ErrNoGachaAccount", err)
	}
	if _, err := svc.Gacha.Refresh(); !errors.Is(err, ErrNoGachaAccount) {
		t.Fatalf("Refresh err = %v, want ErrNoGachaAccount", err)
	}
}
