package docker

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/tokuhirom/dcv/internal/testutil"
)

func TestParseContainerArch(t *testing.T) {
	arch, image, err := parseContainerArch([]byte(`[{"Image":"sha256:abc","Platform":"linux",
		"ImageManifestDescriptor":{"digest":"sha256:def","platform":{"architecture":"arm64","os":"linux"}}}]`))
	require.NoError(t, err)
	assert.Equal(t, "arm64", arch)
	assert.Equal(t, "sha256:abc", image)

	// "Platform" is only the OS, so it must not be taken for the architecture
	arch, image, err = parseContainerArch([]byte(`[{"Image":"sha256:abc","Platform":"linux"}]`))
	require.NoError(t, err)
	assert.Empty(t, arch)
	assert.Equal(t, "sha256:abc", image)

	_, _, err = parseContainerArch([]byte(`[]`))
	assert.Error(t, err)
}

func TestParseImageArch(t *testing.T) {
	arch, err := parseImageArch([]byte(`[{"Architecture":"arm64","Os":"linux"}]`))
	require.NoError(t, err)
	assert.Equal(t, "arm64", arch)

	_, err = parseImageArch([]byte(`[{"Os":"linux"}]`))
	assert.Error(t, err)
}

func TestContainerArch_Integration(t *testing.T) {
	testutil.SkipIfNoDocker(t)

	name := "dcv-test-container-arch"
	out, err := exec.Command("docker", "create", "--name", name, "alpine:latest").CombinedOutput()
	require.NoError(t, err, string(out))
	t.Cleanup(func() {
		_ = exec.Command("docker", "rm", "-f", name).Run()
	})
	out, err = exec.Command("docker", "version", "--format", "{{.Server.Arch}}").Output()
	require.NoError(t, err)

	arch, err := ContainerArch(NewContainer(name, name, name, "created"))
	require.NoError(t, err)
	assert.Equal(t, strings.TrimSpace(string(out)), arch)
}
