//go:build startupsmoke && (darwin || linux)

package springboot_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"testing"
	"time"

	sb "github.com/sivaprasadreddy/progen/internal/generators/springboot"
	"github.com/stretchr/testify/require"
)

func TestGeneratedProjectStartup(t *testing.T) {
	t.Run("maven-mybatis-jwt", func(t *testing.T) {
		pc := sb.DefaultProjectConfig()
		pc.BuildTool = sb.Maven
		pc.Frontend = sb.FrontendNone
		pc.PersistenceType = sb.MyBatisPlus
		pc.DbType = sb.MySQL
		pc.SecuritySupport = true
		baseURL := startSmokeProject(t, pc, "mysql", "./mvnw", "-B", "-ntp", "spring-boot:run")

		client := &http.Client{Timeout: 5 * time.Second}
		profile := baseURL + "/api/users/me"
		req, err := http.NewRequest(http.MethodGet, profile, nil)
		require.NoError(t, err)
		smokeResponse(t, client, req, http.StatusUnauthorized)

		req, err = http.NewRequest(http.MethodPost, baseURL+"/api/auth/login",
			strings.NewReader("{\"email\":\"admin@example.com\",\"password\":\"admin\"}"))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")
		var token struct{ AccessToken string }
		require.NoError(t, json.Unmarshal(smokeResponse(t, client, req, http.StatusOK), &token))
		require.NotEmpty(t, token.AccessToken)

		req, err = http.NewRequest(http.MethodGet, profile, nil)
		require.NoError(t, err)
		req.Header.Set("Authorization", "Bearer "+token.AccessToken)
		var user struct{ Email string }
		require.NoError(t, json.Unmarshal(smokeResponse(t, client, req, http.StatusOK), &user))
		require.Equal(t, "admin@example.com", user.Email)
	})

	t.Run("gradle-jte-session", func(t *testing.T) {
		pc := sb.DefaultProjectConfig()
		pc.BuildTool = sb.Gradle
		pc.Frontend = sb.FrontendJTE
		pc.HTMXSupport = true
		pc.SecuritySupport = true
		baseURL := startSmokeProject(t, pc, "postgres", "./gradlew", "--no-daemon", "--console=plain", "bootRun")

		jar, err := cookiejar.New(nil)
		require.NoError(t, err)
		client := &http.Client{Jar: jar, Timeout: 5 * time.Second}
		req, err := http.NewRequest(http.MethodGet, baseURL+"/login", nil)
		require.NoError(t, err)
		loginPage := smokeResponse(t, client, req, http.StatusOK)
		csrf := regexp.MustCompile("name=\"_csrf\" value=\"([^\"]+)\"").FindSubmatch(loginPage)
		require.Len(t, csrf, 2, "the rendered login form must include a CSRF token")

		form := url.Values{"username": {"admin@example.com"}, "password": {"admin"}, "_csrf": {string(csrf[1])}}
		req, err = http.NewRequest(http.MethodPost, baseURL+"/login", strings.NewReader(form.Encode()))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		require.Contains(t, string(smokeResponse(t, client, req, http.StatusOK)), "admin@example.com")
	})
}

// startSmokeProject starts the real dev profile and waits for the app and its
// Compose database. An OS-assigned HTTP port lets the smoke cases run alongside
// other apps. The wrapper and app run in one process group for cleanup.
func startSmokeProject(t *testing.T, pc sb.ProjectConfig, database, executable string, args ...string) string {
	t.Helper()
	pc.AppName = fmt.Sprintf("progen-smoke-%d", time.Now().UnixNano())
	pc.ArtifactID = pc.AppName
	var formatOutput bytes.Buffer
	result, err := sb.Generate(t.Context(), pc, sb.GenerateOptions{OutputDir: t.TempDir(), Output: &formatOutput})
	require.NoError(t, err)
	require.Empty(t, result.Warnings, "generation output:\n%s", formatOutput.String())
	compose := func(ctx context.Context, args ...string) ([]byte, error) {
		cmd := exec.CommandContext(ctx, "docker", append([]string{"compose", "-p", pc.AppName}, args...)...)
		cmd.Dir = result.ProjectDir
		return cmd.CombinedOutput()
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if output, err := compose(ctx, "down", "--volumes"); err != nil {
			t.Errorf("clean up Compose project %s: %v\n%s", pc.AppName, err, output)
		}
	})

	logFile, err := os.Create(filepath.Join(t.TempDir(), "application.log"))
	require.NoError(t, err)
	defer logFile.Close()
	cmd := exec.Command(executable, args...)
	cmd.Dir = result.ProjectDir
	cmd.Env = append(os.Environ(), "SPRING_PROFILES_ACTIVE=dev", "SERVER_ADDRESS=127.0.0.1", "SERVER_PORT=0",
		"COMPOSE_PROJECT_NAME="+pc.AppName, "COMPOSE_PROFILES=")
	cmd.Stdout, cmd.Stderr = logFile, logFile
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	require.NoError(t, cmd.Start())
	done := make(chan struct{})
	var exitErr error
	go func() {
		exitErr = cmd.Wait()
		close(done)
	}()
	t.Cleanup(func() {
		if err := syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM); err != nil && !errors.Is(err, syscall.ESRCH) {
			t.Errorf("stop application process group: %v", err)
		}
		select {
		case <-done:
		case <-time.After(5 * time.Second):
		}
		// The build wrapper may exit while its Java child is still shutting down.
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		if t.Failed() {
			log, _ := os.ReadFile(logFile.Name())
			t.Logf("application log tail:\n%s", log[max(0, len(log)-16_000):])
		}
	})

	portPattern := regexp.MustCompile("Tomcat started on port ([0-9]+)")
	client := &http.Client{Timeout: 2 * time.Second}
	deadline := time.NewTimer(5 * time.Minute)
	defer deadline.Stop()
	poll := time.NewTicker(time.Second)
	defer poll.Stop()
	for {
		select {
		case <-done:
			t.Fatalf("application exited before it was ready: %v", exitErr)
		case <-deadline.C:
			t.Fatal("application did not become healthy within five minutes")
		case <-poll.C:
			log, err := os.ReadFile(logFile.Name())
			require.NoError(t, err)
			port := portPattern.FindSubmatch(log)
			if len(port) != 2 {
				continue
			}
			baseURL := "http://127.0.0.1:" + string(port[1])
			res, err := client.Get(baseURL + "/actuator/health")
			if err != nil {
				continue
			}
			var health struct{ Status string }
			err = json.NewDecoder(res.Body).Decode(&health)
			res.Body.Close()
			if err != nil || res.StatusCode != http.StatusOK || health.Status != "UP" {
				continue
			}
			ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
			output, err := compose(ctx, "ps", "--status", "running", "--services", database)
			cancel()
			require.NoError(t, err, "%s", output)
			require.Contains(t, strings.Fields(string(output)), database)
			return baseURL
		}
	}
}

func smokeResponse(t *testing.T, client *http.Client, req *http.Request, statusCode int) []byte {
	t.Helper()
	res, err := client.Do(req.WithContext(t.Context()))
	require.NoError(t, err)
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	require.Equal(t, statusCode, res.StatusCode, "%s %s", req.Method, req.URL)
	return body
}
