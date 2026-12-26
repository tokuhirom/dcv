package ui

import (
	"errors"
	"fmt"
	"log/slog"
	"os/exec"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

// RefreshMsg signals that the current view should be refreshed
type RefreshMsg struct{}

// SpinnerTickMsg is sent to animate the loading spinner
type SpinnerTickMsg time.Time

// Update handles messages and updates the model
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		return m.handleKeyPress(msg)

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.Height = msg.Height
		return m, nil

	case logLinesMsg:
		if msg.reader != nil && !m.logViewModel.isActiveLogReader(msg.reader) {
			// The user has already moved on to another log stream.
			return m, nil
		}
		m.logViewModel.LogLines(m, msg.lines)
		if msg.reader == nil {
			return m, nil
		}
		// Continue polling for more logs with a small delay
		return m, tea.Tick(time.Millisecond*50, func(time.Time) tea.Msg {
			return m.logViewModel.pollForLogs(msg.reader)()
		})

	case pollLogsContinueMsg:
		// Continue polling with a delay
		return m, tea.Tick(time.Millisecond*50, func(time.Time) tea.Msg {
			return m.logViewModel.pollForLogs(msg.reader)()
		})

	case commandExecutedMsg:
		// HandleStart polling for logs after command is set
		return m, m.logViewModel.pollForLogs(msg.reader)

	case SpinnerTickMsg:
		// Animate the spinner only when loading
		if m.loading {
			m.spinnerFrame = (m.spinnerFrame + 1) % 10
			return m, tea.Tick(time.Millisecond*100, func(t time.Time) tea.Msg {
				return SpinnerTickMsg(t)
			})
		}
		return m, nil

	case errorMsg:
		m.err = msg.err
		m.loading = false
		return m, nil

	case launchShellMsg:
		// Execute the interactive command in a subprocess
		c := exec.Command("docker", msg.args...)
		return m, tea.ExecProcess(c, func(err error) tea.Msg {
			// After the command exits, we'll get this message
			if !isShellLaunchFailure(err) {
				return nil
			}
			return errorMsg{err: fmt.Errorf("command execution failed: %w, container %s may not contain the %s",
				err,
				msg.container.Title(),
				msg.shell)}
		})

	case commandExecStartedMsg:
		// HandleStart reading output
		return m, m.commandExecutionViewModel.ExecStarted(msg.cmd, msg.output)

	case commandExecOutputMsg:
		return m, m.commandExecutionViewModel.ExecOutput(m, msg.line)

	case commandExecCompleteMsg:
		m.commandExecutionViewModel.Complete(msg.exitCode)
		return m, nil

	case helperInjectorPreparedMsg:
		return m, m.helperInjectorViewModel.Prepared(m, msg)

	case helperInjectorStartedMsg:
		// Start reading output for helper injector
		return m, m.helperInjectorViewModel.ExecStarted(msg.cmd, msg.stdout, msg.stderr)

	case helperInjectorOutputMsg:
		return m, m.helperInjectorViewModel.ExecOutput(msg.output, msg.exitCode)

	case helperInjectorCompleteMsg:
		m.helperInjectorViewModel.Complete(msg.success, msg.err)
		return m, nil

	case RefreshMsg:
		// Handle refresh based on current view. Views that load data turn on
		// the loading indicator in DoLoad; the others have nothing to wait for.
		m.err = nil

		switch m.currentView {
		case ComposeProcessListView:
			return m, m.composeProcessListViewModel.DoLoad(m)
		case DindProcessListView:
			return m, m.dindProcessListViewModel.DoLoad(m)
		case LogView:
			// Logs are continuously streamed, no need to refresh
			return m, nil
		case TopView:
			return m, m.topViewModel.DoLoad(m)
		case StatsView:
			return m, m.statsViewModel.DoLoad(m)
		case ComposeProjectListView:
			return m, m.composeProjectListViewModel.DoLoad(m)
		case DockerContainerListView:
			return m, m.dockerContainerListViewModel.DoLoad(m)
		case ImageListView:
			return m, m.imageListViewModel.DoLoad(m)
		case NetworkListView:
			return m, m.networkListViewModel.DoLoad(m)
		case VolumeListView:
			return m, m.volumeListViewModel.DoLoad(m)
		case FileBrowserView:
			return m, m.fileBrowserViewModel.DoLoad(m)
		case FileContentView:
			// File content doesn't need refresh, it's static
			return m, nil
		case InspectView:
			// Inspect view doesn't need refresh, it's static
			return m, nil
		case HelpView:
			// Help view doesn't need refresh
			return m, nil
		case CommandExecutionView:
			// Command execution is already running, no refresh needed
			return m, nil
		case CommandActionView:
			// Action view doesn't need refresh
			return m, nil
		case ComposeProjectActionView:
			// Action view doesn't need refresh
			return m, nil
		default:
			m.loading = false
			return m, nil
		}

	case autoRefreshTickMsg:
		// Handle auto-refresh for views that support it (without loading indicator)
		switch m.currentView {
		case TopView:
			if m.topViewModel.autoRefresh && msg.seq == m.topViewModel.autoRefreshSeq {
				// Don't show loading indicator for auto-refresh
				return m, tea.Batch(
					m.topViewModel.DoLoadSilent(m),
					m.topViewModel.nextAutoRefresh(),
				)
			}
		case StatsView:
			if m.statsViewModel.autoRefresh && msg.seq == m.statsViewModel.autoRefreshSeq {
				// Don't show loading indicator for auto-refresh
				return m, tea.Batch(
					m.statsViewModel.DoLoadSilent(m),
					m.statsViewModel.nextAutoRefresh(),
				)
			}
		}

		return m, nil

	case containerAutoRefreshTickMsg:
		cmds := []tea.Cmd{m.startContainerAutoRefresh()}
		if m.containerAutoRefresh && !m.containerRefreshInFlight && !m.loading {
			var cmd tea.Cmd
			switch m.currentView {
			case ComposeProcessListView:
				cmd = m.composeProcessListViewModel.DoLoadSilent(m)
			case DindProcessListView:
				cmd = m.dindProcessListViewModel.DoLoadSilent(m)
			case DockerContainerListView:
				cmd = m.dockerContainerListViewModel.DoLoadSilent(m)
			}
			if cmd != nil {
				cmds = append(cmds, cmd)
			}
		}
		return m, tea.Batch(cmds...)

	case dockerContainersLoadedMsg:
		if msg.seq != m.containerLoadSeq {
			// A newer load has been requested; drop this stale response.
			return m, nil
		}
		m.containerRefreshInFlight = false
		if isContainerRefreshView(m.currentView) {
			m.loading = false
		}
		return m.dockerContainerListViewModel.Update(m, msg)

	case composeProcessesLoadedMsg:
		if msg.seq != m.containerLoadSeq {
			// A newer load has been requested; drop this stale response.
			return m, nil
		}
		m.containerRefreshInFlight = false
		if isContainerRefreshView(m.currentView) {
			m.loading = false
		}
		return m.composeProcessListViewModel.Update(m, msg)

	case dindContainersLoadedMsg:
		if msg.seq != m.containerLoadSeq {
			// A newer load has been requested; drop this stale response.
			return m, nil
		}
		m.containerRefreshInFlight = false
		if isContainerRefreshView(m.currentView) {
			m.loading = false
		}
		return m.dindProcessListViewModel.Update(m, msg)

	default:
		// if UpdateAware
		vm := m.GetCurrentViewModel()
		slog.Debug("Update method needs to call UpdateAware",
			slog.String("ViewType", m.currentView.String()))
		if aware, ok := vm.(UpdateAware); ok {
			// Call the Update method on the current view model
			return aware.Update(m, msg)
		}
		return m, nil
	}
}

