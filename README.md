# ginsys-starter

基于 `ginsys` 的 Gin 服务启动器，结合：

- `dig-starter`：依赖注入与分组注册
- `gocfg`：配置读取
- `gocfg-load-module`：按模块装配组件

目标是用“约定 + 分组注入”的方式，快速把路由、中间件、翻译器、自定义校验等装配到 `ginsys.GinServer` 并启动服务。

## 安装

```bash
go get github.com/kordar/ginsys-starter@latest
```

Go 版本：`go1.20+`

## 默认行为

- 配置：可用 `InitDefaultConfig` 或 `InitDefaultI18nConfig` 从 `./conf`（以及可选的 `./language`）加载配置
- 中间件：默认注入 `Recovery` 与 `CORS`
- i18n：当启用 i18n（通过初始化 language 配置）时，会额外注入：
  - Locale 转换中间件（默认 Header：`Locale`，默认语言：`zh`）
  - `gotrans` 中英翻译器（`en/zh`）

## 快速开始

```go
package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	digstarter "github.com/kordar/dig-starter"
	ginsysstarter "github.com/kordar/ginsys-starter"
	"go.uber.org/dig"
)

func main() {
	ginsysstarter.SetLocale("Locale", "zh")
	ginsysstarter.InitDefaultI18nConfig()

	digstarter.ProvideE(func() (func(router *gin.Engine), error) {
		return func(r *gin.Engine) {
			r.GET("/ping", func(c *gin.Context) {
				c.JSON(http.StatusOK, gin.H{"message": "pong"})
			})
		}, nil
	}, dig.Group(ginsysstarter.RouterIocGroup.Value()))

	ginsysstarter.ServerStarter(nil, nil, nil)
}
```

## 启动函数

- `Server()`：直接启动（要求你已自行完成配置初始化与依赖注入注册）
- `ServerStarter(starters, requirements, dependency)`：先按模块装配，再启动
- `ServerStarterWithDefaultConfig(starters, requirements, dependency, enableI18n, envs...)`：在 `ServerStarter` 之前，先初始化默认配置（可选 i18n）

## 分组注入

`ginsys-starter` 通过 `dig` 的 group 聚合以下组件：

- 路由：`RouterIocGroup`（`router-group`）类型 `func(*gin.Engine)`
- 中间件：`ServerMiddlewareIocGroup`（`middleware`）类型 `gin.HandlerFunc`
- 翻译器：`ServerTransIocGroup`（`gotrans`）类型 `gotrans.GoTranslation`
- 自定义校验：`ServerValidateIocGroup`（`govalidator`）类型 `govalidator.IValidation`
- 配置模块：`cfg-group` 类型 `gocfg.Cfg`

### 注册中间件

```go
digstarter.ProvideE(func() (gin.HandlerFunc, error) {
	return func(c *gin.Context) {
		c.Next()
	}, nil
}, dig.Group(ginsysstarter.ServerMiddlewareIocGroup.Value()))
```

### 注册自定义校验

```go
digstarter.ProvideE(func() (govalidator.IValidation, error) {
	return MyValidation{}, nil
}, dig.Group(ginsysstarter.ServerValidateIocGroup.Value()))
```

### 注册翻译器

```go
digstarter.ProvideE(func() (gotrans.GoTranslation, error) {
	return gotrans.NewEnTranslation(), nil
}, dig.Group(ginsysstarter.ServerTransIocGroup.Value()))
```

## 配置约定

`ginsys.GinServer.Start()` 默认读取：

- `server.host`
- `server.port`

因此你需要确保配置里存在这两个键，或自行调用 `StartD(host, port)` 进行启动。
