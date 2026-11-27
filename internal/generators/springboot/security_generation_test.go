package springboot

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGenerateSecurityIsOptionalAndUsesSpringAuthentication(t *testing.T) {
	for _, securityEnabled := range []bool{false, true} {
		name := "disabled"
		if securityEnabled {
			name = "enabled"
		}
		t.Run(name, func(t *testing.T) {
			pc := DefaultProjectConfig()
			pc.SecuritySupport = securityEnabled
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
			pom := read("pom.xml")
			require.NotContains(t, pom, "io.jsonwebtoken")
			if securityEnabled {
				require.Contains(t, pom, "spring-boot-starter-security")
				require.Contains(t, pom, "spring-boot-starter-oauth2-resource-server")
				require.FileExists(t, filepath.Join(result.ProjectDir, "src/main/java/com/mycompany/myapp/config/RestApiSecurityConfig.java"))
				require.NoFileExists(t, filepath.Join(result.ProjectDir, "src/main/java/com/mycompany/myapp/user/api/AuthController.java"))
				securityConfig := read("src/main/java/com/mycompany/myapp/config/RestApiSecurityConfig.java")
				require.Contains(t, securityConfig, "AuthenticationFilter")
				require.Contains(t, securityConfig, "oauth2ResourceServer")
				require.Contains(t, securityConfig, "JwtDecoder")
				require.FileExists(t, filepath.Join(result.ProjectDir, "src/main/resources/db/migration/V001__create_users_table.sql"))
			} else {
				require.NotContains(t, pom, "spring-boot-starter-security")
				require.NotContains(t, pom, "spring-boot-starter-oauth2-resource-server")
				require.NoFileExists(t, filepath.Join(result.ProjectDir, "src/main/java/com/mycompany/myapp/config/SecurityConfig.java"))
				require.NoFileExists(t, filepath.Join(result.ProjectDir, "src/main/java/com/mycompany/myapp/config/RestApiSecurityConfig.java"))
				require.NoFileExists(t, filepath.Join(result.ProjectDir, "src/main/java/com/mycompany/myapp/user/api/UserController.java"))
				require.NoFileExists(t, filepath.Join(result.ProjectDir, "src/main/resources/db/migration/V001__create_users_table.sql"))
			}
		})
	}
}
