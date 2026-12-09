package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"

	"github.com/charmbracelet/x/term"
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/jedib0t/go-pretty/v6/text"
	"github.com/spf13/cobra"
	"gitlab.com/uniget-org/cli/internal/common"
	"gitlab.com/uniget-org/cli/internal/constants"
	"gitlab.com/uniget-org/cli/pkg/logging"
	"gitlab.com/uniget-org/cli/pkg/tool"
)

var (
	toolsListOutput         string = "pretty"
	toolsListInstalledOnly  bool   = false
	toolsListUpgradableOnly bool   = false
)

type toolsListTool struct {
	Name             string `json:"name" yaml:"name"`
	InstalledVersion string `json:"installed_version" yaml:"installed_version"`
	AvailableVersion string `json:"available_version" yaml:"available_version"`
	Description      string `json:"description" yaml:"description"`
}

func initToolsCmd() {
	toolsListCmd.Flags().BoolVar(&toolsListInstalledOnly, "installed", false, "List only installed tools")
	toolsListCmd.Flags().BoolVar(&toolsListUpgradableOnly, "upgradable", false, "List only upgradable tools")
	toolsListCmd.Flags().StringVarP(&toolsListOutput, "output", "o", toolsListOutput, "Output options: pretty, json")
	toolsListCmd.MarkFlagsMutuallyExclusive("installed", "upgradable")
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
	PreRunE: func(cmd *cobra.Command, args []string) (err error) {
		_, err = configuration.EnsureMetadata()
		if err != nil {
			return handleError(err, "Failed to load metadata")
		}

		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		allTools := configuration.GetAllTools()
		if len(allTools) == 0 {
			return handleError(
				errors.New("no tools loaded"),
				"No tools loaded",
			)
		}

		var listTools []toolsListTool
		for index := range allTools {
			if allTools[index].Lifecycle.RemovedWithReason != "" || allTools[index].Lifecycle.RenamedTo != "" {
				continue
			}

			err := allTools[index].UpdateStatus(
				configuration.Prefix,
				configuration.Target,
				configuration.GetCacheDirectory(),
				configuration.Arch,
				configuration.AltArch,
			)
			if err != nil {
				return handleError(err, "Failed to update status for tool %s", allTools[index].Name)
			}

			if toolsListInstalledOnly && !allTools[index].IsInstalled() {
				continue
			}
			if toolsListUpgradableOnly && !allTools[index].IsUpgradable() {
				continue
			}

			listTools = append(listTools, toolsListTool{
				Name:             allTools[index].Name,
				InstalledVersion: allTools[index].Status.Version,
				AvailableVersion: allTools[index].Version,
				Description:      allTools[index].Description,
			})
		}
		if len(listTools) == 0 {
			return handleError(
				errors.New("no tools found"),
				"No tools found",
			)
		}

		switch toolsListOutput {
		case "pretty":
			tableColumnConfig := []table.ColumnConfig{
				{
					Number:   1,
					WidthMax: 5,
				},
				{
					Number:   2,
					WidthMax: 30,
				},
				{
					Number:   3,
					WidthMax: 10,
				},
				{
					Number:   4,
					WidthMax: 20,
				},
				{
					Number:   5,
					WidthMax: 35,
				},
			}
			separatorWidth := (len(tableColumnConfig) - 1) * 2
			requiredWidth := separatorWidth
			for _, col := range tableColumnConfig {
				requiredWidth += col.WidthMax
			}
			logging.Debugf("Required width: %d", requiredWidth)

			terminalWidth, _, err := term.GetSize(os.Stdout.Fd())
			if err != nil {
				if columns, envErr := strconv.Atoi(os.Getenv("COLUMNS")); envErr == nil && columns > 0 {
					terminalWidth = columns
				} else {
					terminalWidth = requiredWidth + 1
				}
			}
			logging.Debugf("Terminal width: %d", terminalWidth)

			remainingDescriptionColumnWidth := terminalWidth - (requiredWidth - tableColumnConfig[4].WidthMax + 1)
			logging.Debugf("Remaining column width description: %d", remainingDescriptionColumnWidth)
			if remainingDescriptionColumnWidth < tableColumnConfig[4].WidthMax {
				return handleError(
					errors.New("terminal width is too small to display the table"),
					"Terminal width (%d) is too small to display the table",
					terminalWidth,
				)
			}
			logging.Debugf("Setting description column width to: %d", remainingDescriptionColumnWidth)
			tableColumnConfig[4].WidthMax = remainingDescriptionColumnWidth

			listTable := table.NewWriter()
			listTable.SetOutputMirror(cmd.OutOrStdout())
			listTable.SetColumnConfigs(tableColumnConfig)
			listTable.SetRowPainter(func(row table.Row) text.Colors {
				defaultColor := text.Colors{
					text.FgWhite,
				}

				if row[2] == row[3] {
					defaultColor = text.Colors{
						text.FgGreen,
					}

				} else if row[2] != "" && row[2] != row[3] {
					defaultColor = text.Colors{
						text.FgRed,
					}
				}

				return defaultColor
			})
			listTable.Style().Options.DrawBorder = false
			listTable.Style().Options.SeparateColumns = false
			listTable.Style().Options.SeparateFooter = false
			listTable.Style().Options.SeparateHeader = false
			listTable.Style().Options.SeparateRows = false

			listTable.AppendHeader(table.Row{"#", "Name", "Installed", "Version", "Description"})

			for index, listTool := range listTools {
				listTable.AppendRow(
					table.Row{
						index + 1,
						listTool.Name,
						listTool.InstalledVersion,
						listTool.AvailableVersion,
						listTool.Description,
					},
				)
			}

			listTable.Render()
		case "json":
			data, err := json.Marshal(listTools)
			if err != nil {
				return handleError(err, "Failed to marshal to JSON")
			}
			fmt.Println(string(data))
		default:
			return handleError(errors.New("invalid output format"), "Invalid output format: %s", toolsListOutput)
		}

		return nil
	},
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
			return handleError(err, "Failed to load metadata")
		}

		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) (err error) {
		toolName := args[0]
		inspectTool, err := configuration.GetToolByName(toolName)
		if err != nil {
			return handleError(err, "tool %s not found", toolName)
		}

		logging.Info.Printfln("Inspecting %s %s", inspectTool.Name, inspectTool.Version)

		if len(inspectTool.Source) == 0 {
			return handleError(err, "tool %s has no source", toolName)
		}

		metadataSource, ok := configuration.MetadataSources[inspectTool.Source]
		if !ok {
			return handleError(err, "metadata source %s not found", inspectTool.Source)
		}
		metadata := metadataSource.Content
		logging.Debugf("Metadata source: %+v", metadataSource)

		vars := inspectTool.CreateTemplatingVariables(configuration.Arch, configuration.AltArch)
		logging.Debugf("Templating variables: %+v", vars)
		logging.Debugf("Asset template: %s", metadata.Source.Templates["asset"])
		err = inspectTool.ResolveTemplate(metadata.Source.Templates["asset"], vars)
		if err != nil {
			return handleError(err, "failed to resolve template for tool %s (%s)", toolName, metadata.Source.Templates["asset"])
		}
		logging.Debugf("Resolved template: %s", inspectTool.URL)

		verifier, err := metadata.NewToolVerifierSigstore(metadata.Source.Templates, vars, &metadata.Source.Verifier)
		if err != nil {
			return handleError(err, "failed to create verifier for tool %s", toolName)
		}
		logging.Debugf("Created verifier: %+v", verifier)

		err = verifier.Verify()
		if err != nil {
			return handleError(err, "failed to verify tool %s", toolName)
		}
		logging.Debugf("Tool verified successfully")

		downloader, err := tool.NewDownloaderFromScheme(inspectTool.URL)
		if err != nil {
			return handleError(err, "failed to create downloader for tool %s", toolName)
		}
		logging.Debugf("Created downloader: %+v", downloader)

		progressReader := common.CreateProgressReader("Downloading", configuration.Debug || configuration.Trace)
		var files []string
		err = downloader.Get(inspectTool.URL, progressReader, func(reader io.ReadCloser) error {
			files, err = inspectTool.Inspect(cmd.OutOrStdout(), reader, []tool.PathRewrite{})
			if err != nil {
				return handleError(err, "Failed to inspect tool %s", inspectTool.Name)
			}
			return nil
		})
		if err != nil {
			return handleError(err, "failed to download tool %s", toolName)
		}

		for _, file := range files {
			//nolint:errcheck
			fmt.Fprintln(logging.OutputWriter, file)
		}

		return nil
	},
}
