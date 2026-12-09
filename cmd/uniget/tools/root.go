package tools

import (
	"github.com/spf13/cobra"
	"gitlab.com/uniget-org/cli/internal/config"
	"gitlab.com/uniget-org/cli/internal/constants"
)

var (
	configuration *config.Config
)

func InitToolsCmd(conf *config.Config, rootCmd *cobra.Command) {
	configuration = conf

	initToolsListCmd()
	initToolsInspectCmd()

	rootCmd.AddCommand(toolsCmd)
}

var toolsCmd = &cobra.Command{
	Use:     "tools",
	Aliases: []string{},
	Short:   "Manage tools",
	Long:    constants.Header + "\nManage tools",
	GroupID: "helper",
	Hidden:  true,
}
