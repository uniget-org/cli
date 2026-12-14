package registry

import (
	"context"

	"github.com/regclient/regclient/pkg/template"
	"github.com/regclient/regclient/types/ref"
	"github.com/spf13/cobra"
	"gitlab.com/uniget-org/cli/internal/constants"
	"gitlab.com/uniget-org/cli/pkg/containers"
	"gitlab.com/uniget-org/cli/pkg/logging"
)

func initRegIndexCmd() {
	regIndexCmd.Flags().StringVarP(&regVersion, "version", "", regVersion, "Specify the version for the index")
	regIndexCmd.Flags().StringVarP(&regFormat, "format", "f", regFormat, "Specify the output format (pretty|json)")

	regCmd.AddCommand(regIndexCmd)
}

var regIndexCmd = &cobra.Command{
	Use:     "index",
	Aliases: []string{"i"},
	Short:   "Display image index",
	Long:    constants.Header + "\nDisplay image index",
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
	RunE: func(cmd *cobra.Command, args []string) (err error) {
		format := getFormatString()

		ctx := context.Background()

		image := buildReference(args[0])
		r, err := ref.New(image)
		if err != nil {
			return logging.HandleError(err, "Failed to parse image name <%s>", image)
		}

		rc := containers.GetRegclient()
		//nolint:errcheck
		defer rc.Close(ctx, r)

		m, err := rc.ManifestGet(ctx, r)
		if err != nil {
			return logging.HandleError(err, "Failed to get manifest")
		}

		err = template.Writer(cmd.OutOrStdout(), format, m)
		if err != nil {
			return logging.HandleError(err, "Failed to write template")
		}

		return nil
	},
}
