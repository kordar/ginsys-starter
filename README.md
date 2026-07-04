# ginsys-starter

`ginsys-starter` 是 [`github.com/kordar/ginsys`](../../packages/ginsys) 的装配层，用“分组注入 + 约定配置”的方式，把路由、中间件、翻译器、自定义校验、响应运行时等组件组装成一个可启动的 Gin HTTP 服务。

本仓库同时提供两套接入方式：

- **Fx 版（推荐）**：[`github.com/kordar/ginsys-starter/fx/v2`](./fx) — 面向 `go.uber.org/fx` 的容器装配与生命周期管理
- **Dig 版（兼容）**：`github.com/kordar/ginsys-starter` — 面向 `go.uber.org/dig` 的启动封装（保留以兼容历史用法）

Go 版本：`go1.25+`

## 安装

```bash
# Fx 版（推荐）
go get github.com/kordar/ginsys-starter/fx/v2

# Dig 版（兼容）
go get github.com/kordar/ginsys-starter
```

## 配置约定

服务监听地址默认从配置读取：

- `server.host`
- `server.port`

Gin 运行模式从系统配置读取：

- `gin_mode`（`debug` / `test` / `release`）

## Fx 版（推荐）

Fx 版的详细文档见：[`fx/README.md`](./fx/README.md)。

### 最小可运行示例

```go
package main

import (
	"github.com/gin-gonic/gin"
	ginsysstarterfx "github.com/kordar/ginsys-starter/fx/v2"
)

func main() {
	app := ginsysstarterfx.NewApp(
		ginsysstarterfx.AppConfig{
			AutoStart:  true,
			EnableI18n: true,
		},
		ginsysstarterfx.ProvideRouterGroup(func(r *gin.Engine) {
			r.GET("/ping", func(c *gin.Context) {
				c.Status(200)
			})
		}),
	)
	app.Run()
}
```

### 可观测性埋点（HTTP）

`ginsys` 的请求级埋点已经收口在中间件里（Tracing/Metrics/AccessLog）。在 Fx 中接入时，建议显式注册（避免默认中间件链“越用越重”）：

```go
import (
	ginsysmiddleware "github.com/kordar/ginsys/middleware"
)

app := ginsysstarterfx.NewApp(
	ginsysstarterfx.AppConfig{AutoStart: true},
	ginsysstarterfx.ProvideMiddleware(ginsysmiddleware.TracingMiddleware()),
	ginsysstarterfx.ProvideMiddleware(ginsysmiddleware.MetricsMiddleware()),
	ginsysstarterfx.ProvideMiddleware(ginsysmiddleware.AccessLogMiddleware(nil)),
)
```

要让 Metrics/Trace 生效，需要在应用层设置全局 OpenTelemetry Provider（推荐使用项目内的 `o11y-starter` / `o11y` 体系）。

## Dig 版（兼容）

Dig 版使用 `dig-starter` 做分组聚合，核心入口在：

- `Server()`：直接启动（要求你已自行完成配置初始化与依赖注入注册）
- `ServerStarter(starters, requirements, dependency)`：先按模块装配，再启动
- `ServerStarterWithDefaultConfig(starters, requirements, dependency, enableI18n, envs...)`：先加载默认配置（可选 i18n），再装配并启动

### 分组注入模型

通过 `dig` 的 group 聚合以下扩展点：

- 路由：`router-group` 类型 `func(*gin.Engine)`
- 中间件：`middleware` 类型 `gin.HandlerFunc`
- 翻译器：`gotrans` 类型 `gotrans.GoTranslation`
- 自定义校验：`govalidator` 类型 `govalidator.IValidation`

对应常量在 `global.go`：

- `RouterIocGroup`
- `ServerMiddlewareIocGroup`
- `ServerTransIocGroup`
- `ServerValidateIocGroup`
