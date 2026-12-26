package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
)

// initialViews are the valid values of initial_view
var initialViews = []string{"docker", "compose", "projects"}

// Config represents the application configuration
type Config struct {
	// General settings
	General GeneralConfig `toml:"general"`
}

// GeneralConfig contains general application settings
type GeneralConfig struct {
	// InitialView specifies which view to show on startup
	// Valid values: "compose", "docker", "projects"
	InitialView string `toml:"initial_view"`

	// ContainerAutoRefresh controls automatic refresh in container list views.
	ContainerAutoRefresh bool `toml:"container_auto_refresh"`
}

// Default returns the default configuration
func Default() *Config {
	return &Config{
		General: GeneralConfig{
			InitialView:          "docker", // Default to docker container list
			ContainerAutoRefresh: true,
		},
	}
}

// Load loads configuration from file
func Load() (*Config, error) {
	// Get config file path
	configPath, err := getConfigPath()
	if err != nil {
		return nil, fmt.Errorf("failed to get config path: %w", err)
	}

	// HandleStart with default config
	cfg := Default()

	// If we couldn't determine config path, return default
	if configPath == "" {
		return cfg, nil
	}

	// Check if config file exists
	if _, err := os.Stat(configPath); err != nil {
		// File doesn't exist, return default
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return nil, fmt.Errorf("failed to stat config file: %w", err)
	}

	// Read config file
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file %s: %w", configPath, err)
	}

	// Parse config file
	meta, err := toml.Decode(string(data), cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to parse config file %s: %w", configPath, err)
	}
	if err := validate(cfg, meta.Undecoded()); err != nil {
		return nil, fmt.Errorf("invalid config file %s: %w", configPath, err)
	}

	return cfg, nil
}

// validate rejects what dcv would otherwise silently ignore, such as a typo
func validate(cfg *Config, unknownKeys []toml.Key) error {
	var errs []error
	for _, key := range unknownKeys {
		errs = append(errs, fmt.Errorf("unknown key %q", key.String()))
	}

	// An empty initial_view means the default
	view := cfg.General.InitialView
	if view != "" && !slices.Contains(initialViews, view) {
		errs = append(errs, fmt.Errorf("unknown value %q for general.initial_view (valid values: %s)",
			view, strings.Join(initialViews, ", ")))
	}
	return errors.Join(errs...)
}

// getConfigPath returns the path where config file is located
func getConfigPath() (string, error) {
	if dir := os.Getenv("XDG_CONFIG_HOME"); dir != "" {
		return configFileIn(dir), nil
	}

	// ~/.config is the documented location on every OS
	if home, err := os.UserHomeDir(); err == nil {
		path := configFileIn(filepath.Join(home, ".config"))
		if _, err := os.Stat(path); err == nil {
			return path, nil
		}
	}

	// Fall back to the directory of the OS, e.g. ~/Library/Application Support
	// on macOS, which is where dcv looked before 1.0
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("failed to get UserConfigDir: %w", err)
	}
	return configFileIn(dir), nil
}

func configFileIn(dir string) string {
	return filepath.Join(dir, "dcv", "config.toml")
}
