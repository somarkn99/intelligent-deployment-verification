package cli

import (
	"fmt"

	"github.com/somarkn99/intelligent-deployment-verification/internal/checks"
	"github.com/somarkn99/intelligent-deployment-verification/internal/config"
	"github.com/somarkn99/intelligent-deployment-verification/internal/reporters"
	"github.com/spf13/cobra"
)

func newCheckCommand() *cobra.Command {
	var configPath string
	var workers int

	cmd := &cobra.Command{
		Use:   "check",
		Short: "Run concurrent HTTP health checks",
		Args:  cobra.NoArgs,

		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(configPath)
			if err != nil {
				return err
			}

			if err := cfg.Validate(); err != nil {
				return fmt.Errorf(
					"configuration validation failed:\n%w",
					err,
				)
			}

			checker := checks.NewHTTPChecker()

			runner, err := checks.NewRunner(checker, workers)
			if err != nil {
				return err
			}

			out := cmd.OutOrStdout()

			fmt.Fprintln(out, "Intelligent Deployment Verification")
			fmt.Fprintln(out)
			fmt.Fprintf(out, "Project: %s\n", cfg.Project.Name)
			fmt.Fprintf(out, "Environment: %s\n", cfg.Project.Environment)
			fmt.Fprintf(out, "Worker limit: %d\n", workers)
			fmt.Fprintln(out)
			fmt.Fprintln(out, "Running HTTP health checks...")
			fmt.Fprintln(out)

			results, err := runner.Run(
				cmd.Context(),
				cfg.Checks.HTTP,
			)

			if err != nil {
				return fmt.Errorf("execute checks: %w", err)
			}

			summary, err := reporters.PrintResults(out, results)
			if err != nil {
				return fmt.Errorf("print results: %w", err)
			}

			if summary.Errors > 0 {
				return ErrCheckExecution
			}

			if summary.Failed > 0 {
				return ErrChecksFailed
			}

			fmt.Fprintln(out, "\nResult: PASSED")

			return nil
		},
	}

	cmd.Flags().StringVarP(
		&configPath,
		"config",
		"c",
		"idv.yaml",
		"Path to configuration file",
	)

	cmd.Flags().IntVarP(
		&workers,
		"workers",
		"w",
		5,
		"Maximum concurrent HTTP checks",
	)

	return cmd
}
