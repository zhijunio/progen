package springboot

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func generateForTaskRunner(t *testing.T, taskRunner TaskRunner, buildTools ...BuildTool) string {
	t.Helper()
	dir := t.TempDir()
	t.Chdir(dir)
	pc := defaultProjectConfig
	pc.AppName = "taskrunnerapp"
	pc.TaskRunner = taskRunner
	if len(buildTools) > 0 {
		pc.BuildTool = buildTools[0]
	}
	pc.Versions = defaultVersions()
	pg := projectGenerator{tmplFS: tmplsFS}
	for _, gen := range []configGenerator{NewReadMeConfig(pg), NewSdkmanConfig(pg), NewTaskfileConfig(pg), NewMiseConfig(pg), NewGhActionsConfig(pg)} {
		require.NoError(t, gen.generate(pc))
	}
	return filepath.Join(dir, pc.AppName)
}

func TestTaskfileRunnerGeneratesTaskfileAndSdkmanrcOnly(t *testing.T) {
	appDir := generateForTaskRunner(t, TaskRunnerTaskfile)
	require.FileExists(t, filepath.Join(appDir, "Taskfile.yml"))
	require.FileExists(t, filepath.Join(appDir, ".sdkmanrc"))
	require.NoFileExists(t, filepath.Join(appDir, "mise.toml"))

	readme, err := os.ReadFile(filepath.Join(appDir, "README.md"))
	require.NoError(t, err)
	require.Contains(t, string(readme), "## Using Taskfile")
	require.Contains(t, string(readme), "sdk env install")
	require.NotContains(t, string(readme), "mise")

	ci, err := os.ReadFile(filepath.Join(appDir, ".github", "workflows", "ci.yml"))
	require.NoError(t, err)
	require.Contains(t, string(ci), "go-task/setup-task@v2")
	require.Contains(t, string(ci), "java-version-file: .sdkmanrc")
	require.Contains(t, string(ci), "run: task verify")
	require.Contains(t, string(ci), "run: task push_image")
	require.NotContains(t, string(ci), "mise")
}

func TestMiseRunnerGeneratesMiseTomlOnly(t *testing.T) {
	appDir := generateForTaskRunner(t, TaskRunnerMise)
	require.FileExists(t, filepath.Join(appDir, "mise.toml"))
	require.NoFileExists(t, filepath.Join(appDir, "Taskfile.yml"))
	require.NoFileExists(t, filepath.Join(appDir, ".sdkmanrc"))

	readme, err := os.ReadFile(filepath.Join(appDir, "README.md"))
	require.NoError(t, err)
	require.Contains(t, string(readme), "## Using mise")
	require.NotContains(t, string(readme), "Taskfile")
	require.NotContains(t, string(readme), "sdkman")

	ci, err := os.ReadFile(filepath.Join(appDir, ".github", "workflows", "ci.yml"))
	require.NoError(t, err)
	require.Contains(t, string(ci), "jdx/mise-action@v5")
	require.Contains(t, string(ci), "run: mise run verify")
	require.Contains(t, string(ci), "run: mise run push_image")
	require.NotContains(t, string(ci), "setup-java")
	require.NotContains(t, string(ci), "sdkmanrc")
	require.NotContains(t, string(ci), "Taskfile")
}

func TestMiseDefaultTaskRunsApplicationForBothBuildTools(t *testing.T) {
	for _, buildTool := range []BuildTool{Maven, Gradle} {
		t.Run(buildTool.String(), func(t *testing.T) {
			appDir := generateForTaskRunner(t, TaskRunnerMise, buildTool)
			mise, err := os.ReadFile(filepath.Join(appDir, "mise.toml"))
			require.NoError(t, err)
			content := string(mise)
			require.Contains(t, content, `[tasks.default]`)
			require.NotContains(t, content, `[tasks.services]`)
			require.NotContains(t, content, `depends = ["services"]`)

			if buildTool == Maven {
				require.Contains(t, content, `SPRING_PROFILES_ACTIVE=dev ./mvnw spring-boot:run`)
			} else {
				require.Contains(t, content, `SPRING_PROFILES_ACTIVE=dev ./gradlew bootRun`)
			}
			require.NotContains(t, content, `[tasks.dev]`)
		})
	}
}

func TestTaskfileDefaultAndRunStartApplicationWithDevProfile(t *testing.T) {
	for _, buildTool := range []BuildTool{Maven, Gradle} {
		t.Run(buildTool.String(), func(t *testing.T) {
			appDir := generateForTaskRunner(t, TaskRunnerTaskfile, buildTool)
			data, err := os.ReadFile(filepath.Join(appDir, "Taskfile.yml"))
			require.NoError(t, err)
			content := string(data)
			require.Contains(t, content, "task: run")
			require.Contains(t, content, "SPRING_PROFILES_ACTIVE: dev")
			if buildTool == Maven {
				require.Contains(t, content, "{{.MVNW}} spring-boot:run")
			} else {
				require.Contains(t, content, "{{.GRADLEW}} bootRun")
			}
			if task, err := exec.LookPath("task"); err == nil {
				cmd := exec.Command(task, "--list")
				cmd.Dir = appDir
				output, err := cmd.CombinedOutput()
				require.NoError(t, err, string(output))
				require.Contains(t, string(output), "run")
			}
		})
	}
}

func TestTaskfileMavenRunPreparesAxelixMetadata(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	pc := defaultProjectConfig
	pc.AppName = "taskrunnerapp"
	pc.TaskRunner = TaskRunnerTaskfile
	pc.BuildTool = Maven
	pc.AxelixSupport = true
	pc.Versions = defaultVersions()
	pg := projectGenerator{tmplFS: tmplsFS}
	require.NoError(t, NewTaskfileConfig(pg).generate(pc))
	data, err := os.ReadFile(filepath.Join(dir, pc.AppName, "Taskfile.yml"))
	require.NoError(t, err)
	require.Contains(t, string(data), "{{.MVNW}} -DskipTests prepare-package spring-boot:run")
}

func TestValidateAndSanitizeDefaultsTaskRunner(t *testing.T) {
	pc := defaultProjectConfig
	pc.TaskRunner = ""
	require.Equal(t, TaskRunnerMise, sanitized(pc).TaskRunner)
	pc.TaskRunner = "bogus"
	require.Equal(t, TaskRunnerMise, sanitized(pc).TaskRunner)
	pc.TaskRunner = TaskRunnerTaskfile
	require.Equal(t, TaskRunnerTaskfile, sanitized(pc).TaskRunner)
}

func sanitized(pc ProjectConfig) ProjectConfig {
	pc, _ = SanitizeConfig(pc)
	return pc
}
