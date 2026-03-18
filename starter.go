package ginsys_starter

import (
	"github.com/kordar/gocfg"
	gocfgmodule "github.com/kordar/gocfg-load-module"
)

func DestroyStarter() {
	gocfgmodule.Destroy()
	I18nEnabled = false
}

func InitStarter(starters []gocfgmodule.GoCfgModule, requirements []string, dependency []string) {
	gocfgmodule.AddRequired(requirements...)
	for _, starter := range starters {
		gocfgmodule.Register(starter, dependency...)
	}
	gocfgmodule.RefreshDepends(nil)
	gocfgmodule.ResolveAll(gocfg.AllSections())
}
