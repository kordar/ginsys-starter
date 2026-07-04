package ginsysstarterfx

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/kordar/ginsys"
	"github.com/kordar/ginsys/resp"
	"github.com/kordar/gocfg"
	"github.com/kordar/gotrans"
	"github.com/kordar/govalidator"
	"go.uber.org/fx"
)

// HealthStatus 记录服务器健康状态。
type HealthStatus struct {
	mu      sync.RWMutex
	running bool
	err     error
}

func (h *HealthStatus) setRunning(r bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.running = r
}

func (h *HealthStatus) setError(err error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.err = err
}

// Healthy 返回服务是否正常。
func (h *HealthStatus) Healthy() bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.running && h.err == nil
}

// Status 返回 "ok" 或错误描述。
func (h *HealthStatus) Status() string {
	h.mu.RLock()
	defer h.mu.RUnlock()
	if !h.running {
		return "not_running"
	}
	if h.err != nil {
		return h.err.Error()
	}
	return "ok"
}

// provideHealthStatus 提供健康状态实例。
func provideHealthStatus() *HealthStatus {
	return &HealthStatus{}
}

// Module 返回 ginsys-starter 的 fx.Option。
//
// 模块按序执行：
//  1. 提供 resp.Runtime、默认中间件、翻译器
//  2. 初始化 validator / translation / validation 注册
//  3. 建造 GinServer 并执行路由注册
//  4. 启动 HTTP 服务 (受 AutoStart 控制)
//
// Fx value group 在无 provider 时会注入空切片，因此验证器、中间件、
// 翻译器、router 都可以按需提供，不再依赖哨兵 provider。
// I18nEnabled 只控制 TransLocaleMiddleware 是否加入中间件链。
func Module(config ModuleConfig) fx.Option {
	providers := []any{
		provideHealthStatus,
		provideRespRuntime,
	}

	if I18nEnabled {
		providers = append(providers,
			fx.Annotate(provideTransLocaleMiddleware, fx.ResultTags(`group:"middleware"`)),
		)
	}

	return fx.Module("ginsys-starter",
		fx.Supply(config),
		fx.Provide(providers...),
		fx.Invoke(initValidationAndTranslations),
		fx.Provide(provideGinServer),
		fx.Invoke(startServer),
	)
}

// NewApp 创建完整的 fx.App，内部完成配置初始化并挂载 Module。
func NewApp(config AppConfig, options ...fx.Option) *fx.App {
	config.initConfig()

	moduleConfig := ModuleConfig{
		AutoStart: config.AutoStart,
		Host:      config.Host,
		Port:      config.Port,
	}

	appOptions := []fx.Option{
		Module(moduleConfig),
	}
	appOptions = append(appOptions, options...)
	return fx.New(appOptions...)
}

// ---- resp.Runtime ----

func provideRespRuntime() *resp.Runtime {
	return resp.NewRuntime(
		resp.WithHeaderKey(LocaleHeaderKey),
		resp.WithDefaultLocale(DefaultLocale),
	)
}

func provideTransLocaleMiddleware(runtime *resp.Runtime) gin.HandlerFunc {
	return runtime.TransLocaleMiddleware()
}

// ---- 校验初始化 (独立 Invoke，便于错误隔离) ----

func initValidationAndTranslations(trans TranslationParams, validations ValidationParams) {
	ginsys.LoadDefaultValidator()

	if len(trans.Trans) > 0 {
		if err := safeInitTranslations(trans.Trans...); err != nil {
			slog.Error("ginsys translations init failed", "err", err)
		}
	}

	if len(validations.Validations) > 0 {
		if err := safeRegisterValidations(validations.Validations...); err != nil {
			slog.Error("ginsys validations register failed", "err", err)
		}
	}

	if len(trans.Trans) > 0 || len(validations.Validations) > 0 {
		slog.Info("ginsys validation initialized", "translations", len(trans.Trans), "validations", len(validations.Validations))
	}
}

func safeInitTranslations(translations ...gotrans.GoTranslation) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("translation init panic: %v", r)
		}
	}()
	ginsys.InitTranslations(translations...)
	return nil
}

func safeRegisterValidations(validations ...govalidator.IValidation) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("validation register panic: %v", r)
		}
	}()
	ginsys.RegisterValidations(validations...)
	return nil
}

// ---- GinServer ----

func provideGinServer(p GinServerParams, routers RouterParams) *ginsys.GinServer {
	server := ginsys.NewGinServer(
		ginsys.WithGinMode(gocfg.GetSystemValue("gin_mode")),
	)
	server.Middleware(p.Middleware...)

	for _, fn := range routers.RouterGroupFn {
		fn(server.R())
	}

	return server
}

// ---- 启动 / 生命周期 ----

func startServer(lifecycle fx.Lifecycle, server *ginsys.GinServer, config ModuleConfig, health *HealthStatus) {
	if !config.AutoStart {
		return
	}

	addr := resolveAddress(config)
	httpServer := &http.Server{
		Addr:    addr,
		Handler: server.R(),
	}

	lifecycle.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			go func() {
				slog.Info("ginsys server is starting", "addr", addr)
				health.setRunning(true)
				if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
					health.setError(err)
					slog.Error("ginsys server error", "addr", addr, "err", err)
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			health.setRunning(false)
			slog.Info("ginsys server is stopping", "addr", addr)
			return httpServer.Shutdown(ctx)
		},
	})
}

func resolveAddress(config ModuleConfig) string {
	host := config.Host
	if host == "" {
		host = gocfg.GetSectionValue("server", "host")
	}

	port := config.Port
	if port == "" {
		port = gocfg.GetSectionValue("server", "port")
	}

	return host + ":" + port
}

// ---- 便捷 Provider 包装函数 ----

func ProvideRouterGroup(fn func(*gin.Engine)) fx.Option {
	return fx.Provide(
		fx.Annotate(
			func() func(*gin.Engine) {
				return fn
			},
			fx.ResultTags(`group:"router-group"`),
		),
	)
}

func ProvideMiddleware(fn gin.HandlerFunc) fx.Option {
	return fx.Provide(
		fx.Annotate(
			func() gin.HandlerFunc {
				return fn
			},
			fx.ResultTags(`group:"middleware"`),
		),
	)
}

func ProvideTranslation(tr gotrans.GoTranslation) fx.Option {
	return fx.Provide(
		fx.Annotate(
			func() gotrans.GoTranslation {
				return tr
			},
			fx.ResultTags(`group:"gotrans"`),
		),
	)
}

func ProvideValidation(validation govalidator.IValidation) fx.Option {
	return fx.Provide(
		fx.Annotate(
			func() govalidator.IValidation {
				return validation
			},
			fx.ResultTags(`group:"govalidator"`),
		),
	)
}

func ProvideCfg(cfg gocfg.Cfg) fx.Option {
	return fx.Provide(
		fx.Annotate(
			func() gocfg.Cfg {
				return cfg
			},
			fx.ResultTags(`group:"cfg-group"`),
		),
	)
}
