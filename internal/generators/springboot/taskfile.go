package springboot

import (
	"fmt"
	"strings"
)

type TaskfileConfig struct {
	pg projectGenerator
}

func NewTaskfileConfig(pg projectGenerator) *TaskfileConfig {
	return &TaskfileConfig{pg: pg}
}

func (t TaskfileConfig) generate(pc ProjectConfig) error {
	if !pc.TaskfileSupport() {
		return nil
	}
	templateFile := "Taskfile.gradle.yml.tmpl"
	if pc.BuildTool == Maven {
		templateFile = "Taskfile.maven.yml.tmpl"
	}
	templateFilePath := fmt.Sprintf("%s/%s", templatesRootDir, templateFile)
	content, err := t.pg.tmplFS.ReadFile(templateFilePath)
	if err != nil {
		return err
	}
	newContent := strings.ReplaceAll(string(content), "{{ .ArtifactID }}", pc.ArtifactID)
	runCommand := "{{.GRADLEW}} bootRun"
	if pc.BuildTool == Maven {
		runCommand = "{{.MVNW}} spring-boot:run"
		if pc.AxelixSupport {
			runCommand = "{{.MVNW}} -DskipTests prepare-package spring-boot:run"
		}
	}
	newContent = strings.ReplaceAll(newContent, "{{ .RunCommand }}", runCommand)

	return t.pg.writeTargetFile(pc, []byte(newContent), "Taskfile.yml")
}
