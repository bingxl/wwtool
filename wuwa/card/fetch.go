package card

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"strconv"
	"time"
)

// Client 抽卡记录获取客户端
type Client struct {
	dataDir string
	http    *http.Client
	urlFor  func(playerID string) (string, error)
}

// NewClient 创建使用默认 HTTP 设置的客户端
func NewClient(dataDir string) *Client {
	return NewClientWithHTTP(dataDir, &http.Client{Timeout: 15 * time.Second}, RequestURLByPlayerID)
}

// NewClientWithHTTP 使用自定义 HTTP 客户端与地址解析函数创建客户端(便于测试)
func NewClientWithHTTP(dataDir string, hc *http.Client, urlFor func(string) (string, error)) *Client {
	if hc == nil {
		hc = &http.Client{Timeout: 15 * time.Second}
	}
	if urlFor == nil {
		urlFor = RequestURLByPlayerID
	}
	return &Client{dataDir: dataDir, http: hc, urlFor: urlFor}
}

// Fetch 拉取全部卡池的最新记录, 与本地记录合并后保存
//
// 返回账号 ID; 网络或解析失败时返回错误, 已成功获取到的卡池不会覆盖本地数据
func (c *Client) Fetch(p RecordParams) (string, error) {
	requestURL, err := c.urlFor(p.PlayerID)
	if err != nil {
		return "", err
	}
	local, err := LoadPool(c.dataDir, p.PlayerID)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, ErrNoData) {
			slog.Warn("加载本地抽卡记录失败, 将重建", "playerID", p.PlayerID, "err", err)
		}
		local = CardPoolData{}
	}

	for i, name := range cardPoolNames {
		params := p
		params.CardPoolType = strconv.Itoa(i + 1)
		body, err := json.Marshal(params)
		if err != nil {
			return "", err
		}
		resp, err := c.http.Post(requestURL, "application/json", bytes.NewReader(body))
		if err != nil {
			return "", fmt.Errorf("查询 %s 失败: %w", name, err)
		}
		var result struct {
			Code int        `json:"code"`
			Data []CardInfo `json:"data"`
			Msg  string     `json:"msg"`
		}
		decodeErr := json.NewDecoder(resp.Body).Decode(&result)
		resp.Body.Close()
		if decodeErr != nil {
			return "", fmt.Errorf("解析 %s 响应失败: %w", name, decodeErr)
		}
		if resp.StatusCode != http.StatusOK || result.Code != 0 {
			slog.Warn("查询卡池返回错误", "pool", name, "status", resp.StatusCode, "code", result.Code, "msg", result.Msg)
			continue
		}
		local[name] = MergeCards(local[name], result.Data)
	}

	if err := SavePool(c.dataDir, p.PlayerID, local); err != nil {
		return "", fmt.Errorf("保存抽卡记录失败: %w", err)
	}
	if err := SaveParams(c.dataDir, p.PlayerID, p); err != nil {
		return "", fmt.Errorf("保存抽卡参数失败: %w", err)
	}
	return p.PlayerID, nil
}
