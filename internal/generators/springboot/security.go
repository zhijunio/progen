package springboot

import "strings"

type SecurityConfig struct {
	pg projectGenerator
}

func NewSecurityConfig(pg projectGenerator) *SecurityConfig {
	return &SecurityConfig{pg: pg}
}

func (s SecurityConfig) generate(pc ProjectConfig) error {
	if !pc.SecuritySupport && !pc.AxelixSupport {
		return nil
	}
	if err := s.createSrcMainJava(pc); err != nil {
		return err
	}
	if err := s.createSrcTestJava(pc); err != nil {
		return err
	}
	if err := s.createSrcTestResources(pc); err != nil {
		return err
	}
	return nil
}

func (s SecurityConfig) createSrcMainJava(pc ProjectConfig) error {
	basePackagePath := strings.ReplaceAll(pc.BasePackage, ".", "/")

	templateMap := map[string]string{}
	if pc.SecuritySupport {
		templateMap = map[string]string{
			"user/Role.java.tmpl":                       "user/domain/Role.java",
			"user/UserDto.java.tmpl":                    "user/api/UserDto.java",
			"user/UserService.java.tmpl":                "user/application/UserService.java",
			"user/SecurityUser.java.tmpl":               "user/security/SecurityUser.java",
			"user/SecurityUserDetailsService.java.tmpl": "user/security/SecurityUserDetailsService.java",
			"user/CreateUserCmd.java.tmpl":              "user/application/CreateUserCmd.java",
			"user/UpdateUserCmd.java.tmpl":              "user/application/UpdateUserCmd.java",
			"user/UserNotFoundException.java.tmpl":      "user/application/UserNotFoundException.java",
			"user/UserAccount.java.tmpl":                "user/domain/UserAccount.java",
			"user/UserProfile.java.tmpl":                "user/application/UserProfile.java",
			"user/UserRepository.java.tmpl":             "user/application/UserRepository.java",
			"user/SecurityUtils.java.tmpl":              "user/security/SecurityUtils.java",
			"config/SecurityConfig.java.tmpl":           "config/SecurityConfig.java",
		}
	} else if pc.AxelixSupport {
		templateMap["config/SecurityConfig.java.tmpl"] = "config/SecurityConfig.java"
	}
	if pc.SecuritySupport && pc.PersistenceType == SpringDataJPA {
		templateMap["user/JpaUserEntity.java.tmpl"] = "user/persistence/UserEntity.java"
		templateMap["user/JpaUserEntityRepository.java.tmpl"] = "user/persistence/UserEntityRepository.java"
		templateMap["user/JpaUserRepository.java.tmpl"] = "user/persistence/JpaUserRepository.java"
	}
	if pc.SecuritySupport && pc.PersistenceType == SpringJdbcClient {
		templateMap["user/JdbcClientUserEntity.java.tmpl"] = "user/persistence/UserEntity.java"
		templateMap["user/JdbcClientUserRepository.java.tmpl"] = "user/persistence/JdbcClientUserRepository.java"
	}
	if pc.SecuritySupport && pc.PersistenceType == SpringJOOQ {
		templateMap["user/JooqUserEntity.java.tmpl"] = "user/persistence/UserEntity.java"
		if pc.BuildTool == Maven {
			templateMap["user/JooqUserRepository.java.tmpl"] = "user/persistence/JooqUserRepository.java"
		}
		if pc.BuildTool == Gradle {
			templateMap["user/GradleJooqUserRepository.java.tmpl"] = "user/persistence/JooqUserRepository.java"
		}
	}
	if pc.SecuritySupport && pc.MyBatisPlusSupport() {
		templateMap["user/MyBatisPlusUserEntity.java.tmpl"] = "user/persistence/UserEntity.java"
		templateMap["user/MyBatisPlusUserMapper.java.tmpl"] = "user/persistence/UserMapper.java"
		templateMap["user/MyBatisPlusUserRepository.java.tmpl"] = "user/persistence/MyBatisPlusUserRepository.java"
		templateMap["config/MyBatisPlusConfig.java.tmpl"] = "config/MyBatisPlusConfig.java"
	}

	if pc.SecuritySupport && pc.ServerRenderedViews() {
		templateMap["config/WebSecurityConfig.java.tmpl"] = "config/WebSecurityConfig.java"
		templateMap["config/WebAppExceptionHandler.java.tmpl"] = "config/GlobalExceptionHandler.java"
		templateMap["user/UserController.java.tmpl"] = "user/api/UserController.java"
	}

	if pc.SecuritySupport && pc.RestApiEnabled() {
		templateMap["config/JwtWebSecurityConfig.java.tmpl"] = "config/RestApiSecurityConfig.java"
		templateMap["user/JsonLoginAuthenticationConverter.java.tmpl"] = "user/security/JsonLoginAuthenticationConverter.java"
		templateMap["user/JwtAuthenticationSuccessHandler.java.tmpl"] = "user/security/JwtAuthenticationSuccessHandler.java"
		templateMap["config/RestApiExceptionHandler.java.tmpl"] = "config/GlobalExceptionHandler.java"
		templateMap["user/UserRestController.java.tmpl"] = "user/api/UserController.java"
	}

	for tmpl, filePath := range templateMap {
		err := s.pg.executeTemplate(pc, srcMainJavaPath+tmpl, srcMainJavaPath+basePackagePath+"/"+filePath)
		if err != nil {
			return err
		}
	}
	return nil
}

func (s SecurityConfig) createSrcTestJava(pc ProjectConfig) error {
	basePackagePath := strings.ReplaceAll(pc.BasePackage, ".", "/")

	templateMap := map[string]string{}

	if pc.SecuritySupport && pc.ServerRenderedViews() {
		templateMap["user/UserControllerTests.java.tmpl"] = "user/api/UserControllerTests.java"
	}

	if pc.SecuritySupport && pc.RestApiEnabled() {
		templateMap["user/AuthenticationFilterTests.java.tmpl"] = "user/api/AuthenticationFilterTests.java"
		templateMap["user/UserRestControllerTests.java.tmpl"] = "user/api/UserRestControllerTests.java"
	}
	if pc.SecuritySupport && pc.MyBatisPlusSupport() {
		templateMap["user/MyBatisPlusUserRepositoryTests.java.tmpl"] = "user/persistence/MyBatisPlusUserRepositoryTests.java"
		templateMap["user/MyBatisPlusPagedResultTests.java.tmpl"] = "shared/MyBatisPlusPagedResultTests.java"
		if pc.RestApiEnabled() {
			templateMap["user/MyBatisPlusRestConflictTests.java.tmpl"] = "user/api/MyBatisPlusRestConflictTests.java"
		}
	}

	for tmpl, filePath := range templateMap {
		err := s.pg.executeTemplate(pc, srcTestJavaPath+tmpl, srcTestJavaPath+basePackagePath+"/"+filePath)
		if err != nil {
			return err
		}
	}
	return nil
}

func (s SecurityConfig) createSrcTestResources(pc ProjectConfig) error {
	if !pc.SecuritySupport {
		return nil
	}
	templateMap := map[string]string{
		"test-data.sql.tmpl": "test-data.sql",
	}

	for tmpl, filePath := range templateMap {
		err := s.pg.executeTemplate(pc, srcTestResourcesPath+tmpl, srcTestResourcesPath+filePath)
		if err != nil {
			return err
		}
	}
	return nil
}
