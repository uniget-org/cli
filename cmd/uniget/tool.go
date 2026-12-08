package main

import (
	"archive/tar"
	"io"

	"github.com/spf13/cobra"
	"gitlab.com/uniget-org/cli/internal/constants"
	"gitlab.com/uniget-org/cli/pkg/logging"
	"gitlab.com/uniget-org/cli/pkg/tool"
	"gitlab.com/uniget-org/cli/pkg/tui"
)

func initToolsCmd() {
	toolsCmd.AddCommand(toolsListCmd)
	toolsCmd.AddCommand(toolsInspectCmd)
	rootCmd.AddCommand(toolsCmd)
}

var toolsCmd = &cobra.Command{
	Use:     "tools",
	Aliases: []string{},
	Short:   "Manage tools",
	Long:    constants.Header + "\nManage tools",
	GroupID: "helper",
	Hidden:  true,
}

var toolsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List tools",
	Long:  constants.Header + "\nList tools",
	RunE: func(cmd *cobra.Command, args []string) error {
		// Implement the logic to list tools here
		return nil
	},
}

var toolsInspectCmd = &cobra.Command{
	Use:   "inspect",
	Short: "Inspect a tool",
	Long:  constants.Header + "\nInspect a tool",
	Args:  cobra.ExactArgs(1),
	ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return tools.GetNames(), cobra.ShellCompDirectiveNoFileComp
	},
	PreRunE: func(cmd *cobra.Command, args []string) (err error) {
		tools, err = configuration.EnsureMetadata()
		if err != nil {
			return handleError(err, "Failed to load metadata")
		}

		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) (err error) {
		toolName := args[0]
		inspectTool, err := tools.GetByName(toolName)
		if err != nil {
			return handleError(err, "tool %s not found", toolName)
		}

		if len(inspectTool.Source) == 0 {
			return handleError(err, "tool %s has no source", toolName)
		}

		metadataSource, ok := configuration.MetadataSources[inspectTool.Source]
		if !ok {
			return handleError(err, "metadata source %s not found", inspectTool.Source)
		}
		metadata := metadataSource.Content

		vars := inspectTool.CreateTemplatingVariables(configuration.Arch, configuration.AltArch)
		err = inspectTool.ResolveTemplate(metadata.Source.Templates["asset"], vars)
		if err != nil {
			return handleError(err, "failed to resolve template for tool %s", toolName)
		}
		logging.Info.Printfln("Resolved template: %s", inspectTool.URL)

		verifier, err := metadata.NewToolVerifierSigstore(metadata.Source.Templates, vars, &metadata.Source.Verifier)
		if err != nil {
			return handleError(err, "failed to create verifier for tool %s", toolName)
		}
		logging.Info.Printfln("Created verifier: %+v", verifier)

		err = verifier.Verify()
		if err != nil {
			return handleError(err, "failed to verify tool %s", toolName)
		}
		logging.Info.Printfln("Tool verified successfully")

		downloader, err := tool.NewDownloaderFromScheme(inspectTool.URL)
		if err != nil {
			return handleError(err, "failed to create downloader for tool %s", toolName)
		}
		logging.Info.Printfln("Created downloader: %+v", downloader)

		err = downloader.Get(inspectTool.URL, tui.NewProgressReader(nil, nil), func(reader io.ReadCloser) error {
			logging.Info.Printfln("Ready to download")

			tarReader := tar.NewReader(reader)
			for {
				header, err := tarReader.Next()
				if err == io.EOF {
					break
				}
				if err != nil {
					return err
				}
				logging.Info.Printfln("Found tar entry: %s", header.Name)
			}

			return nil
		})
		if err != nil {
			return handleError(err, "failed to download tool %s", toolName)
		}

		return nil
	},
}
