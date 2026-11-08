package kujiequ

// 库街区(Kurobbs) API 客户端: 角色查询, 签到, 小组件

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/url"
	"strconv"
	"strings"
	"time"

	"wwtool/wuwa/req"
)

// ------- API 地址 -------

// kujiequHost 库街区 API 服务器地址
const kujiequHost = "https://api.kurobbs.com"

// apis 库街区 API 地址表
var apis = map[string]string{
	"sign":                kujiequHost + "/encourage/signIn/v2",        // 游戏签到
	"findRoles":           kujiequHost + "/user/role/findRoleList",     // 获取角色列表
	"bbsSign":             kujiequHost + "/user/signIn",                // 社区签到
	"wuwaWidget":          kujiequHost + "/gamer/widget/game3/refresh", // 鸣潮小组件
	"punishWidget":        kujiequHost + "/gamer/widget/game2/refresh", // 战双小组件
	"wuwaResourcePeriod":  kujiequHost + "/aki/resource/period/list",   // 鸣潮资源简报索引
	"wuwaResourceMonth":   kujiequHost + "/aki/resource/month",         // 鸣潮每月资源简报
	"wuwaResourceWeek":    kujiequHost + "/aki/resource/week",          // 鸣潮每周资源简报
	"wuwaResourceVersion": kujiequHost + "/aki/resource/version",       // 鸣潮版本资源简报
}

// ------- 常量 -------

// gameIDs 支持签到的游戏 ID 列表
var gameIDs = []int{2, 3}

// gameNames 游戏 ID 到名称的映射
var gameNames = map[int]string{
	2: "战双",
	3: "鸣潮",
}

// ------- 类型 -------

// Kujiequ 库街区 API 客户端
type Kujiequ struct {
	token   string
	devcode string
	headers map[string]string
}

// NewKujiequ 创建库街区客户端
//
// headers 为附加请求头, 会与默认请求头合并; 传 nil 使用默认请求头
func NewKujiequ(token Token, headers map[string]string) Kujiequ {
	if headers == nil {
		headers = map[string]string{}
	}
	headers["devcode"] = token.Devcode

	k := Kujiequ{token: token.Token, devcode: token.Devcode}
	k.SetHeaders(headers)
	return k
}

// defaultHeaders 返回默认请求头(模拟安卓客户端)
func defaultHeaders() map[string]string {
	return map[string]string{
		"ip":          "192.168.100.133",
		"version":     "2.2.5",
		"versioncode": "2250",
		"distinct_id": "da0b5c51-4627-4ea6-8c54-7ddce5cb6c31",
		"model":       "Redmi K30",
		"user-agent":  "okhttp/3.11.0",
	}
}

// SetHeaders 合并设置请求头(默认请求头优先级最低)
func (k *Kujiequ) SetHeaders(headers map[string]string) {
	if k.headers == nil {
		k.headers = map[string]string{}
	}
	for key, value := range defaultHeaders() {
		k.headers[key] = value
	}
	for key, value := range headers {
		k.headers[key] = value
	}
}

// SetToken 设置 token 与 devcode
func (k *Kujiequ) SetToken(token, devcode string) {
	k.token = token
	k.devcode = devcode
}

// ------- 角色查询 -------

// FindRole 查询指定游戏下当前 token 绑定的有效角色
func (k *Kujiequ) FindRole(gameID int) ([]RoleInfo, error) {
	headers := map[string]any{
		"token":           k.token,
		"osversion":       "Android",
		"devcode":         k.devcode,
		"countrycode":     "CN",
		"ip":              k.headers["ip"],
		"model":           k.headers["model"],
		"source":          "android",
		"lang":            "zh-Hans",
		"version":         k.headers["version"],
		"versioncode":     k.headers["versioncode"],
		"content-type":    "application/x-www-form-urlencoded; charset=utf-8",
		"accept-encoding": "gzip",
		"user-agent":      k.headers["user-agent"],
	}

	body := fmt.Sprintf("gameId=%d", gameID)
	respBody, err := req.Post(apis["findRoles"], headers, strings.NewReader(body))
	if err != nil {
		return nil, err
	}

	var res KujiequResponse[[]RoleInfo]
	if err := json.NewDecoder(bytes.NewReader(respBody)).Decode(&res); err != nil {
		return nil, err
	}
	if !res.Success {
		return nil, fmt.Errorf("请求失败, code: %d, msg: %s", res.Code, res.Msg)
	}

	var roles []RoleInfo
	for _, role := range res.Data {
		role.Token = k.token
		if role.IsValid() {
			roles = append(roles, role)
		}
	}
	return roles, nil
}

// FindAllRoles 查询所有游戏下绑定的角色
//
// 结果带 token 级缓存; forceRefresh 为 true 时忽略缓存重新请求
func (k *Kujiequ) FindAllRoles(forceRefresh ...bool) ([]RoleInfo, error) {
	force := len(forceRefresh) > 0 && forceRefresh[0]
	if roles, ok := GetGlobalRoles(k.token); ok && !force {
		return roles, nil
	}

	var roles []RoleInfo
	for _, gameID := range gameIDs {
		gameRoles, err := k.FindRole(gameID)
		if err != nil {
			slog.Error("查询角色失败", "gameId", gameID, "err", err)
			continue
		}
		roles = append(roles, gameRoles...)
	}
	AddGlobalRoles(k.token, roles)
	return roles, nil
}

