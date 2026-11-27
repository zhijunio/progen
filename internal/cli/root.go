package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"

	"charm.land/huh/v2"
	"github.com/sivaprasadreddy/progen/internal/generators/springboot"
	"github.com/sivaprasadreddy/progen/internal/version"
	"github.com/spf13/cobra"
)

// Execute runs the CLI. It is the only place that terminates the process;
// packages under internal/generators always return errors to the caller.
func Execute() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := rootCmd.ExecuteContext(ctx); err != nil {
		stop()
		if errors.Is(err, huh.ErrUserAborted) {
			os.Exit(0)
		}
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

var rootCmd = newRootCommand()

func newRootCommand() *cobra.Command {
	var configFile string
	var options springboot.GenerateOptions
	cmd := &cobra.Command{
		Use:           "progen",
		Short:         "Spring Boot Project Generator CLI",
		Long:          `A CLI tool for generating Spring Boot applications`,
		Version:       version.Version,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			opts := options
			opts.Output = cmd.OutOrStdout()
			return invokeGenerator(cmd.Context(), configFile, opts)
		},
	}
	cmd.Flags().StringVarP(&configFile, "config", "c", "", "--config "+springboot.ProjectConfigFile)
	cmd.Flags().StringVarP(&options.OutputDir, "output", "o", ".", "Parent directory for the generated project")
	cmd.Flags().BoolVar(&options.Overwrite, "overwrite", false, "Replace an existing project directory and its contents")
	return cmd
}
