package service

import (
	"encoding/json"
	"testing"

	"wwtool/wuwa/kujiequ"
)

// TestWidgetItemsWuwa 鸣潮(游戏 3)应挑选鸣潮专有的数据项
func TestWidgetItemsWuwa(t *testing.T) {
	w := kujiequ.WidgetResponseData{
		GameID:          gameIDWutheringWaves,
		ServerName:      "鸣潮",
		RoleName:        "可乐",
		HasSignIn:       true,
		EnergyData:      kujiequ.WidgetItemData{Name: "结晶波片", Cur: 66, Total: 240},
		LivenessData:    kujiequ.WidgetItemData{Name: "活跃度", Cur: 100, Total: 100},
		StoreEnergyData: kujiequ.WidgetItemData{Name: "结晶单质", Cur: 345, Total: 480},
		TowerData:       kujiequ.WidgetItemData{Name: "逆境深塔·深境区", Cur: 12, Total: 36},
		SlashTowerData:  kujiequ.WidgetItemData{Name: "冥歌海墟·禁忌海域", Cur: 0, Total: 0},
		NewTowerData:    kujiequ.WidgetItemData{Name: "终焉矩阵-奇点扩张", Cur: 40490, Total: 0},
		WeeklyData:      kujiequ.WidgetItemData{Name: "战歌重奏", Cur: 1, Total: 3},
		WeeklyFrameData: kujiequ.WidgetItemData{Name: "周度游历", Cur: 6000, Total: 6000},
		// 3.4 起千道门扉的异想并入周度游历, 有周度游历时不再单独展示
		WeeklyRougeData: kujiequ.WidgetItemData{Name: "千道门扉的异想", Cur: 0, Total: 6000},
		BattlePassData: []kujiequ.WidgetItemData{
			{Name: "电台等级", Cur: 20, Total: 0},
		},
	}

	view := newWidgetView(w)
	if view.ServerName != "鸣潮" || view.RoleName != "可乐" || !view.HasSignIn {
		t.Fatalf("视图基础字段不正确: %+v", view)
	}

	wantNames := []string{
		"结晶波片", "活跃度", "结晶单质", "深塔", "海墟",
		"终焉矩阵", "战歌重奏", "周度游历", "电台等级",
	}
	if len(view.Items) != len(wantNames) {
		t.Fatalf("鸣潮应有 %d 个数据项, got %d: %+v", len(wantNames), len(view.Items), view.Items)
	}
	for i, want := range wantNames {
		if view.Items[i].Name != want {
			t.Fatalf("第 %d 项应为 %q, got %q", i+1, want, view.Items[i].Name)
		}
	}

	// 终焉矩阵没有上限, total 应为 0(界面据此只显示当前值)
	if item := view.Items[5]; item.Cur != 40490 || item.Total != 0 {
		t.Fatalf("终焉矩阵 应为 40490 且无上限, got %d/%d", item.Cur, item.Total)
	}
}

// TestWidgetItemsWeeklyFrameFallback 老版本没有周度游历时, 退回展示千道门扉的异想
func TestWidgetItemsWeeklyFrameFallback(t *testing.T) {
	w := kujiequ.WidgetResponseData{
		GameID:          gameIDWutheringWaves,
		WeeklyRougeData: kujiequ.WidgetItemData{Name: "千道门扉的异想", Cur: 6000, Total: 6000},
	}
	items := newWidgetView(w).Items
	if len(items) != 1 {
		t.Fatalf("应只有 1 个数据项, got %d", len(items))
	}
	if items[0].Name != "千道门扉" || items[0].Cur != 6000 {
		t.Fatalf("应展示千道门扉 6000/6000, got %+v", items[0])
	}
}

// TestWidgetItemsSkipEmpty 玩法未开放时接口返回 null(解码成零值), 不应出现在视图里
func TestWidgetItemsSkipEmpty(t *testing.T) {
	w := kujiequ.WidgetResponseData{
		GameID:     gameIDWutheringWaves,
		EnergyData: kujiequ.WidgetItemData{Name: "结晶波片", Cur: 66, Total: 240},
		// NewTowerData / TowerData 等未开放, 保持零值
	}
	items := newWidgetView(w).Items
	if len(items) != 1 || items[0].Name != "结晶波片" {
		t.Fatalf("未开放的数据项应被跳过, got %+v", items)
	}
}

