package tools

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/charmbracelet/x/term"
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/jedib0t/go-pretty/v6/text"
	"github.com/spf13/cobra"
	"gitlab.com/uniget-org/cli/internal/constants"
	"gitlab.com/uniget-org/cli/pkg/logging"
)

var (
	toolsListOutput              = "pretty"
	toolsListInstalledOnly  bool = false
	toolsListUpgradableOnly bool = false
)

type toolsListTool struct {
	Name             string
	Source           string
	InstalledVersion string
	AvailableVersion string
	Description      string
}

func initToolsListCmd() {
	toolsListCmd.Flags().BoolVar(&toolsListInstalledOnly, "installed", false, "List only installed tools")
	toolsListCmd.Flags().BoolVar(&toolsListUpgradableOnly, "upgradable", false, "List only upgradable tools")
	toolsListCmd.Flags().StringVarP(&toolsListOutput, "output", "o", toolsListOutput, "Output options: pretty, json")
	toolsListCmd.MarkFlagsMutuallyExclusive("installed", "upgradable")
	toolsCmd.AddCommand(toolsListCmd)
}

var toolsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List tools",
	Long:  constants.Header + "\nList tools",
	PreRunE: func(cmd *cobra.Command, args []string) (err error) {
		err = configuration.LoadMetadataFromAllSources()
		if err != nil {
			return logging.HandleError(err, "Failed to load metadata")
		}

		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(configuration.Tools) == 0 {
			return logging.HandleError(
				errors.New("no tools loaded"),
				"No tools loaded",
			)
		}

		var listTools []toolsListTool
		for index := range configuration.Tools {
			if configuration.Tools[index].Lifecycle.RemovedWithReason != "" || configuration.Tools[index].Lifecycle.RenamedTo != "" {
				continue
			}

			err := configuration.Tools[index].UpdateStatus(
				configuration.Prefix,
				configuration.Target,
				configuration.GetCacheDirectory(),
				configuration.Arch,
				configuration.AltArch,
			)
			if err != nil {
				return logging.HandleError(err, "Failed to update status for tool %s", configuration.Tools[index].Name)
			}

			if toolsListInstalledOnly && !configuration.Tools[index].IsInstalled() {
				continue
			}
			if toolsListUpgradableOnly && !configuration.Tools[index].IsUpgradable() {
				continue
			}

			listTools = append(listTools, toolsListTool{
				Name:             configuration.Tools[index].Name,
				Source:           configuration.Tools[index].Source,
				InstalledVersion: configuration.Tools[index].Status.Version,
				AvailableVersion: configuration.Tools[index].Version,
				Description:      configuration.Tools[index].Description,
			})
		}
		if len(listTools) == 0 {
			return logging.HandleError(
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
					WidthMax: 16,
				},
				{
					Number:   3,
					WidthMax: 30,
				},
				{
					Number:   4,
					WidthMax: 10,
				},
				{
					Number:   5,
					WidthMax: 20,
				},
				{
					Number:   6,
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

			remainingDescriptionColumnWidth := terminalWidth - (requiredWidth - tableColumnConfig[5].WidthMax + 1)
			logging.Debugf("Remaining column width description: %d", remainingDescriptionColumnWidth)
			if remainingDescriptionColumnWidth < tableColumnConfig[5].WidthMax {
				return logging.HandleError(
					errors.New("terminal width is too small to display the table"),
					"Terminal width (%d) is too small to display the table",
					terminalWidth,
				)
			}
			logging.Debugf("Setting description column width to: %d", remainingDescriptionColumnWidth)
			tableColumnConfig[5].WidthMax = remainingDescriptionColumnWidth

			listTable := table.NewWriter()
			listTable.SetOutputMirror(cmd.OutOrStdout())
			listTable.SetColumnConfigs(tableColumnConfig)
			listTable.SetRowPainter(func(row table.Row) text.Colors {
				defaultColor := text.Colors{
					text.FgWhite,
				}

				if row[3] == row[4] {
					defaultColor = text.Colors{
						text.FgGreen,
					}

				} else if row[3] != "" && row[3] != row[4] {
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

			listTable.AppendHeader(table.Row{"#", "Source", "Name", "Installed", "Version", "Description"})

			for index, listTool := range listTools {
				listTable.AppendRow(
					table.Row{
						index + 1,
						listTool.Source,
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
				return logging.HandleError(err, "Failed to marshal to JSON")
			}
			fmt.Println(string(data))
		default:
			return logging.HandleError(errors.New("invalid output format"), "Invalid output format: %s", toolsListOutput)
		}

		return nil
	},
}
