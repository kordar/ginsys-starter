package ginsysstarterfx

import gocfgmodulefx "github.com/kordar/gocfg-load-module/fx/v2"

type IocGroup string

func (group IocGroup) Value() string {
	return string(group)
}

var (
	RouterIocGroup           IocGroup = "router-group"
	ServerMiddlewareIocGroup IocGroup = "middleware"
	ServerTransIocGroup      IocGroup = "gotrans"
	ServerValidateIocGroup   IocGroup = "govalidator"
)

var (
	I18nEnabled     bool
	LocaleHeaderKey = "Locale"
	DefaultLocale   = "zh"
)

func SetLocale(headerKey string, defaultLocale string) {
	if headerKey != "" {
		LocaleHeaderKey = headerKey
	}
	if defaultLocale != "" {
		DefaultLocale = defaultLocale
	}
}

func DestroyStarter() {
	gocfgmodulefx.Destroy()
	I18nEnabled = false
}
