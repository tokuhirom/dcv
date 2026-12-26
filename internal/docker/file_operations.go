package docker

import (
	"archive/tar"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"

	"github.com/docker/docker/client"

	"github.com/tokuhirom/dcv/internal/models"
)

// FileOperations provides multi-strategy file operations for containers
type FileOperations struct {
	client *client.Client
}

// NewFileOperations creates a new file operations handler
func NewFileOperations(dockerClient *client.Client) *FileOperations {
	return &FileOperations{
		client: dockerClient,
	}
}

// ListFiles lists files in a container path using multiple strategies
func (fo *FileOperations) ListFiles(ctx context.Context, container *Container, path string) ([]models.ContainerFile, error) {
	// Strategy 1: Try native ls command first
	files, errNative := fo.listFilesNative(container, path)
	if errNative == nil {
		return files, nil
	}

	slog.Debug("Native ls failed, trying helper injection", "error", errNative)

	// Strategy 2: Try helper injection
	files, errHelper := fo.listFilesWithHelper(ctx, container, path)
	if errHelper == nil {
		return files, nil
	}

	slog.Debug("Helper injection failed", slog.Any("error", errHelper))

	// All strategies failed
	return nil, fmt.Errorf("unable to list files: native ls and helper injection both failed\nContainer: %s, Path: %s\nnative: %s\nhelper: %s",
		container.containerID, path, errNative, errHelper)
}

// listFilesNative tries to list files using the native ls command
func (fo *FileOperations) listFilesNative(container *Container, path string) ([]models.ContainerFile, error) {
	// Execute ls -la command
	args := container.OperationArgs("exec", "ls", "-la", path)
	captured, err := ExecuteCaptured(args...)
	if err != nil {
		return nil, fmt.Errorf("native ls failed: %w", err)
	}
	output := string(captured)

	// Parse the output
	files := models.ParseLsOutput(output)
	if len(files) == 0 && output != "" {
		return nil, fmt.Errorf("failed to parse ls output")
	}

	return files, nil
}

// listFilesWithHelper lists files using the injected helper binary
func (fo *FileOperations) listFilesWithHelper(ctx context.Context, container *Container, path string) ([]models.ContainerFile, error) {
	// Use the helper path directly
	helperPath := GetHelperPath()

	// Execute helper ls command
	cmd := []string{helperPath, "ls", path}
	args := container.OperationArgs("exec", cmd...)
	outputBytes, err := ExecuteCaptured(args...)
	if err != nil {
		return nil, fmt.Errorf("helper ls failed: %w(%v)", err, cmd)
	}
	output := string(outputBytes)

	// Parse helper output (similar format to ls -la)
	files := parseHelperLsOutput(output)
	return files, nil
}

// GetFileContent retrieves file content from a container. docker cp works even
// when the container is stopped or has no shell; cat covers the files docker cp
// cannot copy, such as those under /proc.
func (fo *FileOperations) GetFileContent(container *Container, filePath string) (string, error) {
	output, err := ExecuteCaptured(copyToStdoutArgs(container, filePath)...)
	if err == nil {
		content, err := extractFileFromTar(output)
		if err == nil {
			return content, nil
		}
		if errors.Is(err, errIsDirectory) {
			return "", fmt.Errorf("%s: %w", filePath, err)
		}
		slog.Debug("Failed to read docker cp output, trying cat", slog.Any("error", err))
	} else {
		slog.Debug("docker cp failed, trying cat", slog.Any("error", err))
	}

	output, err = ExecuteCaptured(container.OperationArgs("exec", "cat", filePath)...)
	if err != nil {
		return "", fmt.Errorf("failed to read file: %w", err)
	}
	return string(output), nil
}

// copyToStdoutArgs returns the docker arguments that write filePath to stdout
// as a tar archive, following symbolic links.
func copyToStdoutArgs(container *Container, filePath string) []string {
	args := []string{"cp", "--follow-link", fmt.Sprintf("%s:%s", container.containerID, filePath), "-"}
	if container.isDind {
		return append([]string{"exec", container.hostContainerID, "docker"}, args...)
	}
	return args
}

var errIsDirectory = errors.New("is a directory")

// extractFileFromTar returns the content of the only file in a docker cp archive
func extractFileFromTar(archive []byte) (string, error) {
	reader := tar.NewReader(bytes.NewReader(archive))
	header, err := reader.Next()
	if err != nil {
		return "", fmt.Errorf("failed to read tar archive: %w", err)
	}
	switch header.Typeflag {
	case tar.TypeReg:
	case tar.TypeDir:
		return "", errIsDirectory
	default:
		return "", fmt.Errorf("not a regular file: %s", header.Name)
	}
	content, err := io.ReadAll(reader)
	if err != nil {
		return "", fmt.Errorf("failed to read tar archive: %w", err)
	}
	return string(content), nil
}

// parseHelperLsOutput parses the output from our helper's ls command
// The format is now similar to ls -la:
// drwxr-xr-x  2 uid gid 4096 Jan 1 00:00 dirname
func parseHelperLsOutput(output string) []models.ContainerFile {
	// The helper now outputs in ls -la format, so we can reuse the standard parser
	return models.ParseLsOutput(output)
}
