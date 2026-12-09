package config

import (
	"fmt"
	"os"

	"gitlab.com/uniget-org/cli/internal/common"
	"gitlab.com/uniget-org/cli/internal/constants"
	"gitlab.com/uniget-org/cli/pkg/containers"
	"gitlab.com/uniget-org/cli/pkg/logging"
	myos "gitlab.com/uniget-org/cli/pkg/os"
	"gitlab.com/uniget-org/cli/pkg/security"
	"gitlab.com/uniget-org/cli/pkg/tool"
)

func (c *Config) HasMetadataUpdate(revision string) (bool, error) {
	t, err := containers.FindToolRef([]string{constants.Registry}, []string{constants.ImageRepository}, "metadata", constants.MetadataImageTag)
	if err != nil {
		return false, fmt.Errorf("error finding metadata: %s", err)
	}

	labels, err := containers.GetImageLabels(t)
	if err != nil {
		return false, fmt.Errorf("error getting image labels: %s", err)
	}
	if labels["org.opencontainers.image.revision"] == revision {
		return false, nil
	}

	return true, nil
}

func (c *Config) DownloadMetadata() error {
	c.AssertCacheDirectory()

	progressReader := common.CreateProgressReader("Downloading metadata", c.Debug || c.Trace)
	err := c.MetadataSources["uniget"].Download(progressReader)
	if err != nil {
		return fmt.Errorf("failed to download metadata: %w", err)
	}

	return nil
}

func (c *Config) LoadMetadata(sourceName, filename string) (loadedTools *tool.Tools, err error) {
	if len(os.Getenv("UNIGET_IGNORE_METADATA_SIGNATURE")) == 0 {
		_, err = security.VerifySigstoreBundleForArtifact(
			filename,
			filename+".sigstore.json",
			constants.SigstoreIssuer,
			"",
			"",
			"https://github\\.com/uniget-org/tools/\\.github/workflows/[^.]+\\.yml@refs/heads/main",
		)
		if err != nil {
			return nil, fmt.Errorf("error verifying sigstore bundle for metadata: %s", err)
		}
	}

	loadedTools, err = tool.LoadFromFile(filename)
	if err != nil {
		return loadedTools, fmt.Errorf("failed to load metadata from file %s: %s", filename, err)
	}
	for index := range loadedTools.Tools {
		loadedTools.Tools[index].Source = sourceName
	}

	if sourceName == "uniget" && len(loadedTools.Source.Templates) == 0 {
		logging.Debugf("Metadata source has no templates. Patching for now.")
		loadedTools.Source = tool.ToolSource{
			Templates: map[string]string{
				"asset": "oci://ghcr.io/uniget-org/tools/{{ .name }}:latest",
			},
			Verifier: tool.ToolVerifierStruct{
				Type: "sigstore-oci",
				Options: map[string]string{
					"issuer":       "https://token.actions.githubusercontent.com",
					"subjectRegex": "https://github\\.com/uniget-org/tools/\\.github/workflows/[^.]+\\.yml@.+",
				},
			},
		}
	}

	c.MetadataSources[sourceName].Content = *loadedTools

	return loadedTools, nil
}

func (c *Config) LoadMetadataFromAllSources() (err error) {
	for sourceName, source := range c.MetadataSources {
		logging.Debugf("Loading metadata from source: %s", sourceName)

		progressReader := common.CreateProgressReader("Downloading metadata from "+sourceName, c.Debug || c.Trace)
		err = source.Download(progressReader)
		if err != nil {
			return fmt.Errorf("failed to download metadata from source %s: %w", sourceName, err)
		}

		sourceTools, err := source.Load()
		if err != nil {
			return fmt.Errorf("failed to load metadata from source %s: %w", sourceName, err)
		}
		for index := range sourceTools.Tools {
			sourceTools.Tools[index].Source = sourceName
		}
		c.MetadataSources[sourceName].Content = *sourceTools

		if sourceName == "uniget" && len(sourceTools.Source.Templates) == 0 {
			logging.Debugf("Metadata source has no templates. Patching for now.")
			sourceTools.Source = tool.ToolSource{
				Templates: map[string]string{
					"asset": "oci://ghcr.io/uniget-org/tools/{{ .name }}:latest",
				},
				Verifier: tool.ToolVerifierStruct{
					Type: "sigstore-oci",
					Options: map[string]string{
						"issuer":       "https://token.actions.githubusercontent.com",
						"subjectRegex": "https://github\\.com/uniget-org/tools/\\.github/workflows/[^.]+\\.yml@.+",
					},
				},
			}
		}

		c.Tools = append(c.Tools, sourceTools.Tools...)
	}

	return nil
}

func (c *Config) EnsureMetadata() (tools *tool.Tools, err error) {
	if !myos.FileExists(c.GetMetadataFile()) ||
		c.AutoUpdate ||
		(len(os.Getenv("UNIGET_IGNORE_METADATA_SIGNATURE")) == 0 &&
			!myos.FileExists(c.GetMetadataFile()+".sigstore.json")) {

		logging.Debugf("Metadata does not exist. Downloading...")
		err := c.DownloadMetadata()
		if err != nil {
			return nil, fmt.Errorf("error downloading metadata: %s", err)
		}
	} else {
		logging.Debugf("Metadata file exists")
	}

	tools, err = c.LoadMetadata("uniget", c.GetMetadataFile())
	if err != nil {
		return nil, fmt.Errorf("error loading metadata: %s", err)
	}

	return tools, nil
}
