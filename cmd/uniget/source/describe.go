package source

import (
	"errors"

	"github.com/spf13/cobra"
	"gitlab.com/uniget-org/cli/internal/constants"
	"gitlab.com/uniget-org/cli/pkg/logging"
)

var sourcesDescribeCmd = &cobra.Command{
	Use:   "describe",
	Short: "Describe a source",
	Long:  constants.Header + "\nDescribe a source",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		sourceName := args[0]

		source, ok := configuration.MetadataSources[sourceName]
		if !ok {
			return logging.HandleError(errors.New("source not found"), "source %s not found", sourceName)
		}
		logging.Info.Printfln("Source %s:", sourceName)
		logging.Info.Printfln("%+v", source)

		//TODO: Proper formatting
		//TODO: Support JSON output

		return nil
	},
}
