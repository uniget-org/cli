package tools

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"
	"gitlab.com/uniget-org/cli/internal/common"
	"gitlab.com/uniget-org/cli/internal/constants"
	"gitlab.com/uniget-org/cli/pkg/logging"
	"gitlab.com/uniget-org/cli/pkg/tool"
)

func initToolsInspectCmd() {
	toolsCmd.AddCommand(toolsInspectCmd)
}

var toolsInspectCmd = &cobra.Command{
	Use:   "inspect",
	Short: "Inspect a tool",
	Long:  constants.Header + "\nInspect a tool",
	Args:  cobra.ExactArgs(1),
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
		toolName := args[0]
		inspectTool, err := configuration.GetToolByName(toolName)
		if err != nil {
			return logging.HandleError(err, "tool %s not found", toolName)
		}

		logging.Info.Printfln("Inspecting %s %s", inspectTool.Name, inspectTool.Version)

		if len(inspectTool.Source) == 0 {
			return logging.HandleError(err, "tool %s has no source", toolName)
		}

		metadataSource, ok := configuration.MetadataSources[inspectTool.Source]
		if !ok {
			return logging.HandleError(err, "metadata source %s not found", inspectTool.Source)
		}
		metadata := metadataSource.Content
		logging.Debugf("Metadata source: %+v", metadataSource)

		vars := inspectTool.CreateTemplatingVariables(configuration.Arch, configuration.AltArch)
		logging.Debugf("Templating variables: %+v", vars)
		logging.Debugf("Asset template: %s", metadata.Source.Templates["asset"])
		err = inspectTool.ResolveTemplate(metadata.Source.Templates["asset"], vars)
		if err != nil {
			return logging.HandleError(err, "failed to resolve template for tool %s (%s)", toolName, metadata.Source.Templates["asset"])
		}
		logging.Debugf("Resolved template: %s", inspectTool.URL)

		verifier, err := metadata.NewToolVerifierSigstore(metadata.Source.Templates, vars, &metadata.Source.Verifier)
		if err != nil {
			return logging.HandleError(err, "failed to create verifier for tool %s", toolName)
		}
		logging.Debugf("Created verifier: %+v", verifier)

		err = verifier.Verify()
		if err != nil {
			return logging.HandleError(err, "failed to verify tool %s", toolName)
		}
		logging.Debugf("Tool verified successfully")

		downloader, err := tool.NewDownloaderFromScheme(inspectTool.URL)
		if err != nil {
			return logging.HandleError(err, "failed to create downloader for tool %s", toolName)
		}
		logging.Debugf("Created downloader: %+v", downloader)

		progressReader := common.CreateProgressReader("Downloading", configuration.Debug || configuration.Trace)
		var files []string
		err = downloader.Get(inspectTool.URL, progressReader, func(reader io.ReadCloser) error {
			files, err = inspectTool.Inspect(cmd.OutOrStdout(), reader, []tool.PathRewrite{})
			if err != nil {
				return logging.HandleError(err, "Failed to inspect tool %s", inspectTool.Name)
			}
			return nil
		})
		if err != nil {
			return logging.HandleError(err, "failed to download tool %s", toolName)
		}

		for _, file := range files {
			//nolint:errcheck
			fmt.Fprintln(logging.OutputWriter, file)
		}

		return nil
	},
}
