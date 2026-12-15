package dependencies

import (
	"fmt"
	"slices"

	"github.com/spf13/cobra"
	"gitlab.com/uniget-org/cli/internal/constants"
	"gitlab.com/uniget-org/cli/pkg/logging"
)

var depsWhoUsesCmd = &cobra.Command{
	Use: "who-uses",
	Aliases: []string{
		"w",
	},
	Short: "Show who uses a tool",
	Long:  constants.Header + "\nShow which tools depend on a specific tool",
	Args:  cobra.ExactArgs(1),
	ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return configuration.GetValidToolNames(), cobra.ShellCompDirectiveNoFileComp
	},
	PreRunE: func(cmd *cobra.Command, args []string) (err error) {
		_, err = configuration.EnsureMetadata()
		if err != nil {
			return logging.HandleError(err, "Failed to load metadata")
		}

		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) (err error) {
		toolName := args[0]

		// Show which tools depend on the selected tool
		for _, tool := range configuration.Tools {
			if slices.Contains(tool.RuntimeDependencies, toolName) {
				fmt.Println(tool.Name)
			}
		}

		return nil
	},
}
