package registry

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/regclient/regclient/types/ref"
	"github.com/spf13/cobra"
	"gitlab.com/uniget-org/cli/internal/common"
	"gitlab.com/uniget-org/cli/internal/constants"
	"gitlab.com/uniget-org/cli/pkg/containers"
	"gitlab.com/uniget-org/cli/pkg/logging"
)

var (
	regSavePath = "./"
)

func initRegSaveCmd() {
	regSaveCmd.Flags().StringVar(&regSavePath, "path", regSavePath, "Specify the path to save the layer")

	regCmd.AddCommand(regSaveCmd)
}

var regSaveCmd = &cobra.Command{
	Use:     "save",
	Aliases: []string{},
	Short:   "Save the first layer to disk",
	Long:    constants.Header + "\nSave the first layer to disk",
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
		if !filepath.IsLocal(toolName) {
			return logging.HandleError(err, "Tool name %s is not a safe file name", toolName)
		}
		saveTool, err := configuration.GetToolByName(toolName)
		if err != nil {
			return logging.HandleError(err, "Failed to get tool %s", toolName)
		}
		registries, repositories := saveTool.GetSourcesWithFallback(constants.Registry, constants.ImageRepository)
		toolRef, err := containers.FindToolRef(registries, repositories, saveTool.Name, saveTool.Version)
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

		progressReader := common.CreateProgressReader("Downloading", configuration.Debug || configuration.Trace)
		err = containers.GetFirstLayerFromRegistry(ctx, rc, r, progressReader, func(reader io.ReadCloser) error {
			file, err := os.Create(regSavePath + "/" + toolName + ".tar") // #nosec G304 -- Both vars are directly controlled by the user
			if err != nil {
				return fmt.Errorf("failed to create file: %w", err)
			}
			//nolint:errcheck
			defer file.Close()

			_, err = io.Copy(file, reader)
			if err != nil {
				return fmt.Errorf("failed to write layer to file: %w", err)
			}

			return nil
		})
		if err != nil {
			return fmt.Errorf("failed to get layer for ref %s: %w", toolName, err)
		}

		return nil
	},
}
