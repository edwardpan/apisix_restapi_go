package apisix

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// APISIX客户端配置
type Config struct {
	BaseURL  string // APISIX Admin API的基础URL，例如：http://apisix:9080
	Username string // 用户名
	APIKey   string // API密钥
}

// APISIX客户端
type Client struct {
	config     Config
	httpClient *http.Client
}

// 全局APISIX客户端实例
var globalClient *Client

// 初始化APISIX客户端
// 文档: https://apisix.apache.org/docs/apisix/admin-api/
func InitClient(config Config) *Client {
	if globalClient != nil {
		return globalClient
	}

	globalClient = &Client{
		config: config,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}

	return globalClient
}

// 获取全局APISIX客户端实例
func GetClient() *Client {
	if globalClient == nil {
		panic("APISIX客户端尚未初始化，请先调用InitClient")
	}
	return globalClient
}

// 发送HTTP请求到APISIX Admin API
func (c *Client) SendRequest(ctx context.Context, method, path string, body interface{}) ([]byte, error) {
	url := fmt.Sprintf("%s%s", c.config.BaseURL, path)

	var reqBody io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("序列化请求体失败: %w", err)
		}
		reqBody = bytes.NewBuffer(jsonData)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, reqBody)
	if err != nil {
		return nil, fmt.Errorf("创建HTTP请求失败: %w", err)
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-KEY", c.config.APIKey)

	// 发送请求
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("发送HTTP请求失败: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应体
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应体失败: %w", err)
	}

	// 检查响应状态码
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("API请求失败，状态码: %d，响应: %s", resp.StatusCode, string(respBody))
	}

	return respBody, nil
}

// 通用响应结构
type Response struct {
	Action  string      `json:"action,omitempty"`
	Node    interface{} `json:"node,omitempty"`
	List    interface{} `json:"list,omitempty"`
	Total   int         `json:"total,omitempty"`
	Success bool        `json:"success,omitempty"`
	Error   string      `json:"error,omitempty"`
}
