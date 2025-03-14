package ginsys_starter

import (
	"github.com/kordar/gocfg"
	"github.com/kordar/gocfg-load-module"
)

func DestroyStarter() {
	gocfgmodule.Destroy()
}

func InitStarter(starters []gocfgmodule.GoCfgModule, requirements []string, dependency []string) {
	gocfgmodule.AddRequired(requirements...)
	for _, starter := range starters {
		gocfgmodule.Register(starter, dependency...)
	}
	gocfgmodule.RefreshDepends(nil)
	// 解析组件
	gocfgmodule.ResolveAll(gocfg.AllSections())
}
