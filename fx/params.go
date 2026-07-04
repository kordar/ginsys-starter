package ginsysstarterfx

import (
	"github.com/gin-gonic/gin"
	"github.com/kordar/gocfg"
	"github.com/kordar/gotrans"
	"github.com/kordar/govalidator"
	"go.uber.org/fx"
)

type GinServerParams struct {
	fx.In
	Middleware []gin.HandlerFunc `group:"middleware"`
}

type TranslationParams struct {
	fx.In
	Trans []gotrans.GoTranslation `group:"gotrans"`
}

type ValidationParams struct {
	fx.In
	Validations []govalidator.IValidation `group:"govalidator"`
}

type RouterParams struct {
	fx.In
	RouterGroupFn []func(router *gin.Engine) `group:"router-group"`
}

type CfgParams struct {
	fx.In
	CfgGroup []gocfg.Cfg `group:"cfg-group"`
}

type ModuleConfig struct {
	AutoStart bool
	Host      string
	Port      string
}
