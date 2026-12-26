package cli

import (
	"fmt"

	"github.com/somarkn99/intelligent-deployment-verification/internal/config"
	"github.com/spf13/cobra"
)

func newValidateCommand() *cobra.Command {
	var configPath string

	cmd := &cobra.Command{
		Use:   "validate",
		Short: "Validate the deployment verification configuration",
		Args:  cobra.NoArgs,

		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(configPath)
			if err != nil {
				return err
			}

			if err := cfg.Validate(); err != nil {
				return fmt.Errorf("configuration validation failed:\n%w", err)
			}

			cmd.Println("Configuration is valid")
			cmd.Printf("Project: %s\n", cfg.Project.Name)
			cmd.Printf("Environment: %s\n", cfg.Project.Environment)
			cmd.Printf("HTTP checks: %d\n", len(cfg.Checks.HTTP))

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

	return cmd
}
