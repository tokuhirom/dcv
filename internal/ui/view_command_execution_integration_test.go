package ui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"

	"github.com/tokuhirom/dcv/internal/testutil"
)

func TestCommandExecution_Integration(t *testing.T) {
	testutil.SkipIfNoDocker(t)

	m := NewModel(DockerContainerListView)
	m.Height = 24
	// More stderr than a pipe holds, written before stdout is closed.
	cmd := m.commandExecutionViewModel.ExecuteCommand(m, false, "run", "--rm", "alpine:latest", "sh", "-c",
		"echo first; i=0; while [ $i -lt 3000 ]; do echo 'progress on stderr, padded to be long' >&2; i=$((i+1)); done; printf last; exit 3")

	var msg tea.Msg
	for cmd != nil {
		msg = cmd()
		_, cmd = m.Update(msg)
	}

	vm := &m.commandExecutionViewModel
	assert.True(t, vm.done)
	assert.Equal(t, 3, vm.exitCode)
	assert.Contains(t, vm.output, "first")
	assert.Contains(t, vm.output, "progress on stderr, padded to be long")
	assert.Contains(t, vm.output, "last")
}
