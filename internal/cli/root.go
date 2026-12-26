package cli

import (
	"github.com/spf13/cobra"
)

func NewRootCommand(version string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "idv",
		Short: "Intelligent Deployment Verification",
		Long: `Intelligent Deployment Verification (IDV)

Know what changed. Detect what broke. Decide whether to proceed.

IDV helps engineering teams verify deployments, detect
regressions, and make informed release decisions.`,
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	cmd.AddCommand(newValidateCommand())
	cmd.AddCommand(newCheckCommand())

	return cmd
}
