package docker

import (
	"encoding/json"
	"fmt"
)

// ContainerArch returns the CPU architecture that the container runs on, such
// as "amd64". It asks the docker command rather than the API, so that it uses
// the same daemon (docker context, DOCKER_HOST) as everything else.
func ContainerArch(container *Container) (string, error) {
	output, err := ExecuteCaptured(container.OperationArgs("inspect")...)
	if err != nil {
		return "", fmt.Errorf("failed to inspect the container: %w", err)
	}
	arch, image, err := parseContainerArch(output)
	if err != nil {
		return "", err
	}
	if arch != "" {
		return arch, nil
	}

	// Older versions of docker report only the ID of the image
	args := []string{"image", "inspect", image}
	if container.IsDind() {
		args = append([]string{"exec", container.HostContainerID(), "docker"}, args...)
	}
	output, err = ExecuteCaptured(args...)
	if err != nil {
		return "", fmt.Errorf("failed to inspect the image: %w", err)
	}
	return parseImageArch(output)
}

// parseContainerArch returns the architecture if "docker inspect" reports it,
// and the ID of the image.
func parseContainerArch(output []byte) (arch, image string, err error) {
	var containers []struct {
		Image                   string
		ImageManifestDescriptor struct {
			Platform struct {
				Architecture string
			}
		}
	}
	if err := json.Unmarshal(output, &containers); err != nil {
		return "", "", fmt.Errorf("failed to parse the container details: %w", err)
	}
	if len(containers) == 0 {
		return "", "", fmt.Errorf("the container details are empty")
	}
	return containers[0].ImageManifestDescriptor.Platform.Architecture, containers[0].Image, nil
}

func parseImageArch(output []byte) (string, error) {
	var images []struct {
		Architecture string
	}
	if err := json.Unmarshal(output, &images); err != nil {
		return "", fmt.Errorf("failed to parse the image details: %w", err)
	}
	if len(images) == 0 || images[0].Architecture == "" {
		return "", fmt.Errorf("the image has no architecture")
	}
	return images[0].Architecture, nil
}
