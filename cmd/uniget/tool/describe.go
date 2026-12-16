package tool

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/spf13/cobra"
	"gitlab.com/uniget-org/cli/internal/constants"
	"gitlab.com/uniget-org/cli/pkg/containers"
	"gitlab.com/uniget-org/cli/pkg/logging"
	"gitlab.com/uniget-org/cli/pkg/net"
	"gitlab.com/uniget-org/cli/pkg/semver"
)

var describeOutput string
var describeVersions bool
var describeUpstreamVersions bool

func initToolDescribeCmd() {
	describeCmd.Flags().BoolVar(&describeVersions, "versions", false, "Find available versions")
	describeCmd.Flags().BoolVar(&describeUpstreamVersions, "upstream-versions", false, "Find upstream versions")
	describeCmd.Flags().StringVarP(&describeOutput, "output", "o", "pretty", "Output options: pretty, json, yaml")

	toolCmd.AddCommand(describeCmd)
}

var describeCmd = &cobra.Command{
	Use: "describe",
	Aliases: []string{
		"d",
		"info",
	},
	Short: "Show detailed information about tools",
	Long:  constants.Header + "\nShow detailed information about tools",
	Args:  cobra.ExactArgs(1),
	ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return configuration.GetValidToolNames(), cobra.ShellCompDirectiveNoFileComp
	},
	PreRunE: func(cmd *cobra.Command, args []string) (err error) {
		_, err = configuration.EnsureMetadata()
		if err != nil {
			return logging.HandleError(err, "Failed to load metadata")
		}

		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) (err error) {
		toolName := args[0]
		tool, err := configuration.GetToolByName(toolName)
		if err != nil {
			return logging.HandleError(err, "Failed to find tool %s", toolName)
		}

		err = tool.UpdateStatus(
			configuration.Prefix,
			configuration.Target,
			configuration.GetCacheDirectory(), configuration.Arch,
			configuration.AltArch,
		)
		if err != nil {
			return logging.HandleError(err, "Failed to update status for tool %s", tool.Name)
		}

		switch describeOutput {
		case "pretty":
			tool.Print(cmd.OutOrStdout())
		case "json":
			data, err := json.Marshal(tool)
			if err != nil {
				return logging.HandleError(err, "Failed to marshal to JSON")
			}
			fmt.Println(string(data))
		case "yaml":
			yamlEncoder := yaml.NewEncoder(cmd.OutOrStdout())
			yamlEncoder.SetIndent(2)
			defer func() {
				err := yamlEncoder.Close()
				if err != nil {
					logging.Warning.Printfln("Failed to close YAML encoder: %s", err)
				}
			}()
			err := yamlEncoder.Encode(tool)
			if err != nil {
				return logging.HandleError(err, "Failed to encode YAML")
			}
		default:
			return logging.HandleError(errors.New("unsupported output format"), "Invalid output format: %s", describeOutput)
		}

		if describeVersions {
			registries, repositories := tool.GetSourcesWithFallback(constants.Registry, constants.ImageRepository)
			toolRef, err := containers.FindToolRef(registries, repositories, tool.Name, tool.Version)
			if err != nil {
				return logging.HandleError(err, "Unable to find tool ref for %s", tool.Name)
			}
			if configuration.VerifyImageSignature {
				err = containers.VerifyContainerImageSignature(toolRef, constants.SigstoreIssuer, "", "", constants.SigstoreSubjectRegexp)
				if err != nil {
					return logging.HandleError(err, "Error verifying tool signature for %s", tool.Name)
				}
			}
			tags, err := containers.GetImageTags(toolRef)
			if err != nil {
				return logging.HandleError(err, "Failed to get image tags for ref: %s", toolRef)
			}

			sort.Sort(sort.Reverse(semver.ByVersion(tags)))
			//nolint:errcheck
			fmt.Fprintf(cmd.OutOrStdout(), "  Available versions:\n")
			for _, tag := range tags {
				//nolint:errcheck
				fmt.Fprintf(cmd.OutOrStdout(), "    %s\n", tag)
			}
		}

		if describeUpstreamVersions {
			var releaseTags []string
			switch tool.Renovate.Datasource {
			case "github-releases":
				releaseTags, err = fetchGitHubReleases(tool.Renovate.Package)
				if err != nil {
					return logging.HandleError(err, "Failed to fetch GitHub releases")
				}

			case "gitlab-releases":
				releaseTags, err = fetchGitLabReleases(tool.Renovate.Package)
				if err != nil {
					return logging.HandleError(err, "Failed to fetch GitLab releases")
				}

			case "gitea-releases":
				releaseTags, err = fetchGiteaReleases(tool.Renovate.Package)
				if err != nil {
					return logging.HandleError(err, "Failed to fetch Gitea releases")
				}

			case "npm":
				releaseTags, err = fetchNpmReleases(tool.Renovate.Package)
				if err != nil {
					return logging.HandleError(err, "Failed to fetch Npm releases")
				}

			case "pypi":
				releaseTags, err = fetchPypiReleases(tool.Renovate.Package)
				if err != nil {
					return logging.HandleError(err, "Failed to fetch Pypi releases")
				}

			default:
				logging.Warning.Printfln("Fetching upstream versions from datasource %s is not implemented", tool.Renovate.Datasource)
			}

			if len(releaseTags) > 0 {
				_, err := fmt.Fprintln(cmd.OutOrStdout(), "  Upstream versions (most recent):")
				if err != nil {
					return logging.HandleError(err, "Failed to write to standard output")
				}
				sort.Sort(sort.Reverse(semver.ByVersion(releaseTags)))
				for _, releaseTag := range releaseTags {
					version, err := extractVersionfromTag(releaseTag, tool.Renovate.ExtractVersion)
					if err != nil {
						return logging.HandleError(err, "Failed to extract version from git tag: %s", releaseTag)
					}
					//nolint:errcheck
					fmt.Fprintf(cmd.OutOrStdout(), "    %s\n", version)
				}

			} else {
				logging.Warning.Printfln("  No upstream versions found")
			}
		}

		return nil
	},
}

