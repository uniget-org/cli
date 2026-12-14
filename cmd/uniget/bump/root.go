package bump

import (
	"github.com/pterm/pterm"
	"github.com/spf13/cobra"
	"gitlab.com/uniget-org/cli/internal/config"
	"gitlab.com/uniget-org/cli/internal/constants"
)

var (
	configuration *config.Config
)

func InitBumpCmd(conf *config.Config, rootCmd *cobra.Command) {
	configuration = conf

	initBumpDockerfileCmd()
	initBumpComposeCmd()
	initBumpKubernetesCmd()
	initBumpGitlabCiCmd()

	rootCmd.AddCommand(bumpCmd)
}

var (
	bumpComposeFileName    = "compose.yaml"
	bumpKubernetesFileName = ""
	bumpGitLabCiFileName   = ".gitlab-ci.yml"
)

var outputCallback = func(toolName string, oldVersion string, newVersion string) {
	pterm.NewStyle(pterm.FgBlack, pterm.BgYellow).Print("  BUMP   ")
	pterm.NewStyle(pterm.FgWhite).Printfln(" %s %s", toolName, newVersion)
}

var bumpCmd = &cobra.Command{
	Use: "bump",
	Aliases: []string{
		"b",
	},
	Short:   "Bump tool versions",
	Long:    constants.Header + "\nBump tool versions",
	GroupID: "helper",
	Args:    cobra.NoArgs,
}
