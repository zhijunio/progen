package cli

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/sivaprasadreddy/progen/internal/generators/springboot"
	"github.com/stretchr/testify/require"
)

func TestGenerateFromConfigProtectsExistingOutput(t *testing.T) {
	config := springboot.DefaultProjectConfig()
	configPath := filepath.Join(t.TempDir(), springboot.ProjectConfigFile)
	require.NoError(t, springboot.WriteConfigFile(config, configPath))

	outputDir := filepath.Join(t.TempDir(), "custom output")
	projectDir := filepath.Join(outputDir, config.AppName)
	require.NoError(t, os.MkdirAll(projectDir, 0o755))
	file := filepath.Join(projectDir, "pom.xml")
	require.NoError(t, os.WriteFile(file, []byte("existing content"), 0o644))

	cmd := newRootCommand()
	cmd.SetOut(io.Discard)
	cmd.SetArgs([]string{"--config", configPath, "--output", outputDir})
	err := cmd.Execute()
	require.ErrorIs(t, err, springboot.ErrProjectDirExists)
	require.ErrorContains(t, err, "--overwrite")
	content, err := os.ReadFile(file)
	require.NoError(t, err)
	require.Equal(t, "existing content", string(content))
}
