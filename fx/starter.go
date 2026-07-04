package ginsysstarterfx

import (
	"github.com/kordar/gocfg"
	gocfgmodulefx "github.com/kordar/gocfg-load-module/fx/v2"
	"go.uber.org/fx"
)

// InitStarter 参考 dig 版本，先注册模块依赖，再将配置解析为 fx.Option。
func InitStarter(starters []gocfgmodulefx.GoCfgModule, requirements []string, dependency []string) []fx.Option {
	return resolveStarterOptions(gocfg.AllSections(), starters, requirements, dependency)
}

// NewAppWithStarter 在 NewApp 之前先解析 gocfg-load-module/fx 配置模块。
func NewAppWithStarter(
	config AppConfig,
	starters []gocfgmodulefx.GoCfgModule,
	requirements []string,
	dependency []string,
	options ...fx.Option,
) *fx.App {
	starterOptions := InitStarter(starters, requirements, dependency)
	mergedOptions := make([]fx.Option, 0, len(starterOptions)+len(options))
	mergedOptions = append(mergedOptions, starterOptions...)
	mergedOptions = append(mergedOptions, options...)
	return NewApp(config, mergedOptions...)
}

func resolveStarterOptions(
	settings map[string]any,
	starters []gocfgmodulefx.GoCfgModule,
	requirements []string,
	dependency []string,
) []fx.Option {
	gocfgmodulefx.AddRequired(requirements...)
	for _, starter := range starters {
		gocfgmodulefx.Register(starter, dependency...)
	}
	gocfgmodulefx.RefreshDepends(nil)
	return gocfgmodulefx.ResolveAll(settings)
}
