// 抽卡记录统计分析(对齐参考项目 CardPoolAnalysisTask / GachaStatService)
package card

import (
	"strconv"
	"strings"
)

// PullItem 单次高星级出货明细
type PullItem struct {
	Name         string
	ResourceID   int
	Count        int // 距上一次同星级出货的抽数
	Date         string
	Featured     bool // 是否限定 UP(五星有效)
	ResourceType string
}

// PoolAnalysis 单个卡池的分析结果
type PoolAnalysis struct {
	PoolName      string
	Empty         bool
	TotalCount    int
	StartDate     string
	EndDate       string
	NoUpSSRPulls  int // 5☆已垫
	NoUpSRPulls   int // 4☆已垫
	SSRCount      int
	SRCount       int
	RCount        int
	SSRAvg        float64
	SSRMin        int
	SSRMax        int
	UpSSRCount    int
	UpSSRAvg      float64
	UpRate        float64 // UP 五星占全部五星比例
	NonBannerRate float64 // 五星不歪率(50/50 胜率)
	SRAvg         float64
	SRMin         int
	SRMax         int
	SSRItems      []PullItem
	SRItems       []PullItem
}

// Analysis 账号的整体分析结果
type Analysis struct {
	PlayerID      string
	SkipFirstSSR  bool
	Pools         []PoolAnalysis
	TotalPulls    int
	TotalStones   int64
	SSRCount      int
	SRCount       int
	RCount        int
	SSRAvg        float64
	UpSSRCount    int
	NonBannerRate float64
	StartDate     string
	EndDate       string
}

// Analyze 对指定账号的抽卡数据做完整分析
//
// skipFirstSSR 为 true 时忽略最旧的那次五星及其之前的记录(该段可能不完整),
// 与参考项目的"忽视第一个五星"一致
func Analyze(playerID string, data CardPoolData, skipFirstSSR bool) Analysis {
	// 统一按时间降序, 保证分段/保底统计不依赖调用方传入顺序
	normalized := make(CardPoolData, len(data))
	for name, cards := range data {
		normalized[name] = normalizeCards(cards)
	}
	data = normalized

	result := Analysis{
		PlayerID:     playerID,
		SkipFirstSSR: skipFirstSSR,
		Pools:        make([]PoolAnalysis, 0, len(cardPoolNames)),
	}

	for _, name := range cardPoolNames {
		cards := data[name]
		result.Pools = append(result.Pools, analyzePool(name, cards, skipFirstSSR))
	}
	// 兼容旧数据中不在 cardPoolNames 内的卡池
	for name, cards := range data {
		if !knownPool(name) {
			result.Pools = append(result.Pools, analyzePool(name, cards, skipFirstSSR))
		}
	}

	all := SortedCards(data)
	for _, c := range all {
		result.TotalPulls += c.Count
		switch c.QualityLevel {
		case 5:
			result.SSRCount++
		case 4:
			result.SRCount++
		case 3:
			result.RCount++
		}
		if c.Time != "" {
			if result.StartDate == "" || c.Time < result.StartDate {
				result.StartDate = c.Time
			}
			if result.EndDate == "" || c.Time > result.EndDate {
				result.EndDate = c.Time
			}
		}
	}
	result.TotalStones = int64(result.TotalPulls) * 160
	if result.SSRCount > 0 {
		result.SSRAvg = float64(result.TotalPulls) / float64(result.SSRCount)
	}
	for _, c := range all {
		if c.QualityLevel == 5 && IsFeaturedSSR(strconv.Itoa(c.ResourceID)) {
			result.UpSSRCount++
		}
	}
	result.NonBannerRate = overallNonBannerRate(data)
	return result
}

func knownPool(name string) bool {
	for _, n := range cardPoolNames {
		if n == name {
			return true
		}
	}
	return false
}

