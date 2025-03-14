package ginsys_starter

import (
	"github.com/kordar/gocfg"
)

func InitDefaultConfig(envs ...string) {
	envs = append(envs, "profile")
	gocfg.InitEnv("GINSYS", envs...)
	InitConfig("./conf", "", "ini", "yml", "yaml", "toml")
}

func InitDefaultI18nConfig(envs ...string) {
	envs = append(envs, "profile")
	gocfg.InitEnv("GINSYS", envs...)
	InitConfig("./conf", "./language", "ini", "yml", "yaml", "toml")
}

func InitConfig(dir string, language string, exts ...string) {
	InitConfigWithParam(dir, language, exts)
}

func InitConfigWithParam(dir string, language string, exts []string) {

	if language != "" {
		gocfg.InitConfigWithSubDir(language, exts...)
		I18nEnabled = true
	}

	gocfg.InitConfigWithDir(dir, exts...)
}
