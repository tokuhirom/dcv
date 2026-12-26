package docker

import (
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/tokuhirom/dcv/internal/testutil"
)

func TestGetFileContent_Integration(t *testing.T) {
	testutil.SkipIfNoDocker(t)

	name := "dcv-test-file-content"
	out, err := exec.Command("docker", "run", "-d", "--name", name, "alpine:latest",
		"sh", "-c", "echo hello > /tmp/file; ln -s /tmp/file /tmp/link; touch /tmp/ready; sleep 300").CombinedOutput()
	require.NoError(t, err, string(out))
	t.Cleanup(func() {
		_ = exec.Command("docker", "rm", "-f", name).Run()
	})
	require.NoError(t, exec.Command("docker", "exec", name, "sh", "-c",
		"until [ -e /tmp/ready ]; do sleep 0.1; done").Run())

	fileOps := NewFileOperations(nil)
	container := NewContainer(name, name, name, "running")

	for _, path := range []string{"/tmp/file", "/tmp/link"} {
		content, err := fileOps.GetFileContent(container, path)
		require.NoError(t, err, path)
		assert.Equal(t, "hello\n", content, path)
	}

	content, err := fileOps.GetFileContent(container, "/proc/version")
	require.NoError(t, err)
	assert.Contains(t, content, "Linux")

	_, err = fileOps.GetFileContent(container, "/tmp")
	assert.ErrorIs(t, err, errIsDirectory)
}

func TestExecuteCaptured_Integration(t *testing.T) {
	testutil.SkipIfNoDocker(t)

	output, err := ExecuteCaptured("run", "--rm", "alpine:latest", "sh", "-c", "echo out; echo warning >&2")
	require.NoError(t, err)
	assert.Equal(t, "out\n", string(output))

	_, err = ExecuteCaptured("run", "--rm", "alpine:latest", "sh", "-c", "echo reason >&2; exit 1")
	assert.ErrorContains(t, err, "reason")
}
