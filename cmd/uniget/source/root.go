package source

import (
	"github.com/spf13/cobra"
	"gitlab.com/uniget-org/cli/internal/config"
	"gitlab.com/uniget-org/cli/internal/constants"
)

var (
	configuration *config.Config
)

func InitSourcesCmd(conf *config.Config, rootCmd *cobra.Command) {
	configuration = conf

	sourcesCmd.AddCommand(sourcesListCmd)
	sourcesCmd.AddCommand(sourcesDescribeCmd)
	sourcesCmd.AddCommand(sourcesUpdateCmd)

	rootCmd.AddCommand(sourcesCmd)
}

var sourcesCmd = &cobra.Command{
	Use:     "sources",
	Aliases: []string{},
	Short:   "Manage sources",
	Long:    constants.Header + "\nManage sources",
	GroupID: "helper",
	Hidden:  true,
}
