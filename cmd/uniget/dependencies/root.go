package dependencies

import (
	"github.com/spf13/cobra"
	"gitlab.com/uniget-org/cli/internal/config"
	"gitlab.com/uniget-org/cli/internal/constants"
)

var (
	configuration *config.Config
)

func InitDepsCmd(config *config.Config, rootCmd *cobra.Command) {
	configuration = config

	depsCmd.AddCommand(depsTreeCmd)
	depsCmd.AddCommand(depsWhoUsesCmd)
	rootCmd.AddCommand(depsCmd)
}

var depsCmd = &cobra.Command{
	Use: "dependencies",
	Aliases: []string{
		"deps",
	},
	Short:   "Show dependencies for a tool",
	Long:    constants.Header + "\nShow the dependencies for a tool",
	GroupID: "tool",
}
