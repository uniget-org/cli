package tool

import (
	"github.com/spf13/cobra"
	"gitlab.com/uniget-org/cli/internal/config"
	"gitlab.com/uniget-org/cli/internal/constants"
)

var (
	configuration *config.Config
)

func InitToolCmd(conf *config.Config, rootCmd *cobra.Command) {
	configuration = conf

	initToolListCmd()
	initToolInspectCmd()
	initToolInstallCmd()
	initToolDescribeCmd()

	rootCmd.AddCommand(toolCmd)
}

var toolCmd = &cobra.Command{
	Use:     "tool",
	Aliases: []string{},
	Short:   "Manage tools",
	Long:    constants.Header + "\nManage tools",
	GroupID: "helper",
	Hidden:  true,
}
