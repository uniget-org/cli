package registry

import (
	"fmt"

	"github.com/spf13/cobra"
	"gitlab.com/uniget-org/cli/internal/constants"
	"gitlab.com/uniget-org/cli/pkg/logging"
)

func initRegRefCmd() {
	regRefCmd.Flags().StringVarP(&regVersion, "version", "", regVersion, "Specify the version for the reference")

	regCmd.AddCommand(regRefCmd)
}

var regRefCmd = &cobra.Command{
	Use:     "reference",
	Aliases: []string{"ref", "r"},
	Short:   "Display image reference",
	Long:    constants.Header + "\nDisplay image reference",
	Args:    cobra.ExactArgs(1),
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
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println(buildReference(args[0]))

		return nil
	},
}
