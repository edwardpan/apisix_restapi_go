# APISIX 操作模块

本模块用于通过REST API向 APISIX 注册路由和上游服务。

## 使用方法

### 1. 初始化客户端

在使用 APISIX 模块前，需要先初始化客户端：

```go
import (
    "context"
    "github.com/edwardpan/apisix_restapi_go"
)

func init() {
    // 初始化 APISIX 客户端
    apisix.InitClient(apisix.Config{
        BaseURL:  "http://apisix-admin:9080",
        Username: "admin",
        APIKey:   "xxxxxxxxxxxxxx",
    })
}
```

### 2. 注册服务

使用 `register` 包提供的接口快速注册服务：

```go
import (
    "context"
    "github.com/edwardpan/apisix_restapi_go/plugin"
    "github.com/edwardpan/apisix_restapi_go/register"
)

func RegisterToAPIGateway(ctx context.Context) {
    // 配置服务注册信息
    config := register.ServiceConfig{
        // 服务基本信息
        ServiceName:   "web-server",
        ServiceDesc:   "web服务",
        ServiceHost:   "control-server",
        ServicePort:   8000,
        ServiceScheme: "http",
        ServiceWeight: 100,
        
        // 路由配置
        RoutePath:    "/api/control",
        RouteHosts:   []string{"web.example.com"},
        RouteMethods: []string{"GET", "POST", "PUT", "DELETE"},
        
        // 启用 OpenID Connect 插件
        EnableOpenIDConnect: true,
        OpenIDConnectConfig: &plugin.OpenIDConnectConfig{
            ClientID:     "web",
            ClientSecret: "client-secret",
            Discovery:    "http://keycloak:8080/realms/web/.well-known/openid-configuration",
            RedirectURI:  "http://web.example.com/callback",
            Scope:        "openid profile email",
            BearerOnly:   true,
        },
    }
    
    // 注册服务
    routeID, upstreamID, err := register.RegisterService(ctx, config)
    if err != nil {
        log.Fatalf("注册服务到APISIX失败: %v\n", err)
        return
    }
    
    log.Printf("服务注册成功，路由ID: %s, 上游服务ID: %s\n", routeID, upstreamID)
    
    // 保存路由ID和上游服务ID，用于后续注销服务
    // ...
}
```

### 3. 注销服务

在服务关闭时注销服务：

```go
import (
    "context"
    "github.com/edwardpan/apisix_restapi_go/register"
)

func UnregisterFromAPIGateway(ctx context.Context, routeID, upstreamID string) {
    err := register.UnregisterService(ctx, routeID, upstreamID)
    if err != nil {
        log.Fatalf("从APISIX注销服务失败: %v\n", err)
        return
    }
    
    log.Printf("服务已从APISIX注销\n")
}
```

### 4. 单独管理插件

可以单独为路由添加或移除插件：

```go
import (
    "context"
    "github.com/edwardpan/apisix_restapi_go/plugin"
    "github.com/edwardpan/apisix_restapi_go/register"
)

func AddKeycloakPlugin(ctx context.Context, routeID string) {
    // 配置 Keycloak 授权插件
    keycloakConfig := plugin.KeycloakConfig{
        ClientID:     "web",
        ClientSecret: "client-secret",
        Discovery:    "http://keycloak:8080/realms/web/.well-known/openid-configuration",
        Resource:     "web-api",
        Scope:        "admin",
        Permissions:  []string{"view-tasks", "modify-tasks"},
    }
    
    // 添加插件
    err := register.AddKeycloakPlugin(ctx, routeID, keycloakConfig)
    if err != nil {
        log.Fatalf("添加Keycloak插件失败: %v\n", err)
        return
    }
    
    log.Printf("成功为路由 %s 添加Keycloak插件\n", routeID)
}

func RemovePlugin(ctx context.Context, routeID string) {
    // 移除插件
    err := register.RemovePlugin(ctx, routeID, "authz-keycloak")
    if err != nil {
        g.Log().Errorf(ctx, "移除Keycloak插件失败: %v", err)
        return
    }
    
    g.Log().Infof(ctx, "成功从路由 %s 移除Keycloak插件", routeID)
}
```

## 支持的插件

目前支持以下插件：

1. **OpenID Connect 插件**
   - 文档：https://apisix.apache.org/docs/apisix/plugins/openid-connect/
   - 用于身份认证

2. **Keycloak 授权插件**
   - 文档：https://apisix.apache.org/docs/apisix/plugins/authz-keycloak/
   - 用于细粒度的权限控制