// TestWidgetItemsCountdown 战歌重奏的 cur 本身就是剩余次数, 不做取反换算
func TestWidgetItemsCountdown(t *testing.T) {
	w := kujiequ.WidgetResponseData{
		GameID:     gameIDWutheringWaves,
		WeeklyData: kujiequ.WidgetItemData{Name: "战歌重奏", Cur: 2, Total: 3},
	}
	items := newWidgetView(w).Items
	if len(items) != 1 {
		t.Fatalf("应只有战歌重奏 1 项, got %d", len(items))
	}
	weekly := items[0]
	if weekly.Cur != 2 || weekly.Total != 3 {
		t.Fatalf("战歌重奏 应原样显示剩余 2/3, got %d/%d", weekly.Cur, weekly.Total)
	}
}

// TestWidgetItemDone 达标判定: 进度项满上限、"剩余次数"式项归零都算达标
func TestWidgetItemDone(t *testing.T) {
	w := kujiequ.WidgetResponseData{
		GameID:          gameIDWutheringWaves,
		EnergyData:      kujiequ.WidgetItemData{Name: "结晶波片", Cur: 66, Total: 240},
		LivenessData:    kujiequ.WidgetItemData{Name: "活跃度", Cur: 100, Total: 100},
		WeeklyData:      kujiequ.WidgetItemData{Name: "战歌重奏", Cur: 0, Total: 3},
		WeeklyFrameData: kujiequ.WidgetItemData{Name: "周度游历", Cur: 6000, Total: 6000},
		NewTowerData:    kujiequ.WidgetItemData{Name: "终焉矩阵-奇点扩张", Cur: 40490, Total: 0},
		BattlePassData: []kujiequ.WidgetItemData{
			{Name: "电台等级", Cur: 70, Total: 0},
		},
	}

	byName := map[string]WidgetItemView{}
	for _, item := range newWidgetView(w).Items {
		byName[item.Name] = item
	}

	// 未满的不算达标
	if byName["结晶波片"].Done {
		t.Error("结晶波片 66/240 不应算达标")
	}
	if byName["终焉矩阵"].Done {
		t.Error("终焉矩阵 无上限, 不应算达标")
	}
	// 满上限的算达标
	if !byName["活跃度"].Done || !byName["周度游历"].Done {
		t.Errorf("活跃度/周度游历 已满, 应算达标: %+v", byName)
	}
	// 战歌重奏: API 返回 0 表示剩余 0 次, 即本周已全部完成
	weekly := byName["战歌重奏"]
	if weekly.Cur != 0 || !weekly.Done {
		t.Errorf("战歌重奏 API 返回 0 应为已完成, got %+v", weekly)
	}
	// 电台等级接口不给上限, 业务侧按满级 70 补, 70 级即满
	level := byName["电台等级"]
	if level.Total != 70 || !level.Done {
		t.Errorf("电台等级 70 级应为 70/70 且达标, got %+v", level)
	}
}

// TestWidgetItemDoneCountdownNotFinished 战歌重奏还有剩余次数时不算完成
func TestWidgetItemDoneCountdownNotFinished(t *testing.T) {
	w := kujiequ.WidgetResponseData{
		GameID:     gameIDWutheringWaves,
		WeeklyData: kujiequ.WidgetItemData{Name: "战歌重奏", Cur: 2, Total: 3},
	}
	items := newWidgetView(w).Items
	if len(items) != 1 {
		t.Fatalf("应只有战歌重奏 1 项, got %+v", items)
	}
	if items[0].Done {
		t.Errorf("还剩 2 次不应算完成, got %+v", items[0])
	}
}

// TestWidgetItemResource 结晶波片/结晶单质是资源存量项, 配色语义与进度项相反
func TestWidgetItemResource(t *testing.T) {
	w := kujiequ.WidgetResponseData{
		GameID:          gameIDWutheringWaves,
		EnergyData:      kujiequ.WidgetItemData{Name: "结晶波片", Cur: 66, Total: 240},
		StoreEnergyData: kujiequ.WidgetItemData{Name: "结晶单质", Cur: 480, Total: 480},
		LivenessData:    kujiequ.WidgetItemData{Name: "活跃度", Cur: 100, Total: 100},
	}

	byName := map[string]WidgetItemView{}
	for _, item := range newWidgetView(w).Items {
		byName[item.Name] = item
	}

	// 未满的资源项: 正常状态(界面用绿色)
	if item := byName["结晶波片"]; !item.Resource || item.Done {
		t.Errorf("结晶波片 66/240 应为资源项且未满, got %+v", item)
	}
	// 满了的资源项: 数值上 Done=true, 但配合 Resource 界面会标黄提醒溢出
	if item := byName["结晶单质"]; !item.Resource || !item.Done {
		t.Errorf("结晶单质 480/480 应为资源项且已满, got %+v", item)
	}
	// 进度项不应带资源标记
	if byName["活跃度"].Resource {
		t.Error("活跃度 是进度项, 不应标记为资源项")
	}
}

