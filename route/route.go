package route

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	apisix "github.com/edwardpan/apisix_restapi_go"
)

// 路由定义
type Route struct {
	ID              string                 `json:"id,omitempty"`
	Name            string                 `json:"name,omitempty"`
	Desc            string                 `json:"desc,omitempty"`
	URI             string                 `json:"uri,omitempty"`
	Hosts           []string               `json:"hosts,omitempty"`
	Methods         []string               `json:"methods,omitempty"`
	Upstream        *Upstream              `json:"upstream,omitempty"`
	UpstreamID      string                 `json:"upstream_id,omitempty"`
	Plugins         map[string]interface{} `json:"plugins,omitempty"`
	Status          int                    `json:"status,omitempty"`
	ServiceID       string                 `json:"service_id,omitempty"`
	Labels          map[string]string      `json:"labels,omitempty"`
	EnableWebsocket bool                   `json:"enable_websocket,omitempty"`
}

// 上游服务定义（简化版，用于路由内嵌）
type Upstream struct {
	Type    string           `json:"type,omitempty"`
	Nodes   interface{}      `json:"nodes,omitempty"`
	Scheme  string           `json:"scheme,omitempty"`
	Timeout *UpstreamTimeout `json:"timeout,omitempty"`
}

// 上游超时配置
type UpstreamTimeout struct {
	Connect int `json:"connect,omitempty"`
	Send    int `json:"send,omitempty"`
	Read    int `json:"read,omitempty"`
}

// 创建路由
// 文档: https://apisix.apache.org/docs/apisix/admin-api/#route
func Create(ctx context.Context, route Route) (*Route, error) {
	client := apisix.GetClient()
	path := "/apisix/admin/routes"

	if route.ID != "" {
		path = fmt.Sprintf("%s/%s", path, route.ID)
	}

	respBody, err := client.SendRequest(ctx, http.MethodPut, path, route)
	if err != nil {
		return nil, err
	}

	var resp apisix.Response
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if !resp.Success {
		return nil, fmt.Errorf("创建路由失败: %s", resp.Error)
	}

	var createdRoute Route
	nodeData, err := json.Marshal(resp.Node)
	if err != nil {
		return nil, fmt.Errorf("序列化节点数据失败: %w", err)
	}

	if err := json.Unmarshal(nodeData, &createdRoute); err != nil {
		return nil, fmt.Errorf("解析路由数据失败: %w", err)
	}

	return &createdRoute, nil
}

// 获取路由
// 文档: https://apisix.apache.org/docs/apisix/admin-api/#route
func Get(ctx context.Context, id string) (*Route, error) {
	client := apisix.GetClient()
	path := fmt.Sprintf("/apisix/admin/routes/%s", id)

	respBody, err := client.SendRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp apisix.Response
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if resp.Node == nil {
		return nil, fmt.Errorf("路由不存在: %s", id)
	}

	var route Route
	nodeData, err := json.Marshal(resp.Node)
	if err != nil {
		return nil, fmt.Errorf("序列化节点数据失败: %w", err)
	}

	if err := json.Unmarshal(nodeData, &route); err != nil {
		return nil, fmt.Errorf("解析路由数据失败: %w", err)
	}

	return &route, nil
}

// 更新路由
// 文档: https://apisix.apache.org/docs/apisix/admin-api/#route
func Update(ctx context.Context, id string, route Route) (*Route, error) {
	route.ID = id
	return Create(ctx, route)
}

// 删除路由
// 文档: https://apisix.apache.org/docs/apisix/admin-api/#route
func Delete(ctx context.Context, id string) error {
	client := apisix.GetClient()
	path := fmt.Sprintf("/apisix/admin/routes/%s", id)

	respBody, err := client.SendRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return err
	}

	var resp apisix.Response
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return fmt.Errorf("解析响应失败: %w", err)
	}

	if !resp.Success {
		return fmt.Errorf("删除路由失败: %s", resp.Error)
	}

	return nil
}

// 获取所有路由
// 文档: https://apisix.apache.org/docs/apisix/admin-api/#route
func List(ctx context.Context) ([]Route, error) {
	client := apisix.GetClient()
	path := "/apisix/admin/routes"

	respBody, err := client.SendRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp apisix.Response
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if resp.List == nil {
		return []Route{}, nil
	}

	listData, err := json.Marshal(resp.List)
	if err != nil {
		return nil, fmt.Errorf("序列化列表数据失败: %w", err)
	}

	var routes []Route
	if err := json.Unmarshal(listData, &routes); err != nil {
		return nil, fmt.Errorf("解析路由列表失败: %w", err)
	}

	return routes, nil
}