// FilterRoles 查询指定游戏的角色(2 战双, 3 鸣潮)
func (k *Kujiequ) FilterRoles(gameID int) []RoleInfo {
	roles, _ := k.FindAllRoles()
	var filtered []RoleInfo
	for _, role := range roles {
		if role.GameID == gameID {
			filtered = append(filtered, role)
		}
	}
	return filtered
}

// ------- 签到 -------

// Sign 角色签到, 返回签到结果消息
func (k *Kujiequ) Sign(role RoleInfo) (string, error) {
	if !role.IsValid() {
		return "", fmt.Errorf("角色信息不完整: %v", role)
	}

	headers := map[string]any{
		"token":              k.token,
		"sec-ch-ua":          `"Not)A;Brand";v="99", "Android WebView";v="127", "Chromium";v="127"`,
		"source":             "android",
		"sec-ch-ua-mobile":   "?1",
		"user-agent":         "Mozilla/5.0 (Linux; Android 12; Redmi k30 Build/UKQ1.210908.001; wv) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/129.0.6668.100 Mobile Safari/537.36 Kuro/2.2.5 KuroGameBox/2.2.5",
		"content-type":       "application/x-www-form-urlencoded",
		"devcode":            "183.17.51.208, Mozilla/5.0 (Linux; Android 12; Redmi k30 Build/UKQ1.210908.001; wv) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/129.0.6668.100 Mobile Safari/537.36 Kuro/2.2.5 KuroGameBox/2.2.5",
		"sec-ch-ua-platform": `"Android"`,
		"origin":             "https://web-static.kurobbs.com",
		"x-requested-with":   "com.kurogame.kjq",
		"accept-language":    "zh-CN,zh;q=0.9,en-US;q=0.8,en;q=0.7",
	}

	payload := url.Values{
		"roleId":   {role.RoleID},
		"serverId": {role.ServerID},
		"gameId":   {strconv.Itoa(role.GameID)},
		"userId":   {role.UserID},
		"reqMonth": {time.Now().Format("01")},
	}

	respBody, err := req.Post(apis["sign"], headers, strings.NewReader(payload.Encode()))
	if err != nil {
		return "", err
	}

	var res KujiequResponse[any]
	if err := json.NewDecoder(bytes.NewReader(respBody)).Decode(&res); err != nil {
		return "", fmt.Errorf("解析响应失败: %w", err)
	}
	return res.Msg, nil
}

// BbsSign 库街区社区签到, 返回签到结果消息
func (k *Kujiequ) BbsSign() (string, error) {
	headers := map[string]any{
		"token":        k.token,
		"osversion":    "Android",
		"devcode":      k.devcode,
		"distinct_id":  k.headers["distinct_id"],
		"countrycode":  "CN",
		"ip":           k.headers["ip"],
		"model":        k.headers["model"],
		"source":       "android",
		"lang":         "zh-Hans",
		"version":      k.headers["version"],
		"versioncode":  k.headers["versioncode"],
		"content-type": "application/x-www-form-urlencoded",
		"user-agent":   k.headers["user-agent"],
	}

	respBody, err := req.Post(apis["bbsSign"], headers, strings.NewReader("gameId=2"))
	if err != nil {
		return "", err
	}

	var res KujiequResponse[any]
	if err := json.NewDecoder(bytes.NewReader(respBody)).Decode(&res); err != nil {
		return "", fmt.Errorf("解析响应失败: %w", err)
	}
	return res.Msg, nil
}

// StartSign 对所有 token 执行角色签到与社区签到, 返回结果汇总文本
func StartSign(tokens []Token, headers map[string]string) string {
	if len(tokens) == 0 {
		return "没有获取到任何token"
	}

	var report strings.Builder
	for _, token := range tokens {
		k := NewKujiequ(token, headers)

		roles, err := k.FindAllRoles()
		if err != nil {
			slog.Error("获取角色信息失败", "err", err)
			report.WriteString("获取角色信息失败: " + err.Error() + "\n")
			continue
		}

		for _, role := range roles {
			slog.Info("开始签到", "gameId", role.GameID, "roleName", role.RoleName)
			result, err := k.Sign(role)
			if err != nil {
				result = err.Error()
			}
			report.WriteString(fmt.Sprintf("%s:%s => %s\n",
				gameNames[role.GameID], role.RoleName, result))
			time.Sleep(time.Millisecond) // 每个角色签到间隔, 防止请求过于频繁
		}

		slog.Info("开始库街区社区签到")
		bbsResult, err := k.BbsSign()
		if err != nil {
			bbsResult = err.Error()
		}
		report.WriteString("库街区签到结果:" + bbsResult + "\n")

		time.Sleep(time.Millisecond) // 每个 token 之间间隔, 防止请求过于频繁
	}
	return report.String()
}
