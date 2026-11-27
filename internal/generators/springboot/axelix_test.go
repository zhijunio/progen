package springboot

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAxelixGeneration(t *testing.T) {
	for _, buildTool := range []BuildTool{Maven, Gradle} {
		for _, frontend := range []Frontend{FrontendNone, FrontendThymeleaf, FrontendJTE, FrontendAngular, FrontendReact} {
			for _, enabled := range []bool{false, true} {
				name := buildTool.String() + "/" + frontend.String() + "/disabled"
				if enabled {
					name = buildTool.String() + "/" + frontend.String() + "/enabled"
				}
				t.Run(name, func(t *testing.T) {
					t.Chdir(t.TempDir())
					pc := defaultProjectConfig
					pc.Versions = defaultVersions()
					pc.BuildTool = buildTool
					pc.Frontend = frontend
					pc.SetFeatures(nil)
					if enabled {
						pc.SetFeatures([]string{FeatureAxelixSupport})
					}
					require.Equal(t, enabled, pc.AxelixSupport)
					pg := projectGenerator{tmplFS: tmplsFS}
					for _, gen := range []configGenerator{NewBuildToolConfig(pg), NewSecurityConfig(pg), NewReadMeConfig(pg)} {
						require.NoError(t, gen.generate(pc))
					}
					require.NoError(t, NewDockerComposeConfig(pg).generate(pc))
					require.NoError(t, NewMiseConfig(pg).generate(pc))
					for _, template := range []struct {
						source string
						target string
					}{
						{"src/main/resources/application-dev.yaml.tmpl", "src/main/resources/application-dev.yaml"},
						{"src/main/resources/application-prod.yaml.tmpl", "src/main/resources/application-prod.yaml"},
					} {
						require.NoError(t, pg.executeTemplate(pc, template.source, template.target))
					}
					buildFile := "pom.xml"
					if buildTool == Gradle {
						buildFile = "build.gradle"
					}
					data, err := os.ReadFile(filepath.Join(pc.AppName, buildFile))
					require.NoError(t, err)
					if buildTool == Maven {
						var doc any
						require.NoError(t, xml.Unmarshal(data, &doc))
					}
					readme, err := os.ReadFile(filepath.Join(pc.AppName, "README.md"))
					require.NoError(t, err)
					compose, err := os.ReadFile(filepath.Join(pc.AppName, "compose.yml"))
					require.NoError(t, err)
					devConfig, err := os.ReadFile(filepath.Join(pc.AppName, "src/main/resources/application-dev.yaml"))
					require.NoError(t, err)
					prodConfig, err := os.ReadFile(filepath.Join(pc.AppName, "src/main/resources/application-prod.yaml"))
					require.NoError(t, err)
					miseConfig, err := os.ReadFile(filepath.Join(pc.AppName, "mise.toml"))
					require.NoError(t, err)
					if enabled {
						security, err := os.ReadFile(filepath.Join(pc.AppName, "src/main/java/com/mycompany/myapp/config/SecurityConfig.java"))
						require.NoError(t, err)
						require.Contains(t, string(data), "spring-boot-starter-security")
						require.Contains(t, string(data), "axelix-spring-boot-4-starter")
						require.Contains(t, string(data), axelixVersion)
						if buildTool == Maven {
							require.Contains(t, string(data), "axelix-maven-plugin")
							require.Contains(t, string(data), "<goal>axelix-generate-project-info</goal>")
							require.Contains(t, string(data), "<phase>prepare-package</phase>")
						} else {
							require.Contains(t, string(data), `id "com.axelixlabs.axelix"`)
						}
						require.Contains(t, string(security), `http.securityMatcher("/actuator/axelix-*/**")`)
						require.Contains(t, string(security), "@Order(0)")
						require.NotContains(t, string(security), "FilterRegistrationBean")
						require.NotContains(t, string(security), "throws Exception")
						require.Contains(t, string(security), "Unable to configure Axelix security filter chain")
						require.Contains(t, string(security), ".csrf(csrf -> csrf.disable())")
						require.Contains(t, string(readme), "## Axelix")
						require.Contains(t, string(compose), "image: ghcr.io/axelixlabs/axelix:"+axelixVersion)
						require.Contains(t, string(compose), "AXELIX_SBS_DISCOVERY_SELFREGISTRATION: \"true\"")
						require.Contains(t, string(compose), "http://axelix-master:2935/api/internal/service/register")
						require.Contains(t, string(devConfig), "self-registration: true")
						require.Contains(t, string(devConfig), "http://localhost:${AXELIX_MASTER_HOST_PORT:2935}/api/internal/service/register")
						require.Contains(t, string(devConfig), "http://host.docker.internal:${SERVER_PORT:8080}/actuator")
						require.Contains(t, string(prodConfig), "enabled: ${AXELIX_ENABLED:false}")
						if buildTool == Maven {
							require.Contains(t, string(miseConfig), "-DskipTests prepare-package spring-boot:run")
							require.Contains(t, string(miseConfig), "-DskipTests clean prepare-package spring-boot:build-image")
						}
					} else {
						require.NotContains(t, string(data), "axelix")
						require.NotContains(t, string(compose), "axelix")
						require.NotContains(t, string(devConfig), "axelix")
						require.NotContains(t, string(prodConfig), "axelix")
						if buildTool == Maven {
							require.Contains(t, string(miseConfig), "./mvnw spring-boot:run")
							require.NotContains(t, string(miseConfig), "prepare-package spring-boot:run")
						}
						require.NoFileExists(t, filepath.Join(pc.AppName, "src/main/java/com/mycompany/myapp/config/SecurityConfig.java"))
						require.NotContains(t, string(readme), "Axelix")
					}
					configPath := filepath.Join(pc.AppName, ProjectConfigFile)
					require.NoError(t, WriteConfigFile(pc, configPath))
					loaded, _, err := LoadConfigFile(configPath)
					require.NoError(t, err)
					require.Equal(t, enabled, loaded.AxelixSupport)
				})
			}
		}
	}
}
