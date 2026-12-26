# dcv - Docker Container Viewer

DCV is a TUI (Terminal User Interface) tool for monitoring Docker containers and Docker Compose applications.

## Screenshots

<table>
  <tr>
    <td><img src="docs/screenshots/compose-process-list.png" alt="Compose Process List" /></td>
    <td><img src="docs/screenshots/docker-container-list.png" alt="Docker Container List" /></td>
  </tr>
  <tr>
    <td><img src="docs/screenshots/stats-view.png" alt="Stats View" /></td>
    <td><img src="docs/screenshots/log-view.png" alt="Log View" /></td>
  </tr>
</table>

## Features

- View all Docker containers (both standalone and Docker Compose managed)
- List and manage Docker images
- List and manage Docker networks
- List and manage Docker volumes with size information
- Browse files inside containers
- Execute shell commands in containers
- Inspect container configuration
- List and manage Docker Compose containers
- Switch between multiple Docker Compose projects
- Real-time container log streaming (shows last 1000 lines, then follows new logs)
- Manage containers inside Docker-in-Docker (dind) containers
- Vim-style key bindings and command-line interface
- Help view accessible with `?` key
- Quit confirmation dialog for safer exits
- Display executed commands for debugging

## Views

For a complete list of keyboard shortcuts and commands, see [docs/keymap.md](docs/keymap.md).

### Docker Container List View

Displays `docker ps` results in a table format. Shows all Docker containers, not limited to Docker Compose.

![Docker Container List](docs/screenshots/docker-container-list.png)

