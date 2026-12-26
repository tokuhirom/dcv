package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func loadString(t *testing.T, content string) (*Config, error) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	path := filepath.Join(dir, "dcv", "config.toml")
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0755))
	require.NoError(t, os.WriteFile(path, []byte(content), 0644))
	return Load()
}

func TestLoad_Valid(t *testing.T) {
	for _, view := range []string{"docker", "compose", "projects", ""} {
		cfg, err := loadString(t, "[general]\ninitial_view = \""+view+"\"\ncontainer_auto_refresh = false")
		require.NoError(t, err, view)
		assert.Equal(t, view, cfg.General.InitialView)
		assert.False(t, cfg.General.ContainerAutoRefresh)
	}
	_, err := loadString(t, "")
	assert.NoError(t, err)
}

func TestLoad_Invalid(t *testing.T) {
	tests := map[string]struct {
		content string
		want    []string
	}{
		"unknown key":     {"[general]\ninitial_veiw = \"compose\"", []string{"config.toml", `unknown key "general.initial_veiw"`}},
		"unknown section": {"[genral]\ninitial_view = \"compose\"", []string{`unknown key "genral.initial_view"`}},
		"unknown value":   {"[general]\ninitial_view = \"compse\"", []string{`unknown value "compse"`, "docker, compose, projects"}},
		"wrong type":      {"[general]\ninitial_view = 1", []string{"general.initial_view"}},
		"all at once":     {"a = 1\n[general]\ninitial_view = \"x\"", []string{`unknown key "a"`, `unknown value "x"`}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := loadString(t, tt.content)
			for _, want := range tt.want {
				assert.ErrorContains(t, err, want)
			}
		})
	}
}
