package config

import "errors"

type Credentials struct {
	APIKey       string
	APISecret    string
	AccessToken  string
	AccessSecret string
}

type Config struct {
	Credentials
	DefaultOutput string
}

var (
	ErrNoCredentials       = errors.New("no credentials: set CLIX_* env or ~/.config/clix/config.toml")
	ErrConfigWorldReadable = errors.New("config is world-readable; refusing to read")
)

func Load() (*Config, error) {
	return nil, ErrNoCredentials
}