// analyzePool 分析单个卡池; cards 按时间从新到旧排列
func analyzePool(name string, cards []CardInfo, skipFirstSSR bool) PoolAnalysis {
	cards = append([]CardInfo{}, cards...)
	if skipFirstSSR {
		for i := len(cards) - 1; i >= 0; i-- {
			if cards[i].QualityLevel == 5 {
				cards = cards[:i]
				break
			}
		}
	}

	p := PoolAnalysis{
		PoolName: name,
		Empty:    len(cards) == 0,
		SSRItems: []PullItem{},
		SRItems:  []PullItem{},
	}
	if p.Empty {
		return p
	}

	p.TotalCount = len(cards)
	p.StartDate = datePart(cards[len(cards)-1].Time)
	p.EndDate = datePart(cards[0].Time)

	var ssrIdx, srIdx, rIdx []int
	for i, c := range cards {
		switch c.QualityLevel {
		case 5:
			ssrIdx = append(ssrIdx, i)
		case 4:
			srIdx = append(srIdx, i)
		case 3:
			rIdx = append(rIdx, i)
		}
	}
	p.SSRCount, p.SRCount, p.RCount = len(ssrIdx), len(srIdx), len(rIdx)

	// 当前保底进度(已垫抽数)
	p.NoUpSSRPulls = len(cards)
	if len(ssrIdx) > 0 {
		p.NoUpSSRPulls = ssrIdx[0]
	}
	p.NoUpSRPulls = p.NoUpSSRPulls
	if len(srIdx) > 0 && srIdx[0] < p.NoUpSRPulls {
		p.NoUpSRPulls = srIdx[0]
	}

	p.SSRItems, p.SSRAvg, p.SSRMin, p.SSRMax = segmentStats(cards, ssrIdx, 80, true)
	p.SRItems, p.SRAvg, p.SRMin, p.SRMax = segmentStats(cards, srIdx, 10, false)

	if len(ssrIdx) > 0 {
		// UP 五星数量与平均抽数: 按时间正序计算相邻 UP 之间的间隔
		upCount := 0
		totalUpPulls := 0
		lastUpIdx := -1
		for i := len(ssrIdx) - 1; i >= 0; i-- {
			idx := ssrIdx[i]
			if !IsFeaturedSSR(strconv.Itoa(cards[idx].ResourceID)) {
				continue
			}
			upCount++
			if lastUpIdx < 0 {
				totalUpPulls += len(cards) - idx
			} else {
				totalUpPulls += lastUpIdx - idx
			}
			lastUpIdx = idx
		}
		p.UpSSRCount = upCount
		if upCount > 0 {
			p.UpSSRAvg = float64(totalUpPulls) / float64(upCount)
		}
		p.UpRate = float64(upCount) / float64(len(ssrIdx))
		p.NonBannerRate = fiftyFiftyWinRate(cards, ssrIdx)
	}
	return p
}

// segmentStats 按指定星级的索引把列表分段, 段长度即抽到该次出货所经历的抽数
func segmentStats(cards []CardInfo, idxs []int, initMin int, markUp bool) ([]PullItem, float64, int, int) {
	items := make([]PullItem, 0, len(idxs))
	minPulls, maxPulls, total := initMin, 0, 0
	for i, idx := range idxs {
		end := len(cards)
		if i+1 < len(idxs) {
			end = idxs[i+1]
		}
		count := end - idx
		if count < minPulls {
			minPulls = count
		}
		if count > maxPulls {
			maxPulls = count
		}
		total += count
		c := cards[idx]
		items = append(items, PullItem{
			Name:         c.Name,
			ResourceID:   c.ResourceID,
			Count:        count,
			Date:         c.Time,
			Featured:     markUp && IsFeaturedSSR(strconv.Itoa(c.ResourceID)),
			ResourceType: c.ResourceType,
		})
	}
	if len(idxs) == 0 {
		return items, 0, 0, 0
	}
	return items, float64(total) / float64(len(idxs)), minPulls, maxPulls
}

// fiftyFiftyWinRate 计算真实不歪率(50/50 胜率): 大保底不计入
func fiftyFiftyWinRate(cards []CardInfo, ssrIdx []int) float64 {
	total, won := 0, 0
	guaranteed := false
	for i := len(ssrIdx) - 1; i >= 0; i-- {
		c := cards[ssrIdx[i]]
		featured := IsFeaturedSSR(strconv.Itoa(c.ResourceID))
		if guaranteed {
			guaranteed = false
			continue
		}
		total++
		if featured {
			won++
		} else {
			guaranteed = true
		}
	}
	if total == 0 {
		return 0
	}
	return float64(won) / float64(total)
}

// overallNonBannerRate 按角色活动池计算整体不歪率(与参考项目 GachaStatService 一致)
func overallNonBannerRate(data CardPoolData) float64 {
	total, won := 0, 0
	for name, cards := range data {
		if !strings.HasPrefix(name, "角色") || strings.Contains(name, "常驻") {
			continue
		}
		var ssrIdx []int
		for i, c := range cards {
			if c.QualityLevel == 5 {
				ssrIdx = append(ssrIdx, i)
			}
		}
		if len(ssrIdx) == 0 {
			continue
		}
		guaranteed := false
		for i := len(ssrIdx) - 1; i >= 0; i-- {
			c := cards[ssrIdx[i]]
			featured := IsFeaturedSSR(strconv.Itoa(c.ResourceID))
			if guaranteed {
				guaranteed = false
				continue
			}
			total++
			if featured {
				won++
			} else {
				guaranteed = true
			}
		}
	}
	if total == 0 {
		return 0
	}
	return float64(won) / float64(total)
}

func datePart(t string) string {
	if idx := strings.Index(t, " "); idx > 0 {
		return t[:idx]
	}
	return t
}
