package registry

import (
	"github.com/spf13/cobra"
	"gitlab.com/uniget-org/cli/internal/config"
	"gitlab.com/uniget-org/cli/internal/constants"
)

var (
	configuration       *config.Config
	regResolveLatest    = false
	regVersion          = "latest"
	regFormat           = "pretty"
	regManifestPlatform = ""
)

func InitRegCmd(conf *config.Config, rootCmd *cobra.Command) {
	configuration = conf

	regCmd.PersistentFlags().BoolVarP(&regResolveLatest, "resolve-latest", "", regResolveLatest, "Resolve latest version to the actual version")

	initRegIndexCmd()
	initRegManifestCmd()
	initRegRefCmd()
	initRegSaveCmd()
	initRegSizeCmd()
	initRegTagsCmd()

	rootCmd.AddCommand(regCmd)
}

var regCmd = &cobra.Command{
	Use: "registry",
	Aliases: []string{
		"reg",
		"r",
	},
	Short:   "Display installation paths as environment variables",
	Long:    constants.Header + "\nDisplay installation paths as environment variables",
	GroupID: "helper",
	Hidden:  true,
}

func getFormatString() string {
	format := "{{printPretty .}}"
	switch regFormat {
	case "pretty":
		format = "{{printPretty .}}"
	case "json":
		format = "{{printf \"%s\" .RawBody}}"
	}

	return format
}

func resolveLatestToVersion(toolName string) string {
	tool, err := configuration.GetToolByName(toolName)
	if err == nil {
		return tool.Version
	}

	return "latest"
}

func buildReference(tool string) string {
	if regVersion == "latest" && regResolveLatest {
		regVersion = resolveLatestToVersion(tool)
	}
	return constants.Registry + "/" + constants.ImageRepository + constants.ToolSeparator + tool + ":" + regVersion
}
