package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"
	"runtime/debug"

	tea "charm.land/bubbletea/v2"

	"github.com/tokuhirom/dcv/internal/config"
	"github.com/tokuhirom/dcv/internal/ui"
)

// version is set by GoReleaser through -ldflags "-X main.version=..."
var version = ""

// versionString returns the released version, or for other builds whatever the
// Go toolchain recorded.
func versionString() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}

func main() {
	// Parse command-line flags
	var debugLog string
	flag.StringVar(&debugLog, "debug", "", "enable debug logging to a file")
	var showVersion bool
	flag.BoolVar(&showVersion, "version", false, "print the version and exit")
	flag.Parse()

	if showVersion {
		fmt.Printf("dcv %s\n", versionString())
		return
	}

	setupLog(debugLog)

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading configuration: %v\n", err)
		os.Exit(1)
	}

	// Determine initial view from config
	var initialView ui.ViewType
	switch cfg.General.InitialView {
	case "compose":
		initialView = ui.ComposeProcessListView
	case "projects":
		initialView = ui.ComposeProjectListView
	case "docker":
		initialView = ui.DockerContainerListView
	case "":
		// Empty is valid, use default
		initialView = ui.DockerContainerListView
	default:
		slog.Warn("Unknown initial_view in config, using default",
			slog.String("initial_view", cfg.General.InitialView),
			slog.String("valid_values", "docker, compose, projects"))
		initialView = ui.DockerContainerListView
	}

	slog.Info("Starting dcv",
		slog.String("initial_view", cfg.General.InitialView))

	m := ui.NewModel(initialView)
	m.SetContainerAutoRefresh(cfg.General.ContainerAutoRefresh)
	p := tea.NewProgram(m)
	_, err = p.Run()
	m.Shutdown()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error running program: %v\n", err)
		os.Exit(1)
	}
}

func setupLog(debugLog string) {
	if debugLog != "" {
		logFile, err := os.OpenFile(debugLog,
			os.O_CREATE|os.O_WRONLY|os.O_APPEND,
			0600)
		if err != nil {
			slog.Error("failed to open log file",
				slog.Any("error", err))
			os.Exit(1)
		}
		handler := slog.NewTextHandler(logFile, &slog.HandlerOptions{
			Level: slog.LevelDebug,
		})
		logger := slog.New(handler)
		slog.SetDefault(logger)
	} else {
		// Set the default logger to discard if no debug log is specified
		slog.SetDefault(slog.New(slog.DiscardHandler))
	}
}
