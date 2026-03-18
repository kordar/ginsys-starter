package ginsys_starter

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
