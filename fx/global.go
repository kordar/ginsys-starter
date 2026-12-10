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
	// LanguageDir / LanguageExts 供 FileSource 使用（由 InitConfig* 在启用 i18n 时写入）。
	LanguageDir  = "./language"
	LanguageExts = []string{"ini", "yml", "yaml", "toml"}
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
