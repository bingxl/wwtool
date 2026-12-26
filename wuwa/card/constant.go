package card

import "wwtool/i18n"

// T 翻译函数
var T = i18n.T

// 抽卡记录请求地址
const (
	// RecordRequestURLCN 国服抽卡记录请求地址
	RecordRequestURLCN = "https://gmserver-api.aki-game2.com/gacha/record/query"
	// RecordRequestURLGlobal 国际服抽卡记录请求地址
	RecordRequestURLGlobal = "https://gmserver-api.aki-game2.net/gacha/record/query"
)

// 卡池名称列表(与游戏日志、pool.json 中的键保持一致)
//
// 下标 i 对应请求参数 cardPoolType = i+1, 与参考项目一致(1..13)
var cardPoolNames = []string{
	"角色活动唤取",
	"武器活动唤取",
	"角色常驻唤取",
	"武器常驻唤取",
	"新手唤取",
	"新手自选唤取",
	"新手自选唤取（感恩定向唤取）",
	"角色新旅唤取",
	"武器新旅唤取",
	"角色联动唤取",
	"武器联动唤取",
	"角色忆旅唤取",
	"武器忆旅唤取",
}

// BaseSSRIDs 常驻五星(角色与武器)资源 ID 列表
//
// 用于判定一次五星是否为限定 UP; 与参考项目 ui.analysis.base_role 一致
var BaseSSRIDs = map[string]bool{
	"1104":     true,
	"1203":     true,
	"1301":     true,
	"1503":     true,
	"1405":     true,
	"21010015": true,
	"21020015": true,
	"21030015": true,
	"21040015": true,
	"21050015": true,
	"21050045": true,
	"21030045": true,
	"21010045": true,
	"21020045": true,
	"21040045": true,
}

// PoolNames 返回有序的卡池名称列表(即 cardPoolType 1..len 对应的名字)
func PoolNames() []string {
	out := make([]string, len(cardPoolNames))
	copy(out, cardPoolNames)
	return out
}

// poolLabels 卡池展示名翻译表(值用字面量调用 T, 便于 gotext 提取)
var poolLabels = map[string]string{
	"角色活动唤取":         T("角色活动唤取"),
	"武器活动唤取":         T("武器活动唤取"),
	"角色常驻唤取":         T("角色常驻唤取"),
	"武器常驻唤取":         T("武器常驻唤取"),
	"新手唤取":           T("新手唤取"),
	"新手自选唤取":         T("新手自选唤取"),
	"新手自选唤取（感恩定向唤取）": T("新手自选唤取（感恩定向唤取）"),
	"角色新旅唤取":         T("角色新旅唤取"),
	"武器新旅唤取":         T("武器新旅唤取"),
	"角色联动唤取":         T("角色联动唤取"),
	"武器联动唤取":         T("武器联动唤取"),
	"角色忆旅唤取":         T("角色忆旅唤取"),
	"武器忆旅唤取":         T("武器忆旅唤取"),
}

// PoolLabel 返回卡池的展示名; 存储键始终使用规范的中文名
func PoolLabel(name string) string {
	if label, ok := poolLabels[name]; ok {
		return label
	}
	return name
}

// IsFeaturedSSR 判断一条五星是否为限定 UP
func IsFeaturedSSR(resourceID string) bool {
	return !BaseSSRIDs[resourceID]
}

// RequestURLByPlayerID 根据账号 ID 首字符确定请求地址
//
// 1 开头为国服, 其余(6/7/8/9)为国际服
func RequestURLByPlayerID(playerID string) (string, error) {
	if playerID == "" {
		return "", ErrEmptyPlayerID
	}
	if playerID[0] == '1' {
		return RecordRequestURLCN, nil
	}
	return RecordRequestURLGlobal, nil
}
