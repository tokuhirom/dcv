package ui

import (
	"bufio"
	"fmt"
	"io"
	"log/slog"
	"os/exec"
	"strings"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"
)

// logReader manages log streaming from a container
type logReader struct {
	cmd    *exec.Cmd
	stdout io.ReadCloser
	stderr io.ReadCloser
	lines  []string // lines not yet handed to the UI
	total  int      // number of lines read so far
	mu     sync.Mutex
	done   bool
}

// newLogReader creates a new log reader
func newLogReader(cmd *exec.Cmd) (*logReader, error) {
	lr := &logReader{
		lines: make([]string, 0),
		cmd:   cmd,
	}

	var err error
	lr.stdout, err = lr.cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to create stdout pipe: %w", err)
	}

	lr.stderr, err = lr.cmd.StderrPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to create stderr pipe: %w", err)
	}

	// Log the command execution
	startTime := time.Now()
	if err := lr.cmd.Start(); err != nil {
		slog.Error("Failed to start log command",
			slog.String("command", strings.Join(lr.cmd.Args, " ")),
			slog.Duration("startTime", time.Since(startTime)),
			slog.Any("error", err))
		return nil, fmt.Errorf("failed to start log command '%s': %w", strings.Join(lr.cmd.Args, " "), err)
	}

	// Log successful start
	slog.Info("Log command started",
		slog.String("command", strings.Join(lr.cmd.Args, " ")),
		slog.Duration("startTime", time.Since(startTime)))

	// HandleStart reading logs in background
	go lr.readLogs()

	return lr, nil
}

// readLogs reads logs from stdout and stderr
func (lr *logReader) readLogs() {
	var wg sync.WaitGroup
	wg.Add(2)

	// Read stdout
	go func() {
		defer wg.Done()
		slog.Debug("Log reader started for stdout.")
		if err := readLines(lr.stdout, lr.appendLine); err != nil {
			lr.appendLine(fmt.Sprintf("[ERROR reading stdout: %v]", err))
		}
		slog.Debug("Log reader finished(stdout).")
	}()

	// Read stderr
	go func() {
		defer wg.Done()
		slog.Debug("Log reader started for stderr.")
		if err := readLines(lr.stderr, func(line string) {
			lr.appendLine("[STDERR] " + line)
		}); err != nil {
			lr.appendLine(fmt.Sprintf("[ERROR reading stderr: %v]", err))
		}
		slog.Debug("Log reader finished(stderr).")
	}()

	wg.Wait()
	if err := lr.cmd.Wait(); err != nil {
		lr.appendLine(fmt.Sprintf("[ERROR: Command failed: %v]", err))
	}

	slog.Debug("Log reader finished(wait).")
	lr.mu.Lock()
	lr.done = true
	lr.mu.Unlock()
}

// readLines calls emit for every line in r. Unlike bufio.Scanner it has no
// limit on the line length, so one huge log record does not end the stream.
func readLines(r io.Reader, emit func(string)) error {
	reader := bufio.NewReader(r)
	for {
		line, err := reader.ReadString('\n')
		if line != "" {
			emit(strings.TrimRight(line, "\r\n"))
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

func (lr *logReader) appendLine(line string) {
	lr.mu.Lock()
	defer lr.mu.Unlock()
	lr.lines = append(lr.lines, line)
	lr.total++
}

// takeNewLines hands over the lines read since the last call. The reader does
// not keep them, so following a container for a long time uses bounded memory.
func (lr *logReader) takeNewLines() (lines []string, total int, done bool) {
	lr.mu.Lock()
	defer lr.mu.Unlock()

	lines = lr.lines
	lr.lines = nil
	return lines, lr.total, lr.done
}

type LogReaderManager struct {
	logReaderMu     sync.Mutex
	activeLogReader *logReader

	// wrapText controls whether long log lines wrap to the terminal width.
	// When false, lines stay on one row and horizontal scroll is used instead.
	wrapText bool
}

// WrapText reports whether long log lines are wrapped to the terminal width.
func (lrm *LogReaderManager) WrapText() bool {
	return lrm.wrapText
}

// ToggleWrapText toggles line wrapping for the log view.
func (lrm *LogReaderManager) ToggleWrapText() {
	lrm.wrapText = !lrm.wrapText
}

// streamLogsReal creates a command that starts log streaming
func (lrm *LogReaderManager) streamLogsReal(cmd *exec.Cmd) tea.Cmd {
	return func() tea.Msg {
		lrm.stopLogReader()

		lrm.logReaderMu.Lock()
		defer lrm.logReaderMu.Unlock()

		// Create new log reader
		slog.Debug("Creating new log reader",
			slog.String("cmd", cmd.String()))

		lr, err := newLogReader(cmd)
		if err != nil {
			slog.Info("Failed to create log reader",
				slog.String("cmd", cmd.String()),
				slog.Any("error", err))
			return errorMsg{err: err}
		}

		lrm.activeLogReader = lr

		// Send command info message
		cmdStr := strings.Join(lr.cmd.Args, " ")
		return commandExecutedMsg{command: cmdStr, reader: lr}
	}
}

// isActiveLogReader reports whether reader is the stream being displayed.
func (lrm *LogReaderManager) isActiveLogReader(reader *logReader) bool {
	lrm.logReaderMu.Lock()
	defer lrm.logReaderMu.Unlock()
	return lrm.activeLogReader == reader
}

// stopLogReader stops the active log reader
func (lrm *LogReaderManager) stopLogReader() {
	lrm.logReaderMu.Lock()
	defer lrm.logReaderMu.Unlock()

	if lrm.activeLogReader != nil {
		if lrm.activeLogReader.cmd != nil && lrm.activeLogReader.cmd.Process != nil {
			if err := lrm.activeLogReader.cmd.Process.Kill(); err != nil {
				slog.Warn("Failed to kill log reader process in stopLogReader", slog.Any("error", err))
			}
			// Don't wait here as it might block
		}
		lrm.activeLogReader = nil
	}
}

// pollForLogs polls reader for new log lines. Polling ends when the log stream
// ends, or when reader is no longer the active one (the user left the log view
// or opened the logs of another container).
func (lrm *LogReaderManager) pollForLogs(reader *logReader) tea.Cmd {
	return func() tea.Msg {
		lrm.logReaderMu.Lock()
		defer lrm.logReaderMu.Unlock()

		if reader == nil || lrm.activeLogReader != reader {
			return nil
		}

		newLines, total, done := reader.takeNewLines()
		slog.Debug("Got new log lines",
			slog.Int("newLinesCount", len(newLines)))

		if len(newLines) > 0 {
			// Return all new lines at once
			return logLinesMsg{lines: newLines, reader: reader}
		}

		if done {
			// Log streaming finished
			lrm.activeLogReader = nil
			if total == 0 {
				return logLinesMsg{lines: []string{"[No logs available for this container]"}}
			}
			return nil
		}

		// No new lines, continue polling
		return pollLogsContinueMsg{reader: reader}
	}
}
