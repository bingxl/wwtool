package kujiequ

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/url"
	"slices"

	"wwtool/wuwa/req"
)

// widgetRequestHeaders 返回小组件请求头(模拟安卓客户端)
func widgetRequestHeaders(token string) map[string]any {
	return map[string]any{
		"token":              token,
		"source":             "android",
		"sec-ch-ua-mobile":   "?1",
		"sec-ch-ua-platform": `"Android"`,
		"user-agent":         "Mozilla/5.0 (Linux; Android 14; 23127PN0CC Build/UKQ1.230804.001; wv) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/127.0.6533.2 Mobile Safari/537.36 Kuro/2.2.0 KuroGameBox/2.2.0",
		"content-type":       "application/x-www-form-urlencoded",
		"devcode":            "61.178.245.214, Mozilla/5.0 (Linux; Android 14; 23127PN0CC Build/UKQ1.230804.001; wv) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/127.0.6533.2 Mobile Safari/537.36 Kuro/2.2.0 KuroGameBox/2.2.0",
		"origin":             "https://web-static.kurobbs.com",
		"accept-language":    "zh-CN,zh;q=0.9,en-US;q=0.8,en;q=0.7",
	}
}

// widgetAPIs 游戏 ID 到小组件 API 的映射
var widgetAPIs = map[int]string{
	2: apis["punishWidget"],
	3: apis["wuwaWidget"],
}

// GetWidget 获取指定角色的小组件数据
func (k *Kujiequ) GetWidget(role RoleInfo) (WidgetResponseData, error) {
	api, ok := widgetAPIs[role.GameID]
	if !ok {
		return WidgetResponseData{}, fmt.Errorf("不支持的游戏 ID: %d", role.GameID)
	}

	payload := url.Values{
		"gameId":   {fmt.Sprintf("%d", role.GameID)},
		"roleId":   {role.RoleID},
		"serverId": {role.ServerID},
		"type":     {"2"},
		"sizeType": {"1"},
	}

	headers := widgetRequestHeaders(k.token)
	body, err := req.Post(api, headers, bytes.NewBufferString(payload.Encode()))
	if err != nil {
		return WidgetResponseData{}, fmt.Errorf("获取小组件失败 角色名:%s, err: %w", role.RoleName, err)
	}

	var res KujiequResponse[WidgetResponseData]
	if err := json.NewDecoder(bytes.NewReader(body)).Decode(&res); err != nil {
		return WidgetResponseData{}, err
	}
	return res.Data, nil
}

// GetAllWidgets 并发获取所有角色的小组件数据, 按游戏 ID 排序
func (k *Kujiequ) GetAllWidgets() ([]WidgetResponseData, error) {
	roles, err := k.FindAllRoles()
	if err != nil {
		return nil, fmt.Errorf("获取角色失败: %w", err)
	}

	type result struct {
		widget WidgetResponseData
		err    error
	}
	results := make(chan result, len(roles))

	for _, role := range roles {
		go func() {
			widget, err := k.GetWidget(role)
			if err != nil {
				slog.Error("获取小组件失败", "角色名", role.RoleName, "err", err)
			}
			results <- result{widget: widget, err: err}
		}()
	}

	var widgets []WidgetResponseData
	for range roles {
		r := <-results
		if r.err == nil && r.widget.RoleID != "" {
			widgets = append(widgets, r.widget)
		}
	}

	slices.SortFunc(widgets, func(a, b WidgetResponseData) int {
		return a.GameID - b.GameID
	})
	return widgets, nil
}
