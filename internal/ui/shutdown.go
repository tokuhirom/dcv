package ui

import (
	"log/slog"
	"os"
)

// Shutdown stops the docker processes that dcv started and removes its
// temporary files. Without it, "docker logs --follow" on a quiet container
// would keep running after dcv exits.
func (m *Model) Shutdown() {
	m.logViewModel.stopLogReader()

	exec := &m.commandExecutionViewModel
	if exec.cmd != nil && !exec.done {
		if err := exec.cmd.Process.Kill(); err != nil {
			slog.Warn("Failed to stop the running command", slog.Any("error", err))
		}
	}

	if tempFile := m.helperInjectorViewModel.tempFile; tempFile != "" {
		if err := os.Remove(tempFile); err != nil {
			slog.Warn("Failed to remove temporary file", slog.Any("error", err))
		}
	}
}
