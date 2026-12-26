package ui

import (
	"io"
	"log/slog"
	"os/exec"

	tea "charm.land/bubbletea/v2"
	"github.com/docker/docker/client"

	"github.com/tokuhirom/dcv/internal/docker"
)

// ViewType represents the current view
type ViewType int

const (
	ComposeProcessListView ViewType = iota
	LogView
	DindProcessListView
	TopView
	StatsView
	ComposeProjectListView
	DockerContainerListView
	ImageListView
	NetworkListView
	VolumeListView
	FileBrowserView
	FileBrowserActionView
	FileContentView
	InspectView
	HelpView
	CommandExecutionView
	CommandActionView
	ComposeProjectActionView
	HelperInjectorView
)

// UI Chrome offsets for different views
const (
	LogViewChromeOffset              = 4
	InspectViewChromeOffset          = 5
	CommandExecutionViewChromeOffset = 6
)

func (view ViewType) String() string {
	switch view {
	case ComposeProcessListView:
		return "Compose Process List"
	case LogView:
		return "Log View"
	case DindProcessListView:
		return "Docker in Docker"
	case TopView:
		return "Process Info"
	case StatsView:
		return "Container Stats"
	case ComposeProjectListView:
		return "Project List"
	case DockerContainerListView:
		return "Docker Containers"
	case ImageListView:
		return "Docker Images"
	case NetworkListView:
		return "Docker Networks"
	case VolumeListView:
		return "Docker Volumes"
	case FileBrowserView:
		return "File Browser"
	case FileBrowserActionView:
		return "File Browser Actions"
	case FileContentView:
		return "File Content"
	case InspectView:
		return "Inspect"
	case HelpView:
		return "Help"
	case CommandExecutionView:
		return "Command Execution"
	case CommandActionView:
		return "Command Actions"
	case ComposeProjectActionView:
		return "Compose Project Actions"
	case HelperInjectorView:
		return "Helper Injection"
	default:
		return "Unknown View"
	}
}

// Model represents the application state
type Model struct {
	// Current view
	currentView ViewType
	viewHistory []ViewType

	// Docker client
	dockerClient    *docker.Client
	dockerSDKClient *client.Client
	fileOperations  *docker.FileOperations

	dockerContainerListViewModel  DockerContainerListViewModel
	logViewModel                  LogViewModel
	commandExecutionViewModel     CommandExecutionViewModel
	commandActionViewModel        CommandActionViewModel
	composeProjectActionViewModel ComposeProjectActionViewModel
	fileBrowserViewModel          FileBrowserViewModel
	fileBrowserActionViewModel    FileBrowserActionViewModel
	inspectViewModel              InspectViewModel
	composeProjectListViewModel   ComposeProjectListViewModel
	helperInjectorViewModel       HelperInjectorViewModel
	composeProcessListViewModel   ComposeProcessListViewModel
	topViewModel                  TopViewModel
	dindProcessListViewModel      DindProcessListViewModel
	imageListViewModel            ImageListViewModel
	fileContentViewModel          FileContentViewModel
	helpViewModel                 HelpViewModel
	networkListViewModel          NetworkListViewModel
	statsViewModel                StatsViewModel
	volumeListViewModel           VolumeListViewModel

	// Error state
	err error

	// Window dimensions
	width  int
	Height int

	// Loading state
	loading      bool
	spinnerFrame int

	// Navigation bar visibility
	navbarHidden             bool
	containerAutoRefresh     bool
	containerRefreshInFlight bool
	// containerLoadSeq is incremented on every container list load request.
	// Only the response matching the latest request is applied.
	containerLoadSeq uint64

	globalKeymap   map[string]KeyHandler
	globalHandlers []KeyConfig

	// Key handler maps and configurations for all views
	composeProcessListViewKeymap    map[string]KeyHandler
	composeProcessListViewHandlers  []KeyConfig
	logViewKeymap                   map[string]KeyHandler
	logViewHandlers                 []KeyConfig
	dindListViewKeymap              map[string]KeyHandler
	dindListViewHandlers            []KeyConfig
	topViewKeymap                   map[string]KeyHandler
	topViewHandlers                 []KeyConfig
	statsViewKeymap                 map[string]KeyHandler
	statsViewHandlers               []KeyConfig
	composeProjectListViewKeymap    map[string]KeyHandler
	composeProjectListViewHandlers  []KeyConfig
	dockerListViewKeymap            map[string]KeyHandler
	dockerContainerListViewHandlers []KeyConfig
	imageListViewKeymap             map[string]KeyHandler
	imageListViewHandlers           []KeyConfig
	networkListViewKeymap           map[string]KeyHandler
	networkListViewHandlers         []KeyConfig
	volumeListViewKeymap            map[string]KeyHandler
	volumeListViewHandlers          []KeyConfig
	fileBrowserKeymap               map[string]KeyHandler
	fileBrowserHandlers             []KeyConfig
	fileContentKeymap               map[string]KeyHandler
	fileContentHandlers             []KeyConfig
	inspectViewKeymap               map[string]KeyHandler
	inspectViewHandlers             []KeyConfig
	helpViewKeymap                  map[string]KeyHandler
	helpViewHandlers                []KeyConfig
	commandExecKeymap               map[string]KeyHandler
	commandExecHandlers             []KeyConfig
	commandActionKeymap             map[string]KeyHandler
	commandActionHandlers           []KeyConfig
	composeProjectActionKeymap      map[string]KeyHandler
	composeProjectActionHandlers    []KeyConfig
	helperInjectorKeymap            map[string]KeyHandler
	helperInjectorHandlers          []KeyConfig
	fileBrowserActionKeymap         map[string]KeyHandler
	fileBrowserActionHandlers       []KeyConfig

	// Command-line mode state
	commandViewModel CommandViewModel

	quitConfirmation bool

	// Command registry - stores all available commands
	viewCommandRegistry map[ViewType]map[string]CommandHandler
	allCommands         map[string]struct{}
}

