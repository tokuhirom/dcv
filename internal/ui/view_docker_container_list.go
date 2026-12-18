package ui

import (
	"log/slog"
	"strings"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/tokuhirom/dcv/internal/docker"

	"github.com/tokuhirom/dcv/internal/models"
)

type dockerContainersLoadedMsg struct {
	containers []models.DockerContainer
	err        error
	// seq identifies the load request; stale responses are dropped.
	seq uint64
}

var _ ContainerAware = (*DockerContainerListViewModel)(nil)
var _ UpdateAware = (*DockerContainerListViewModel)(nil)
var _ ContainerSearchAware = (*DockerContainerListViewModel)(nil)

type DockerContainerListViewModel struct {
	TableViewModel
	dockerContainers []models.DockerContainer
	showAll          bool
}

func (m *DockerContainerListViewModel) Init(_ *Model) {
	m.InitTableViewModel(func() {
		m.performSearch()
	})
}

func (m *DockerContainerListViewModel) Update(model *Model, msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case dockerContainersLoadedMsg:
		if model.currentView == DockerContainerListView {
			model.loading = false
		}
		if msg.err != nil {
			if model.currentView == DockerContainerListView {
				model.err = msg.err
			}
		} else {
			if model.currentView == DockerContainerListView {
				model.err = nil
			}
			m.Loaded(model, msg.containers)
		}
		return model, nil

	default:
		return model, nil
	}
}

func (m *DockerContainerListViewModel) Loaded(model *Model, containers []models.DockerContainer) {
	selectedID := ""
	if m.Cursor >= 0 && m.Cursor < len(m.dockerContainers) {
		selectedID = m.dockerContainers[m.Cursor].ID
	}
	m.dockerContainers = containers
	m.SetRows(m.buildRows(), model.ViewHeight())
	m.performSearch()
	if !m.IsSearchActive() && selectedID != "" {
		for i, container := range m.dockerContainers {
			if container.ID == selectedID {
				m.Cursor = i
				m.SetRows(m.Rows, model.ViewHeight())
				break
			}
		}
	}
}

type ColumnMap struct {
	containerID table.Column
	image       table.Column
	state       table.Column
	status      table.Column
	ports       table.Column
	names       table.Column
}

func NewColumnMap() ColumnMap {
	return ColumnMap{
		containerID: table.Column{Title: "CONTAINER ID", Width: -1},
		image:       table.Column{Title: "IMAGE", Width: -1},
		state:       table.Column{Title: "STATE", Width: -1},
		status:      table.Column{Title: "STATUS", Width: -1},
		ports:       table.Column{Title: "PORTS", Width: -1},
		names:       table.Column{Title: "NAMES", Width: -1},
	}
}

func (c *ColumnMap) ToArray() []table.Column {
	return []table.Column{
		c.containerID,
		c.image,
		c.state,
		c.status,
		c.ports,
		c.names,
	}
}

func (m *DockerContainerListViewModel) performSearch() {
	if m.searchText == "" {
		m.searchResults = nil
		m.currentSearchIdx = 0
		return
	}

	var results []int
	for i, container := range m.dockerContainers {
		// Create searchable text from container fields
		searchableText := container.ID + " " + container.Image + " " +
			container.Names + " " + container.Status + " " + container.Ports

		if m.MatchContainer(searchableText) {
			results = append(results, i)
		}
	}

	m.SetResults(results)

	// Jump to first result if found
	if len(results) > 0 {
		m.Cursor = results[0]
	}
}

func (m *DockerContainerListViewModel) buildRows() []table.Row {
	rows := make([]table.Row, 0, len(m.dockerContainers))
	for i, container := range m.dockerContainers {
		// Truncate container ID
		id := container.ID
		if len(id) > 12 { // shorten ID to 12 characters
			id = id[:12]
		}

		image := container.Image

		state := container.State

		// Status with color
		status := container.Status

		ports := container.Ports

		name := container.Names
		if container.IsDind() {
			name = "🔄 " + name
		}

		// Highlight if this container matches search
		if m.IsSearchActive() && m.GetSearchText() != "" {
			for _, idx := range m.searchResults {
				if idx == i {
					if m.IsCurrentSearchLine(i) {
						name = searchCurrentMatchStyle.Render(name)
					} else {
						name = searchMatchStyle.Render(name)
					}
					break
				}
			}
		}

		rows = append(rows, table.Row{id, image, state, status, ports, name})
	}
	return rows
}

func (m *DockerContainerListViewModel) renderDockerList(model *Model, availableHeight int) string {
	// Container list
	if len(m.dockerContainers) == 0 {
		var s strings.Builder
		s.WriteString("\nNo containers found.\n")
		return s.String()
	}

	columns := NewColumnMap()

	// Reduce available height if search info will be displayed
	tableHeight := availableHeight
	if m.IsSearchActive() && m.GetSearchText() != "" && m.GetSearchInfo() != "" {
		tableHeight -= 2 // Reserve lines for search info
	}

	return m.RenderTable(model, columns.ToArray(), tableHeight, func(row, col int) lipgloss.Style {
		if row == m.Cursor {
			return tableSelectedCellStyle
		}
		return tableNormalCellStyle
	})
}

func (m *DockerContainerListViewModel) GetContainer(model *Model) *docker.Container {
	// Get the selected Docker container
	if m.Cursor < len(m.dockerContainers) {
		container := m.dockerContainers[m.Cursor]
		return docker.NewContainer(container.ID, container.Names, container.Names, container.State)
	}
	return nil
}

func (m *DockerContainerListViewModel) Show(model *Model) tea.Cmd {
	model.SwitchView(DockerContainerListView)
	return m.DoLoad(model)
}

func (m *DockerContainerListViewModel) HandleBack(model *Model) tea.Cmd {
	model.SwitchToPreviousView()
	return nil
}

func (m *DockerContainerListViewModel) HandleToggleAll(model *Model) tea.Cmd {
	m.showAll = !m.showAll
	return m.DoLoad(model)
}

func (m *DockerContainerListViewModel) DoLoad(model *Model) tea.Cmd {
	// Explicit loads always run so that user actions (e.g. toggling "all")
	// are never dropped while a background refresh is in flight.
	model.loading = true
	return m.doLoad(model)
}

func (m *DockerContainerListViewModel) DoLoadSilent(model *Model) tea.Cmd {
	if model.containerRefreshInFlight {
		return nil
	}
	return m.doLoad(model)
}

func (m *DockerContainerListViewModel) doLoad(model *Model) tea.Cmd {
	model.containerLoadSeq++
	model.containerRefreshInFlight = true
	seq := model.containerLoadSeq
	return func() tea.Msg {
		containers, err := model.dockerClient.ListContainers(m.showAll)
		return dockerContainersLoadedMsg{
			containers: containers,
			err:        err,
			seq:        seq,
		}
	}
}

func (m *DockerContainerListViewModel) HandleDindProcessList(model *Model) tea.Cmd {
	container := m.GetContainer(model)
	if container == nil {
		slog.Error("Failed to get selected container for DinD process list")
		return nil
	}

	return model.dindProcessListViewModel.Load(model, container)
}
