package ginsys_starter

import (
	"github.com/kordar/gocfg"
)

func normalizeEnvs(envs []string) []string {
	for _, e := range envs {
		if e == "profile" {
			return envs
		}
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

	I18nEnabled = language != ""
	if I18nEnabled {
		gocfg.InitConfigWithSubDir(language, exts...)
	}

	gocfg.InitConfigWithDir(dir, exts...)
}
