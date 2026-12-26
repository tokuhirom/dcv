package models

import "strings"

// ComposeProject represents a Docker Compose project from `docker compose ls --format json`
type ComposeProject struct {
	Name        string `json:"Name"`
	Status      string `json:"Status"`
	ConfigFiles string `json:"ConfigFiles"`
}

// ConfigFileArgs returns the -f options that select the project's compose files.
// Commands that read the compose files need them, because docker compose would
// otherwise use whatever file is in the directory dcv was started from.
func (p ComposeProject) ConfigFileArgs() []string {
	var args []string
	for file := range strings.SplitSeq(p.ConfigFiles, ",") {
		if file != "" {
			args = append(args, "-f", file)
		}
	}
	return args
}

// ComposeArgs returns the arguments that run a docker compose command which
// reads the compose files (up, build, pull) on this project.
func (p ComposeProject) ComposeArgs(command ...string) []string {
	args := append([]string{"compose", "-p", p.Name}, p.ConfigFileArgs()...)
	return append(args, command...)
}
