package main

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"
	"gitlab.com/uniget-org/cli/internal/common"
	"gitlab.com/uniget-org/cli/internal/constants"
	"gitlab.com/uniget-org/cli/pkg/containers"
	"gitlab.com/uniget-org/cli/pkg/logging"

	"gitlab.com/uniget-org/cli/pkg/tool"
)

var inspectToolVersion = "latest"
var inspectRawContents bool

func initInspectCmd() {
	inspectCmd.Flags().StringVar(&inspectToolVersion, "version", inspectToolVersion, "Inspect a specific version of the tool")
	inspectCmd.Flags().BoolVar(&inspectRawContents, "raw", false, "Show raw contents")

	rootCmd.AddCommand(inspectCmd)
}

var inspectCmd = &cobra.Command{
	Use:     "inspect",
	Aliases: []string{},
	Short:   "Inspect tool",
	Long:    constants.Header + "\nInspect tools",
	GroupID: "tool",
	Example: "" +
		"  Use regctl/jq/xargs/tar to display raw contents:\n" +
		"    regctl manifest get ghcr.io/uniget-org/tools/TOOL:latest --platform linux/amd64 --format raw-body \\\n" +
		"    | jq --raw-output '.layers[0].digest' \\\n" +
		"    | xargs -I{} regctl blob get ghcr.io/uniget-org/tools/TOOL {} \\\n" +
		"    | tar -tvz",
	Args: cobra.ExactArgs(1),
	ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return tools.GetNames(), cobra.ShellCompDirectiveNoFileComp
	},
	PreRunE: func(cmd *cobra.Command, args []string) (err error) {
		tools, err = configuration.EnsureMetadata()
		if err != nil {
			return logging.HandleError(err, "Failed to load metadata")
		}

		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) (err error) {
		var inspectTool *tool.Tool
		if inspectToolVersion == "latest" {
			inspectTool, err = tools.GetByName(args[0])
			if err != nil {
				return logging.HandleError(err, "Tool %s not found", args[0])
			}
			inspectTool.ReplaceVariables(
				configuration.Prefix+configuration.Target,
				configuration.Arch,
				configuration.AltArch,
			)

		} else {
			inspectTool = &tool.Tool{
				Name:    args[0],
				Version: inspectToolVersion,
			}
		}

		logging.Info.Printfln("Inspecting %s %s\n", inspectTool.Name, inspectTool.Version)
		registries, repositories := inspectTool.GetSourcesWithFallback(constants.Registry, constants.ImageRepository)
		toolRef, err := containers.FindToolRef(registries, repositories, inspectTool.Name, inspectToolVersion)
		if err != nil {
			return logging.HandleError(err, "Failed to find tool %s v%s among sources in metadata", inspectTool.Name, inspectTool.Version)
		}
		if configuration.VerifyImageSignature {
			err = containers.VerifyContainerImageSignature(toolRef, constants.SigstoreIssuer, "", "", constants.SigstoreSubjectRegexp)
			if err != nil {
				return logging.HandleError(err, "Failed to verify tool signature for %s", inspectTool.Name)
			}
		}
		effectivePathRewriteRules := configuration.PathRewriteRules
		if inspectRawContents {
			effectivePathRewriteRules = []tool.PathRewrite{}
		}

		progressReader := common.CreateProgressReader("Downloading", configuration.Debug || configuration.Trace)
		var files []string
		err = fetchLayer(toolRef, progressReader, func(reader io.ReadCloser) error {
			files, err = inspectTool.Inspect(cmd.OutOrStdout(), reader, effectivePathRewriteRules)
			if err != nil {
				return logging.HandleError(err, "Failed to inspect tool %s", inspectTool.Name)
			}
			return nil
		})
		if err != nil {
			return logging.HandleError(err, "Failed to fetch image layer for tool %s", inspectTool.Name)
		}

		for _, file := range files {
			//nolint:errcheck
			fmt.Fprintln(logging.OutputWriter, file)
		}

		return nil
	},
}
