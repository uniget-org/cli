package bump

import (
	"github.com/spf13/cobra"
	"gitlab.com/uniget-org/cli/internal/constants"
	"gitlab.com/uniget-org/cli/pkg/logging"
	"gitlab.com/uniget-org/cli/pkg/parse"
	"gitlab.com/uniget-org/cli/pkg/tool"
)

func initBumpGitlabCiCmd() {
	bumpGitlabCiCmd.Flags().StringVarP(&bumpGitLabCiFileName, "file", "f", bumpGitLabCiFileName, "Path to GitLab CI file")

	bumpCmd.AddCommand(bumpGitlabCiCmd)
}

var bumpGitlabCiCmd = &cobra.Command{
	Use: "gitlab-ci",
	Aliases: []string{
		"gitlab",
		"gl",
	},
	Short: "Bump image references in a GitLab CI file",
	Long:  constants.Header + "\nBump image references in a GitLab CI file",
	Args:  cobra.NoArgs,
	PreRunE: func(cmd *cobra.Command, args []string) (err error) {
		_, err = configuration.EnsureMetadata()
		if err != nil {
			return logging.HandleError(err, "Failed to load metadata")
		}

		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) (err error) {
		err = parse.BumpGitlabCiFile(bumpGitLabCiFileName, &tool.Tools{Tools: configuration.Tools}, outputCallback)
		if err != nil {
			return logging.HandleError(err, "Failed to bump GitLab CI file")
		}

		return nil
	},
}
