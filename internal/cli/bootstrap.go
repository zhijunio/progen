package cli

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/sivaprasadreddy/progen/internal/generators/springboot"
)

func invokeGenerator(ctx context.Context, configFile string, opts springboot.GenerateOptions) error {
	var projectConfig springboot.ProjectConfig
	if strings.TrimSpace(configFile) != "" {
		pc, warnings, err := springboot.LoadConfigFile(configFile)
		if err != nil {
			return err
		}
		for _, w := range warnings {
			fmt.Fprintln(opts.Output, "WARNING: "+w)
		}
		projectConfig = pc
	} else {
		pc, err := getAnswers(opts)
		if err != nil {
			return err
		}
		projectConfig = pc
	}
	result, err := springboot.Generate(ctx, projectConfig, opts)
	if errors.Is(err, springboot.ErrProjectDirExists) {
		return fmt.Errorf("%w. Choose another --output or use --overwrite to replace the directory", err)
	}
	if err != nil {
		return err
	}
	for _, w := range result.Warnings {
		fmt.Fprintln(opts.Output, "WARNING: "+w)
	}
	fmt.Fprintln(opts.Output, "Project generated successfully:", result.ProjectDir)
	return nil
}
