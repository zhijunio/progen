package springboot

import "strings"

type AsyncConfig struct {
	pg projectGenerator
}

func NewAsyncConfig(pg projectGenerator) *AsyncConfig {
	return &AsyncConfig{pg: pg}
}

func (a AsyncConfig) generate(pc ProjectConfig) error {
	if !pc.AsyncSupport {
		return nil
	}

	basePackagePath := strings.ReplaceAll(pc.BasePackage, ".", "/")
	return a.pg.executeTemplate(
		pc,
		srcMainJavaPath+"config/AsyncConfig.java.tmpl",
		srcMainJavaPath+basePackagePath+"/config/AsyncConfig.java",
	)
}
