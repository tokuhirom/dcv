package ui

import (
	"errors"
	"os/exec"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/tokuhirom/dcv/internal/docker"
	"github.com/tokuhirom/dcv/internal/models"
)

func TestViewKeysAreNotShadowedByGlobalKeys(t *testing.T) {
	m := NewModel(DockerContainerListView)
	m.initializeKeyHandlers()

	for view := ComposeProcessListView; view.String() != "Unknown View"; view++ {
		handlers := m.GetViewKeyHandlers(view)
		if handlers == nil {
			break
		}
		for _, handler := range handlers {
			for _, key := range handler.Keys {
				_, global := m.globalKeymap[key]
				assert.False(t, global, "%s: %q (%s) is unreachable, a global key uses it", view, key, handler.Description)
			}
		}
	}
}

func TestRefreshDoesNotLeaveStaticViewsLoading(t *testing.T) {
	for _, view := range []ViewType{LogView, HelpView, InspectView, FileContentView, CommandExecutionView, FileBrowserActionView} {
		m := NewModel(view)
		m.loading = false
		_, _ = m.Update(RefreshMsg{}) // e.g. sent when the navbar is toggled
		assert.False(t, m.loading, view.String())
	}
}

func TestLeavingAViewCancelsItsLoadingState(t *testing.T) {
	m := NewModel(DockerContainerListView)
	m.loading = false
	_ = m.volumeListViewModel.Show(m)
	require.True(t, m.loading)

	_ = m.volumeListViewModel.HandleBack(m)
	assert.Equal(t, DockerContainerListView, m.currentView)
	assert.False(t, m.loading)
}

func TestLogPollingStops(t *testing.T) {
	t.Run("when the view was left", func(t *testing.T) {
		vm := &LogViewModel{}
		assert.Nil(t, vm.pollForLogs(&logReader{})())
	})

	t.Run("when a container without logs has exited", func(t *testing.T) {
		m := NewModel(LogView)
		reader := &logReader{done: true}
		m.logViewModel.activeLogReader = reader

		msg := m.logViewModel.pollForLogs(reader)()
		_, cmd := m.Update(msg)
		assert.Equal(t, []string{"[No logs available for this container]"}, m.logViewModel.logs)
		assert.Nil(t, cmd)
	})

	t.Run("lines of a previous stream are dropped", func(t *testing.T) {
		m := NewModel(LogView)
		m.logViewModel.activeLogReader = &logReader{}
		_, cmd := m.Update(logLinesMsg{lines: []string{"other container"}, reader: &logReader{}})
		assert.Empty(t, m.logViewModel.logs)
		assert.Nil(t, cmd)
	})
}

func TestReadLinesHasNoLengthLimit(t *testing.T) {
	long := strings.Repeat("x", 200*1024)
	var got []string
	require.NoError(t, readLines(strings.NewReader("a\r\n"+long+"\n\nlast"), func(line string) {
		got = append(got, line)
	}))
	assert.Equal(t, []string{"a", long, "", "last"}, got)
}

func TestShellLaunchFailure(t *testing.T) {
	exitWith := func(code string) error {
		return exec.Command("sh", "-c", "exit "+code).Run()
	}
	assert.False(t, isShellLaunchFailure(nil))
	assert.False(t, isShellLaunchFailure(exitWith("1")))
	assert.False(t, isShellLaunchFailure(exitWith("130")))
	assert.True(t, isShellLaunchFailure(exitWith("126")))
	assert.True(t, isShellLaunchFailure(exitWith("127")))
	assert.True(t, isShellLaunchFailure(errors.New("docker not found")))
}

func TestComposeCommandsSelectTheProjectFiles(t *testing.T) {
	project := models.ComposeProject{Name: "app", Status: "running(1)", ConfigFiles: "/a/compose.yml,/a/override.yml"}

	for name, tt := range map[string]struct {
		run  func(m *Model) (tea.Model, tea.Cmd)
		want string
	}{
		"up":    {func(m *Model) (tea.Model, tea.Cmd) { return m.CmdComposeUp(tea.KeyPressMsg{}) }, "up -d"},
		"build": {func(m *Model) (tea.Model, tea.Cmd) { return m.CmdComposeBuild(tea.KeyPressMsg{}) }, "build"},
		"pull":  {func(m *Model) (tea.Model, tea.Cmd) { return m.CmdComposePull(tea.KeyPressMsg{}) }, "pull"},
	} {
		t.Run(name, func(t *testing.T) {
			m := NewModel(ComposeProjectListView)
			m.composeProjectListViewModel.projects = []models.ComposeProject{project}
			_, _ = tt.run(m)
			assert.Equal(t, "docker compose -p app -f /a/compose.yml -f /a/override.yml "+tt.want, m.commandExecutionViewModel.cmdString)
		})
	}
}

func TestFileBrowserDeleteArgs(t *testing.T) {
	file := &models.ContainerFile{Name: "it's $(odd)"}

	m := NewModel(FileBrowserActionView)
	container := docker.NewContainer("cid", "web", "web", "running")
	m.fileBrowserActionViewModel.Initialize(file, container, "/data")
	_ = m.fileBrowserActionViewModel.handleDelete(m, file, container)
	assert.Equal(t, []string{"exec", "cid", "rm", "-f", "--", "/data/it's $(odd)"}, m.commandExecutionViewModel.pendingArgs)

	m = NewModel(FileBrowserActionView)
	dind := docker.NewDindContainer("host", "dind", "cid", "web", "running")
	m.fileBrowserActionViewModel.Initialize(file, dind, "/data")
	_ = m.fileBrowserActionViewModel.handleDelete(m, file, dind)
	assert.Equal(t, []string{"exec", "host", "docker", "exec", "cid", "rm", "-f", "--", "/data/it's $(odd)"}, m.commandExecutionViewModel.pendingArgs)
	for _, action := range m.fileBrowserActionViewModel.actions {
		assert.NotEqual(t, "Copy to Local", action.Name)
	}
}

func TestAutoRefreshRunsOneLoop(t *testing.T) {
	m := NewModel(DockerContainerListView)
	_ = m.statsViewModel.Show(m)
	stale := autoRefreshTickMsg{seq: m.statsViewModel.autoRefreshSeq}
	_ = m.statsViewModel.Show(m)

	_, cmd := m.Update(stale)
	assert.Nil(t, cmd, "a superseded loop must end")
	_, cmd = m.Update(autoRefreshTickMsg{seq: m.statsViewModel.autoRefreshSeq})
	assert.NotNil(t, cmd)
}

func TestReverseSortIsStable(t *testing.T) {
	vm := &StatsViewModel{sortField: StatsSortByCPU, sortReverse: true, stats: []models.ContainerStats{
		{Name: "a", CPUPerc: "0.00%"}, {Name: "b", CPUPerc: "0.00%"}, {Name: "c", CPUPerc: "5.00%"},
	}}
	for range 3 {
		vm.sortStats()
		assert.Equal(t, "c", vm.stats[0].Name)
		assert.Equal(t, "a", vm.stats[1].Name)
		assert.Equal(t, "b", vm.stats[2].Name)
	}
}
