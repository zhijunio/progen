package springboot

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestComposeJWTSecretDoesNotBlockInfrastructureStartup(t *testing.T) {
	workingDir := t.TempDir()
	t.Chdir(workingDir)

	pc := defaultProjectConfig
	pc.AppName = "composeapp"
	pc.SecuritySupport = true
	pc.Versions = defaultVersions()
	pg := projectGenerator{tmplFS: tmplsFS}
	require.NoError(t, NewDockerComposeConfig(pg).generate(pc))

	compose, err := os.ReadFile(filepath.Join(workingDir, pc.AppName, "compose.yml"))
	require.NoError(t, err)
	require.Contains(t, string(compose), "JWT_SECRET: ${JWT_SECRET:-}")
	require.NotContains(t, string(compose), "${JWT_SECRET:?")
	require.Contains(t, string(compose), "profiles:\n      - app")
}

func TestRabbitMQDevDefaultsMatchComposeDefaults(t *testing.T) {
	workingDir := t.TempDir()
	t.Chdir(workingDir)

	pc := defaultProjectConfig
	pc.AppName = "rabbitmqapp"
	pc.RabbitMQSupport = true
	pc.Versions = defaultVersions()
	pg := projectGenerator{tmplFS: tmplsFS}
	require.NoError(t, NewDockerComposeConfig(pg).generate(pc))
	require.NoError(t, pg.executeTemplate(pc, "src/main/resources/application-dev.yaml.tmpl", "src/main/resources/application-dev.yaml"))

	compose, err := os.ReadFile(filepath.Join(workingDir, pc.AppName, "compose.yml"))
	require.NoError(t, err)
	require.Contains(t, string(compose), "RABBITMQ_DEFAULT_USER: ${SPRING_RABBITMQ_USERNAME:-guest}")
	require.Contains(t, string(compose), "RABBITMQ_DEFAULT_PASS: ${SPRING_RABBITMQ_PASSWORD:-guest}")

	application, err := os.ReadFile(filepath.Join(workingDir, pc.AppName, "src/main/resources/application-dev.yaml"))
	require.NoError(t, err)
	require.Contains(t, string(application), "username: ${SPRING_RABBITMQ_USERNAME:guest}")
	require.Contains(t, string(application), "password: ${SPRING_RABBITMQ_PASSWORD:guest}")
}

func TestDevComposeUsesCollisionResistantHostPorts(t *testing.T) {
	workingDir := t.TempDir()
	t.Chdir(workingDir)

	pc := defaultProjectConfig
	pc.AppName = "devservicesapp"
	pc.EmailSupport = true
	pc.RabbitMQSupport = true
	pc.RedisCachingSupport = true
	pc.Versions = defaultVersions()
	pg := projectGenerator{tmplFS: tmplsFS}
	require.NoError(t, NewDockerComposeConfig(pg).generate(pc))
	require.NoError(t, pg.executeTemplate(pc, "src/main/resources/application-dev.yaml.tmpl", "src/main/resources/application-dev.yaml"))

	compose, err := os.ReadFile(filepath.Join(workingDir, pc.AppName, "compose.yml"))
	require.NoError(t, err)
	require.Contains(t, string(compose), `"${POSTGRES_HOST_PORT:-0}:5432"`)
	require.Contains(t, string(compose), `"${RABBITMQ_HOST_PORT:-0}:5672"`)
	require.Contains(t, string(compose), `"${REDIS_HOST_PORT:-0}:6379"`)
	require.Contains(t, string(compose), `"${MAILPIT_SMTP_HOST_PORT:-11025}:1025"`)

	application, err := os.ReadFile(filepath.Join(workingDir, pc.AppName, "src/main/resources/application-dev.yaml"))
	require.NoError(t, err)
	require.Contains(t, string(application), "port: ${EMAIL_PORT:11025}")
}