// NewModel creates a new model with initial state
func NewModel(initialView ViewType) *Model {
	dockerClient := docker.NewClient()

	// Create Docker SDK client for FileOperations
	dockerSDKClient, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		slog.Error("Failed to create Docker SDK client, file operations may be limited", "error", err)
		// Continue without SDK client - some features won't work
	}

	slog.Info("Creating new model",
		slog.String("initial_view", initialView.String()))

	m := &Model{
		currentView:          initialView,
		dockerClient:         dockerClient,
		dockerSDKClient:      dockerSDKClient,
		loading:              true,
		containerAutoRefresh: true,
	}
	m.logViewModel.wrapText = true

	// Initialize FileOperations if SDK client is available
	if dockerSDKClient != nil {
		m.fileOperations = docker.NewFileOperations(dockerSDKClient)
	}

	return m
}

// SetContainerAutoRefresh controls automatic refresh in container list views.
func (m *Model) SetContainerAutoRefresh(enabled bool) {
	m.containerAutoRefresh = enabled
}

// Init returns an initial command for the application
// PageSize returns the available page size for scrolling in the current view
func (m *Model) PageSize() int {
	switch m.currentView {
	case LogView:
		return m.Height - LogViewChromeOffset
	case InspectView:
		return m.Height - InspectViewChromeOffset
	case CommandExecutionView:
		return m.Height - CommandExecutionViewChromeOffset
	default:
		// Default page size for other views
		return m.Height - LogViewChromeOffset
	}
}

func (m *Model) Init() tea.Cmd {
	m.initializeKeyHandlers()
	m.composeProcessListViewModel.Init(m)
	m.dockerContainerListViewModel.Init(m)
	m.dindProcessListViewModel.Init(m)

	return tea.Batch(
		func() tea.Msg {
			return RefreshMsg{}
		},
		m.startContainerAutoRefresh(),
		tea.RequestWindowSize,
	)
}

func (m *Model) SwitchView(view ViewType) {
	if view == m.currentView {
		slog.Info("SwitchView called with the same view, ignoring",
			slog.String("view", view.String()))
		return
	}

	m.viewHistory = append(m.viewHistory, m.currentView)
	m.currentView = view
}

func (m *Model) SwitchToPreviousView() {
	m.err = nil
	// Results that arrive after the user left a view are dropped, so a load
	// that is still running must not keep the previous view in "Loading...".
	m.loading = false

	for len(m.viewHistory) > 0 && m.viewHistory[len(m.viewHistory)-1] == m.currentView {
		// Remove consecutive duplicates from the history
		m.viewHistory = m.viewHistory[:len(m.viewHistory)-1]
	}

	if len(m.viewHistory) == 0 {
		slog.Info("No previous view to switch to, staying in current view",
			slog.String("current_view", m.currentView.String()))
		return
	}

	previousView := m.viewHistory[len(m.viewHistory)-1]
	slog.Info("Switching to previous view",
		slog.String("previous_view", previousView.String()))
	m.viewHistory = m.viewHistory[:len(m.viewHistory)-1] // Remove the last
	m.currentView = previousView
}

func (m *Model) GetCurrentViewModel() interface{} {
	switch m.currentView {
	case ComposeProcessListView:
		return &m.composeProcessListViewModel
	case LogView:
		return &m.logViewModel
	case DindProcessListView:
		return &m.dindProcessListViewModel
	case TopView:
		return &m.topViewModel
	case StatsView:
		return &m.statsViewModel
	case ComposeProjectListView:
		return &m.composeProjectListViewModel
	case DockerContainerListView:
		return &m.dockerContainerListViewModel
	case ImageListView:
		return &m.imageListViewModel
	case NetworkListView:
		return &m.networkListViewModel
	case VolumeListView:
		return &m.volumeListViewModel
	case FileBrowserView:
		return &m.fileBrowserViewModel
	case FileContentView:
		return &m.fileContentViewModel
	case InspectView:
		return &m.inspectViewModel
	case HelpView:
		return &m.helpViewModel
	case CommandExecutionView:
		return &m.commandExecutionViewModel
	case CommandActionView:
		return &m.commandActionViewModel
	case ComposeProjectActionView:
		return &m.composeProjectActionViewModel
	case HelperInjectorView:
		return &m.helperInjectorViewModel
	case FileBrowserActionView:
		return &m.fileBrowserActionViewModel
	default:
		panic("GetCurrentViewModel called with unknown view: " + m.currentView.String())
	}
}

