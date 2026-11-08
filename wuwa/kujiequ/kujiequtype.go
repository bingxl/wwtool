package kujiequ

import (
	"fmt"
	"strings"
	"time"
)

// KujiequResponse 库街区 API 通用响应包装
type KujiequResponse[T any] struct {
	Code    int    `json:"code"`    // 响应码, 200 成功; 202 token 过期
	Msg     string `json:"msg"`     // 提示信息
	Success bool   `json:"success"` // token 有效时才有
	Data    T      `json:"data"`    // 具体返回数据
}

// Token 库街区访问令牌
type Token struct {
	Token   string `json:"token"`
	Devcode string `json:"devcode"`
}

// ------- 小组件数据结构 -------

// WidgetItemData 小组件中的单项数据
//
// 该模式未开放/未解锁时 API 会把这些字段所在的对象返回 null,
// 解码后得到的是零值(Name 为空), 消费方应据此跳过
type WidgetItemData struct {
	Name             string `json:"name"`             // 名称, 如 结晶波片/活跃度
	Img              string `json:"img"`              // 图标链接
	Key              string `json:"key"`              // 单位
	Value            string `json:"value"`            // 值, 如 "奖励进度：暂无数据"
	Status           int    `json:"status"`           // 状态, 0 正常, 非 0 表示暂无数据
	Cur              int    `json:"cur"`              // 当前数量
	Total            int    `json:"total"`            // 最大数量, 0 表示无上限(如等级/积分)
	RefreshTimeStamp int64  `json:"refreshTimeStamp"` // 回满时间戳
	TimePreDesc      string `json:"timePreDesc"`      // 刷新时间的前缀文案, 如 深境区/剩余时间
	ExpireTimeStamp  int64  `json:"expireTimeStamp"`  // 过期时间戳
}

func (w WidgetItemData) String() string {
	refreshTime := time.Unix(w.RefreshTimeStamp, 0).Format("2006-1-2 15")
	return fmt.Sprintf("%s:%d/%d 刷新时间: %s", w.Name, w.Cur, w.Total, refreshTime)
}

// WidgetResponseData 小组件请求返回的数据
type WidgetResponseData struct {
	// 战双与鸣潮共同字段
	GameID     int    `json:"gameId"`     // 游戏 ID
	UserID     int    `json:"userId"`     // 库街区用户 ID
	ServerTime int64  `json:"serverTime"` // 服务器时间戳
	ServerID   string `json:"serverId"`   // 服务器 ID
	ServerName string `json:"serverName"` // 服务器名称
	SignInURL  string `json:"signInUrl"`  // 签到页面链接
	HasSignIn  bool   `json:"hasSignIn"`  // 是否已签到
	SignInTxt  string `json:"signInTxt"`  // 签到提示文本
	RoleID     string `json:"roleId"`     // 角色 ID
	RoleName   string `json:"roleName"`   // 角色名称

	// GameID = 3 鸣潮专有
	//
	// 3.4 版本后接口新增 newTowerData(终焉矩阵) 与 weeklyFrameData(周度游历):
	// 千道门扉的异想的奖励已并入周度游历, weeklyRougeData 仍为兼容旧版本保留
	EnergyData      WidgetItemData   `json:"energyData"`      // 结晶波片
	StoreEnergyData WidgetItemData   `json:"storeEnergyData"` // 结晶单质
	LivenessData    WidgetItemData   `json:"livenessData"`    // 每日活跃
	TowerData       WidgetItemData   `json:"towerData"`       // 深塔
	SlashTowerData  WidgetItemData   `json:"slashTowerData"`  // 海墟
	NewTowerData    WidgetItemData   `json:"newTowerData"`    // 终焉矩阵(3.4 新增)
	WeeklyData      WidgetItemData   `json:"weeklyData"`      // 战歌重奏
	WeeklyFrameData WidgetItemData   `json:"weeklyFrameData"` // 周度游历(3.4 新增)
	WeeklyRougeData WidgetItemData   `json:"weeklyRougeData"` // 千道门扉的异想(旧版, 已并入周度游历)
	BattlePassData  []WidgetItemData `json:"battlePassData"`  // 其他经验数据

	// 接口另有 activityData(活动横幅: 标题/图/结束时间/奖励图标) 与 downloadUrl(游戏下载页),
	// 与角色养成数据无关, 界面没有对应位置, 因此不解析

	// GameID = 2 战双专有
	ActionData          WidgetItemData   `json:"actionData"`          // 血清
	DormData            WidgetItemData   `json:"dormData"`            // 宿舍委托
	ActiveData          WidgetItemData   `json:"activeData"`          // 每日活跃
	BossData            []WidgetItemData `json:"bossData"`            // 副本挑战
	ActionRecoverSwitch any              `json:"actionRecoverSwitch"` // 不常用, 使用 RoleName 替代
}

func (w WidgetResponseData) String() string {
	joinItems := func(items []WidgetItemData) string {
		strs := make([]string, len(items))
		for i, item := range items {
			strs[i] = item.String()
		}
		return strings.Join(strs, "\t")
	}

	switch w.GameID {
	case 2:
		return fmt.Sprintf("战双 %s %s %s %s",
			w.RoleName, w.ActionData, w.DormData, joinItems(w.BossData))
	case 3:
		return fmt.Sprintf("鸣潮 %s %s %s %s %s %s %s %s %s %s %s",
			w.RoleName, w.EnergyData, w.LivenessData, w.TowerData, w.StoreEnergyData,
			w.SlashTowerData, w.NewTowerData, w.WeeklyRougeData, w.WeeklyFrameData, w.WeeklyData,
			joinItems(w.BattlePassData))
	}
	return ""
}

// ------- 角色信息 -------

// RoleInfo 角色信息
type RoleInfo struct {
	Token      string `json:"token"`      // 令牌
	GameID     int    `json:"gameId"`     // 游戏 ID
	RoleID     string `json:"roleId"`     // 角色 ID
	RoleName   string `json:"roleName"`   // 角色名
	UserID     string `json:"userId"`     // 用户 ID
	ServerID   string `json:"serverId"`   // 服务器 ID
	ServerName string `json:"serverName"` // 服务器名
}

// IsValid 检查角色信息是否完整
func (r RoleInfo) IsValid() bool {
	return r.Token != "" &&
		r.GameID != 0 &&
		r.RoleID != "" &&
		r.RoleName != "" &&
		r.UserID != "" &&
		r.ServerID != "" &&
		r.ServerName != ""
}
