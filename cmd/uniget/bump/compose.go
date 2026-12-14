package bump

import (
	"github.com/spf13/cobra"
	"gitlab.com/uniget-org/cli/internal/constants"
	"gitlab.com/uniget-org/cli/pkg/logging"
	"gitlab.com/uniget-org/cli/pkg/parse"
	"gitlab.com/uniget-org/cli/pkg/tool"
)

func initBumpComposeCmd() {
	bumpComposeCmd.Flags().StringVarP(&bumpComposeFileName, "file", "f", bumpComposeFileName, "Path to compose file")

	bumpCmd.AddCommand(bumpComposeCmd)
}

var bumpComposeCmd = &cobra.Command{
	Use: "compose",
	Aliases: []string{
		"c",
		"docker-compose",
		"dc",
	},
	Short: "Bump image references in a compose file",
	Long:  constants.Header + "\nBump image references in a compose file",
	Args:  cobra.NoArgs,
	PreRunE: func(cmd *cobra.Command, args []string) (err error) {
		_, err = configuration.EnsureMetadata()
		if err != nil {
			return logging.HandleError(err, "Failed to load metadata")
		}

		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) (err error) {
		err = parse.BumpComposeFile(bumpComposeFileName, &tool.Tools{Tools: configuration.Tools}, outputCallback)
		if err != nil {
			return logging.HandleError(err, "Failed to bump compose file")
		}

		return nil
	},
}
