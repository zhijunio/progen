package springboot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGenerateWritesIntoOutputDirWithoutChangingWorkingDir(t *testing.T) {
	cwd := t.TempDir()
	t.Chdir(cwd)
	outputDir := filepath.Join(t.TempDir(), "with space")
	pc := DefaultProjectConfig()
	pc.Frontend = FrontendReact

	result, err := Generate(context.Background(), pc, GenerateOptions{OutputDir: outputDir, SkipCodeFormat: true})
	require.NoError(t, err)
	require.Equal(t, filepath.Join(outputDir, pc.AppName), result.ProjectDir)
	for _, f := range []string{"pom.xml", "mise.toml", ProjectConfigFile, "frontend/package.json",
		"src/main/java/com/mycompany/myapp/ui/SpaForwardController.java"} {
		require.FileExists(t, filepath.Join(result.ProjectDir, f))
	}
	entries, err := os.ReadDir(cwd)
	require.NoError(t, err)
	require.Empty(t, entries, "nothing should be written to the working directory")

	loaded, warnings, err := LoadConfigFile(filepath.Join(result.ProjectDir, ProjectConfigFile))
	require.NoError(t, err)
	require.Empty(t, warnings)
	require.Equal(t, pc.Frontend, loaded.Frontend)
}

func TestTestProfileProvidesMailpitDefaultsWhenEmailSupportIsEnabled(t *testing.T) {
	pc := DefaultProjectConfig()
	pc.EmailSupport = true

	result, err := Generate(context.Background(), pc, GenerateOptions{OutputDir: t.TempDir(), SkipCodeFormat: true})
	require.NoError(t, err)

	testConfig, err := os.ReadFile(filepath.Join(result.ProjectDir, "src/main/resources/application-test.yaml"))
	require.NoError(t, err)
	require.Contains(t, string(testConfig), "mail:\n    host: ${EMAIL_HOST:127.0.0.1}\n    port: ${EMAIL_PORT:1025}")
	require.Contains(t, string(testConfig), "starttls:\n            enable: false\n            required: false")
}

func TestGenerateMyBatisPlusPersistenceAcrossBuildDatabaseAndMigrationChoices(t *testing.T) {
	for _, buildTool := range []BuildTool{Maven, Gradle} {
		for _, dbType := range []DatabaseType{PostgreSQL, MySQL, MariaDB} {
			for _, migration := range []DbMigrationTool{Flyway, Liquibase} {
				name := fmt.Sprintf("%s-%s-%s", strings.ToLower(buildTool.String()), strings.ToLower(dbType.String()), strings.ToLower(migration.String()))
				t.Run(name, func(t *testing.T) {
					pc := DefaultProjectConfig()
					pc.AppName = "mybatis-demo"
					pc.ArtifactID = pc.AppName
					pc.BuildTool = buildTool
					pc.PersistenceType = MyBatisPlus
					pc.SecuritySupport = true
					pc.DbType = dbType
					pc.DbMigrationTool = migration
					result, err := Generate(context.Background(), pc, GenerateOptions{OutputDir: t.TempDir(), SkipCodeFormat: true})
					require.NoError(t, err)

					buildFile := "pom.xml"
					if buildTool == Gradle {
						buildFile = "build.gradle"
					}
					build, err := os.ReadFile(filepath.Join(result.ProjectDir, buildFile))
					require.NoError(t, err)
					require.Contains(t, string(build), "mybatis-plus-spring-boot4-starter")
					require.Contains(t, string(build), "mybatis-plus-jsqlparser")
					require.NotContains(t, string(build), "spring-boot-starter-data-jpa")
					require.NotContains(t, string(build), "spring-boot-starter-jdbc\"")
					require.NotContains(t, string(build), "spring-boot-starter-jooq\"")

					readGenerated := func(path string) string {
						data, readErr := os.ReadFile(filepath.Join(result.ProjectDir, path))
						require.NoError(t, readErr)
						return string(data)
					}
					userService := readGenerated("src/main/java/com/mycompany/myapp/user/application/UserService.java")
					require.Contains(t, userService, "UserRepository")
					require.NotContains(t, userService, "UserMapper")
					repository := readGenerated("src/main/java/com/mycompany/myapp/user/persistence/MyBatisPlusUserRepository.java")
					require.Contains(t, repository, "userMapper.updateById(entity)")
					entity := readGenerated("src/main/java/com/mycompany/myapp/user/persistence/UserEntity.java")
					require.Contains(t, entity, "@Version")
					config := readGenerated("src/main/java/com/mycompany/myapp/config/MyBatisPlusConfig.java")
					require.Contains(t, config, "new OptimisticLockerInnerInterceptor()")
					require.Contains(t, config, map[DatabaseType]string{
						PostgreSQL: "DbType.POSTGRE_SQL",
						MySQL:      "DbType.MYSQL",
						MariaDB:    "DbType.MARIADB",
					}[dbType])
					pagedResult := readGenerated("src/main/java/com/mycompany/myapp/shared/PagedResult.java")
					require.Contains(t, pagedResult, "com.baomidou.mybatisplus.extension.plugins.pagination.Page")
				})
			}
		}
	}
}

