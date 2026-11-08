package service

import "wwtool/wuwa/kujiequ"

// WidgetView 小组件的展示视图
//
// Kujiequ.Widgets() 把库街区 API 的原始响应转换成本类型。
// "展示哪些数据项""数值怎么换算""长名怎么缩写"都是业务规则,
// 全部收敛在本文件, 界面层只消费 WidgetView,
// 因此库街区接口字段变化不会波及 UI
type WidgetView struct {
	ServerName string           // 服务器名
	RoleName   string           // 角色名
	HasSignIn  bool             // 是否已签到
	Items      []WidgetItemView // 需要展示的数据项
}

// WidgetItemView 小组件单项的展示视图
type WidgetItemView struct {
	Name  string // 展示名(长名已换成简称)
	Cur   int    // 当前数量
	Total int    // 上限, 0 表示无上限
	Done  bool   // 是否已达标: 上限已满, 或"剩余次数"式的项已用完
}

// 库街区的 gameId 取值
const (
	gameIDPunishingGrayRaven = 2 // 战双帕弥什
	gameIDWutheringWaves     = 3 // 鸣潮
)

// showAsRemaining 这些项界面上展示"剩余次数",
// 而 API 返回的 Cur 是"已用次数", 转换时需要取反
var showAsRemaining = map[string]bool{
	"战歌重奏": true,
}

// knownCaps 接口没有给出上限、但业务上有满值的项
//
// 电台等级的 total 恒为 0(API 不给上限), 满级 70 级, 由业务侧补上,
// 这样界面能显示 70/70 并按"已满"标绿
var knownCaps = map[string]int{
	"电台等级": 70,
}

// nameAliases 数据项展示名别名, 原名过长时换成简称
var nameAliases = map[string]string{
	"逆境深塔·深境区":   "深塔",
	"冥歌海墟·禁忌海域":  "海墟",
	"冥歌海墟·再生-湍渊": "湍渊",
	"千道门扉的异想":    "千道门扉",
	"终焉矩阵-奇点扩张":  "终焉矩阵",
}

// newWidgetView 把库街区的原始响应转换成展示视图
func newWidgetView(w kujiequ.WidgetResponseData) WidgetView {
	return WidgetView{
		ServerName: w.ServerName,
		RoleName:   w.RoleName,
		HasSignIn:  w.HasSignIn,
		Items:      widgetItems(w),
	}
}

// widgetItems 按游戏 ID 挑选需要展示的数据项并转换成展示视图
//
// 两个游戏的字段完全不同, 由各自的分支负责挑选;
// 未知 gameId 返回空切片, 界面会显示"暂无数据"而不是渲染一堆零值
func widgetItems(w kujiequ.WidgetResponseData) []WidgetItemView {
	var raw []kujiequ.WidgetItemData
	switch w.GameID {
	case gameIDPunishingGrayRaven:
		raw = []kujiequ.WidgetItemData{w.ActionData, w.DormData, w.ActiveData}
		raw = append(raw, w.BossData...)
	case gameIDWutheringWaves:
		raw = []kujiequ.WidgetItemData{
			w.EnergyData, w.LivenessData, w.StoreEnergyData,
			w.TowerData, w.SlashTowerData, w.NewTowerData, w.WeeklyData,
		}
		// 3.4 版本起"千道门扉的异想"的奖励并入"周度游历", 接口会同时返回两者:
		// 有周度游历(weeklyFrameData)时只展示周度游历, 否则退回千道门扉,
		// 避免新老版本都展示导致同一个 6000 上限出现两行
		if w.WeeklyFrameData.Name != "" {
			raw = append(raw, w.WeeklyFrameData)
		} else {
			raw = append(raw, w.WeeklyRougeData)
		}
		raw = append(raw, w.BattlePassData...)
	}

	items := make([]WidgetItemView, 0, len(raw))
	for _, item := range raw {
		// 展示名: 战双的每日活跃等项 name 为 null, 名字放在 key 上
		name := item.Name
		if name == "" {
			name = item.Key
		}
		// 玩法未开放时接口把该项返回 null, 解码成零值, 直接跳过
		if name == "" {
			continue
		}
		cur := item.Cur
		// 该规则按接口返回的原始名称匹配
		remaining := showAsRemaining[item.Name]
		if remaining {
			cur = item.Total - item.Cur
		}
		if alias, ok := nameAliases[name]; ok {
			name = alias
		}

		total := item.Total
		if total == 0 {
			total = knownCaps[item.Name]
		}
		// 达标判定: 正向项看当前值够不够上限, "剩余次数"式的项看是否已用完
		done := false
		if total > 0 {
			if remaining {
				done = cur <= 0
			} else {
				done = cur >= total
			}
		}
		items = append(items, WidgetItemView{Name: name, Cur: cur, Total: total, Done: done})
	}
	return items
}
