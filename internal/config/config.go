package config

import (
	"flag"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

// Структура кофига
type Config struct {
	Env              string        `yaml:"env" env-default:"local"`
	StoragePatch     string        `yaml:"sorege_patch" env-required:"true"`
	GRPC             GrpcConfig    `yaml:"grpc"`
	AccesToken_Ttl   time.Duration `yaml:"accesTokenTtl"`
	RefreshToken_ttl time.Duration `yaml:"refreshTokenTtl"`
}

// Структура для запуска сервера
type GrpcConfig struct {
	Port    int           `yaml:"port" env-default:"8080"`
	TimeOut time.Duration `yaml:"timeout"`
}

// Загрузка конфига
func MustLoad() *Config {
	patch := fetchConfigPatch()
	if patch == "" {
		panic("config patch is empty")
	}

	return MustLoadByPatch(patch)

}

func MustLoadByPatch(configPath string) *Config {

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		panic("config file does not exist:" + configPath)
	}

	var cfg Config

	if err := cleanenv.ReadConfig(configPath, &cfg); err != nil {
		panic("failed to read config:\t" + err.Error())
	}
	return &cfg
}

// Получения пути до конфиг файла из параметров запуска проиложения
func fetchConfigPatch() string {
	var res string
	flag.StringVar(&res, "config", "", "patch to config file")
	flag.Parse()

	if res == "" {
		res = os.Getenv("CONFIG_PATCH")
	}

	return res

}
