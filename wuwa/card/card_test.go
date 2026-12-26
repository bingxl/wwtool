package card

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// encryptLog 与 decryptLog 互逆, 用于构造测试日志
//
// 解密按密文字节低 4 位奇偶选择异或值(奇 0xA5 / 偶 0xEF),
// 因此加密需按明文字节低 4 位奇偶取相反的异或值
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

func TestGetLinkFromLogAndParseParams(t *testing.T) {
	link := `https://gmserver-api.aki-game2.com/aki/gacha/index.html#/record?player_id=116989005\u0026record_id=R123\u0026resources_id=610000\u0026gacha_type=1\u0026svr_id=1\u0026lang=zh-CN`
	gameDir := t.TempDir()
	logDir := filepath.Join(gameDir, "Client", "Saved", "Logs")
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		t.Fatal(err)
	}
	content := "some header\n[Open] " + link + `", tail` + "\n"
	if err := os.WriteFile(filepath.Join(logDir, "Client.log"), encryptLog(content), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := GetLinkFromLog(gameDir)
	if err != nil {
		t.Fatalf("GetLinkFromLog: %v", err)
	}
	want := strings.ReplaceAll(link, `\u0026`, "&")
	if got != want {
		t.Fatalf("link = %q, want %q", got, want)
	}

	p, err := ParseParams(got)
	if err != nil {
		t.Fatalf("ParseParams: %v", err)
	}
	wantParams := RecordParams{
		PlayerID: "116989005", RecordID: "R123", CardPoolID: "610000",
		CardPoolType: "1", ServerID: "1", LanguageCode: "zh-CN",
	}
	if p != wantParams {
		t.Fatalf("params = %+v, want %+v", p, wantParams)
	}
}

func TestRequestURLByPlayerID(t *testing.T) {
	cn, err := RequestURLByPlayerID("116989005")
	if err != nil || cn != RecordRequestURLCN {
		t.Fatalf("国服 URL = %q, %v", cn, err)
	}
	global, err := RequestURLByPlayerID("701234567")
	if err != nil || global != RecordRequestURLGlobal {
		t.Fatalf("国际服 URL = %q, %v", global, err)
	}
	if _, err := RequestURLByPlayerID(""); err != ErrEmptyPlayerID {
		t.Fatalf("空 playerID err = %v, want ErrEmptyPlayerID", err)
	}
}

func TestLoadPoolLegacyFormat(t *testing.T) {
	dir := t.TempDir()
	legacy := `{"info":null,"list":{"116989005":{"角色活动唤取":[{"cardPoolType":"1","resourceId":1104,"qualityLevel":5,"resourceType":"角色","name":"安可","count":1,"time":"2024-06-30 18:58:23"}]}}}`
	if err := os.MkdirAll(filepath.Join(dir, "116989005"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(PoolFile(dir, "116989005"), []byte(legacy), 0o644); err != nil {
		t.Fatal(err)
	}
	data, err := LoadPool(dir, "116989005")
	if err != nil {
		t.Fatalf("LoadPool: %v", err)
	}
	if len(data["角色活动唤取"]) != 1 || data["角色活动唤取"][0].Name != "安可" {
		t.Fatalf("旧格式读取结果 = %+v", data)
	}
	accounts := Accounts(dir)
	if !reflect.DeepEqual(accounts, []string{"116989005"}) {
		t.Fatalf("Accounts = %v", accounts)
	}
}

func TestSaveLoadParamsAndAccounts(t *testing.T) {
	dir := t.TempDir()
	p := RecordParams{PlayerID: "116989005", RecordID: "R1", LanguageCode: "zh-CN"}
	if err := SaveParams(dir, p.PlayerID, p); err != nil {
		t.Fatalf("SaveParams: %v", err)
	}
	got, err := LoadParams(dir, p.PlayerID)
	if err != nil || got != p {
		t.Fatalf("LoadParams = %+v, %v", got, err)
	}
	if err := SavePool(dir, p.PlayerID, CardPoolData{"角色活动唤取": {{Name: "安可", QualityLevel: 5, Time: "2026-01-01 10:00:00"}}}); err != nil {
		t.Fatalf("SavePool: %v", err)
	}
	data, err := LoadPool(dir, p.PlayerID)
	if err != nil || len(data["角色活动唤取"]) != 1 {
		t.Fatalf("LoadPool = %+v, %v", data, err)
	}
}

func TestMergeCards(t *testing.T) {
	old := []CardInfo{
		{Name: "新五星", QualityLevel: 5, ResourceID: 1, Time: "2026-03-01 10:00:00"},
		{Name: "旧四星", QualityLevel: 4, ResourceID: 2, Time: "2026-02-01 10:00:00"},
	}
	newer := []CardInfo{
		{Name: "新五星", QualityLevel: 5, ResourceID: 1, Time: "2026-03-01 10:00:00"},
		{Name: "更新五星", QualityLevel: 5, ResourceID: 3, Time: "2026-03-02 10:00:00"},
	}
	got := MergeCards(old, newer)
	if len(got) != 3 {
		t.Fatalf("合并后应有 3 条, got %d: %+v", len(got), got)
	}
	if got[0].Name != "更新五星" || got[1].Name != "新五星" || got[2].Name != "旧四星" {
		t.Fatalf("按时间降序合并结果不正确: %+v", got)
	}
}

func TestFetchWithMockServer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var p RecordParams
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			t.Errorf("解码请求参数失败: %v", err)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"code": 0,
			"data": []CardInfo{{Name: "限定角色", QualityLevel: 5, ResourceID: 9999, Count: 1, Time: "2026-05-01 12:00:00"}},
		})
	}))
	defer srv.Close()

	dir := t.TempDir()
	client := NewClientWithHTTP(dir, srv.Client(), func(string) (string, error) { return srv.URL, nil })
	p := RecordParams{PlayerID: "116989005", RecordID: "R1", LanguageCode: "zh-CN"}
	id, err := client.Fetch(p)
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if id != p.PlayerID {
		t.Fatalf("playerID = %q", id)
	}
	data, err := LoadPool(dir, id)
	if err != nil {
		t.Fatalf("LoadPool: %v", err)
	}
	if len(data) != len(cardPoolNames) {
		t.Fatalf("卡池数 = %d, want %d", len(data), len(cardPoolNames))
	}
	params, err := LoadParams(dir, id)
	if err != nil || params != p {
		t.Fatalf("LoadParams = %+v, %v", params, err)
	}
}

