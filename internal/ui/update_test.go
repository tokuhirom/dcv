package ui

import (
	"errors"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/tokuhirom/dcv/internal/docker"

	"github.com/tokuhirom/dcv/internal/models"
)

func TestHandleKeyPress(t *testing.T) {
	tests := []struct {
		name        string
		model       Model
		key         tea.KeyPressMsg
		wantView    ViewType
		wantLoading bool
		checkFunc   func(t *testing.T, m *Model)
	}{
		{
			name: "navigate down in process list",
			model: Model{
				currentView: ComposeProcessListView,
				composeProcessListViewModel: ComposeProcessListViewModel{
					composeContainers: []models.ComposeContainer{
						{Name: "web-1"},
						{Name: "db-1"},
					},
					TableViewModel: TableViewModel{Cursor: 0},
				},
			},
			key:      newSpecialKey(tea.KeyDown),
			wantView: ComposeProcessListView,
			checkFunc: func(t *testing.T, m *Model) {
				assert.Equal(t, 1, m.composeProcessListViewModel.Cursor)
			},
		},
		{
			name: "navigate up in process list",
			model: Model{
				currentView: ComposeProcessListView,
				composeProcessListViewModel: ComposeProcessListViewModel{
					composeContainers: []models.ComposeContainer{
						{Name: "web-1"},
						{Name: "db-1"},
					},
					TableViewModel: TableViewModel{Cursor: 1},
				},
			},
			key:      newSpecialKey(tea.KeyUp),
			wantView: ComposeProcessListView,
			checkFunc: func(t *testing.T, m *Model) {
				assert.Equal(t, 0, m.composeProcessListViewModel.Cursor)
			},
		},
		{
			name: "enter log view",
			model: Model{
				currentView: ComposeProcessListView,
				composeProcessListViewModel: ComposeProcessListViewModel{
					composeContainers: []models.ComposeContainer{
						{Name: "web-1"},
					},
					TableViewModel: TableViewModel{Cursor: 0},
				},
			},
			key:      newSpecialKey(tea.KeyEnter),
			wantView: LogView,
			checkFunc: func(t *testing.T, m *Model) {
				assert.Equal(t, "web-1", m.logViewModel.container.GetName())
			},
		},
		{
			name: "enter dind view",
			model: Model{
				currentView: ComposeProcessListView,
				composeProcessListViewModel: ComposeProcessListViewModel{
					composeContainers: []models.ComposeContainer{
						{
							Name:    "dind-1",
							Command: "dockerd",
						},
					},
					TableViewModel: TableViewModel{Cursor: 0},
				},
			},
			key:         newKeyPress("d"),
			wantView:    DindProcessListView,
			wantLoading: true,
			checkFunc: func(t *testing.T, m *Model) {
				assert.Equal(t, "dind-1", m.dindProcessListViewModel.hostContainer.GetName())
			},
		},
		{
			name: "quit from process list",
			model: Model{
				currentView: ComposeProcessListView,
			},
			key:      newKeyPress("q"),
			wantView: ComposeProcessListView,
		},
		{
			name: "escape from log view",
			model: Model{
				currentView: LogView,
				viewHistory: []ViewType{ComposeProcessListView},
				logViewModel: LogViewModel{
					container: docker.NewContainer("web-1", "web-1", "web-1", "running"),
				},
			},
			key:      newSpecialKey(tea.KeyEsc),
			wantView: ComposeProcessListView,
		},
		{
			name: "scroll down in log view",
			model: Model{
				currentView: LogView,
				Height:      10,
				logViewModel: LogViewModel{
					logs:       []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10"},
					logScrollY: 0,
				},
			},
			key:      newKeyPress("j"),
			wantView: LogView,
			checkFunc: func(t *testing.T, m *Model) {
				assert.Equal(t, 1, m.logViewModel.logScrollY)
			},
		},
		{
			name: "jump to end in log view",
			model: Model{
				currentView: LogView,
				Height:      5,
				logViewModel: LogViewModel{
					logs:       []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10"},
					logScrollY: 0,
				},
			},
			key:      newKeyPress("G"),
			wantView: LogView,
			checkFunc: func(t *testing.T, m *Model) {
				assert.Equal(t, 9, m.logViewModel.logScrollY) // 10 logs - (5 Height - 4 ui elements) = 9
			},
		},
		{
			name: "enter search mode",
			model: Model{
				currentView: LogView,
			},
			key:      newKeyPress("/"),
			wantView: LogView,
			checkFunc: func(t *testing.T, m *Model) {
				assert.True(t, m.logViewModel.searchMode)
				assert.Equal(t, "", m.logViewModel.searchText)
			},
		},
		{
			name: "refresh process list",
			model: Model{
				currentView: ComposeProcessListView,
			},
			key:         newKeyPress("r"),
			wantView:    ComposeProcessListView,
			wantLoading: false, // Loading is set in Update when handling RefreshMsg, not in the key handler
		},
	}

	for i := range tests {
		tt := &tests[i]
		t.Run(tt.name, func(t *testing.T) {
			// Initialize key handlers for the test model
			tt.model.initializeKeyHandlers()

			// Build rows for compose process list if needed
			if tt.model.currentView == ComposeProcessListView && len(tt.model.composeProcessListViewModel.composeContainers) > 0 {
				tt.model.composeProcessListViewModel.SetRows(
					tt.model.composeProcessListViewModel.buildRows(),
					tt.model.ViewHeight(),
				)
			}

			newModel, _ := tt.model.handleKeyPress(tt.key)
			m := newModel.(*Model)

			assert.Equal(t, tt.wantView, m.currentView)
			if tt.checkFunc != nil {
				tt.checkFunc(t, m)
			}
		})
	}
}

