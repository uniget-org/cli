package source

import (
	"errors"

	"github.com/spf13/cobra"
	"gitlab.com/uniget-org/cli/internal/constants"
	"gitlab.com/uniget-org/cli/pkg/logging"
)

var sourcesUpdateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update sources",
	Long:  constants.Header + "\nUpdate sources",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		sourceName := args[0]

		source, ok := configuration.MetadataSources[sourceName]
		if !ok {
			return logging.HandleError(errors.New("source not found"), "source %s not found", sourceName)
		}

		logging.Info.Printfln("Updating source from %s\n", source.Source.URL)

		return nil
	},
}
