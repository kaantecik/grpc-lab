package config

import (
	"strings"

	conf "github.com/Selfuel/pkg/config"
	"github.com/joho/godotenv"
	"github.com/knadh/koanf/providers/env"
	"github.com/knadh/koanf/v2"
)

var k = koanf.New(".")

type (
	Config struct {
		Env    conf.Env
		DB     *conf.DB
		Cache  *conf.Cache
		Client *ClientConfig
	}

	ClientConfig struct {
		Port string
	}
)

func (cfg *Config) loadEnv() *Config {
	if k.String("env") != "" {
		switch k.String("env") {
		case "development":
			cfg.Env = conf.Development
		case "staging":
			cfg.Env = conf.Staging
		case "production":
			cfg.Env = conf.Production
		}
	}

	return cfg
}

func (cfg *Config) loadDB() *Config {
	if k.String("db.driver") != "" {
		cfg.DB.Driver = k.String("db.driver")
	}

	if k.String("db.host") != "" {
		cfg.DB.Host = k.String("db.host")
	}

	if k.String("db.port") != "" {
		cfg.DB.Port = k.String("db.port")
	}

	if k.String("db.name") != "" {
		cfg.DB.Name = k.String("db.name")
	}

	if k.String("db.username") != "" {
		cfg.DB.Username = k.String("db.username")
	}

	if k.String("db.password") != "" {
		cfg.DB.Password = k.String("db.password")
	}

	if k.Int("db.retries") != 0 {
		cfg.DB.Retries = k.Int("db.retries")
	}

	return cfg
}

func (cfg *Config) loadCache() *Config {
	if k.Int64("cache.max.cost") != 0 {
		cfg.Cache.MaxCost = k.Int64("cache.max.cost")
	}

	if k.Int64("cache.num.counters") != 0 {
		cfg.Cache.NumCounters = k.Int64("cache.num.counters")
	}

	if k.Int64("cache.buffer.items") != 0 {
		cfg.Cache.BufferItems = k.Int64("cache.buffer.items")
	}

	return cfg
}

func (cfg *Config) load() *Config {
	return cfg.
		loadEnv().
		loadDB()
}

func Load() (*Config, error) {
	godotenv.Load()

	providerCb := func(s string) string {
		return strings.ReplaceAll(
			strings.ToLower(
				strings.TrimPrefix(
					s,
					EnvPrefix,
				),
			),
			EnvReplace,
			EnvDelim,
		)
	}

	provider := env.Provider(EnvPrefix, EnvDelim, providerCb)

	err := k.Load(provider, nil)
	if err != nil {
		return nil, err
	}

	cfg := defaultConfig()

	return cfg.load(), nil
}