func TestNavigationTabArrows(t *testing.T) {
	model := Model{currentView: DockerContainerListView}
	model.initializeKeyHandlers()

	newModel, cmd := model.handleKeyPress(newSpecialKey(tea.KeyRight))
	m := newModel.(*Model)
	assert.Equal(t, ComposeProjectListView, m.currentView)
	assert.NotNil(t, cmd)

	newModel, cmd = m.handleKeyPress(newSpecialKey(tea.KeyLeft))
	m = newModel.(*Model)
	assert.Equal(t, DockerContainerListView, m.currentView)
	assert.NotNil(t, cmd)

	model = Model{
		currentView: LogView,
		logViewModel: LogViewModel{
			SearchViewModel: SearchViewModel{searchMode: true, searchText: "abc"},
		},
	}
	model.initializeKeyHandlers()
	newModel, _ = model.handleKeyPress(newSpecialKey(tea.KeyRight))
	m = newModel.(*Model)
	assert.Equal(t, LogView, m.currentView)
	assert.Equal(t, 1, m.logViewModel.searchCursorPos)

	model = Model{
		currentView: LogView,
		width:       10,
		logViewModel: LogViewModel{
			logs:             []string{"a very long log line"},
			LogReaderManager: LogReaderManager{wrapText: false},
		},
	}
	model.initializeKeyHandlers()
	newModel, _ = model.handleKeyPress(newSpecialKey(tea.KeyRight))
	m = newModel.(*Model)
	assert.Equal(t, LogView, m.currentView)
	assert.Equal(t, 1, m.logViewModel.logScrollX)
}

func TestContainerAutoRefreshLifecycle(t *testing.T) {
	model := Model{
		currentView:          DockerContainerListView,
		containerAutoRefresh: true,
	}

	newModel, cmd := model.Update(containerAutoRefreshTickMsg{})
	m := newModel.(*Model)
	assert.NotNil(t, cmd)
	assert.True(t, m.containerRefreshInFlight)

	newModel, _ = m.Update(containerAutoRefreshTickMsg{})
	m = newModel.(*Model)
	assert.True(t, m.containerRefreshInFlight)

	previous := []models.DockerContainer{{ID: "keep", Names: "keep"}}
	m.dockerContainerListViewModel.dockerContainers = previous
	newModel, _ = m.Update(dockerContainersLoadedMsg{
		err: errors.New("docker unavailable"),
		seq: m.containerLoadSeq,
	})
	m = newModel.(*Model)
	assert.False(t, m.containerRefreshInFlight)
	assert.Equal(t, previous, m.dockerContainerListViewModel.dockerContainers)
	assert.ErrorContains(t, m.err, "docker unavailable")
}

func TestContainerExplicitLoadNotDroppedDuringAutoRefresh(t *testing.T) {
	model := &Model{
		currentView:          DockerContainerListView,
		containerAutoRefresh: true,
	}

	// A background refresh is in flight.
	newModel, _ := model.Update(containerAutoRefreshTickMsg{})
	m := newModel.(*Model)
	require.True(t, m.containerRefreshInFlight)
	silentSeq := m.containerLoadSeq

	// An explicit load (e.g. toggling "all") must still be issued.
	cmd := m.dockerContainerListViewModel.DoLoad(m)
	assert.NotNil(t, cmd)
	assert.Greater(t, m.containerLoadSeq, silentSeq)

	// The stale background response is dropped.
	stale := []models.DockerContainer{{ID: "stale", Names: "stale"}}
	newModel, _ = m.Update(dockerContainersLoadedMsg{containers: stale, seq: silentSeq})
	m = newModel.(*Model)
	assert.True(t, m.containerRefreshInFlight)
	assert.Empty(t, m.dockerContainerListViewModel.dockerContainers)

	// The latest response is applied.
	fresh := []models.DockerContainer{{ID: "fresh", Names: "fresh"}}
	newModel, _ = m.Update(dockerContainersLoadedMsg{containers: fresh, seq: m.containerLoadSeq})
	m = newModel.(*Model)
	assert.False(t, m.containerRefreshInFlight)
	assert.Equal(t, fresh, m.dockerContainerListViewModel.dockerContainers)
}

