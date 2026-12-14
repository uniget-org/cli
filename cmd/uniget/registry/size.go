package registry

import (
	"context"
	"fmt"

	"github.com/regclient/regclient/types/manifest"
	"github.com/regclient/regclient/types/platform"
	"github.com/regclient/regclient/types/ref"
	"github.com/spf13/cobra"
	"gitlab.com/uniget-org/cli/internal/constants"
	"gitlab.com/uniget-org/cli/pkg/containers"
	"gitlab.com/uniget-org/cli/pkg/logging"
)

var (
	regSizeHuman = false
)

func initRegSizeCmd() {
	regSizeCmd.Flags().StringVarP(&regVersion, "version", "", regVersion, "Specify the version for the manifest")
	regSizeCmd.Flags().StringVarP(&regManifestPlatform, "platform", "", "", "Specify the platform for the manifest")
	regSizeCmd.Flags().BoolVarP(&regSizeHuman, "human", "H", regSizeHuman, "Display size in human-readable format")
	regSizeCmd.Flags().StringVarP(&regFormat, "format", "f", regFormat, "Specify the output format (json|text)")

	regCmd.AddCommand(regSizeCmd)
}

var regSizeCmd = &cobra.Command{
	Use:     "size",
	Aliases: []string{"s"},
	Short:   "Display size of first layer",
	Long:    constants.Header + "\nDisplay image size",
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
		ctx := context.Background()

		toolName := args[0]
		sizeTool, err := configuration.GetToolByName(toolName)
		if err != nil {
			return logging.HandleError(err, "Failed to get tool by name <%s>", toolName)
		}
		registries, repositories := sizeTool.GetSourcesWithFallback(constants.Registry, constants.ImageRepository)
		toolRef, err := containers.FindToolRef(registries, repositories, sizeTool.Name, sizeTool.Version)
		if err != nil {
			return logging.HandleError(err, "Failed to find tool reference for <%s>", toolName)
		}
		if configuration.VerifyImageSignature {
			err = containers.VerifyContainerImageSignature(toolRef, constants.SigstoreIssuer, "", "", constants.SigstoreSubjectRegexp)
			if err != nil {
				return logging.HandleError(err, "Failed to verify tool signature for %s", toolName)
			}
		}

		image := buildReference(toolName)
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

		mi, ok := m.(manifest.Imager)
		if !ok {
			return logging.HandleError(err, "Failed to assert manifest as imager")
		}
		size, err := mi.GetSize()
		if err != nil {
			return logging.HandleError(err, "Failed to get size")
		}

		units := []string{"B", "KB", "MB", "GB", "TB"}
		index := 0
		if regSizeHuman {
			for size > 1024 {
				size /= 1024
				index++
			}
			fmt.Printf("%v%s\n", size, units[index])

		} else {
			fmt.Printf("%v\n", size)
		}

		return nil
	},
}