// GetViewKeyHandlers returns the key handlers for the specified view
func (m *Model) GetViewKeyHandlers(view ViewType) []KeyConfig {
	switch view {
	case ComposeProcessListView:
		return m.composeProcessListViewHandlers
	case LogView:
		return m.logViewHandlers
	case DindProcessListView:
		return m.dindListViewHandlers
	case TopView:
		return m.topViewHandlers
	case StatsView:
		return m.statsViewHandlers
	case ComposeProjectListView:
		return m.composeProjectListViewHandlers
	case DockerContainerListView:
		return m.dockerContainerListViewHandlers
	case ImageListView:
		return m.imageListViewHandlers
	case NetworkListView:
		return m.networkListViewHandlers
	case VolumeListView:
		return m.volumeListViewHandlers
	case FileBrowserView:
		return m.fileBrowserHandlers
	case FileContentView:
		return m.fileContentHandlers
	case InspectView:
		return m.inspectViewHandlers
	case HelpView:
		return m.helpViewHandlers
	case CommandExecutionView:
		return m.commandExecHandlers
	case CommandActionView:
		return m.commandActionHandlers
	case ComposeProjectActionView:
		return m.composeProjectActionHandlers
	case HelperInjectorView:
		return m.helperInjectorHandlers
	case FileBrowserActionView:
		return m.fileBrowserActionHandlers
	default:
		return nil
	}
}

// GetGlobalHandlers returns the global key handlers that work across all views
func (m *Model) GetGlobalHandlers() []KeyConfig {
	return m.globalHandlers
}

// GetViewKeymap returns the keymap for the specified view
func (m *Model) GetViewKeymap(view ViewType) map[string]KeyHandler {
	switch view {
	case ComposeProcessListView:
		return m.composeProcessListViewKeymap
	case LogView:
		return m.logViewKeymap
	case DindProcessListView:
		return m.dindListViewKeymap
	case TopView:
		return m.topViewKeymap
	case StatsView:
		return m.statsViewKeymap
	case ComposeProjectListView:
		return m.composeProjectListViewKeymap
	case DockerContainerListView:
		return m.dockerListViewKeymap
	case ImageListView:
		return m.imageListViewKeymap
	case NetworkListView:
		return m.networkListViewKeymap
	case VolumeListView:
		return m.volumeListViewKeymap
	case FileBrowserView:
		return m.fileBrowserKeymap
	case FileContentView:
		return m.fileContentKeymap
	case InspectView:
		return m.inspectViewKeymap
	case HelpView:
		return m.helpViewKeymap
	case CommandExecutionView:
		return m.commandExecKeymap
	case CommandActionView:
		return m.commandActionKeymap
	case ComposeProjectActionView:
		return m.composeProjectActionKeymap
	case HelperInjectorView:
		return m.helperInjectorKeymap
	case FileBrowserActionView:
		return m.fileBrowserActionKeymap
	default:
		return nil
	}
}

func (m *Model) ViewHeight() int {
	height := m.Height
	if !m.navbarHidden {
		height -= 2 // navbar
	}
	height -= 2 // header
	height -= 2 // footer
	height -= 3 // padding
	return height
}

// Messages

type logLinesMsg struct {
	lines []string
	// reader is the stream to keep polling. It is nil when the stream ended.
	reader *logReader
}

type pollLogsContinueMsg struct {
	reader *logReader
}

type errorMsg struct {
	err error
}

type commandExecutedMsg struct {
	command string
	reader  *logReader
}

type launchShellMsg struct {
	container *docker.Container
	args      []string
	shell     string
}

// autoRefreshTickMsg is sent periodically to refresh views
type autoRefreshTickMsg struct {
	// seq identifies the refresh loop; ticks of a superseded loop are dropped.
	seq uint64
}

type containerAutoRefreshTickMsg struct{}

type commandExecOutputMsg struct {
	line string
}

type commandExecCompleteMsg struct {
	exitCode int
}

type commandExecStartedMsg struct {
	cmd    *exec.Cmd
	output io.ReadCloser // stdout and stderr, interleaved
}

// Helper injector messages
type helperInjectorStartedMsg struct {
	cmd    *exec.Cmd
	stdout io.ReadCloser
	stderr io.ReadCloser
}

type helperInjectorOutputMsg struct {
	output   string
	exitCode int
}

type helperInjectorCompleteMsg struct {
	success bool
	err     error
}