func TestGenerateMyBatisPlusAcrossFrontends(t *testing.T) {
	for _, frontend := range []Frontend{FrontendNone, FrontendThymeleaf, FrontendJTE, FrontendAngular, FrontendReact} {
		t.Run(frontend.String(), func(t *testing.T) {
			pc := DefaultProjectConfig()
			pc.AppName = "mybatis-demo"
			pc.ArtifactID = pc.AppName
			pc.PersistenceType = MyBatisPlus
			pc.SecuritySupport = true
			pc.Frontend = frontend
			pc.HTMXSupport = frontend == FrontendThymeleaf || frontend == FrontendJTE
			result, err := Generate(context.Background(), pc, GenerateOptions{OutputDir: t.TempDir(), SkipCodeFormat: true})
			require.NoError(t, err)
			service, err := os.ReadFile(filepath.Join(result.ProjectDir, "src/main/java/com/mycompany/myapp/user/application/UserService.java"))
			require.NoError(t, err)
			require.Contains(t, string(service), "UserRepository")
			if frontend == FrontendThymeleaf || frontend == FrontendJTE {
				require.FileExists(t, filepath.Join(result.ProjectDir, "src/main/java/com/mycompany/myapp/config/GlobalExceptionHandler.java"))
			} else {
				handler, readErr := os.ReadFile(filepath.Join(result.ProjectDir, "src/main/java/com/mycompany/myapp/config/GlobalExceptionHandler.java"))
				require.NoError(t, readErr)
				require.NotContains(t, string(handler), "HttpStatus.CONFLICT")
			}
		})
	}
}

func TestGeneratedWebViewsUseValidHomeLinkAndHandleMissingResources(t *testing.T) {
	for _, frontend := range []Frontend{FrontendThymeleaf, FrontendJTE} {
		t.Run(frontend.String(), func(t *testing.T) {
			pc := DefaultProjectConfig()
			pc.SecuritySupport = true
			pc.Frontend = frontend
			result, err := Generate(context.Background(), pc, GenerateOptions{OutputDir: t.TempDir(), SkipCodeFormat: true})
			require.NoError(t, err)

			layoutPath := "src/main/resources/templates/layout.html"
			if frontend == FrontendJTE {
				layoutPath = "src/main/jte/layout.jte"
			}
			layout, err := os.ReadFile(filepath.Join(result.ProjectDir, layoutPath))
			require.NoError(t, err)
			require.NotContains(t, string(layout), "/dashboard")
			require.Contains(t, string(layout), "Home")

			handler, err := os.ReadFile(filepath.Join(
				result.ProjectDir,
				"src/main/java/com/mycompany/myapp/config/GlobalExceptionHandler.java",
			))
			require.NoError(t, err)
			require.Contains(t, string(handler), "@ExceptionHandler(NoResourceFoundException.class)")
			require.Contains(t, string(handler), "handleException(e, \"error/404\", HttpStatus.NOT_FOUND)")
		})
	}
}

