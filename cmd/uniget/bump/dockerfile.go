package bump

import (
	"github.com/spf13/cobra"
	"gitlab.com/uniget-org/cli/internal/constants"
	"gitlab.com/uniget-org/cli/pkg/logging"
	"gitlab.com/uniget-org/cli/pkg/parse"
	"gitlab.com/uniget-org/cli/pkg/tool"
)

var (
	bumpDockerfileName = "Dockerfile"
)

func initBumpDockerfileCmd() {
	bumpDockerfileCmd.Flags().StringVarP(&bumpDockerfileName, "file", "f", bumpDockerfileName, "Path to Dockerfile")

	bumpCmd.AddCommand(bumpDockerfileCmd)
}

var bumpDockerfileCmd = &cobra.Command{
	Use: "dockerfile",
	Aliases: []string{
		"docker",
		"df",
	},
	Short: "Bump image references in a Dockerfile",
	Long:  constants.Header + "\nBump image references in a Dockerfile",
	Args:  cobra.NoArgs,
	PreRunE: func(cmd *cobra.Command, args []string) (err error) {
		_, err = configuration.EnsureMetadata()
		if err != nil {
			return logging.HandleError(err, "Failed to load metadata")
		}

		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) (err error) {
		err = parse.BumpDockerfile(bumpDockerfileName, &tool.Tools{Tools: configuration.Tools}, outputCallback)
		if err != nil {
			return logging.HandleError(err, "Failed to bump dockerfile")
		}

		return nil
	},
}
