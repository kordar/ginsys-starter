package ginsysstarterfx

import (
	"slices"

	"github.com/kordar/gocfg"
)

func normalizeEnvs(envs []string) []string {
	if slices.Contains(envs, "profile") {
		return envs
	}
	return append(envs, "profile")
}

func InitDefaultConfig(envs ...string) {
	envs = normalizeEnvs(envs)
	gocfg.InitEnv("GINSYS", envs...)
	InitConfig("./conf", "", "ini", "yml", "yaml", "toml")
}

func InitDefaultI18nConfig(envs ...string) {
	envs = normalizeEnvs(envs)
	gocfg.InitEnv("GINSYS", envs...)
	InitConfig("./conf", "./language", "ini", "yml", "yaml", "toml")
}

func InitConfig(dir string, language string, exts ...string) {
	InitConfigWithParam(dir, language, exts)
}

func InitConfigWithParam(dir string, language string, exts []string) {
	// I18nEnabled 仅打开中间件与 Catalog 启动；语言文件由 i18n.FileSource 经 Catalog 加载，
	// 便于数据库 / 配置中心等更高优先级 Source 覆盖。
	I18nEnabled = language != ""
	if I18nEnabled {
		LanguageDir = language
		if len(exts) > 0 {
			LanguageExts = append([]string(nil), exts...)
		}
	}

	gocfg.InitConfigWithDir(dir, exts...)
}

type AppConfig struct {
	EnableI18n  bool
	Envs        []string
	ConfigDir   string
	LanguageDir string
	ConfigExts  []string
	AutoStart   bool
	Host        string
	Port        string
}

func DefaultAppConfig(enableI18n bool, envs ...string) AppConfig {
	return AppConfig{
		EnableI18n:  enableI18n,
		Envs:        envs,
		ConfigDir:   "./conf",
		LanguageDir: "./language",
		ConfigExts:  []string{"ini", "yml", "yaml", "toml"},
		AutoStart:   true,
	}
}

func (c AppConfig) initConfig() {
	if c.ConfigDir == "" {
		return
	}

	exts := c.ConfigExts
	if len(exts) == 0 {
		exts = []string{"ini", "yml", "yaml", "toml"}
	}

	envs := normalizeEnvs(c.Envs)
	gocfg.InitEnv("GINSYS", envs...)

	if c.EnableI18n {
		languageDir := c.LanguageDir
		if languageDir == "" {
			languageDir = "./language"
		}
		InitConfig(c.ConfigDir, languageDir, exts...)
		return
	}

	InitConfig(c.ConfigDir, "", exts...)
}