func TestGenerateWarnsWhenCodeFormattingFails(t *testing.T) {
	original := formatProjectCode
	t.Cleanup(func() { formatProjectCode = original })
	formatProjectCode = func(projectGenerator, context.Context, ProjectConfig) error {
		return errors.New("failed to format project code: exit status 1")
	}
	pc := DefaultProjectConfig()

	result, err := Generate(context.Background(), pc, GenerateOptions{OutputDir: t.TempDir()})
	require.NoError(t, err)
	require.Len(t, result.Warnings, 1)
	require.Contains(t, result.Warnings[0], "exit status 1")
	require.Contains(t, result.Warnings[0], "spotless")
	require.FileExists(t, filepath.Join(result.ProjectDir, "pom.xml"))
	require.FileExists(t, filepath.Join(result.ProjectDir, ProjectConfigFile))
}

func TestGenerateFailsWhenCancelledWhileFormatting(t *testing.T) {
	original := formatProjectCode
	t.Cleanup(func() { formatProjectCode = original })
	ctx, cancel := context.WithCancel(context.Background())
	formatProjectCode = func(projectGenerator, context.Context, ProjectConfig) error {
		cancel()
		return errors.New("signal: killed")
	}

	_, err := Generate(ctx, DefaultProjectConfig(), GenerateOptions{OutputDir: t.TempDir()})
	require.ErrorIs(t, err, context.Canceled)
}

func TestGenerateRefusesExistingProjectDirUnlessOverwrite(t *testing.T) {
	outputDir := t.TempDir()
	pc := DefaultProjectConfig()
	marker := filepath.Join(outputDir, pc.AppName, "keep.txt")
	require.NoError(t, os.MkdirAll(filepath.Dir(marker), 0o755))
	require.NoError(t, os.WriteFile(marker, []byte("x"), 0o644))

	_, err := Generate(context.Background(), pc, GenerateOptions{OutputDir: outputDir, SkipCodeFormat: true})
	require.ErrorIs(t, err, ErrProjectDirExists)
	require.FileExists(t, marker)

	_, err = Generate(context.Background(), pc, GenerateOptions{OutputDir: outputDir, SkipCodeFormat: true, Overwrite: true})
	require.NoError(t, err)
	require.NoFileExists(t, marker)
}

func TestGenerateStopsWhenContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := Generate(ctx, DefaultProjectConfig(), GenerateOptions{OutputDir: t.TempDir(), SkipCodeFormat: true})
	require.ErrorIs(t, err, context.Canceled)
}

func TestGenerateDoesNotReplaceAnExistingFile(t *testing.T) {
	pc := DefaultProjectConfig()
	outputDir := t.TempDir()
	path := filepath.Join(outputDir, pc.AppName)
	require.NoError(t, os.WriteFile(path, []byte("keep"), 0o644))

	for _, overwrite := range []bool{false, true} {
		_, err := Generate(t.Context(), pc, GenerateOptions{OutputDir: outputDir, Overwrite: overwrite})
		require.Error(t, err)
		content, err := os.ReadFile(path)
		require.NoError(t, err)
		require.Equal(t, "keep", string(content))
	}
}

func TestGenerateRejectsInvalidConfig(t *testing.T) {
	pc := DefaultProjectConfig()
	pc.AppName = "../escape"
	pc.GroupID = ""
	pc.BuildTool = "Ant"
	_, err := Generate(context.Background(), pc, GenerateOptions{OutputDir: t.TempDir(), SkipCodeFormat: true})

	var verrs ValidationErrors
	require.True(t, errors.As(err, &verrs))
	fields := []string{}
	for _, e := range verrs {
		fields = append(fields, e.Field)
	}
	require.Equal(t, []string{"AppName", "GroupID", "BuildTool"}, fields)
}

func TestValidateAppName(t *testing.T) {
	require.NoError(t, ValidateAppName("boot-demo"))
	for _, name := range []string{"", "  ", " app", ".", "..", "a/b", `a\b`} {
		require.Error(t, ValidateAppName(name), name)
	}
}

