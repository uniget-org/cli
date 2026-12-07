package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"go.yaml.in/yaml/v3"

	"gitlab.com/uniget-org/cli/internal/config"
	"gitlab.com/uniget-org/cli/internal/constants"
)

func initConfigCmd() {
	configCmd.AddCommand(viewConfigCmd)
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
	Hidden:  true,
	Args:    cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		yamlConfig := config.NewDefaultConfig()

		configPaths := []string{
			"/etc/uniget/config.yaml",
			"$HOME/.config/uniget/config.yaml",
		}
		for _, path := range configPaths {
			path = os.ExpandEnv(path)

			if _, err := os.Stat(path); err != nil {
				if os.IsNotExist(err) {
					continue
				}
				return fmt.Errorf("failed to stat config %s: %w", path, err)
			}

			data, err := os.ReadFile(path)
			if err != nil {
				return fmt.Errorf("failed to read config from %s: %w", path, err)
			}

			if err := yaml.Unmarshal(data, yamlConfig); err != nil {
				return fmt.Errorf("failed to unmarshal config from %s: %w", path, err)
			}
		}

		fmt.Printf("Config: %+v\n", yamlConfig)

		return nil
	},
}