// TestWidgetJSONDecode 3.4 版本接口的新字段能正确解析并进入视图
//
// 采样自真实响应(https://api.kurobbs.com/gamer/widget/game3/refresh)
func TestWidgetJSONDecode(t *testing.T) {
	const payload = `{"data":{"gameId":3,"serverId":"s1","serverName":"鸣潮","hasSignIn":true,
		"roleId":"101959760","roleName":"bing",
		"energyData":{"name":"结晶波片","cur":70,"total":240,"refreshTimeStamp":1794199889},
		"towerData":{"name":"逆境深塔·深境区","cur":36,"total":36,"timePreDesc":"深境区"},
		"newTowerData":{"name":"终焉矩阵-奇点扩张","cur":40490,"total":0,"status":0,"timePreDesc":"剩余时间"},
		"weeklyData":{"name":"战歌重奏","cur":0,"total":3},
		"weeklyFrameData":{"name":"周度游历","cur":6000,"total":6000},
		"weeklyRougeData":{"name":"千道门扉的异想","cur":0,"total":6000}}}`

	var res kujiequ.KujiequResponse[kujiequ.WidgetResponseData]
	if err := json.Unmarshal([]byte(payload), &res); err != nil {
		t.Fatalf("解析响应失败: %v", err)
	}
	view := newWidgetView(res.Data)

	wantNames := []string{"结晶波片", "深塔", "终焉矩阵", "战歌重奏", "周度游历"}
	if len(view.Items) != len(wantNames) {
		t.Fatalf("应有 %d 个数据项, got %+v", len(wantNames), view.Items)
	}
	for i, want := range wantNames {
		if view.Items[i].Name != want {
			t.Fatalf("第 %d 项应为 %q, got %q", i+1, want, view.Items[i].Name)
		}
	}
	// 战歌重奏: cur 就是剩余次数, 0 表示本周已全部完成
	if weekly := view.Items[3]; weekly.Cur != 0 || weekly.Total != 3 || !weekly.Done {
		t.Fatalf("战歌重奏 应为 0/3 且已完成, got %+v", weekly)
	}
	// 终焉矩阵的 timePreDesc 不影响数值
	if newTower := view.Items[2]; newTower.Cur != 40490 || newTower.Total != 0 {
		t.Fatalf("终焉矩阵 应为 40490/无上限, got %d/%d", newTower.Cur, newTower.Total)
	}
}

// TestWidgetItemsPunishingGrayRaven 战双(游戏 2)应挑选战双专有的数据项
func TestWidgetItemsPunishingGrayRaven(t *testing.T) {
	w := kujiequ.WidgetResponseData{
		GameID:     gameIDPunishingGrayRaven,
		ActionData: kujiequ.WidgetItemData{Name: "血清", Cur: 30, Total: 120},
		DormData:   kujiequ.WidgetItemData{Name: "委托情况", Cur: 2, Total: 4},
		// 战双的每日活跃 name 为 null, 名字在 key 上
		ActiveData: kujiequ.WidgetItemData{Key: "每日活跃", Cur: 40, Total: 100},
		BossData: []kujiequ.WidgetItemData{
			{Name: "副本挑战", Cur: 1, Total: 3},
		},
		// 鸣潮专有的字段不应出现在战双的视图里
		EnergyData: kujiequ.WidgetItemData{Name: "结晶波片", Cur: 66, Total: 240},
	}

	items := newWidgetView(w).Items
	if len(items) != 4 {
		t.Fatalf("战双应有 4 个数据项, got %+v", items)
	}
	if items[2].Name != "每日活跃" || items[2].Cur != 40 {
		t.Fatalf("name 为 null 时应用 key 兜底, got %+v", items[2])
	}
	for _, item := range items {
		if item.Name == "结晶波片" {
			t.Fatal("战双视图不应包含鸣潮专有的结晶波片")
		}
	}
}

// TestWidgetItemsUnknownGame 未知游戏 ID 不应展示任何数据项
func TestWidgetItemsUnknownGame(t *testing.T) {
	w := kujiequ.WidgetResponseData{
		GameID:     99,
		ActionData: kujiequ.WidgetItemData{Name: "血清", Cur: 30, Total: 120},
		EnergyData: kujiequ.WidgetItemData{Name: "结晶波片", Cur: 66, Total: 240},
	}
	if items := newWidgetView(w).Items; len(items) != 0 {
		t.Fatalf("未知游戏应无数据项, got %d", len(items))
	}
}
