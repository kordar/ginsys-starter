package ginsys_starter

import (
	"github.com/gin-gonic/gin"
	digstarter "github.com/kordar/dig-starter"
	"github.com/kordar/ginsys/middleware"
	"github.com/kordar/ginsys/resp"
	"github.com/kordar/gotrans"
	"go.uber.org/dig"
)

// serverProvider 向 dig 容器注册默认中间件、翻译器、resp.Runtime。
func serverProvider() {
	// 基础中间件
	digstarter.ProvideE(func() (gin.HandlerFunc, error) {
		return middleware.RecoveryMiddleware(), nil
	}, dig.Group(ServerMiddlewareIocGroup.Value()))

	digstarter.ProvideE(func() (gin.HandlerFunc, error) {
		return middleware.CorsMiddleware(), nil
	}, dig.Group(ServerMiddlewareIocGroup.Value()))

	// resp.Runtime — 使用可配置的 locale 设置
	digstarter.ProvideE(func() (*resp.Runtime, error) {
		return resp.NewRuntime(
			resp.WithHeaderKey(LocaleHeaderKey),
			resp.WithDefaultLocale(DefaultLocale),
		), nil
	})

	// i18n 相关提供者
	if I18nEnabled {
		digstarter.ProvideE(func() (gin.HandlerFunc, error) {
			runtime := resp.DefaultRuntime()
			return runtime.TransLocaleMiddleware(), nil
		}, dig.Group(ServerMiddlewareIocGroup.Value()))

		digstarter.ProvideE(func() (gotrans.GoTranslation, error) {
			return gotrans.NewEnTranslation(), nil
		}, dig.Group(ServerTransIocGroup.Value()))

		digstarter.ProvideE(func() (gotrans.GoTranslation, error) {
			return gotrans.NewZhTranslation(), nil
		}, dig.Group(ServerTransIocGroup.Value()))
	}
}
