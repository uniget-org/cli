package main

import (
	"archive/tar"
	"io"

	"github.com/pterm/pterm"
	"gitlab.com/uniget-org/cli/internal/config"
	"gitlab.com/uniget-org/cli/pkg/logging"
	"gitlab.com/uniget-org/cli/pkg/tool"
	"gitlab.com/uniget-org/cli/pkg/tui"
)

var (
	metadataJSON = `{
	"revision": "dev",
	"source": {
		"templates": {
			"asset": "oci://ghcr.io/uniget-org/tools/{{ .name }}:latest"
		},
		"verifier": {
			"type": "sigstore-oci",
			"options": {
				"issuer": "https://token.actions.githubusercontent.com",
				"subjectRegex": "https://github\\.com/uniget-org/tools/\\.github/workflows/[^.]+\\.yml@.+"
			}
		}
	},
	"tools": [
		{
			"name": "yq",
			"version": "1.0.0"
		}
	]
}`
)

func main() {
	configuration, err := config.NewDefaultConfig()
	if err != nil {
		panic(err)
	}
	configuration.Debug = true
	pterm.EnableDebugMessages()
	logging.Level = pterm.LogLevelDebug

	metadata, err := tool.LoadFromBytes([]byte(metadataJSON))
	if err != nil {
		panic(err)
	}
	logging.Info.Printfln("Loaded metadata: %+v", metadata)

	testTool, err := metadata.GetByName("yq")
	if err != nil {
		panic(err)
	}
	logging.Info.Printfln("Got tool: %+v", testTool)

	vars := testTool.CreateTemplatingVariables(configuration.Arch, configuration.AltArch)
	logging.Info.Printfln("Variables: %+v", vars)

	err = testTool.ResolveTemplate(metadata.Source.Templates["asset"], vars)
	if err != nil {
		panic(err)
	}
	logging.Info.Printfln("Resolved template: %s", testTool.Source)

	verifier, err := metadata.NewToolVerifierSigstore(metadata.Source.Templates, vars, &metadata.Source.Verifier)
	if err != nil {
		panic(err)
	}
	logging.Info.Printfln("Created verifier: %+v", verifier)

	err = verifier.Verify()
	if err != nil {
		panic(err)
	}
	logging.Info.Printfln("Tool verified successfully")

	downloader, err := tool.NewDownloaderFromScheme(testTool.Source)
	if err != nil {
		panic(err)
	}
	logging.Info.Printfln("Created downloader: %+v", downloader)

	err = downloader.Get(testTool.Source, tui.NewProgressReader(nil, nil), func(reader io.ReadCloser) error {
		logging.Info.Printfln("Ready to download")

		tarReader := tar.NewReader(reader)
		for {
			header, err := tarReader.Next()
			if err == io.EOF {
				break
			}
			if err != nil {
				return err
			}
			logging.Info.Printfln("Found tar entry: %s", header.Name)
		}

		return nil
	})
	if err != nil {
		panic(err)
	}
}
