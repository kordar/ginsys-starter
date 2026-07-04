# ginsys-starter/fx

`ginsys-starter/fx` 是基于 `Uber Fx` 的 HTTP 启动器，用来把 `ginsys` 相关能力装配成一个可运行的 `fx.App`。

它主要解决这几类问题：

- 把 `GinServer` 作为容器对象提供出来
- 统一收集中间件、路由、翻译器、校验器
- 用 `fx.Lifecycle` 管理 HTTP 服务启停
- 将 `resp.Runtime` 纳入容器，而不是依赖默认全局实例

## 模块定位

这个模块属于“容器装配层”，职责边界如下：

- `github.com/kordar/ginsys`
  - 能力层
  - 提供 `GinServer`、`resp.Runtime`、validator 初始化、middleware 等
- `github.com/kordar/ginsys-starter/fx/v2`
  - 装配层
  - 负责把上面的能力注册到 `fx` 容器
  - 负责从配置构建 HTTP 服务并启动
- 业务模块
  - 只负责输出路由、中间件、翻译器、校验器等扩展点

## 安装

```bash
go get github.com/kordar/ginsys-starter/fx/v2
```

## 提供的能力

启动器默认会提供以下对象：

- `*ginsys.GinServer`
- `*resp.Runtime`
- `group:"middleware"` 的默认中间件
  - Recovery
  - CORS
  - 当启用 i18n 时，还会自动注册 locale middleware
- `group:"gotrans"` 的默认翻译器
  - `en`
  - `zh`
  - 仅在启用 i18n 时提供

它还会自动消费以下扩展点：

- `group:"router-group"`：路由注册函数
- `group:"middleware"`：自定义中间件
- `group:"gotrans"`：自定义翻译器
- `group:"govalidator"`：自定义校验器
- `group:"cfg-group"`：预留配置对象分组

### 可观测性（HTTP）

`ginsys` 已内置请求级可观测性中间件（OTel Trace / Metrics / Access Log），但 **starter 不会默认开启**，避免默认中间件链过重。

按需开启方式：

```go
import (
	ginsysmiddleware "github.com/kordar/ginsys/middleware"
)

fx.New(
	ginsysstarterfx.Module(ginsysstarterfx.ModuleConfig{AutoStart: true}),
	ginsysstarterfx.ProvideMiddleware(ginsysmiddleware.TracingMiddleware()),
	ginsysstarterfx.ProvideMiddleware(ginsysmiddleware.MetricsMiddleware()),
	ginsysstarterfx.ProvideMiddleware(ginsysmiddleware.AccessLogMiddleware(nil)),
)
```

要让 Trace/Metrics 真正导出，需要在应用层设置全局 OpenTelemetry Provider（可使用项目内 `o11y` / `o11y-starter`）。

## 核心入口

### `Module(config ModuleConfig)`

用于把启动器注册为 `fx.Option`。

```go
app := fx.New(
    ginsysstarterfx.Module(ginsysstarterfx.ModuleConfig{
        AutoStart: true,
        Host:      "0.0.0.0",
        Port:      "8080",
    }),
)
```

`ModuleConfig` 字段说明：

- `AutoStart`
  - 是否在 `fx.App.Start()` 时自动启动 HTTP 服务
- `Host`
  - 监听地址，优先级高于配置文件
- `Port`
  - 监听端口，优先级高于配置文件

如果 `Host` 或 `Port` 为空，会回退到配置文件：

- `server.host`
- `server.port`

### `NewApp(config AppConfig, options ...fx.Option)`

用于快速创建完整 `fx.App`，内部会先初始化配置，再挂载 `Module(...)`。

```go
app := ginsysstarterfx.NewApp(ginsysstarterfx.AppConfig{
    AutoStart: true,
    ConfigDir: "./conf",
    EnableI18n: true,
}, myBusinessModule)
```

适合“应用入口直接启动”的场景。

## 配置初始化

### `AppConfig`

`AppConfig` 是 `NewApp(...)` 的输入配置，主要字段：

- `EnableI18n`
  - 是否启用国际化配置与默认翻译器
- `Envs`
  - 环境变量后缀列表
- `ConfigDir`
  - 配置目录，默认 `./conf`
- `LanguageDir`
  - 语言目录，默认 `./language`
- `ConfigExts`
  - 配置文件扩展名，默认 `ini/yml/yaml/toml`
- `AutoStart`
  - 是否自动启动 HTTP 服务
- `Host`
  - 覆盖监听 host
- `Port`
  - 覆盖监听 port

### 便捷初始化函数

模块提供了几组便捷函数：

- `InitDefaultConfig(envs ...string)`
  - 加载 `./conf`
- `InitDefaultI18nConfig(envs ...string)`
  - 加载 `./conf` 和 `./language`
- `InitConfig(dir, language string, exts ...string)`
- `InitConfigWithParam(dir, language string, exts []string)`

注意：

- 所有环境列表都会自动补上 `profile`
- 当 `language != ""` 时，`I18nEnabled` 会被设置为 `true`

## 依赖注入模型

### 输入分组

`GinServerParams` 会从容器中收集以下分组：

```go
type GinServerParams struct {
    fx.In
    Middleware    []gin.HandlerFunc          `group:"middleware"`
    Trans         []gotrans.GoTranslation    `group:"gotrans"`
    Validations   []govalidator.IValidation  `group:"govalidator"`
    RouterGroupFn []func(router *gin.Engine) `group:"router-group"`
    CfgGroup      []gocfg.Cfg                `group:"cfg-group"`
}
```

