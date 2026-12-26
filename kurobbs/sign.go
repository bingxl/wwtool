package kurobbs

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Sign 角色签到, 返回签到结果消息
func (k *Client) Sign(role RoleInfo) (string, error) {
	if !role.IsValid() {
		return "", fmt.Errorf("角色信息不完整: %v", role)
	}

	headers := map[string]string{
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

	respBody, err := k.http.Post(apis["sign"], headers, strings.NewReader(payload.Encode()))
	if err != nil {
		return "", err
	}

	var res Response[any]
	if err := json.NewDecoder(bytes.NewReader(respBody)).Decode(&res); err != nil {
		return "", fmt.Errorf("解析响应失败: %w", err)
	}
	return res.Msg, nil
}

// BbsSign 库街区社区签到, 返回签到结果消息
func (k *Client) BbsSign() (string, error) {
	headers := map[string]string{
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

	respBody, err := k.http.Post(apis["bbsSign"], headers, strings.NewReader("gameId=2"))
	if err != nil {
		return "", err
	}

	var res Response[any]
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
		client := NewClient(token, headers)

		roles, err := client.FindAllRoles()
		if err != nil {
			slog.Error("获取角色信息失败", "err", err)
			report.WriteString("获取角色信息失败: " + err.Error() + "\n")
			continue
		}

		for _, role := range roles {
			slog.Info("开始签到", "gameId", role.GameID, "roleName", role.RoleName)
			result, err := client.Sign(role)
			if err != nil {
				result = err.Error()
			}
			report.WriteString(fmt.Sprintf("%s:%s => %s\n",
				gameNames[role.GameID], role.RoleName, result))
			time.Sleep(time.Millisecond) // 每个角色签到间隔, 防止请求过于频繁
		}

		slog.Info("开始库街区社区签到")
		bbsResult, err := client.BbsSign()
		if err != nil {
			bbsResult = err.Error()
		}
		report.WriteString("库街区签到结果:" + bbsResult + "\n")

		time.Sleep(time.Millisecond) // 每个 token 之间间隔, 防止请求过于频繁
	}
	return report.String()
}