func extractVersionfromTag(tag string, regex string) (string, error) {
	if len(regex) > 0 {
		re, err := regexp.Compile(regex)
		if err != nil {
			return "", fmt.Errorf("cannot compile regexp: %w", err)
		}
		matches := re.FindStringSubmatch(tag)
		if len(matches) > 1 {
			return matches[re.SubexpIndex("version")], nil
		}
	}

	return tag, nil
}

func fetchGitHubReleases(project string) ([]string, error) {
	if len(os.Getenv("GITHUB_TOKEN")) == 0 {
		logging.Warning.Printfln("GITHUB_TOKEN is not set. You may experience failed requests due to rate limiting.")
	}

	url := fmt.Sprintf("https://api.github.com/repos/%s/releases", project)
	logging.Debugf("Fetching releases from %s", url)

	bodyBytes, err := net.FetchURL(url)
	if err != nil {
		return []string{}, fmt.Errorf("failed to fetch body of GitHub release: %s", err)
	}

	var releases []any
	err = json.Unmarshal(bodyBytes, &releases)
	if err != nil {
		return []string{}, fmt.Errorf("failed to parse body of GitHub releases: %s", err)
	}

	var releaseTags = make([]string, 0)
	for index := range releases {
		release := releases[index].(map[string]any)
		releaseTags = append(releaseTags, release["tag_name"].(string))
	}

	return releaseTags, nil
}

func fetchGitLabReleases(project string) ([]string, error) {
	projectURLEncoded := strings.ReplaceAll(project, "/", "%2f")
	url := fmt.Sprintf("https://gitlab.com/api/v4/projects/%s/releases", projectURLEncoded)
	logging.Debugf("Fetching releases from %s", url)

	bodyBytes, err := net.FetchURL(url)
	if err != nil {
		return []string{}, fmt.Errorf("failed to fetch body of GitLab release: %s", err)
	}

	var releases []any
	err = json.Unmarshal(bodyBytes, &releases)
	if err != nil {
		return []string{}, fmt.Errorf("failed to parse body of GitLab releases: %s", err)
	}

	var releaseTags = make([]string, 0)
	for index := range releases {
		release := releases[index].(map[string]any)
		releaseTags = append(releaseTags, release["tag_name"].(string))
	}

	return releaseTags, nil
}

func fetchGiteaReleases(project string) ([]string, error) {
	url := fmt.Sprintf("https://gitea.com/api/v1/repos/%s/releases", project)
	logging.Debugf("Fetching releases from %s", url)

	bodyBytes, err := net.FetchURL(url)
	if err != nil {
		return []string{}, fmt.Errorf("failed to fetch body of Gitea release: %s", err)
	}

	var releases []any
	err = json.Unmarshal(bodyBytes, &releases)
	if err != nil {
		return []string{}, fmt.Errorf("failed to parse body of Gitea releases: %s", err)
	}

	var releaseTags = make([]string, 0)
	for index := range releases {
		release := releases[index].(map[string]any)
		releaseTags = append(releaseTags, release["tag_name"].(string))
	}

	return releaseTags, nil
}

func fetchNpmReleases(project string) ([]string, error) {
	url := fmt.Sprintf("https://registry.npmjs.com/%s", project)
	logging.Debugf("Fetching releases from %s", url)

	bodyBytes, err := net.FetchURL(url)
	if err != nil {
		return []string{}, fmt.Errorf("failed to fetch body of npm release: %s", err)
	}

	var npmPackage map[string]any
	err = json.Unmarshal(bodyBytes, &npmPackage)
	if err != nil {
		return []string{}, fmt.Errorf("failed to parse body of npm releases: %s", err)
	}

	var versionTags = make([]string, 0)
	versions := npmPackage["versions"].(map[string]any)
	for versionTag := range versions {
		versionTags = append(versionTags, versionTag)
	}

	return versionTags, nil
}

func fetchPypiReleases(project string) ([]string, error) {
	url := fmt.Sprintf("https://pypi.org/pypi/%s/json", project)
	logging.Debugf("Fetching releases from %s", url)

	bodyBytes, err := net.FetchURL(url)
	if err != nil {
		return []string{}, fmt.Errorf("failed to fetch body of pypi release: %s", err)
	}

	var pypiPackage map[string]any
	err = json.Unmarshal(bodyBytes, &pypiPackage)
	if err != nil {
		return []string{}, fmt.Errorf("failed to parse body of pypi releases: %s", err)
	}

	var versionTags = make([]string, 0)
	versions := pypiPackage["releases"].(map[string]any)
	for versionTag := range versions {
		versionTags = append(versionTags, versionTag)
	}

	return versionTags, nil
}
