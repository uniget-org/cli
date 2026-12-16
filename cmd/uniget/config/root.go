package config

import (
	"fmt"

	"github.com/spf13/cobra"

	"gitlab.com/uniget-org/cli/internal/config"
	"gitlab.com/uniget-org/cli/internal/constants"
)

var (
	configuration *config.Config
)

func InitConfigCmd(config *config.Config, rootCmd *cobra.Command) {
	configuration = config

	configCmd.AddCommand(viewConfigCmd)
	configCmd.AddCommand(debugConfigCmd)

	rootCmd.AddCommand(configCmd)
}

var configCmd = &cobra.Command{
	Use:     "config",
	Aliases: []string{},
	Short:   "Manage config",
	Long:    constants.Header + "\nManage config",
	Hidden:  true,
	Args:    cobra.NoArgs,
}

var viewConfigCmd = &cobra.Command{
	Use:     "view",
	Aliases: []string{},
	Short:   "View config",
	Long:    constants.Header + "\nView config",
	Args:    cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		yamlConfig, err := config.NewDefaultConfig()
		if err != nil {
			return fmt.Errorf("failed to create default config: %w", err)
		}

		err = config.ReadConfigFromFile(yamlConfig)
		if err != nil {
			return fmt.Errorf("failed to read config: %w", err)
		}

		fmt.Printf("Config: %+v\n", yamlConfig)

		return nil
	},
}

var debugConfigCmd = &cobra.Command{
	Use:     "debug",
	Aliases: []string{},
	Short:   "Debug config",
	Long:    constants.Header + "\nDebug config",
	Args:    cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		//nolint:errcheck
		fmt.Fprintf(cmd.OutOrStdout(), "configuration: %s\n", configuration)

		return nil
	},
}
