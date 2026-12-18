package main

import (
	_ "embed"
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"

	"gitlab.com/uniget-org/cli/internal/common"
	"gitlab.com/uniget-org/cli/internal/config"

	"github.com/njayp/ophis"
	"github.com/pterm/pterm"
	"github.com/spf13/cobra"

	cmdbump "gitlab.com/uniget-org/cli/cmd/uniget/bump"
	cmdconfig "gitlab.com/uniget-org/cli/cmd/uniget/config"
	cmddeps "gitlab.com/uniget-org/cli/cmd/uniget/dependencies"
	cmdreg "gitlab.com/uniget-org/cli/cmd/uniget/registry"
	cmdsource "gitlab.com/uniget-org/cli/cmd/uniget/source"
	cmdtool "gitlab.com/uniget-org/cli/cmd/uniget/tool"
	"gitlab.com/uniget-org/cli/internal/constants"
	"gitlab.com/uniget-org/cli/pkg/logging"
	myos "gitlab.com/uniget-org/cli/pkg/os"
	"gitlab.com/uniget-org/cli/pkg/tool"
)

var (
	configuration *config.Config
	tools         = &tool.Tools{
		Tools: make([]tool.Tool, 0),
	}
	rootCmd = &cobra.Command{
		Use:     constants.ProjectName,
		Version: common.GetBuildVersion(),
		Short:   constants.Header + constants.Slogan,
		Example: `  Quickstart
    Download metadata: uniget update
    Search for tools: uniget search kubectl
    Install tools: uniget install kubectl helm`,
		SilenceUsage:  true,
		SilenceErrors: false,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) (err error) {
			logging.OutputWriter = cmd.OutOrStdout()
			logging.ErrorWriter = cmd.ErrOrStderr()

			pterm.ThemeDefault.SuccessMessageStyle = pterm.Style{pterm.FgDefault, pterm.BgDefault}
			pterm.ThemeDefault.ErrorMessageStyle = pterm.Style{pterm.FgDefault, pterm.BgDefault}

			if !myos.IsTty() {
				pterm.DefaultSpinner.Sequence = []string{"[ ]"}
				pterm.DefaultSpinner.ShowTimer = false
			}

			if configuration.User {
				configuration.SetUserConfig()
			} else {
				configuration.SetGlobalConfig()
			}

			if configuration.Trace {
				pterm.EnableDebugMessages()
				logging.Level = pterm.LogLevelTrace

			} else if configuration.Debug {
				pterm.EnableDebugMessages()
				logging.Level = pterm.LogLevelDebug

			} else {
				pterm.DisableDebugMessages()
				logging.Level = pterm.LogLevelInfo
			}

			logging.Init()

			if len(configuration.Prefix) > 0 {
				re, err := regexp.Compile(`^\/`)
				if err != nil {
					return fmt.Errorf("cannot compile regexp: %w", err)
				}
				if !re.MatchString(configuration.Prefix) {
					wd, err := os.Getwd()
					if err != nil {
						return fmt.Errorf("cannot determine working directory: %w", err)
					}
					configuration.Prefix = wd + "/" + configuration.Prefix
					logging.Debugf("Converted prefix to absolute path %s", configuration.Prefix)
				}
			}

			if strings.HasPrefix(configuration.Target, "/") {
				configuration.Target = strings.TrimLeft(configuration.Target, "/")
			}

			if configuration.Debug {
				logging.Debugf("configuration: %s", configuration)

				logging.Debug("Path rewrite rules:")
				for _, rule := range configuration.PathRewriteRules {
					logging.Debugf("  %s -> %s (%s)", rule.Source, rule.Target, rule.Operation)
				}
			}

			if myos.IsTty() {
				file, err := os.Stat(configuration.GetMetadataFile())
				if err == nil {
					now := time.Now()
					modifiedtime := file.ModTime()
					if now.Sub(modifiedtime).Hours() > 24 {
						logging.Warning.Println("Metadata file is older than 24 hours")
					}
				}
			}

			return nil
		},
	}
)

