package main

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"
	"gitlab.com/uniget-org/cli/internal/constants"
	"gitlab.com/uniget-org/cli/pkg/logging"
)

func initSourcesCmd() {
	sourcesCmd.AddCommand(sourcesListCmd)
	sourcesCmd.AddCommand(sourcesDescribeCmd)
	sourcesCmd.AddCommand(sourcesUpdateCmd)
	rootCmd.AddCommand(sourcesCmd)
}

var sourcesCmd = &cobra.Command{
	Use:     "sources",
	Aliases: []string{},
	Short:   "Manage sources",
	Long:    constants.Header + "\nManage sources",
	GroupID: "helper",
	Hidden:  true,
}

var sourcesListCmd = &cobra.Command{
	Use: "list",
	Aliases: []string{
		"get",
	},
	Short: "List sources",
	Long:  constants.Header + "\nList sources",
	RunE: func(cmd *cobra.Command, args []string) error {
		for _, source := range configuration.MetadataSources {
			fmt.Println(source)
		}

		return nil
	},
}

var sourcesDescribeCmd = &cobra.Command{
	Use:   "describe",
	Short: "Describe a source",
	Long:  constants.Header + "\nDescribe a source",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		sourceName := args[0]

		source, ok := configuration.MetadataSources[sourceName]
		if !ok {
			return logging.HandleError(errors.New("source not found"), "source %s not found", sourceName)
		}
		logging.Info.Printfln("Source %s:", sourceName)
		logging.Info.Printfln("%+v", source)

		//TODO: Proper formatting
		//TODO: Support JSON output

		return nil
	},
}

var sourcesUpdateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update sources",
	Long:  constants.Header + "\nUpdate sources",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		sourceName := args[0]

		source, ok := configuration.MetadataSources[sourceName]
		if !ok {
			return logging.HandleError(errors.New("source not found"), "source %s not found", sourceName)
		}

		logging.Info.Printfln("Updating source from %s\n", source.Source.URL)

		return nil
	},
}
