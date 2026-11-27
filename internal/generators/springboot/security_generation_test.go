package springboot

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGenerateSecurityIsOptionalAndUsesSpringAuthentication(t *testing.T) {
	for _, buildTool := range []BuildTool{Maven, Gradle} {
		for _, securityEnabled := range []bool{false, true} {
			name := strings.ToLower(buildTool.String()) + "-disabled"
			if securityEnabled {
				name = strings.ToLower(buildTool.String()) + "-enabled"
			}
			t.Run(name, func(t *testing.T) {
				pc := DefaultProjectConfig()
				pc.SecuritySupport = securityEnabled
				pc.BuildTool = buildTool
				result, err := Generate(context.Background(), pc, GenerateOptions{
					OutputDir:      t.TempDir(),
					SkipCodeFormat: true,
				})
				require.NoError(t, err)

				read := func(path string) string {
					data, readErr := os.ReadFile(filepath.Join(result.ProjectDir, path))
					require.NoError(t, readErr)
					return string(data)
				}
				buildFile := "pom.xml"
				if buildTool == Gradle {
					buildFile = "build.gradle"
				}
				build := read(buildFile)
				require.NotContains(t, build, "io.jsonwebtoken")
				if securityEnabled {
					require.Contains(t, build, "spring-boot-starter-security")
					require.Contains(t, build, "spring-boot-starter-oauth2-resource-server")
					require.FileExists(t, filepath.Join(result.ProjectDir, "src/main/java/com/mycompany/myapp/config/RestApiSecurityConfig.java"))
					require.NoFileExists(t, filepath.Join(result.ProjectDir, "src/main/java/com/mycompany/myapp/user/api/AuthController.java"))
					securityConfig := read("src/main/java/com/mycompany/myapp/config/RestApiSecurityConfig.java")
					require.Contains(t, securityConfig, "AuthenticationFilter")
					require.Contains(t, securityConfig, "oauth2ResourceServer")
					require.Contains(t, securityConfig, "JwtDecoder")
					require.FileExists(t, filepath.Join(result.ProjectDir, "src/main/resources/db/migration/V001__create_users_table.sql"))
				} else {
					require.NotContains(t, build, "spring-boot-starter-security")
					require.NotContains(t, build, "spring-boot-starter-oauth2-resource-server")
					require.NoFileExists(t, filepath.Join(result.ProjectDir, "src/main/java/com/mycompany/myapp/config/SecurityConfig.java"))
					require.NoFileExists(t, filepath.Join(result.ProjectDir, "src/main/java/com/mycompany/myapp/config/RestApiSecurityConfig.java"))
					require.NoFileExists(t, filepath.Join(result.ProjectDir, "src/main/java/com/mycompany/myapp/user/api/UserController.java"))
					require.NoFileExists(t, filepath.Join(result.ProjectDir, "src/main/resources/db/migration/V001__create_users_table.sql"))
				}
			})
		}
	}
}

func TestGenerateServerRenderedSecurityDoesNotRequireResourceServer(t *testing.T) {
	pc := DefaultProjectConfig()
	pc.SecuritySupport = true
	pc.Frontend = FrontendThymeleaf
	pc.HTMXSupport = true
	result, err := Generate(context.Background(), pc, GenerateOptions{
		OutputDir:      t.TempDir(),
		SkipCodeFormat: true,
	})
	require.NoError(t, err)

	pom, err := os.ReadFile(filepath.Join(result.ProjectDir, "pom.xml"))
	require.NoError(t, err)
	require.Contains(t, string(pom), "spring-boot-starter-security")
	require.NotContains(t, string(pom), "spring-boot-starter-oauth2-resource-server")

	securityUtils, err := os.ReadFile(filepath.Join(result.ProjectDir, "src/main/java/com/mycompany/myapp/user/security/SecurityUtils.java"))
	require.NoError(t, err)
	require.NotContains(t, string(securityUtils), "JwtAuthenticationToken")
	require.FileExists(t, filepath.Join(result.ProjectDir, "src/main/java/com/mycompany/myapp/config/WebSecurityConfig.java"))
	require.NoFileExists(t, filepath.Join(result.ProjectDir, "src/main/java/com/mycompany/myapp/config/RestApiSecurityConfig.java"))
}
