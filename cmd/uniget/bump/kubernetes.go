package bump

import (
	"github.com/spf13/cobra"
	"gitlab.com/uniget-org/cli/internal/constants"
	"gitlab.com/uniget-org/cli/pkg/logging"
	"gitlab.com/uniget-org/cli/pkg/parse"
	"gitlab.com/uniget-org/cli/pkg/tool"
)

func initBumpKubernetesCmd() {
	bumpKubernetesCmd.Flags().StringVarP(&bumpKubernetesFileName, "file", "f", bumpKubernetesFileName, "Path to Kubernetes manifest")

	err := bumpKubernetesCmd.MarkFlagRequired("file")
	if err != nil {
		_ = logging.HandleError(err, "Failed to mark flag file as required for subcommand bump")
	}

	bumpCmd.AddCommand(bumpKubernetesCmd)
}

var bumpKubernetesCmd = &cobra.Command{
	Use: "kubernetes",
	Aliases: []string{
		"k",
		"k8s",
	},
	Short: "Bump image references in a Kubernetes manifest",
	Long:  constants.Header + "\nBump image references in a Kubernetes manifest",
	Args:  cobra.NoArgs,
	PreRunE: func(cmd *cobra.Command, args []string) (err error) {
		_, err = configuration.EnsureMetadata()
		if err != nil {
			return logging.HandleError(err, "Failed to load metadata")
		}

		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) (err error) {
		err = parse.BumpKubernetesFile(bumpKubernetesFileName, &tool.Tools{Tools: configuration.Tools}, outputCallback)
		if err != nil {
			return logging.HandleError(err, "Failed to bump kubernetes file")
		}

		return nil
	},
}
