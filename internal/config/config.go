package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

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

var errInvalidOutput = errors.New(`default_output must be "line" or "json"`)

func Load() (*Config, error) {
	return load(func(msg string) { fmt.Fprintln(os.Stderr, msg) })
}

func load(warn func(string)) (*Config, error) {
	if c := credentialsFromEnv(); c.complete() {
		return &Config{Credentials: c}, nil
	}
	path, err := configPath()
	if err != nil {
		return nil, err
	}
	return loadFromFile(path, warn)
}

func (c Credentials) complete() bool {
	return c.APIKey != "" && c.APISecret != "" && c.AccessToken != "" && c.AccessSecret != ""
}

func credentialsFromEnv() Credentials {
	return Credentials{
		APIKey:       os.Getenv("CLIX_API_KEY"),
		APISecret:    os.Getenv("CLIX_API_SECRET"),
		AccessToken:  os.Getenv("CLIX_ACCESS_TOKEN"),
		AccessSecret: os.Getenv("CLIX_ACCESS_SECRET"),
	}
}

func configPath() (string, error) {
	if dir := os.Getenv("XDG_CONFIG_HOME"); dir != "" {
		return filepath.Join(dir, "clix", "config.toml"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolving home dir: %w", err)
	}
	return filepath.Join(home, ".config", "clix", "config.toml"), nil
}

func loadFromFile(path string, warn func(string)) (*Config, error) {
	info, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, ErrNoCredentials
		}
		return nil, fmt.Errorf("stat config %s: %w", path, err)
	}
	if err := checkPerms(path, info.Mode().Perm(), warn); err != nil {
		return nil, err
	}
	return parseConfig(path)
}

func checkPerms(path string, mode os.FileMode, warn func(string)) error {
	if mode&0o044 != 0 {
		return fmt.Errorf("%s has mode %#o: %w", path, mode, ErrConfigWorldReadable)
	}
	if mode&0o133 != 0 {
		warn(fmt.Sprintf("warning: %s has mode %#o, want 0600", path, mode))
	}
	return nil
}

func parseConfig(path string) (*Config, error) {
	var raw struct {
		APIKey        string `toml:"api_key"`
		APISecret     string `toml:"api_secret"`
		AccessToken   string `toml:"access_token"`
		AccessSecret  string `toml:"access_secret"`
		DefaultOutput string `toml:"default_output"`
	}
	if _, err := toml.DecodeFile(path, &raw); err != nil {
		return nil, fmt.Errorf("parsing config %s: %w", path, err)
	}
	creds := Credentials{
		APIKey:       raw.APIKey,
		APISecret:    raw.APISecret,
		AccessToken:  raw.AccessToken,
		AccessSecret: raw.AccessSecret,
	}
	if !creds.complete() {
		return nil, ErrNoCredentials
	}
	if err := validateOutput(raw.DefaultOutput); err != nil {
		return nil, err
	}
	return &Config{Credentials: creds, DefaultOutput: raw.DefaultOutput}, nil
}

func validateOutput(v string) error {
	switch v {
	case "", "line", "json":
		return nil
	default:
		return fmt.Errorf("default_output %q: %w", v, errInvalidOutput)
	}
}
