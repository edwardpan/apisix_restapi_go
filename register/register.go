package register

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/edwardpan/apisix_restapi_go/plugin"
	"github.com/edwardpan/apisix_restapi_go/route"
	"github.com/edwardpan/apisix_restapi_go/upstream"
)

// 服务注册配置
type ServiceConfig struct {
	// 服务基本信息
	ServiceName   string // 服务名称
	ServiceDesc   string // 服务描述
	ServiceHost   string // 服务主机地址
	ServicePort   int    // 服务端口
	ServiceScheme string // 服务协议，如http、https、grpc
	ServiceWeight int    // 服务权重

	// 路由配置
	RouteID      string            // 路由ID，为空时自动生成
	RoutePath    string            // 路由路径，如/api/v1/users
	RouteHosts   []string          // 路由主机名，如example.com
	RouteMethods []string          // 路由HTTP方法，如GET、POST
	RouteLabels  map[string]string // 路由标签

	// 上游服务配置
	UpstreamID     string            // 上游服务ID，为空时自动生成
	UpstreamType   string            // 上游服务类型，如roundrobin、chash
	UpstreamDesc   string            // 上游服务描述
	UpstreamLabels map[string]string // 上游服务标签

	// 插件配置
	EnableOpenIDConnect bool                        // 是否启用OpenID Connect插件
	OpenIDConnectConfig *plugin.OpenIDConnectConfig // OpenID Connect插件配置

	EnableKeycloak bool                   // 是否启用Keycloak授权插件
	KeycloakConfig *plugin.KeycloakConfig // Keycloak授权插件配置
}

// 注册服务到APISIX
// 该方法会创建上游服务和路由，并根据配置添加插件
func RegisterService(ctx context.Context, config ServiceConfig) (string, string, error) {
	slog.InfoContext(ctx, "开始注册服务到APISIX...", config.ServiceName)

	// 1. 创建上游服务
	upstreamID := config.UpstreamID
	if upstreamID == "" {
		upstreamID = fmt.Sprintf("%s_upstream", config.ServiceName)
	}

	// 设置上游服务节点
	nodes := map[string]int{
		fmt.Sprintf("%s:%d", config.ServiceHost, config.ServicePort): config.ServiceWeight,
	}

	// 设置上游服务类型
	upstreamType := config.UpstreamType
	if upstreamType == "" {
		upstreamType = "roundrobin"
	}

	// 设置上游服务描述
	upstreamDesc := config.UpstreamDesc
	if upstreamDesc == "" {
		upstreamDesc = fmt.Sprintf("%s服务上游配置", config.ServiceName)
	}

	// 创建上游服务
	up := upstream.Upstream{
		ID:     upstreamID,
		Name:   config.ServiceName,
		Desc:   upstreamDesc,
		Type:   upstreamType,
		Nodes:  nodes,
		Scheme: config.ServiceScheme,
		Labels: config.UpstreamLabels,
		Timeout: &upstream.Timeout{
			Connect: 6,
			Send:    6,
			Read:    6,
		},
	}

	createdUpstream, err := upstream.Create(ctx, up)
	if err != nil {
		return "", "", fmt.Errorf("创建上游服务失败: %w", err)
	}

	slog.InfoContext(ctx, "上游服务创建成功: %s", createdUpstream.ID)

	// 2. 创建路由
	routeID := config.RouteID
	if routeID == "" {
		routeID = fmt.Sprintf("%s_route", config.ServiceName)
	}

	// 确保路由路径以/开头
	routePath := config.RoutePath
	if !strings.HasPrefix(routePath, "/") {
		routePath = "/" + routePath
	}

	// 设置路由方法
	routeMethods := config.RouteMethods
	if len(routeMethods) == 0 {
		routeMethods = []string{"GET", "POST", "PUT", "DELETE", "PATCH", "HEAD", "OPTIONS"}
	}

	// 创建路由
	r := route.Route{
		ID:         routeID,
		Name:       config.ServiceName,
		Desc:       config.ServiceDesc,
		URI:        routePath,
		Hosts:      config.RouteHosts,
		Methods:    routeMethods,
		UpstreamID: upstreamID,
		Labels:     config.RouteLabels,
		Status:     1, // 启用状态
	}

	// 初始化插件映射
	r.Plugins = make(map[string]interface{})

	// 3. 添加插件配置
	// 添加OpenID Connect插件
	if config.EnableOpenIDConnect && config.OpenIDConnectConfig != nil {
		r.Plugins["openid-connect"] = config.OpenIDConnectConfig
	}

	// 添加Keycloak授权插件
	if config.EnableKeycloak && config.KeycloakConfig != nil {
		r.Plugins["authz-keycloak"] = config.KeycloakConfig
	}

	// 创建路由
	createdRoute, err := route.Create(ctx, r)
	if err != nil {
		// 如果路由创建失败，尝试删除已创建的上游服务
		_ = upstream.Delete(ctx, upstreamID)
		return "", "", fmt.Errorf("创建路由失败: %w", err)
	}

	slog.InfoContext(ctx, "路由创建成功: %s", createdRoute.ID)

	return createdRoute.ID, createdUpstream.ID, nil
}

// 注销服务
// 该方法会删除路由和上游服务
func UnregisterService(ctx context.Context, routeID string, upstreamID string) error {
	slog.InfoContext(ctx, "开始注销服务，路由ID: %s, 上游服务ID: %s", routeID, upstreamID)

	// 1. 删除路由
	if routeID != "" {
		err := route.Delete(ctx, routeID)
		if err != nil {
			slog.ErrorContext(ctx, "删除路由失败: %v", err)
			return fmt.Errorf("删除路由失败: %w", err)
		}
		slog.InfoContext(ctx, "路由删除成功: %s", routeID)
	}

	// 2. 删除上游服务
	if upstreamID != "" {
		err := upstream.Delete(ctx, upstreamID)
		if err != nil {
			slog.ErrorContext(ctx, "删除上游服务失败: %v", err)
			return fmt.Errorf("删除上游服务失败: %w", err)
		}
		slog.InfoContext(ctx, "上游服务删除成功: %s", upstreamID)
	}

	return nil
}

// 为已存在的路由添加OpenID Connect插件
func AddOpenIDConnectPlugin(ctx context.Context, routeID string, config plugin.OpenIDConnectConfig) error {
	return plugin.AddOpenIDConnectToRoute(ctx, routeID, config)
}

// 为已存在的路由添加Keycloak授权插件
func AddKeycloakPlugin(ctx context.Context, routeID string, config plugin.KeycloakConfig) error {
	return plugin.AddKeycloakToRoute(ctx, routeID, config)
}

// 从路由移除插件
func RemovePlugin(ctx context.Context, routeID string, pluginName string) error {
	return plugin.RemovePluginFromRoute(ctx, routeID, pluginName)
}
