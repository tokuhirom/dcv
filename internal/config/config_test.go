package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDefault(t *testing.T) {
	cfg := Default()
	assert.NotNil(t, cfg)
	assert.Equal(t, "docker", cfg.General.InitialView)
	assert.True(t, cfg.General.ContainerAutoRefresh)
}

func TestLoad_NoConfigFile(t *testing.T) {
	// Ensure no config files exist in test environment
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(tmpDir, ".config"))

	cfg, err := Load()
	require.NoError(t, err)
	assert.NotNil(t, cfg)
	assert.Equal(t, "docker", cfg.General.InitialView)
	assert.True(t, cfg.General.ContainerAutoRefresh)
}

func TestLoad_FromUserConfigDir(t *testing.T) {
	// Setup temp config dir
	tmpDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmpDir)

	// Create config file
	configContent := `[general]
initial_view = "projects"`
	err := os.MkdirAll(filepath.Join(tmpDir, "dcv"), 0755)
	require.NoError(t, err)
	err = os.WriteFile(filepath.Join(tmpDir, "dcv", "config.toml"), []byte(configContent), 0644)
	require.NoError(t, err)

	cfg, err := Load()
	require.NoError(t, err)
	assert.NotNil(t, cfg)
	assert.Equal(t, "projects", cfg.General.InitialView)
	assert.True(t, cfg.General.ContainerAutoRefresh)
}

func TestLoad_ContainerAutoRefreshDisabled(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmpDir)
	require.NoError(t, os.MkdirAll(filepath.Join(tmpDir, "dcv"), 0755))
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "dcv", "config.toml"), []byte(`[general]
container_auto_refresh = false`), 0644))

	cfg, err := Load()
	require.NoError(t, err)
	assert.False(t, cfg.General.ContainerAutoRefresh)
}

func TestGetConfigPath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", "")

	osDir, err := os.UserConfigDir()
	require.NoError(t, err)
	path, err := getConfigPath()
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(osDir, "dcv", "config.toml"), path)

	want := filepath.Join(home, ".config", "dcv", "config.toml")
	require.NoError(t, os.MkdirAll(filepath.Dir(want), 0755))
	require.NoError(t, os.WriteFile(want, nil, 0644))
	path, err = getConfigPath()
	require.NoError(t, err)
	assert.Equal(t, want, path)

	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdg)
	path, err = getConfigPath()
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(xdg, "dcv", "config.toml"), path)
}
