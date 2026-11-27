package springboot

import "strings"

type SpringModulithConfig struct {
	pg projectGenerator
}

func NewSpringModulithConfig(pg projectGenerator) *SpringModulithConfig {
	return &SpringModulithConfig{pg: pg}
}

func (s SpringModulithConfig) generate(pc ProjectConfig) error {
	basePackagePath := strings.ReplaceAll(pc.BasePackage, ".", "/")
	files := map[string]string{
		srcMainJavaPath + "shared/package-info.java.tmpl": srcMainJavaPath + basePackagePath + "/shared/package-info.java",
		srcTestJavaPath + "ModularityTests.java.tmpl":     srcTestJavaPath + basePackagePath + "/ModularityTests.java",
	}
	for template, destination := range files {
		if err := s.pg.executeTemplate(pc, template, destination); err != nil {
			return err
		}
	}
	return nil
}
