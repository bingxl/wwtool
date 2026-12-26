// Package kurobbs 库街区(Kurobbs) API 客户端: 角色查询、签到与小组件。
//
// 同时支持战双(gameID=2)与鸣潮(gameID=3), 与具体游戏领域解耦。
package kurobbs

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"

	"wwtool/httpx"
)

// kujiequHost 库街区 API 服务器地址
const kujiequHost = "https://api.kurobbs.com"

// apis 库街区 API 地址表
var apis = map[string]string{
	"sign":         kujiequHost + "/encourage/signIn/v2",        // 游戏签到
	"findRoles":    kujiequHost + "/user/role/findRoleList",     // 获取角色列表
	"bbsSign":      kujiequHost + "/user/signIn",                // 社区签到
	"wuwaWidget":   kujiequHost + "/gamer/widget/game3/refresh", // 鸣潮小组件
	"punishWidget": kujiequHost + "/gamer/widget/game2/refresh", // 战双小组件
}

// gameIDs 支持签到的游戏 ID 列表
var gameIDs = []int{2, 3}

// gameNames 游戏 ID 到名称的映射
var gameNames = map[int]string{
	2: "战双",
	3: "鸣潮",
}

// Client 库街区 API 客户端
type Client struct {
	token   string
	devcode string
	headers map[string]string
	http    *httpx.Client
}

// NewClient 创建库街区客户端
//
// headers 为附加请求头, 会与默认请求头合并; 传 nil 使用默认请求头。
// 不会修改调用方传入的 map。
func NewClient(token Token, headers map[string]string) *Client {
	return &Client{
		token:   token.Token,
		devcode: token.Devcode,
		headers: mergeHeaders(defaultHeaders(), headers),
		http:    httpx.Default,
	}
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

// mergeHeaders 合并默认请求头与附加请求头(后者优先)
func mergeHeaders(base, extra map[string]string) map[string]string {
	merged := make(map[string]string, len(base)+len(extra))
	for key, value := range base {
		merged[key] = value
	}
	for key, value := range extra {
		merged[key] = value
	}
	return merged
}

// ------- 角色查询 -------

// FindRole 查询指定游戏下当前 token 绑定的有效角色
func (k *Client) FindRole(gameID int) ([]RoleInfo, error) {
	headers := map[string]string{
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
	respBody, err := k.http.Post(apis["findRoles"], headers, strings.NewReader(body))
	if err != nil {
		return nil, err
	}

	var res Response[[]RoleInfo]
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
func (k *Client) FindAllRoles() ([]RoleInfo, error) {
	var roles []RoleInfo
	for _, gameID := range gameIDs {
		gameRoles, err := k.FindRole(gameID)
		if err != nil {
			slog.Error("查询角色失败", "gameId", gameID, "err", err)
			continue
		}
		roles = append(roles, gameRoles...)
	}
	return roles, nil
}