func TestAnalyze(t *testing.T) {
	// 倒序: 最新两条五星为限定(9999/9998), 最旧一条五星为常驻(1104)
	// 时间正序: 常驻(1104 歪) -> 限定A(大保底, 不计入50/50) -> 限定B(50/50 胜)
	// 因此 50/50 共 2 次, 胜 1 次 => 不歪率 0.5
	cards := []CardInfo{
		{Name: "限定B", QualityLevel: 5, ResourceID: 9999, Count: 1, Time: "2026-03-10 10:00:00"},
		{Name: "四星A", QualityLevel: 4, ResourceID: 1602, Count: 1, Time: "2026-03-05 10:00:00"},
		{Name: "限定A", QualityLevel: 5, ResourceID: 9998, Count: 1, Time: "2026-02-20 10:00:00"},
		{Name: "三星A", QualityLevel: 3, ResourceID: 21010013, Count: 1, Time: "2026-02-15 10:00:00"},
		{Name: "常驻A", QualityLevel: 5, ResourceID: 1104, Count: 1, Time: "2026-01-01 10:00:00"},
	}
	data := CardPoolData{"角色活动唤取": cards}
	a := Analyze("116989005", data, false)
	p := a.Pools[0]
	if p.TotalCount != 5 || p.SSRCount != 3 || p.SRCount != 1 || p.RCount != 1 {
		t.Fatalf("基础统计错误: %+v", p)
	}
	if p.NoUpSSRPulls != 0 || p.NoUpSRPulls != 0 {
		t.Fatalf("最新一抽即五星, 已垫应为 0, got %d/%d", p.NoUpSSRPulls, p.NoUpSRPulls)
	}
	if p.UpSSRCount != 2 || p.NonBannerRate != 0.5 {
		t.Fatalf("UP 统计错误: count=%d, rate=%v", p.UpSSRCount, p.NonBannerRate)
	}
	if len(p.SSRItems) != 3 || p.SSRItems[0].Count != 2 || p.SSRItems[1].Count != 2 || p.SSRItems[2].Count != 1 {
		t.Fatalf("五星分段错误: %+v", p.SSRItems)
	}
	if a.TotalPulls != 5 || a.TotalStones != 800 {
		t.Fatalf("总体统计错误: %+v", a)
	}

	// 忽视最旧五星及其之前记录后, 剩余 4 条, 2 个五星
	skipped := Analyze("116989005", data, true)
	sp := skipped.Pools[0]
	if sp.TotalCount != 4 || sp.SSRCount != 2 || !sp.SSRItems[0].Featured {
		t.Fatalf("skipFirstSSR 结果错误: %+v", sp)
	}
}
