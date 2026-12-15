package dependencies

import (
	"fmt"

	"github.com/spf13/cobra"
	"gitlab.com/uniget-org/cli/internal/constants"
	"gitlab.com/uniget-org/cli/pkg/logging"
	"gitlab.com/uniget-org/cli/pkg/tool"
)

var depsTreeCmd = &cobra.Command{
	Use: "tree",
	Aliases: []string{
		"t",
	},
	Short: "Show dependency tree",
	Long:  constants.Header + "\nShow the dependency tree for a tool",
	Args:  cobra.OnlyValidArgs,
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
		if len(args) > 0 {
			for _, toolName := range args {
				tool, err := configuration.GetToolByName(toolName)
				if err != nil {
					return logging.HandleError(err, "Failed to find tool %s", toolName)
				}

				showDependencyTree(tool, "")
			}

		} else {
			for _, tool := range configuration.Tools {
				showDependencyTree(&tool, "")
			}
		}

		return nil
	},
}

func showDependencyTree(tool *tool.Tool, indent string) {
	fmt.Println(indent + tool.Name)
	for _, depName := range tool.RuntimeDependencies {
		dep, err := configuration.GetToolByName(depName)
		if err != nil {
			fmt.Printf("error getting dependency %s: %s\n", depName, err)
			continue
		}

		showDependencyTree(dep, indent+"  ")
	}
}