装配顺序大致如下：

1. 初始化 validator
2. 初始化翻译器
3. 注册所有校验器
4. 创建 `GinServer`
5. 绑定所有 middleware
6. 执行所有 router-group 函数

### 内置分组常量

模块暴露了几组 group 名称常量，便于业务模块统一引用：

- `RouterIocGroup = "router-group"`
- `ServerMiddlewareIocGroup = "middleware"`
- `ServerTransIocGroup = "gotrans"`
- `ServerValidateIocGroup = "govalidator"`

推荐业务模块统一使用这些常量，而不是手写字符串。

## 公开的 Provider 包装函数

为了简化业务模块接入，模块提供了几个包装函数：

### `ProvideRouterGroup(fn func(*gin.Engine))`

注册一组路由。

```go
fx.New(
    ginsysstarterfx.Module(ginsysstarterfx.ModuleConfig{AutoStart: false}),
    ginsysstarterfx.ProvideRouterGroup(func(r *gin.Engine) {
        r.GET("/ping", func(c *gin.Context) {
            c.Status(http.StatusOK)
        })
    }),
)
```

### `ProvideMiddleware(fn gin.HandlerFunc)`

注册一个中间件到 `group:"middleware"`。

### `ProvideTranslation(tr gotrans.GoTranslation)`

注册一个翻译器到 `group:"gotrans"`。

### `ProvideValidation(validation govalidator.IValidation)`

注册一个校验器到 `group:"govalidator"`。

### `ProvideCfg(cfg gocfg.Cfg)`

注册一个配置对象到 `group:"cfg-group"`。

## `resp.Runtime` 注入

当前版本中，`*resp.Runtime` 会作为正式依赖由 starter 提供：

```go
func provideRespRuntime() *resp.Runtime
```

它默认会使用以下设置：

- `headerKey = LocaleHeaderKey`
- `defaultLocale = DefaultLocale`

这意味着业务模块可以直接注入 `*resp.Runtime`，而不需要继续依赖 `resp.DefaultRuntime()`。

例如：

```go
type params struct {
    fx.In
    Runtime *resp.Runtime
}
```

## i18n 行为

### 默认行为

当 `I18nEnabled == true` 时：

- 自动注册 `zh` / `en` 翻译器
- 自动注册 locale middleware
- `resp.Runtime` 会按 `LocaleHeaderKey` 和 `DefaultLocale` 工作

### 全局设置

模块保留了几个全局开关：

- `I18nEnabled`
- `LocaleHeaderKey`
- `DefaultLocale`

可通过以下方法调整：

```go
ginsysstarterfx.SetLocale("Locale", "zh")
```

### 销毁

```go
ginsysstarterfx.DestroyStarter()
```

当前仅重置：

- `I18nEnabled = false`

## 生命周期

HTTP 服务通过 `fx.Lifecycle` 启动和停止：

- `OnStart`
  - 异步执行 `ListenAndServe`
- `OnStop`
  - 调用 `http.Server.Shutdown(ctx)`

当 `AutoStart == false` 时，不会自动启动服务，但 `*ginsys.GinServer` 仍然会被构建并注入。

这对以下场景很有用：

- 单元测试
- 只做路由装配，不真正监听端口
- 由上层接管启动流程

## 推荐用法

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
                c.JSON(200, gin.H{"message": "pong"})
            })
        }),
    )

    app.Run()
}
```

### 与业务模块配合

业务模块推荐这样输出路由：

```go
fx.Provide(
    fx.Annotate(
        Router,
        fx.ResultTags(`group:"router-group"`),
    ),
)
```

业务模块推荐这样输出校验器：

```go
ginsysstarterfx.ProvideValidation(MyValidation{})
```

## 测试方式

当前测试主要验证两类行为：

- `Module(...)` 能正确构建 `*ginsys.GinServer`
- `ProvideRouterGroup(...)` 注册的路由会被挂载到 `gin.Engine`
- `resolveAddress(...)` 会优先使用显式 `Host/Port`

可参考 [module_test.go](file:///home/kordar/projects/goadmin/kordar-starters/ginsys-starter/fx/module_test.go)。

## 扩展建议

### 扩展新中间件

- 用 `ProvideMiddleware(...)` 注册
- 不要直接在业务模块里 new server 再调用 `Use(...)`

### 扩展新翻译器

- 用 `ProvideTranslation(...)` 注册
- 如需自定义 locale 头或默认语言，使用 `SetLocale(...)`

### 扩展新校验器

- 实现 `govalidator.IValidation`
- 用 `ProvideValidation(...)` 注册

### 扩展新路由模块

- 输出 `func(*gin.Engine)` 并注册到 `group:"router-group"`
- 路由函数内部只处理路由挂载，不做服务启动

## 注意事项

- `provideGinServer(...)` 当前会在构建阶段执行 validator、translation、validation 初始化，因此这些逻辑属于“容器装配副作用”
- `cfg-group` 当前只是预留分组，starter 自身还没有消费这些配置对象
- `DestroyStarter()` 当前只重置 `I18nEnabled`，如果未来全局状态继续增多，建议进一步收敛为显式配置对象

## 适合的场景

适合：

- 需要快速把 Gin 服务接到 Fx 容器里
- 需要插件化注册路由和中间件
- 需要统一 validator / i18n / resp runtime 的初始化

不适合：

- 需要完全无全局状态的纯函数式运行模型
- 需要多套 HTTP runtime 并行且共享同一个包级全局配置