func TestParseConfigReturnsWarningsForReplacedValues(t *testing.T) {
	data, err := MarshalConfig(DefaultProjectConfig())
	require.NoError(t, err)
	var raw map[string]any
	require.NoError(t, json.Unmarshal(data, &raw))
	raw["AppName"] = "demo"
	raw["BuildTool"] = "Ant"
	raw["SpringAIModels"] = []string{"bogus", "openai"}
	data, err = json.Marshal(raw)
	require.NoError(t, err)

	pc, warnings, err := ParseConfig(data)
	require.NoError(t, err)
	require.Equal(t, "demo", pc.AppName)
	require.Equal(t, Maven, pc.BuildTool)
	require.Equal(t, []AIModelProvider{AIModelOpenAI}, pc.SpringAIModels)
	require.Len(t, warnings, 2)
	require.Contains(t, warnings[0], "BuildTool 'Ant' is invalid")
	require.Contains(t, warnings[1], "SpringAIModels entry 'bogus' is invalid")
	require.NoError(t, pc.Validate())
}

func TestFeaturesRoundTrip(t *testing.T) {
	require.NotContains(t, AvailableFeatures(FrontendReact), FeatureHTMXSupport)
	require.Contains(t, AvailableFeatures(FrontendJTE), FeatureHTMXSupport)

	pc := ProjectConfig{Frontend: FrontendThymeleaf}
	pc.SetFeatures([]string{FeatureHTMXSupport, FeatureEmailSupport, FeatureSecuritySupport, FeatureAsyncSupport, FeatureSpringModulithSupport})
	require.Equal(t, []string{FeatureEmailSupport, FeatureSecuritySupport, FeatureAsyncSupport, FeatureSpringModulithSupport, FeatureHTMXSupport}, pc.EnabledFeatures())
	require.True(t, pc.AsyncSupport)
	require.True(t, pc.SpringModulithSupport)
	require.True(t, pc.SecuritySupport)

	pc.Frontend = FrontendNone
	pc.SetFeatures([]string{FeatureHTMXSupport})
	require.False(t, pc.HTMXSupport)
}

func TestSpringModulithGenerationIsOptional(t *testing.T) {
	for _, buildTool := range []BuildTool{Maven, Gradle} {
		t.Run(buildTool.String(), func(t *testing.T) {
			pc := DefaultProjectConfig()
			pc.BuildTool = buildTool
			pc.AppName = "modulith-demo"
			pc.ArtifactID = pc.AppName

			withoutModulith, err := Generate(context.Background(), pc, GenerateOptions{OutputDir: t.TempDir(), SkipCodeFormat: true})
			require.NoError(t, err)
			buildFile := "pom.xml"
			if buildTool == Gradle {
				buildFile = "build.gradle"
			}
			build, err := os.ReadFile(filepath.Join(withoutModulith.ProjectDir, buildFile))
			require.NoError(t, err)
			require.NotContains(t, string(build), "spring-modulith")
			require.NoFileExists(t, filepath.Join(withoutModulith.ProjectDir, "src/test/java/com/mycompany/myapp/ModularityTests.java"))

			pc.SpringModulithSupport = true
			withModulith, err := Generate(context.Background(), pc, GenerateOptions{OutputDir: t.TempDir(), SkipCodeFormat: true})
			require.NoError(t, err)
			build, err = os.ReadFile(filepath.Join(withModulith.ProjectDir, buildFile))
			require.NoError(t, err)
			require.Contains(t, string(build), "spring-modulith-starter-core")
			require.Contains(t, string(build), "spring-modulith-starter-jdbc")
			require.Contains(t, string(build), "spring-modulith-starter-test")
			require.FileExists(t, filepath.Join(withModulith.ProjectDir, "src/main/java/com/mycompany/myapp/shared/package-info.java"))
			require.FileExists(t, filepath.Join(withModulith.ProjectDir, "src/test/java/com/mycompany/myapp/ModularityTests.java"))
		})
	}
}

func TestChoicesAreValidAndDefaultFirst(t *testing.T) {
	c := Choices()
	def := DefaultProjectConfig()
	require.Equal(t, def.BuildTool.String(), c.BuildTools[0].Value)
	require.Equal(t, def.Frontend.String(), c.Frontends[0].Value)
	require.Equal(t, def.TaskRunner.String(), c.TaskRunners[0].Value)
	for _, ch := range c.Frontends {
		require.True(t, Frontend(ch.Value).IsValid())
	}
	for _, ch := range c.SpringAIModels {
		require.True(t, AIModelProvider(ch.Value).IsValid())
	}
}
