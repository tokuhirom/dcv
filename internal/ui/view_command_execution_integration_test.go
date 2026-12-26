package ui

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/tokuhirom/dcv/internal/testutil"
)

func TestCommandExecution_Integration(t *testing.T) {
	testutil.SkipIfNoDocker(t)
	testutil.PullImage(t, "alpine:latest")

	run := func(script string) *CommandExecutionViewModel {
		m := NewModel(DockerContainerListView)
		m.Height = 24
		cmd := m.commandExecutionViewModel.ExecuteCommand(m, false, "run", "--rm", "alpine:latest", "sh", "-c", script)
		for cmd != nil {
			_, cmd = m.Update(cmd())
		}
		return &m.commandExecutionViewModel
	}

	t.Run("stderr larger than a pipe does not block", func(t *testing.T) {
		vm := run("echo first; i=0; while [ $i -lt 3000 ]; do echo 'progress on stderr, padded to be long' >&2; i=$((i+1)); done; exit 3")
		assert.True(t, vm.done)
		assert.Equal(t, 3, vm.exitCode)
		assert.Len(t, vm.output, 3001)
		// docker relays the two streams independently, so the order may vary
		assert.True(t, slices.Contains(vm.output, "first"))
	})

	t.Run("last line without a newline is shown", func(t *testing.T) {
		vm := run("echo first; printf last")
		assert.Equal(t, []string{"first", "last"}, vm.output)
		assert.Equal(t, 0, vm.exitCode)
	})
}
