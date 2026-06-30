package config

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
)

const validFile = `api_key       = "fk"
api_secret    = "fs"
access_token  = "ft"
access_secret = "fa"
`

func clearEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{
		"CLIX_API_KEY", "CLIX_API_SECRET", "CLIX_ACCESS_TOKEN", "CLIX_ACCESS_SECRET",
	} {
		t.Setenv(k, "")
	}
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
}

func writeConfig(t *testing.T, content string, mode os.FileMode) {
	t.Helper()
	dir := filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "clix")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	path := filepath.Join(dir, "config.toml")
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := os.Chmod(path, mode); err != nil {
		t.Fatalf("chmod: %v", err)
	}
}

func nopWarn(string) {}

func TestLoadPrecedence(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		file    string
		want    *Config
		wantErr error
	}{
		{
			name: "env complete wins over file",
			env: map[string]string{
				"CLIX_API_KEY": "ek", "CLIX_API_SECRET": "es",
				"CLIX_ACCESS_TOKEN": "et", "CLIX_ACCESS_SECRET": "ea",
			},
			file: validFile,
			want: &Config{Credentials: Credentials{APIKey: "ek", APISecret: "es", AccessToken: "et", AccessSecret: "ea"}},
		},
		{
			name: "env partial falls through to file",
			env: map[string]string{
				"CLIX_API_KEY": "ek", "CLIX_API_SECRET": "es",
			},
			file: validFile,
			want: &Config{Credentials: Credentials{APIKey: "fk", APISecret: "fs", AccessToken: "ft", AccessSecret: "fa"}},
		},
		{
			name:    "no env no file",
			wantErr: ErrNoCredentials,
		},
		{
			name:    "file incomplete creds",
			file:    "api_key = \"fk\"\n",
			wantErr: ErrNoCredentials,
		},
		{
			name: "file with default_output json",
			file: validFile + "default_output = \"json\"\n",
			want: &Config{
				Credentials:   Credentials{APIKey: "fk", APISecret: "fs", AccessToken: "ft", AccessSecret: "fa"},
				DefaultOutput: "json",
			},
		},
		{
			name:    "file with invalid default_output",
			file:    validFile + "default_output = \"yaml\"\n",
			wantErr: errInvalidOutput,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clearEnv(t)
			for k, v := range tt.env {
				t.Setenv(k, v)
			}
			if tt.file != "" {
				writeConfig(t, tt.file, 0o600)
			}

			got, err := load(nopWarn)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("err = %v, want %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected err: %v", err)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("config mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestLoadPermissions(t *testing.T) {
	tests := []struct {
		name     string
		mode     os.FileMode
		wantErr  error
		wantWarn bool
	}{
		{name: "0600 ok", mode: 0o600},
		{name: "0400 stricter ok no warn", mode: 0o400},
		{name: "0700 looser warns", mode: 0o700, wantWarn: true},
		{name: "0620 group write warns", mode: 0o620, wantWarn: true},
		{name: "0640 group readable refused", mode: 0o640, wantErr: ErrConfigWorldReadable},
		{name: "0644 world readable refused", mode: 0o644, wantErr: ErrConfigWorldReadable},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clearEnv(t)
			writeConfig(t, validFile, tt.mode)

			warned := false
			_, err := load(func(string) { warned = true })

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("err = %v, want %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected err: %v", err)
			}
			if warned != tt.wantWarn {
				t.Errorf("warned = %v, want %v", warned, tt.wantWarn)
			}
		})
	}
}

func TestLoadMissingFile(t *testing.T) {
	clearEnv(t)
	if _, err := load(nopWarn); !errors.Is(err, ErrNoCredentials) {
		t.Fatalf("err = %v, want %v", err, ErrNoCredentials)
	}
}

func TestConfigPathHonorsXDG(t *testing.T) {
	clearEnv(t)
	want := filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "clix", "config.toml")
	got, err := configPath()
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if got != want {
		t.Errorf("path = %q, want %q", got, want)
	}
}

func TestConfigPathFallsBackToHome(t *testing.T) {
	clearEnv(t)
	t.Setenv("XDG_CONFIG_HOME", "")
	home := os.Getenv("HOME")
	want := filepath.Join(home, ".config", "clix", "config.toml")
	got, err := configPath()
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if got != want {
		t.Errorf("path = %q, want %q", got, want)
	}
}