func initCommands() {
	rootCmd.AddGroup(&cobra.Group{
		ID:    "tool",
		Title: "Tool-related commands",
	})
	rootCmd.AddGroup(&cobra.Group{
		ID:    "tag",
		Title: "Tag-related commands",
	})
	rootCmd.AddGroup(&cobra.Group{
		ID:    "config",
		Title: "Configuration commands",
	})
	rootCmd.AddGroup(&cobra.Group{
		ID:    "metadata",
		Title: "Metadata commands",
	})
	rootCmd.AddGroup(&cobra.Group{
		ID:    "helper",
		Title: "Helper commands",
	})

	initCronCmd()
	initEnvCmd()
	initGenerateCmd()
	initHealthcheckCmd()
	initHooksCmd()
	initImportCmd()
	initManpagesCmd()
	initMetadataCmd()
	initMessageCmd()
	initReleaseNotesCmd()
	initSearchCmd()
	initSelfUpgradeCmd()
	initShimCmd()
	initTagsCmd()
	initTestCmd()
	initUninstallCmd()
	initUpdateCmd()
	initUpgradeCmd()
	initVerifyCmd()
	initVersionCmd()

	cmdbump.InitBumpCmd(configuration, rootCmd)
	cmdconfig.InitConfigCmd(configuration, rootCmd)
	cmddeps.InitDepsCmd(configuration, rootCmd)
	cmdreg.InitRegCmd(configuration, rootCmd)
	cmdsource.InitSourcesCmd(configuration, rootCmd)
	cmdtool.InitToolCmd(configuration, rootCmd)

	for _, command := range rootCmd.Commands() {
		if command.Use == "tool" {
			for _, subCommand := range command.Commands() {
				if subCommand.Use == "describe" {
					//subCommand.GroupID = "tool"
					rootCmd.AddCommand(subCommand)
				}
				if subCommand.Use == "inspect" {
					//subCommand.GroupID = "tool"
					rootCmd.AddCommand(subCommand)
				}
				if subCommand.Use == "list" {
					//subCommand.GroupID = "tool"
					rootCmd.AddCommand(subCommand)
				}
				if subCommand.Use == "install" {
					//subCommand.GroupID = "tool"
					rootCmd.AddCommand(subCommand)
				}
			}
		}
		if command.Use == "config" {
			for _, subCommand := range command.Commands() {
				if subCommand.Use == "debug" {
					rootCmd.AddCommand(subCommand)
				}
			}
		}
	}
}

func main() {
	var err error

	configuration, err = config.NewDefaultConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to build config: %v\n", err)
		os.Exit(1)
	}
	if configuration.Os == "android" || configuration.Os == "darwin" {
		if len(os.Getenv("UNIGET_EXPERIMENTAL")) == 0 {
			logging.Warning.Println("Warning: " + configuration.Os + " is only an experiment and not ready for public use.")
			os.Exit(1)
		}
		logging.Warning.Println("Warning: " + configuration.Os + " is only an experiment. Use at your own risk.")
	}

	initCommands()

	pf := rootCmd.PersistentFlags()
	pf.StringVar(&configuration.LogLevel, "log-level", configuration.LogLevel, "Log level (trace, debug, info, warning, error)")
	pf.BoolVarP(&configuration.Debug, "debug", "d", configuration.Debug, "Set log level to debug")
	pf.BoolVar(&configuration.Trace, "trace", configuration.Trace, "Set log level to trace")
	pf.StringVarP(&configuration.Prefix, "prefix", "p", configuration.Prefix, "Base directory for the installation (useful when preparing a chroot environment)")
	pf.StringVarP(&configuration.Target, "target", "t", configuration.Target, "Target directory for installation relative to PREFIX")
	pf.BoolVarP(&configuration.User, "user", "u", configuration.User, "Install in user context")
	pf.BoolVar(&configuration.AutoUpdate, "auto-update", configuration.AutoUpdate, "Automatically update metadata")
	pf.BoolVar(&configuration.IntegrateProfileD, "integrate-profiled", configuration.IntegrateProfileD, "Integrate profile.d scripts")
	pf.BoolVar(&configuration.IntegrateEtc, "integrate-etc", configuration.IntegrateEtc, "Integrate configuration files from /etc")
	pf.BoolVar(&configuration.IntegrateAll, "integrate-all", configuration.IntegrateAll, "Integrate all available integrations")
	pf.BoolVar(&configuration.VerifyImageSignature, "verify-image-signature", configuration.VerifyImageSignature, "Enable or disable verifyImageSignature")

	rootCmd.MarkFlagsMutuallyExclusive("prefix", "user")
	rootCmd.MarkFlagsMutuallyExclusive("target", "user")

	_ = rootCmd.Flags().MarkHidden("log-level")
	_ = rootCmd.Flags().MarkHidden("trace")
	_ = rootCmd.Flags().MarkHidden("integrate-profiled")
	_ = rootCmd.Flags().MarkHidden("integrate-etc")
	_ = rootCmd.Flags().MarkHidden("integrate-all")
	_ = rootCmd.Flags().MarkHidden("cache")
	_ = rootCmd.Flags().MarkHidden("cache-directory")
	_ = rootCmd.Flags().MarkHidden("cache-retention")
	_ = rootCmd.Flags().MarkHidden("verify-image-signature")

	rootCmd.SetHelpCommand(&cobra.Command{GroupID: "helper"})
	rootCmd.SetCompletionCommandGroupID("config")

	mcp := ophis.Command(nil)
	mcp.GroupID = "helper"
	rootCmd.AddCommand(mcp)

	err = rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}
