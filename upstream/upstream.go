package upstream

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	apisix "github.com/edwardpan/apisix_restapi_go"
)

// 上游服务定义
type Upstream struct {
	ID           string            `json:"id,omitempty"`
	Name         string            `json:"name,omitempty"`
	Desc         string            `json:"desc,omitempty"`
	Type         string            `json:"type,omitempty"` // roundrobin, chash等
	Nodes        interface{}       `json:"nodes,omitempty"`
	Scheme       string            `json:"scheme,omitempty"` // http, https, grpc等
	Timeout      *Timeout          `json:"timeout,omitempty"`
	Retries      int               `json:"retries,omitempty"`
	Labels       map[string]string `json:"labels,omitempty"`
	PassHost     string            `json:"pass_host,omitempty"`
	UpstreamHost string            `json:"upstream_host,omitempty"`
}

// 超时配置
type Timeout struct {
	Connect int `json:"connect,omitempty"`
	Send    int `json:"send,omitempty"`
	Read    int `json:"read,omitempty"`
}

// 创建上游服务
// 文档: https://apisix.apache.org/docs/apisix/admin-api/#upstream
func Create(ctx context.Context, upstream Upstream) (*Upstream, error) {
	client := apisix.GetClient()
	path := "/apisix/admin/upstreams"

	if upstream.ID != "" {
		path = fmt.Sprintf("%s/%s", path, upstream.ID)
	}

	respBody, err := client.SendRequest(ctx, http.MethodPut, path, upstream)
	if err != nil {
		return nil, err
	}

	var resp apisix.Response
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if !resp.Success {
		return nil, fmt.Errorf("创建上游服务失败: %s", resp.Error)
	}

	var createdUpstream Upstream
	nodeData, err := json.Marshal(resp.Node)
	if err != nil {
		return nil, fmt.Errorf("序列化节点数据失败: %w", err)
	}

	if err := json.Unmarshal(nodeData, &createdUpstream); err != nil {
		return nil, fmt.Errorf("解析上游服务数据失败: %w", err)
	}

	return &createdUpstream, nil
}

// 获取上游服务
// 文档: https://apisix.apache.org/docs/apisix/admin-api/#upstream
func Get(ctx context.Context, id string) (*Upstream, error) {
	client := apisix.GetClient()
	path := fmt.Sprintf("/apisix/admin/upstreams/%s", id)

	respBody, err := client.SendRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp apisix.Response
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if resp.Node == nil {
		return nil, fmt.Errorf("上游服务不存在: %s", id)
	}

	var upstream Upstream
	nodeData, err := json.Marshal(resp.Node)
	if err != nil {
		return nil, fmt.Errorf("序列化节点数据失败: %w", err)
	}

	if err := json.Unmarshal(nodeData, &upstream); err != nil {
		return nil, fmt.Errorf("解析上游服务数据失败: %w", err)
	}

	return &upstream, nil
}

// 更新上游服务
// 文档: https://apisix.apache.org/docs/apisix/admin-api/#upstream
func Update(ctx context.Context, id string, upstream Upstream) (*Upstream, error) {
	upstream.ID = id
	return Create(ctx, upstream)
}

// 删除上游服务
// 文档: https://apisix.apache.org/docs/apisix/admin-api/#upstream
func Delete(ctx context.Context, id string) error {
	client := apisix.GetClient()
	path := fmt.Sprintf("/apisix/admin/upstreams/%s", id)

	respBody, err := client.SendRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return err
	}

	var resp apisix.Response
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return fmt.Errorf("解析响应失败: %w", err)
	}

	if !resp.Success {
		return fmt.Errorf("删除上游服务失败: %s", resp.Error)
	}

	return nil
}

// 获取所有上游服务
// 文档: https://apisix.apache.org/docs/apisix/admin-api/#upstream
func List(ctx context.Context) ([]Upstream, error) {
	client := apisix.GetClient()
	path := "/apisix/admin/upstreams"

	respBody, err := client.SendRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp apisix.Response
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if resp.List == nil {
		return []Upstream{}, nil
	}

	listData, err := json.Marshal(resp.List)
	if err != nil {
		return nil, fmt.Errorf("序列化列表数据失败: %w", err)
	}

	var upstreams []Upstream
	if err := json.Unmarshal(listData, &upstreams); err != nil {
		return nil, fmt.Errorf("解析上游服务列表失败: %w", err)
	}

	return upstreams, nil
}