func TestContainerRefreshPreservesSelection(t *testing.T) {
	model := Model{
		currentView: DockerContainerListView,
		Height:      30,
		dockerContainerListViewModel: DockerContainerListViewModel{
			dockerContainers: []models.DockerContainer{
				{ID: "first", Names: "first"},
				{ID: "selected", Names: "selected"},
			},
			TableViewModel: TableViewModel{Cursor: 1},
		},
	}
	model.dockerContainerListViewModel.Loaded(&model, []models.DockerContainer{
		{ID: "selected", Names: "selected"},
		{ID: "first", Names: "first"},
	})

	assert.Equal(t, 0, model.dockerContainerListViewModel.Cursor)
}

func TestHandleSearchMode(t *testing.T) {
	tests := []struct {
		name           string
		model          Model
		key            tea.KeyPressMsg
		wantSearchMode bool
		wantSearchText string
	}{
		{
			name: "type in search mode",
			model: Model{
				currentView: LogView,
				logViewModel: LogViewModel{
					SearchViewModel: SearchViewModel{
						searchMode:      true,
						searchText:      "err",
						searchCursorPos: 3, // at end of "err"
					},
				},
			},
			key:            newKeyPress("o"),
			wantSearchMode: true,
			wantSearchText: "erro",
		},
		{
			name: "backspace in search mode",
			model: Model{
				currentView: LogView,
				logViewModel: LogViewModel{
					SearchViewModel: SearchViewModel{
						searchMode:      true,
						searchText:      "error",
						searchCursorPos: 5, // at end of "error"
					},
				},
			},
			key:            newSpecialKey(tea.KeyBackspace),
			wantSearchMode: true,
			wantSearchText: "erro",
		},
		{
			name: "escape search mode",
			model: Model{
				currentView: LogView,
				logViewModel: LogViewModel{
					SearchViewModel: SearchViewModel{
						searchMode: true,
						searchText: "error",
					},
				},
			},
			key:            newSpecialKey(tea.KeyEsc),
			wantSearchMode: false,
			wantSearchText: "",
		},
		{
			name: "enter to confirm search",
			model: Model{
				currentView: LogView,
				logViewModel: LogViewModel{
					SearchViewModel: SearchViewModel{
						searchMode: true,
						searchText: "error",
					},
				},
			},
			key:            newSpecialKey(tea.KeyEnter),
			wantSearchMode: false,
			wantSearchText: "error",
		},
	}

	for i := range tests {
		tt := &tests[i]
		t.Run(tt.name, func(t *testing.T) {
			// Initialize key handlers for the test model
			tt.model.initializeKeyHandlers()

			newModel, _ := tt.model.handleSearchMode(tt.key, &tt.model.logViewModel.SearchViewModel)
			m := newModel.(*Model)

			assert.Equal(t, tt.wantSearchMode, m.logViewModel.searchMode)
			assert.Equal(t, tt.wantSearchText, m.logViewModel.searchText)
		})
	}
}

func TestLogFilterRemainsAppliedToLiveLogs(t *testing.T) {
	model := Model{
		currentView: LogView,
		width:       100,
		Height:      12,
		logViewModel: LogViewModel{
			logs: []string{"error one", "info only"},
		},
	}
	model.logViewModel.HandleFilter()
	model.logViewModel.filterText = "error"
	model.logViewModel.filterCursorPos = len("error")
	model.initializeKeyHandlers()
	model.handleFilterMode(newSpecialKey(tea.KeyEnter))

	assert.False(t, model.logViewModel.filterMode)
	assert.True(t, model.logViewModel.filterActive)
	assert.Equal(t, []string{"error one"}, model.logViewModel.displayLogs())

	model.logViewModel.searchText = "two"
	model.logViewModel.PerformLogSearch(&model)
	assert.Empty(t, model.logViewModel.logSearchMatches)

	model.logViewModel.LogLines(&model, []string{"error two", "info two"})
	assert.Equal(t, []string{"error one", "error two"}, model.logViewModel.displayLogs())
	assert.Equal(t, []logSearchMatch{{lineIndex: 1, start: 6, end: 9}}, model.logViewModel.logSearchMatches)
}