// isShellLaunchFailure reports whether an interactive docker exec failed to run
// the shell. A shell exits with the status of its last command, so any other
// non-zero status is a normal way to leave it.
func isShellLaunchFailure(err error) bool {
	if err == nil {
		return false
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		// 125: docker itself failed, 126: not executable, 127: not found
		code := exitErr.ExitCode()
		return code >= 125 && code <= 127
	}
	return true
}

func isContainerRefreshView(view ViewType) bool {
	switch view {
	case ComposeProcessListView, DindProcessListView, DockerContainerListView:
		return true
	default:
		return false
	}
}

func (m *Model) startContainerAutoRefresh() tea.Cmd {
	return tea.Tick(2*time.Second, func(time.Time) tea.Msg {
		return containerAutoRefreshTickMsg{}
	})
}

func (m *Model) handleKeyPress(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	// Handle command mode first
	if m.commandViewModel.commandMode {
		return m.commandViewModel.HandleKeys(m, msg)
	}

	// Handle quit confirmation dialog
	if m.quitConfirmation {
		return m.handleQuitConfirmation(msg)
	}

	// Handle command execution confirmation dialog
	if m.currentView == CommandExecutionView && m.commandExecutionViewModel.pendingConfirmation {
		switch msg.String() {
		case "y", "Y":
			cmd := m.commandExecutionViewModel.HandleConfirmation(m, true)
			return m, cmd
		case "n", "N", "esc":
			cmd := m.commandExecutionViewModel.HandleConfirmation(m, false)
			return m, cmd
		default:
			// Ignore other keys during confirmation
			return m, nil
		}
	}

	// Handle input mode in FileBrowserActionView
	if m.currentView == FileBrowserActionView && m.fileBrowserActionViewModel.inputMode {
		return m.fileBrowserActionViewModel.HandleInput(m, msg)
	}

	// Handle search mode
	if m.currentView == LogView && m.logViewModel.searchMode {
		return m.handleSearchMode(msg, &m.logViewModel.SearchViewModel)
	} else if m.currentView == InspectView && m.inspectViewModel.searchMode {
		return m.handleSearchMode(msg, &m.inspectViewModel.SearchViewModel)
	}

	// Handle container search mode
	vm := m.GetCurrentViewModel()
	if searchable, ok := vm.(ContainerSearchAware); ok {
		if searchable.IsSearchActive() {
			return m, searchable.HandleSearchInput(m, msg)
		}
	}

	// Handle filter mode
	if m.currentView == LogView && m.logViewModel.filterMode {
		return m.handleFilterMode(msg)
	}

	if msg.Code == tea.KeyLeft || msg.Code == tea.KeyRight {
		if isNavigationTabView(m.currentView) {
			direction := -1
			if msg.Code == tea.KeyRight {
				direction = 1
			}
			return m.navigateNavigationTab(direction)
		}
	}

	handler, ok := m.globalKeymap[msg.String()]
	if ok {
		return handler(msg)
	}

	// Handle view-specific keys
	return m.handleViewKeys(msg)
}

