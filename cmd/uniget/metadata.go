package main

import (
	"fmt"

	"github.com/spf13/cobra"

	"gitlab.com/uniget-org/cli/internal/common"
	"gitlab.com/uniget-org/cli/internal/constants"
)

func initMetadataCmd() {
	metadataCmd.AddCommand(listMetadataCmd)
	metadataCmd.AddCommand(describeMetadataCmd)
	metadataCmd.AddCommand(downloadMetadataCmd)
	rootCmd.AddCommand(metadataCmd)
}

var metadataCmd = &cobra.Command{
	Use: "metadata",
	Aliases: []string{
		"meta",
	},
	Short:  "Manage metadata",
	Long:   constants.Header + "\nManage metadata",
	Hidden: true,
	Args:   cobra.NoArgs,
}

var listMetadataCmd = &cobra.Command{
	Use: "list",
	Aliases: []string{
		"l",
	},
	Short: "List metadata",
	Long:  constants.Header + "\nList metadata",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) (err error) {
		for name := range configuration.MetadataSources {
			_, _ = cmd.OutOrStdout().Write([]byte(name + "\n"))
		}

		return nil
	},
}

var describeMetadataCmd = &cobra.Command{
	Use:     "describe",
	Aliases: []string{},
	Short:   "Describe metadata",
	Long:    constants.Header + "\nDescribe metadata",
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) (err error) {
		metadataName := args[0]
		if _, ok := configuration.MetadataSources[metadataName]; !ok {
			return fmt.Errorf("metadata source %q not found", metadataName)
		}
		_, _ = fmt.Fprintln(cmd.OutOrStdout(), configuration.MetadataSources[metadataName].String())

		return nil
	},
}

var downloadMetadataCmd = &cobra.Command{
	Use: "download",
	Aliases: []string{
		"down",
		"d",
		"get",
		"fetch",
	},
	Short: "Download metadata",
	Long:  constants.Header + "\nDownload metadata",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) (err error) {
		configuration.AssertCacheDirectory()
		metadataName := args[0]
		if _, ok := configuration.MetadataSources[metadataName]; !ok {
			return fmt.Errorf("metadata source %q not found", metadataName)
		}
		metadataSource := configuration.MetadataSources[metadataName]

		progressReader := common.CreateProgressReader("Downloading metadata", configuration.Debug || configuration.Trace)
		err = metadataSource.Download(progressReader)
		if err != nil {
			return fmt.Errorf("failed to download metadata: %w", err)
		}

		return nil
	},
}
