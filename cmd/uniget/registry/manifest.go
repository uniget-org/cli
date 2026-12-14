package registry

import (
	"context"

	"github.com/regclient/regclient/pkg/template"
	"github.com/regclient/regclient/types/platform"
	"github.com/regclient/regclient/types/ref"
	"github.com/spf13/cobra"
	"gitlab.com/uniget-org/cli/internal/constants"
	"gitlab.com/uniget-org/cli/pkg/containers"
	"gitlab.com/uniget-org/cli/pkg/logging"
)

func initRegManifestCmd() {
	regManifestCmd.Flags().StringVarP(&regVersion, "version", "", regVersion, "Specify the version for the manifest")
	regManifestCmd.Flags().StringVarP(&regManifestPlatform, "platform", "", "", "Specify the platform for the manifest")
	regManifestCmd.Flags().StringVarP(&regFormat, "format", "f", regFormat, "Specify the output format (pretty|json)")

	regCmd.AddCommand(regManifestCmd)
}

var regManifestCmd = &cobra.Command{
	Use:     "manifest",
	Aliases: []string{"m"},
	Short:   "Display image manifest",
	Long:    constants.Header + "\nDisplay image manifest",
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

		if regManifestPlatform == "" {
			regManifestPlatform = platform.Local().String()
		}

		p, err := platform.Parse(regManifestPlatform)
		if err != nil {
			return logging.HandleError(err, "Failed to parse platform <%s>", regManifestPlatform)
		}
		m, err := containers.GetPlatformManifest(ctx, rc, r, p)
		if err != nil {
			return logging.HandleError(err, "Failed to get platform manifest")
		}

		err = template.Writer(cmd.OutOrStdout(), format, m)
		if err != nil {
			return logging.HandleError(err, "Failed to write template")
		}

		return nil
	},
}
