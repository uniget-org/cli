package tool

import (
	"github.com/spf13/cobra"
	"gitlab.com/uniget-org/cli/internal/constants"
	"gitlab.com/uniget-org/cli/pkg/logging"
	"gitlab.com/uniget-org/cli/pkg/tool"
)

func initToolInstallCmd() {
	toolCmd.AddCommand(toolInstallCmd)
}

var toolInstallCmd = &cobra.Command{
	Use:   "install",
	Short: "Install a tool",
	Long:  constants.Header + "\nInstall a tool",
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
		requestedTools := make([]*tool.Tool, 0, len(args))
		for _, toolName := range args {
			requestedTool, err := configuration.GetToolByName(toolName)
			if err != nil {
				return logging.HandleError(err, "tool %s not found", toolName)
			}
			requestedTools = append(requestedTools, requestedTool)
		}

		for _, requestedTool := range requestedTools {
			logging.Info.Printfln("Installing tool %s...", requestedTool.Name)
		}

		return nil
	},
}