For keyboard shortcuts, see [docs/keymap.md](docs/keymap.md#docker-container-list).

### Docker Compose Process List View

Displays `docker compose ps` results in a table format.

![Docker Compose Process List](docs/screenshots/compose-process-list.png)

For keyboard shortcuts, see [docs/keymap.md](docs/keymap.md#docker-compose-process-list).

### Log View

Displays container logs. Initially shows the last 1000 lines, then streams new logs in real-time. JSON records are syntax-highlighted automatically; press `J` to toggle pretty printing.

![Log View](docs/screenshots/log-view.png)

For keyboard shortcuts, see [docs/keymap.md](docs/keymap.md#log-view).

### Docker-in-Docker Process List View

Shows containers running inside a dind container.

![Docker-in-Docker Process List](docs/screenshots/dind-process-list.png)

For keyboard shortcuts, see [docs/keymap.md](docs/keymap.md#docker-in-docker).

### Image List View

Displays Docker images with repository, tag, ID, creation time, and size information.

![Image List](docs/screenshots/image-list.png)

For keyboard shortcuts, see [docs/keymap.md](docs/keymap.md#image-list).

### Network List View

Displays Docker networks with ID, name, driver, scope, and container count.

![Network List](docs/screenshots/network-list.png)

For keyboard shortcuts, see [docs/keymap.md](docs/keymap.md#network-list).

### Volume List View

Displays Docker volumes with name, driver, scope, size, creation time, and reference count.

![Volume List](docs/screenshots/volume-list.png)

For keyboard shortcuts, see [docs/keymap.md](docs/keymap.md#volume-list).

### File Browser View

Browse the filesystem inside a container. Navigate directories and view file contents.

![File Browser](docs/screenshots/file-browser.png)

For keyboard shortcuts, see [docs/keymap.md](docs/keymap.md#file-browser).

### File Content View

View the contents of a file from within a container.

![File Content](docs/screenshots/file-content.png)

For keyboard shortcuts, see [docs/keymap.md](docs/keymap.md#file-content).

### Inspect View

Displays the full Docker inspect output for containers, images, or networks in JSON format with syntax highlighting.

![Inspect View](docs/screenshots/inspect-view.png)

For keyboard shortcuts, see [docs/keymap.md](docs/keymap.md#inspect-view).

### Top View

Shows process information (docker compose top) for the selected container.

![Top View](docs/screenshots/top-view.png)

For keyboard shortcuts, see [docs/keymap.md](docs/keymap.md#top-view).

### Stats View

Shows container resource usage statistics including CPU, memory, network I/O, and block I/O.

![Stats View](docs/screenshots/stats-view.png)

For keyboard shortcuts, see [docs/keymap.md](docs/keymap.md#stats-view).

### Compose Project List View

Shows all Docker Compose projects on the system.

![Project List](docs/screenshots/project-list.png)

For keyboard shortcuts, see [docs/keymap.md](docs/keymap.md#project-list).

### Help View

Shows all available keyboard shortcuts and their corresponding commands for the current view.

![Help View](docs/screenshots/help-view.png)

The help view displays three columns:
- **Key**: The keyboard shortcut (e.g., 'j' or 'down')
- **Command**: The vim-style command that can be used in command mode (e.g., ':down')
- **Description**: What the action does

For keyboard shortcuts, see [docs/keymap.md](docs/keymap.md#help-view).

### Command Mode

Vim-style command line interface for executing commands.

**Built-in commands:**
- `:q` or `:quit`: Quit the application (with confirmation)
- `:q!` or `:quit!`: Force quit without confirmation
- `:h` or `:help`: Show the keys and commands of the current view

All key handler functions can be called as commands. For a complete list of available commands in each view, see [docs/keymap.md](docs/keymap.md#command-mode) or press `?`.

## Usage

### Options

```bash
dcv [-debug <logfile>] [-version]
```

- `-debug <logfile>`: Enable debug logging to a file
- `-version`: Print the version and exit

### Examples

```bash
# Start dcv with the default initial view (docker containers)
dcv

# Start dcv with debug logging
dcv -debug dcv.log

# Configure initial view via config file (see Configuration section)
# To start with Docker Compose view: set initial_view = "compose" in config
# To start with project list: set initial_view = "projects" in config
```

dcv runs the `docker` command for everything, so it connects to the same daemon: the current
`docker context`, or `DOCKER_HOST` / `DOCKER_CONTEXT` if set.

## Configuration

DCV supports configuration through a TOML file located at:
- `$XDG_CONFIG_HOME/dcv/config.toml`, if `XDG_CONFIG_HOME` is set
- `~/.config/dcv/config.toml` otherwise

If `~/.config/dcv/config.toml` does not exist, dcv also looks in the config directory of the OS
(`~/Library/Application Support/dcv/config.toml` on macOS, `%AppData%\dcv\config.toml` on Windows).

### Configuration Options

```toml
[general]
# Initial view to show on startup
# Valid values: "docker", "compose", "projects"
# Default: "docker"
initial_view = "docker"

# Automatically refresh Docker, Compose, and Docker-in-Docker container lists
# Default: true. Press A to toggle during a session.
container_auto_refresh = true
```

dcv does not start if the file contains an unknown key or an invalid value.

### Example Configuration

```bash
# Create config directory
mkdir -p ~/.config/dcv

# Create config file
cat > ~/.config/dcv/config.toml << EOF
[general]
initial_view = "compose"
EOF
```

## Installation

### Using Homebrew (macOS and Linux)

```bash
brew tap tokuhirom/tap
brew install dcv
```

Or install directly:

```bash
brew install tokuhirom/tap/dcv
```

### Using mise

With [mise](https://mise.jdx.dev/), you can install the pre-built binary from GitHub Releases:

```bash
mise use -g github:tokuhirom/dcv
```

### Download from GitHub Releases

Pre-built binaries are available on the [releases page](https://github.com/tokuhirom/dcv/releases) for:
- Linux (amd64, arm64, armv7)
- macOS (amd64, arm64)
- Windows (amd64)

For example, on Linux (amd64), download the latest release and put `dcv` into `/usr/local/bin`:

```bash
curl -sSL https://github.com/tokuhirom/dcv/releases/latest/download/dcv_linux_amd64.tar.gz \
  | sudo tar -zx -C /usr/local/bin dcv
dcv
```

Replace `linux_amd64` with `linux_arm64`, `linux_armv7`, `darwin_amd64`, or `darwin_arm64` for other platforms.

### Build from source

dcv embeds helper binaries, so build them with `make build-helpers` before building dcv itself.

```bash
git clone https://github.com/tokuhirom/dcv.git
cd dcv
make build-helpers
go build -o dcv
./dcv
```

## Requirements

- Go 1.26 or later (for building from source)
- Docker and Docker Compose installed
- Terminal with TUI support

## Known Issues

### Snap-packaged Docker

If you're using Docker installed via snap (common on Ubuntu), the helper binary injection feature may fail due to snap confinement restrictions. Snap's security model prevents Docker from accessing files in `/tmp` and other system directories.

**Workaround**: The helper injection will use your home directory for temporary files. Ensure your home directory has sufficient space for temporary files (a few MB).

**Note**: This limitation only affects the file browser's helper injection feature. All other dcv functionality works normally with snap-packaged Docker.

## Implementation Details

- Language: Go
- TUI Framework: [Bubble Tea](https://github.com/charmbracelet/bubbletea)
- Styling: [Lipgloss](https://github.com/charmbracelet/lipgloss)
- Testing: testify

### Architecture

- Uses Model-View-Update (MVU) pattern
- Async log streaming
- Shows executed commands on error for easier debugging
- Comprehensive unit tests

## Command Execution View

Shows real-time output when executing Docker commands (start, stop, restart, kill, rm, docker compose up/down).

For keyboard shortcuts, see [docs/keymap.md](docs/keymap.md#command-execution).

## Debugging Features

- Commands are displayed when executing operations
- Real-time streaming output for all Docker operations
- Error messages with exit codes
- Color-coded status indicators (success/failure)

## Development

### Setting up development environment

```bash
# Install all development dependencies including lefthook
make dev-deps
```

This will install:
- golangci-lint for linting
- goimports for code formatting
- lefthook for git hooks

### Git Hooks (Lefthook)

This project uses [lefthook](https://github.com/evilmartians/lefthook) to ensure code quality:

- **Pre-commit**: Automatically formats Go code and runs quick tests
- **Pre-push**: Runs full linting and test suite

To manually run hooks:
```bash
lefthook run pre-commit
lefthook run pre-push
```

### Running tests

```bash
make test
```

### Building

```bash
make all
```

### Formatting code

```bash
make fmt
```

## Release Process

Releases are automated with [tagpr](https://github.com/Songmu/tagpr), [GoReleaser](https://goreleaser.com/) and GitHub Actions.

1. When changes land on `main`, tagpr opens (or updates) a release pull request that bumps the version and updates `CHANGELOG.md`.
2. To choose the version, add the `tagpr:minor` or `tagpr:major` label to that pull request. Without a label it is a patch release.
3. Merging the release pull request creates the tag. GoReleaser then builds the binaries, publishes the GitHub release and updates the Homebrew tap.

### Release Configuration

- **tagpr**: `.tagpr` and `.github/workflows/tagpr.yml`
- **GoReleaser**: `.goreleaser.yml` and `.github/workflows/release.yml`
- **Homebrew Tap**: the formula in `tokuhirom/homebrew-tap` is updated automatically

### Required Secrets

The following secrets must be set in the GitHub repository settings:

- `TAP_GITHUB_TOKEN`: Fine-grained Personal Access Token with:
  - Repository access to `tokuhirom/homebrew-tap`
  - Permissions: Contents (Read and Write), Metadata (Read)

### Versioning

dcv follows [Semantic Versioning](https://semver.org/). From 1.0 on, these are the public interface, and incompatible changes to them require a new major version:

- Command-line options
- Configuration file location, keys and values
- Default key bindings and command names (`:command`)

The screen layout, the debug log format and the Go packages in this repository are not covered.

## See also

- [lazydocker](https://github.com/jesseduffield/lazydocker)

## License

[MIT](LICENSE)
