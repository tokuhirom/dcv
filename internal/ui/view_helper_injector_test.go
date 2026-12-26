package ui

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/tokuhirom/dcv/internal/docker"
	"github.com/tokuhirom/dcv/internal/testutil"
)

func TestHelperInjector_Prepared(t *testing.T) {
	container := docker.NewContainer("c1", "c1", "c1", "running")

	t.Run("shows the error", func(t *testing.T) {
		m := NewModel(DockerContainerListView)
		require.NotNil(t, m.helperInjectorViewModel.HandleInjectHelper(m, container))

		_, cmd := m.Update(helperInjectorPreparedMsg{container: container, err: errors.New("unsupported architecture")})

		assert.Nil(t, cmd)
		assert.True(t, m.helperInjectorViewModel.done)
		assert.ErrorContains(t, m.helperInjectorViewModel.err, "unsupported architecture")
	})

	t.Run("does not inject after leaving the view", func(t *testing.T) {
		m := NewModel(DockerContainerListView)
		require.NotNil(t, m.helperInjectorViewModel.HandleInjectHelper(m, container))
		m.helperInjectorViewModel.HandleBack(m)
		tempFile := filepath.Join(t.TempDir(), "helper")
		require.NoError(t, os.WriteFile(tempFile, nil, 0600))

		_, cmd := m.Update(helperInjectorPreparedMsg{container: container, tempFile: tempFile})

		assert.Nil(t, cmd)
		assert.NoFileExists(t, tempFile)
	})
}

func TestHelperInjector_Integration(t *testing.T) {
	testutil.SkipIfNoDocker(t)

	name := "dcv-test-helper-injector"
	out, err := exec.Command("docker", "run", "-d", "--name", name, "alpine:latest", "sleep", "300").CombinedOutput()
	require.NoError(t, err, string(out))
	t.Cleanup(func() {
		_ = exec.Command("docker", "rm", "-f", name).Run()
	})

	m := NewModel(DockerContainerListView)
	vm := &m.helperInjectorViewModel
	cmd := vm.HandleInjectHelper(m, docker.NewContainer(name, name, name, "running"))
	for cmd != nil {
		_, cmd = m.Update(cmd())
	}
	t.Cleanup(func() { m.Shutdown() })
	require.NoError(t, vm.err)
	assert.True(t, vm.success)

	out, err = exec.Command("docker", "exec", name, docker.GetHelperPath(), "ls", "/etc").CombinedOutput()
	require.NoError(t, err, string(out))
	assert.Contains(t, string(out), "alpine-release")
}
