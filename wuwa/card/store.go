// 抽卡记录的本地存储、参数读写与合并规则。
//
// 数据目录约定与参考项目一致: <dataDir>/<playerID>/pool.json 与 data.json
//   - pool.json: {卡池名: []CardInfo}, 每条记录按时间从新到旧排列
//   - data.json: 抽卡链接解析出的请求参数, 供后续直接刷新使用
package card

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"time"
)

var (
	// ErrEmptyPlayerID 抽卡链接中缺少 player_id
	ErrEmptyPlayerID = errors.New("empty player id")
	// ErrNoData 本地没有该账号的抽卡记录
	ErrNoData = errors.New("no gacha data")
)

// CardInfo 抽卡记录单条, 字段与游戏接口及参考项目 pool.json 对齐
type CardInfo struct {
	CardPoolType string `json:"cardPoolType"`
	ResourceID   int    `json:"resourceId"`
	QualityLevel int    `json:"qualityLevel"`
	ResourceType string `json:"resourceType"`
	Name         string `json:"name"`
	Count        int    `json:"count"`
	Time         string `json:"time"`
}

// CardPoolData 卡池名 -> 抽卡记录列表(从新到旧)
type CardPoolData map[string][]CardInfo

// PoolFile 返回指定账号的抽卡数据文件路径
func PoolFile(dataDir, playerID string) string {
	return filepath.Join(dataDir, playerID, "pool.json")
}

// ParamsFile 返回指定账号的请求参数文件路径
func ParamsFile(dataDir, playerID string) string {
	return filepath.Join(dataDir, playerID, "data.json")
}

// Accounts 列出本地已有抽卡记录的账号 ID(按字典序)
func Accounts(dataDir string) []string {
	entries, err := os.ReadDir(dataDir)
	if err != nil {
		return nil
	}
	var ids []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if _, err := os.Stat(filepath.Join(dataDir, e.Name(), "pool.json")); err == nil {
			ids = append(ids, e.Name())
		}
	}
	sort.Strings(ids)
	return ids
}

// LoadPool 读取指定账号的抽卡记录
//
// 兼容两种文件格式:
//   - 参考项目/新版: {"角色活动唤取": [...]}
//   - 本项目旧版: {"info": null, "list": {"<playerID>": {"角色活动唤取": [...]}}}
func LoadPool(dataDir, playerID string) (CardPoolData, error) {
	if playerID == "" {
		return nil, ErrEmptyPlayerID
	}
	var raw json.RawMessage
	if err := readJSON(PoolFile(dataDir, playerID), &raw); err != nil {
		return nil, err
	}

	// 优先尝试扁平 map
	data := CardPoolData{}
	if err := json.Unmarshal(raw, &data); err == nil {
		// 旧格式最外层是 {"info":..., "list":...}, 不会解析出 CardInfo 数组
		if len(data) > 0 {
			for name, cards := range data {
				data[name] = normalizeCards(cards)
			}
			return data, nil
		}
	}

	// 兼容旧格式
	var legacy struct {
		List map[string]CardPoolData `json:"list"`
	}
	if err := json.Unmarshal(raw, &legacy); err != nil {
		return nil, fmt.Errorf("解析抽卡记录失败: %w", err)
	}
	if legacy.List == nil {
		return nil, ErrNoData
	}
	if data, ok := legacy.List[playerID]; ok && len(data) > 0 {
		for name, cards := range data {
			data[name] = normalizeCards(cards)
		}
		return data, nil
	}
	return nil, ErrNoData
}

// SavePool 保存指定账号的抽卡记录
//
// 若文件上次修改时间早于今天, 先备份为 pool.json.bak(与参考项目行为一致)
func SavePool(dataDir, playerID string, data CardPoolData) error {
	if playerID == "" {
		return ErrEmptyPlayerID
	}
	path := PoolFile(dataDir, playerID)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if info, err := os.Stat(path); err == nil {
		now := time.Now()
		today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		if info.ModTime().Before(today) {
			if err := os.Rename(path, filepath.Join(filepath.Dir(path), "pool.json.bak")); err != nil {
				slog.Warn("备份抽卡记录失败", "file", path, "err", err)
			}
		}
	}
	return writeJSON(path, data)
}

// LoadParams 读取指定账号上次使用的请求参数
func LoadParams(dataDir, playerID string) (RecordParams, error) {
	var p RecordParams
	if err := readJSON(ParamsFile(dataDir, playerID), &p); err != nil {
		return p, err
	}
	if p.PlayerID == "" {
		return p, ErrNoData
	}
	return p, nil
}

// SaveParams 保存指定账号的请求参数
func SaveParams(dataDir, playerID string, p RecordParams) error {
	if playerID == "" {
		return ErrEmptyPlayerID
	}
	path := ParamsFile(dataDir, playerID)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return writeJSON(path, p)
}

// MergeCards 合并本地旧记录与接口返回的新记录
//
// 新记录按时间降序排列; 按 (时间+资源+卡池) 去重并取较大出现次数,
// 避免重复拉取或同秒十连导致记录丢失/重复, 最后统一按时间降序排列
func MergeCards(oldCards, newCards []CardInfo) []CardInfo {
	type key struct {
		time     string
		resource int
		name     string
		poolType string
	}
	counts := map[key]int{}
	items := map[key]CardInfo{}
	for _, c := range append(append([]CardInfo{}, oldCards...), newCards...) {
		k := key{c.Time, c.ResourceID, c.Name, c.CardPoolType}
		if counts[k] < c.Count {
			counts[k] = c.Count
		}
		items[k] = c
	}

	merged := make([]CardInfo, 0, len(items))
	order := make([]key, 0, len(items))
	for k, c := range items {
		c.Count = counts[k]
		order = append(order, k)
		merged = append(merged, c)
	}
	// 稳定按时间降序; 同时间的记录保留首次出现顺序
	pos := map[key]int{}
	for i, k := range order {
		pos[k] = i
	}
	sort.SliceStable(merged, func(i, j int) bool {
		a, b := merged[i], merged[j]
		if a.Time != b.Time {
			return a.Time > b.Time
		}
		return pos[key{a.Time, a.ResourceID, a.Name, a.CardPoolType}] < pos[key{b.Time, b.ResourceID, b.Name, b.CardPoolType}]
	})
	return merged
}

// normalizeCards 按时间降序整理记录, 过滤无效条目
func normalizeCards(cards []CardInfo) []CardInfo {
	out := make([]CardInfo, 0, len(cards))
	for _, c := range cards {
		if c.Time == "" {
			continue
		}
		out = append(out, c)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Time > out[j].Time })
	return out
}

// readJSON 读取并解析 JSON 文件
func readJSON(path string, v any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}

// writeJSON 以缩进格式写入 JSON 文件
func writeJSON(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "\t")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// SortedCards 返回按时间降序排列的全部抽卡记录
func SortedCards(data CardPoolData) []CardInfo {
	var all []CardInfo
	for _, cards := range data {
		all = append(all, cards...)
	}
	slices.SortStableFunc(all, func(a, b CardInfo) int {
		if a.Time > b.Time {
			return -1
		}
		if a.Time < b.Time {
			return 1
		}
		return 0
	})
	return all
}
