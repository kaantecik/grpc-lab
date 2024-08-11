package config

import conf "github.com/Selfuel/pkg/config"

const (
	EnvPrefix  = "AUTH_"
	EnvDelim   = "."
	EnvReplace = "_"
)

func defaultConfig() *Config {
	return &Config{
		Env: conf.Development,
		DB: &conf.DB{
			Driver:   "postgres",
			Host:     "localhost",
			Port:     "5432",
			Name:     "grpc-lab",
			Username: "db_user",
			Password: "db_password",
			Retries:  10,
		},
		Cache: &conf.Cache{
			MaxCost:     int64(1_000),
			NumCounters: int64(100_000_000),
			BufferItems: int64(64),
		},
		Client: &ClientConfig{
			Port: ":50051",
		},
	}
}
