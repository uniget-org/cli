package main

import (
	"errors"

	"github.com/spf13/cobra"
	"gitlab.com/uniget-org/cli/internal/constants"
	"gitlab.com/uniget-org/cli/pkg/logging"
	myos "gitlab.com/uniget-org/cli/pkg/os"
)

func initHealthcheckCmd() {
	rootCmd.AddCommand(healthcheckCmd)
}

var healthcheckCmd = &cobra.Command{
	Use: "healthcheck",
	Aliases: []string{
		"h",
		"health",
	},
	Short:   "Check health of installed tool",
	Long:    constants.Header + "\nCheck health of installed tool",
	Hidden:  true,
	GroupID: "tool",
	Args:    cobra.ExactArgs(1),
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
		toolName := args[0]
		tool, err := tools.GetByName(toolName)
		if err != nil {
			return logging.HandleError(err, "Unable to find tool %s", toolName)
		}

		err = tool.UpdateStatus(
			configuration.Prefix,
			configuration.Target,
			configuration.GetCacheDirectory(),
			configuration.Arch,
			configuration.AltArch,
		)
		if err != nil {
			return logging.HandleError(err, "Failed to update status for tool %s", tool.Name)
		}

		testFailed := false

		if tool.Status.MarkerFilePresent {
			logging.Success.Printfln("%s: Marker file is present", tool.Name)
		} else {
			logging.Warning.Printfln("%s: Marker file is not present", tool.Name)
		}
		if tool.Binary == "false" {
			tool.ReplaceVariables(
				configuration.Prefix+configuration.Target,
				configuration.Arch,
				configuration.AltArch,
			)
		} else if tool.Status.BinaryPresent {
			logging.Success.Printfln("%s: Binary is present (%s)", tool.Name, tool.Binary)
		} else {
			logging.Error.Printfln("%s: Binary is not present (%s)", tool.Name, tool.Binary)
			testFailed = true
		}

		markerFilePresent := myos.FileExists(configuration.GetLibDirectory() + "/manifests/" + tool.Name + ".txt")
		if !tool.Status.MarkerFilePresent && !tool.Status.BinaryPresent && !markerFilePresent {
			logging.Warning.Printfln("Tool %s is not installed", tool.Name)
			testFailed = true
		}

		if tool.Check == "" {
			logging.Warning.Printfln("%s: Tool does not support version check", tool.Name)
			logging.Info.Printfln("%s: Manifest version is %s", tool.Name, tool.Version)

		} else {
			tool.ReplaceVariables(
				configuration.Prefix+"/"+configuration.Target,
				configuration.Arch,
				configuration.AltArch,
			)
			version, err := tool.RunVersionCheck()
			if err != nil {
				logging.Error.Printfln("%s: Error getting version: %s", tool.Name, err)
				testFailed = true
			}
			logging.Success.Printfln("%s: Installed version is %s", tool.Name, version)
		}

		if testFailed {
			return logging.HandleError(errors.New("healthcheck failed"), "Healthcheck failed for %s", tool.Name)
		}

		return nil
	},
}
