package plugin

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	apisix "github.com/edwardpan/apisix_restapi_go"
	"github.com/edwardpan/apisix_restapi_go/route"
)

// OpenID Connect插件配置
// 文档: https://apisix.apache.org/docs/apisix/plugins/openid-connect/
type OpenIDConnectConfig struct {
	ClientID                        string   `json:"client_id"`
	ClientSecret                    string   `json:"client_secret"`
	Discovery                       string   `json:"discovery"`
	RedirectURI                     string   `json:"redirect_uri,omitempty"`
	Scope                           string   `json:"scope,omitempty"`
	BearerOnly                      bool     `json:"bearer_only,omitempty"`
	Realm                           string   `json:"realm,omitempty"`
	LogoutPath                      string   `json:"logout_path,omitempty"`
	PostLogoutRedirectURI           string   `json:"post_logout_redirect_uri,omitempty"`
	PublicKey                       string   `json:"public_key,omitempty"`
	Token                           []string `json:"token,omitempty"`
	Introspection                   []string `json:"introspection,omitempty"`
	SetUserinfo                     []string `json:"set_userinfo,omitempty"`
	Access                          []string `json:"access,omitempty"`
	Refresh                         []string `json:"refresh,omitempty"`
	ID                              []string `json:"id,omitempty"`
	Userinfo                        []string `json:"userinfo,omitempty"`
	Keep                            []string `json:"keep,omitempty"`
	Timeout                         int      `json:"timeout,omitempty"`
	IntrospectionEndpointAuthMethod string   `json:"introspection_endpoint_auth_method,omitempty"`
	SSL                             bool     `json:"ssl_verify,omitempty"`
}

// Keycloak授权插件配置
// 文档: https://apisix.apache.org/docs/apisix/plugins/authz-keycloak/
type KeycloakConfig struct {
	ClientID        string   `json:"client_id"`
	ClientSecret    string   `json:"client_secret,omitempty"`
	Discovery       string   `json:"discovery"`
	Realm           string   `json:"realm,omitempty"`
	SSL             bool     `json:"ssl_verify,omitempty"`
	Timeout         int      `json:"timeout,omitempty"`
	Audience        string   `json:"audience,omitempty"`
	Resource        string   `json:"resource,omitempty"`
	Scope           string   `json:"scope,omitempty"`
	Permissions     []string `json:"permissions,omitempty"`
	Policy          string   `json:"policy,omitempty"`
	Keep            []string `json:"keep,omitempty"`
	Access          []string `json:"access,omitempty"`
	Refresh         []string `json:"refresh,omitempty"`
	ID              []string `json:"id,omitempty"`
	Userinfo        []string `json:"userinfo,omitempty"`
	Token           []string `json:"token,omitempty"`
	Introspection   []string `json:"introspection,omitempty"`
	Cache           bool     `json:"cache,omitempty"`
	CacheTTL        int      `json:"cache_ttl,omitempty"`
	ForceHTTPS      bool     `json:"force_https,omitempty"`
	GrantType       string   `json:"grant_type,omitempty"`
	TokenSigningAlg string   `json:"token_signing_alg,omitempty"`
	PublicKey       string   `json:"public_key,omitempty"`
	UseJWKS         bool     `json:"use_jwks,omitempty"`
}

// 为路由添加OpenID Connect插件
// 文档: https://apisix.apache.org/docs/apisix/plugins/openid-connect/
func AddOpenIDConnectToRoute(ctx context.Context, routeID string, config OpenIDConnectConfig) error {
	// 获取现有路由
	existingRoute, err := route.Get(ctx, routeID)
	if err != nil {
		return fmt.Errorf("获取路由失败: %w", err)
	}

	// 初始化插件映射
	if existingRoute.Plugins == nil {
		existingRoute.Plugins = make(map[string]interface{})
	}

	// 添加OpenID Connect插件
	existingRoute.Plugins["openid-connect"] = config

	// 更新路由
	_, err = route.Update(ctx, routeID, *existingRoute)
	if err != nil {
		return fmt.Errorf("更新路由失败: %w", err)
	}

	return nil
}

// 为路由添加Keycloak授权插件
// 文档: https://apisix.apache.org/docs/apisix/plugins/authz-keycloak/
func AddKeycloakToRoute(ctx context.Context, routeID string, config KeycloakConfig) error {
	// 获取现有路由
	existingRoute, err := route.Get(ctx, routeID)
	if err != nil {
		return fmt.Errorf("获取路由失败: %w", err)
	}

	// 初始化插件映射
	if existingRoute.Plugins == nil {
		existingRoute.Plugins = make(map[string]interface{})
	}

	// 添加Keycloak授权插件
	existingRoute.Plugins["authz-keycloak"] = config

	// 更新路由
	_, err = route.Update(ctx, routeID, *existingRoute)
	if err != nil {
		return fmt.Errorf("更新路由失败: %w", err)
	}

	return nil
}

// 从路由移除插件
// 文档: https://apisix.apache.org/docs/apisix/admin-api/#delete-a-specific-plugin-of-a-route
func RemovePluginFromRoute(ctx context.Context, routeID string, pluginName string) error {
	client := apisix.GetClient()
	path := fmt.Sprintf("/apisix/admin/routes/%s/plugins/%s", routeID, pluginName)

	respBody, err := client.SendRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return err
	}

	var resp apisix.Response
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return fmt.Errorf("解析响应失败: %w", err)
	}

	if !resp.Success {
		return fmt.Errorf("从路由移除插件失败: %s", resp.Error)
	}

	return nil
}

// 获取路由的插件配置
// 文档: https://apisix.apache.org/docs/apisix/admin-api/#get-a-specific-plugin-of-a-route
func GetRoutePlugin(ctx context.Context, routeID string, pluginName string) (interface{}, error) {
	client := apisix.GetClient()
	path := fmt.Sprintf("/apisix/admin/routes/%s/plugins/%s", routeID, pluginName)

	respBody, err := client.SendRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp apisix.Response
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if resp.Node == nil {
		return nil, fmt.Errorf("插件不存在: %s", pluginName)
	}

	return resp.Node, nil
}
