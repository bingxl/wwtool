// Package httpx 对 net/http 的薄封装: 统一超时、状态码检查与调试日志。
//
// 不包含任何业务语义, 供领域包注入或直接使用。
package httpx

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"
)

// DefaultTimeout 默认请求超时时间, 避免网络异常时永久阻塞。
const DefaultTimeout = 20 * time.Second

// Client HTTP 请求客户端
type Client struct {
	http *http.Client
}

// NewClient 创建使用指定超时的客户端; timeout <= 0 时使用 DefaultTimeout
func NewClient(timeout time.Duration) *Client {
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	return &Client{http: &http.Client{Timeout: timeout}}
}

// Default 默认客户端(20 秒超时)
var Default = NewClient(DefaultTimeout)

// Request 发送请求并读取完整响应体; 非 2xx 状态码返回错误
func (c *Client) Request(method, rawURL string, header map[string]string, body io.Reader) ([]byte, error) {
	req, err := http.NewRequest(method, rawURL, body)
	if err != nil {
		return nil, fmt.Errorf("创建 HTTP 请求失败: %w", err)
	}
	for key, value := range header {
		req.Header.Set(key, value)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	payload, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取 HTTP 响应失败: %w", err)
	}
	slog.Debug("HTTP 响应", "method", method, "url", rawURL, "status", resp.StatusCode)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP 状态码异常: %d", resp.StatusCode)
	}
	return payload, nil
}

// Get 发送 GET 请求
func (c *Client) Get(rawURL string, header map[string]string, body io.Reader) ([]byte, error) {
	return c.Request(http.MethodGet, rawURL, header, body)
}

// Post 发送 POST 请求
func (c *Client) Post(rawURL string, header map[string]string, body io.Reader) ([]byte, error) {
	return c.Request(http.MethodPost, rawURL, header, body)
}

// Get 使用默认客户端发送 GET 请求
func Get(rawURL string, header map[string]string, body io.Reader) ([]byte, error) {
	return Default.Get(rawURL, header, body)
}

// Post 使用默认客户端发送 POST 请求
func Post(rawURL string, header map[string]string, body io.Reader) ([]byte, error) {
	return Default.Post(rawURL, header, body)
}