// handleViewKeys handles key presses for the current view using the generic keymap
func (m *Model) handleViewKeys(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	// Special case for ComposeProcessListView logging
	if m.currentView == ComposeProcessListView {
		slog.Info(fmt.Sprintf("Key: %s", msg.String()),
			slog.Bool("ok", m.composeProcessListViewKeymap != nil),
			slog.Any("handler", m.composeProcessListViewKeymap))
	}

	keymap := m.GetViewKeymap(m.currentView)
	if keymap != nil {
		handler, ok := keymap[msg.String()]
		if ok {
			return handler(msg)
		}
	}
	return m, nil
}

func (m *Model) handleSearchMode(msg tea.KeyPressMsg, searchViewModel *SearchViewModel) (tea.Model, tea.Cmd) {
	performSearch := func() {
		switch m.currentView {
		case LogView:
			m.logViewModel.PerformLogSearch(m)
		case InspectView:
			m.inspectViewModel.PerformSearch(m, strings.Split(m.inspectViewModel.inspectContent, "\n"), func(scrollY int) { m.inspectViewModel.inspectScrollY = scrollY })
		default:
			panic("unhandled default case")
		}
	}

	// TODO: support CtrlD/Del
	switch msg.Code {
	case tea.KeyEsc:
		if m.currentView == LogView {
			m.logViewModel.logSearchMatches = nil
		}
		searchViewModel.InputEscape()
		return m, nil

	case tea.KeyEnter:
		searchViewModel.searchMode = false
		performSearch()
		return m, nil

	case tea.KeyBackspace:
		updated := searchViewModel.DeleteLastChar()
		if updated {
			performSearch()
		}
		return m, nil

	case tea.KeyLeft:
		searchViewModel.CursorLeft()
		return m, nil

	case tea.KeyRight:
		searchViewModel.CursorRight()
		return m, nil

	default:
		switch {
		case isCtrlKey(msg, 'h'):
			updated := searchViewModel.DeleteLastChar()
			if updated {
				performSearch()
			}
		case isCtrlKey(msg, 'b'):
			searchViewModel.CursorLeft()
		case isCtrlKey(msg, 'f'):
			searchViewModel.CursorRight()
		case isCtrlKey(msg, 'i'):
			searchViewModel.ToggleIgnoreCase()
			performSearch()
		case isCtrlKey(msg, 'r'):
			searchViewModel.ToggleRegex()
			performSearch()
		case len(msg.Text) > 0:
			searchViewModel.AppendString(msg.Text)
			performSearch()
		}
		return m, nil
	}
}

func (m *Model) handleQuitConfirmation(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "y", "Y":
		// Confirm quit
		m.quitConfirmation = false
		return m, tea.Quit
	case "n", "N", "esc":
		// Cancel quit
		m.quitConfirmation = false
		return m, nil
	}
	return m, nil
}

func (m *Model) handleFilterMode(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	// Check if ESC was pressed to clear filter
	if msg.Code == tea.KeyEsc {
		m.logViewModel.ClearFilter()
		m.logViewModel.scrollToTop()
		m.logViewModel.PerformLogSearch(m)
		return m, nil
	}

	perform := m.logViewModel.HandleKey(msg)
	if perform {
		m.logViewModel.performFilter()
		m.logViewModel.PerformLogSearch(m)
	}
	return m, nil
}
