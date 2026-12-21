package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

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
	if err := toml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file %s: %w", configPath, err)
	}

	return cfg, nil
}

// getConfigPath returns the path where config file is located
func getConfigPath() (string, error) {
	// User config directory
	dir, err := configDir()
	if err != nil {
		return "", fmt.Errorf("failed to get config directory: %w", err)
	}

	return filepath.Join(dir, "dcv", "config.toml"), nil
}

func configDir() (string, error) {
	dir := os.Getenv("XDG_CONFIG_HOME")
	if dir != "" {
		return dir, nil
	}

	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("failed to get UserConfigDir: %w", err)
	}
	return configDir, nil
}
