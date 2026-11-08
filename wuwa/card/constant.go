package card

import "wwtool/i18n"

// T 翻译函数
var T = i18n.T

// 抽卡记录请求地址
var (
	// RECORD_REQUEST_URL_CN 国服抽卡记录请求地址
	RECORD_REQUEST_URL_CN = "https://gmserver-api.aki-game2.com/gacha/record/query"
	// RECORD_REQUEST_URL_OVERSEA 国际服抽卡记录请求地址
	RECORD_REQUEST_URL_OVERSEA = "https://gmserver-api.aki-game2.net/gacha/record/"
)

// CARD_TYPE 卡池类型表: key 为请求参数值, value 为卡池类型名称(用于存储)
var CARD_TYPE = map[int]string{
	1: T("角色活动唤取"),
	2: T("武器活动唤取"),
	3: T("角色常驻唤取"),
	4: T("武器常驻唤取"),
	5: T("新手唤取"),
	6: T("新手自选唤取"),
	7: T("新手自选唤取（感恩定向唤取）"),
	8: T("角色新旅唤取"),
	9: T("武器新旅唤取"),
}