func TestHandleDindListKeys(t *testing.T) {
	model := Model{
		currentView: DindProcessListView,
		dindProcessListViewModel: DindProcessListViewModel{
			hostContainer: docker.NewDindContainer("dind-1", "dind-1", "dind-1", "dind-1", "running"),
			dindContainers: []models.DockerContainer{
				{ID: "abc123", Names: "test-1"},
				{ID: "def456", Names: "test-2"},
			},
			TableViewModel: TableViewModel{Cursor: 0},
		},
	}
	// Initialize key handlers
	model.initializeKeyHandlers()

	// Build rows for table navigation
	model.dindProcessListViewModel.SetRows(
		model.dindProcessListViewModel.buildRows(),
		model.ViewHeight(),
	)

	// Test navigation
	newModel, _ := model.handleViewKeys(newSpecialKey(tea.KeyDown))
	m := newModel.(*Model)
	assert.Equal(t, 1, m.dindProcessListViewModel.Cursor)

	// Test entering log view
	newModel, cmd := m.handleViewKeys(newSpecialKey(tea.KeyEnter))
	m = newModel.(*Model)
	assert.Equal(t, LogView, m.currentView)
	assert.NotNil(t, cmd)

	// Test escape - add viewHistory for proper navigation
	model.currentView = DindProcessListView
	model.viewHistory = []ViewType{ComposeProcessListView}
	newModel, _ = model.handleViewKeys(newSpecialKey(tea.KeyEsc))
	m = newModel.(*Model)
	assert.Equal(t, ComposeProcessListView, m.currentView)
}

func TestUpdateMessages(t *testing.T) {
	model := NewModel(ComposeProcessListView)

	// Test window size message
	newModel, _ := model.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m := newModel.(*Model)
	assert.Equal(t, 100, m.width)
	assert.Equal(t, 30, m.Height)

	// Test composeContainers loaded message
	processes := []models.ComposeContainer{
		{Name: "test-1"},
	}
	newModel, _ = m.Update(composeProcessesLoadedMsg{processes: processes})
	m = newModel.(*Model)
	assert.Equal(t, processes, m.composeProcessListViewModel.composeContainers)
	assert.False(t, m.loading)

	// Test error message
	testErr := errors.New("test error")
	newModel, _ = m.Update(errorMsg{err: testErr})
	m = newModel.(*Model)
	assert.Equal(t, testErr, m.err)
	assert.False(t, m.loading)

	// Test log lines message (status messages are now handled same as regular logs)
	m.currentView = LogView
	m.Height = 10
	newModel, cmd := m.Update(logLinesMsg{lines: []string{"[Log reader stopped]"}})
	m = newModel.(*Model)
	assert.Contains(t, m.logViewModel.logs, "[Log reader stopped]")
	assert.Nil(t, cmd) // No reader to continue polling

	// Test log lines message (for actual log streaming)
	m.logViewModel.logs = []string{} // Reset logs
	reader := &logReader{}
	m.logViewModel.activeLogReader = reader
	newModel, cmd = m.Update(logLinesMsg{lines: []string{"log line 1", "log line 2"}, reader: reader})
	m = newModel.(*Model)
	assert.Contains(t, m.logViewModel.logs, "log line 1")
	assert.Contains(t, m.logViewModel.logs, "log line 2")
	assert.NotNil(t, cmd) // Should continue streaming

	// Test dind composeContainers loaded through dindProcessListViewModel
	// Since dindContainersLoadedMsg is now internal to the view, we test it via the ViewModel's Update method
	containers := []models.DockerContainer{
		{ID: "abc123", Names: "test-container"},
	}
	m.currentView = DindProcessListView
	newModel, _ = m.dindProcessListViewModel.Update(m, dindContainersLoadedMsg{containers: containers})
	m = newModel.(*Model)
	assert.Equal(t, containers, m.dindProcessListViewModel.dindContainers)
	assert.False(t, m.loading)
}

