package config

import (
	"strings"

	"github.com/spf13/viper"
)

// Config is the small set of knobs needed by the dispatch console.  Keeping
// the parsing here means the transport and application packages do not know
// whether a value came from .env, a container, or a test.
type Config struct {
	HTTPAddr              string
	DatabaseURL           string
	LocalTimezone         string
	StoreMode             string
	RequestTimeoutSeconds int
}

func Load() Config {
	settings := viper.New()
	settings.SetEnvKeyReplacer(strings.NewReplacer(".", "_", "-", "_"))
	settings.AutomaticEnv()
	settings.SetDefault("HTTP_ADDR", ":8080")
	settings.SetDefault("DATABASE_URL", "")
	settings.SetDefault("LOCAL_TIMEZONE", "Asia/Shanghai")
	settings.SetDefault("STORE_MODE", "memory")
	settings.SetDefault("REQUEST_TIMEOUT_SECONDS", 10)
	return Config{
		HTTPAddr:              settings.GetString("HTTP_ADDR"),
		DatabaseURL:           settings.GetString("DATABASE_URL"),
		LocalTimezone:         settings.GetString("LOCAL_TIMEZONE"),
		StoreMode:             settings.GetString("STORE_MODE"),
		RequestTimeoutSeconds: settings.GetInt("REQUEST_TIMEOUT_SECONDS"),
	}
}
