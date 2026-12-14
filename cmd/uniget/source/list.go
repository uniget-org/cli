package source

import (
	"fmt"

	"github.com/spf13/cobra"
	"gitlab.com/uniget-org/cli/internal/constants"
)

var sourcesListCmd = &cobra.Command{
	Use: "list",
	Aliases: []string{
		"get",
	},
	Short: "List sources",
	Long:  constants.Header + "\nList sources",
	RunE: func(cmd *cobra.Command, args []string) error {
		for _, source := range configuration.MetadataSources {
			fmt.Println(source)
		}

		return nil
	},
}