func TestBoundaryConditions(t *testing.T) {
	// Test navigation at boundaries
	model := Model{
		currentView: ComposeProcessListView,
		composeProcessListViewModel: ComposeProcessListViewModel{
			composeContainers: []models.ComposeContainer{
				{Name: "test-1"},
			},
			TableViewModel: TableViewModel{Cursor: 0},
		},
	}
	model.Init() // Initialize key handlers

	// Try to go up at the top
	newModel, _ := model.Update(newSpecialKey(tea.KeyUp))
	m := newModel.(*Model)
	assert.Equal(t, 0, m.composeProcessListViewModel.Cursor) // Should stay at 0

	// Try to go down at the bottom
	newModel, _ = m.Update(newSpecialKey(tea.KeyDown))
	m = newModel.(*Model)
	assert.Equal(t, 0, m.composeProcessListViewModel.Cursor) // Should stay at 0 (only one item)

	// Test with empty list
	model.composeProcessListViewModel.composeContainers = []models.ComposeContainer{}
	newModel, _ = model.Update(newSpecialKey(tea.KeyEnter))
	m = newModel.(*Model)
	assert.Equal(t, ComposeProcessListView, m.currentView) // Should stay in process list
}

func TestQuitBehaviorInDifferentViews(t *testing.T) {
	// From process list - should show quit confirmation
	model := Model{currentView: ComposeProcessListView}
	model.initializeKeyHandlers() // Initialize key handlers to register global 'q' handler
	newModel, cmd := model.handleKeyPress(newKeyPress("q"))
	m := newModel.(*Model)
	assert.True(t, m.quitConfirmation)
	assert.Nil(t, cmd) // No command yet, just showing confirmation

	// From log view - should now show quit confirmation
	model = Model{currentView: LogView}
	model.initializeKeyHandlers() // Initialize key handlers to register global 'q' handler
	newModel, cmd = model.handleKeyPress(newKeyPress("q"))
	m = newModel.(*Model)
	assert.Equal(t, LogView, m.currentView) // View should not change
	assert.True(t, m.quitConfirmation)
	assert.Nil(t, cmd)

	// From dind view - should now show quit confirmation
	model = Model{currentView: DindProcessListView}
	model.initializeKeyHandlers() // Initialize key handlers to register global 'q' handler
	newModel, cmd = model.handleKeyPress(newKeyPress("q"))
	m = newModel.(*Model)
	assert.Equal(t, DindProcessListView, m.currentView) // View should not change
	assert.True(t, m.quitConfirmation)
	assert.Nil(t, cmd)
}

func TestFileBrowserParentDirectory(t *testing.T) {
	// Test 'u' key to go to parent directory
	dockerClient := docker.NewClient()
	container := docker.NewContainer("test-container", "test", "test", "running")
	model := Model{
		currentView:  FileBrowserView,
		dockerClient: dockerClient,
		fileBrowserViewModel: FileBrowserViewModel{
			browsingContainer: container,
			currentPath:       "/app/src",
			pathHistory:       []string{"/", "/app", "/app/src"},
			containerFiles: []models.ContainerFile{
				{Name: "..", IsDir: true},
				{Name: "file.txt", IsDir: false},
			},
		},
	}
	model.initializeKeyHandlers()

	// Press 'u' to go to parent directory
	newModel, cmd := model.handleKeyPress(newKeyPress("u"))
	m := newModel.(*Model)

	assert.Equal(t, "/app", m.fileBrowserViewModel.currentPath)
	assert.Equal(t, 4, len(m.fileBrowserViewModel.pathHistory)) // Should have added parent to history
	assert.True(t, m.loading)
	assert.Equal(t, 0, m.fileBrowserViewModel.Cursor) // Should reset selection
	assert.NotNil(t, cmd)                             // Should trigger loading parent directory files

	// Test at root directory - should not change
	model.fileBrowserViewModel.currentPath = "/"
	model.fileBrowserViewModel.pathHistory = []string{"/"}
	model.loading = false

	newModel, cmd = model.handleKeyPress(newKeyPress("u"))
	m = newModel.(*Model)

	assert.Equal(t, "/", m.fileBrowserViewModel.currentPath) // Should stay at root
	assert.Equal(t, 1, len(m.fileBrowserViewModel.pathHistory))
	assert.False(t, m.loading) // Should not trigger loading
	assert.Nil(t, cmd)         // No command when already at root
}

func TestContainerAutoRefreshDisabled(t *testing.T) {
	m := NewModel(DockerContainerListView)
	assert.True(t, m.containerAutoRefresh)
	m.SetContainerAutoRefresh(false)
	m.loading = false

	updated, _ := m.Update(containerAutoRefreshTickMsg{})
	m = updated.(*Model)
	assert.False(t, m.containerRefreshInFlight)

	updated, _ = m.CmdToggleContainerAutoRefresh(tea.KeyPressMsg{})
	m = updated.(*Model)
	updated, _ = m.Update(containerAutoRefreshTickMsg{})
	m = updated.(*Model)
	assert.True(t, m.containerRefreshInFlight)
}
