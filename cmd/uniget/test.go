package main

import (
	"context"
	"fmt"
	"io"

	"github.com/google/safearchive/tar"
	"github.com/regclient/regclient"
	"github.com/regclient/regclient/config"
	"github.com/regclient/regclient/types/ref"
	rref "github.com/regclient/regclient/types/ref"

	"github.com/spf13/cobra"
	"gitlab.com/uniget-org/cli/internal/common"
	"gitlab.com/uniget-org/cli/internal/constants"
	"gitlab.com/uniget-org/cli/pkg/archive"
	"gitlab.com/uniget-org/cli/pkg/containers"
	"gitlab.com/uniget-org/cli/pkg/logging"
	myos "gitlab.com/uniget-org/cli/pkg/os"
	"gitlab.com/uniget-org/cli/pkg/tui"
)

func initTestCmd() {
	testCmd.AddCommand(testZstdCmd)

	rootCmd.AddCommand(testCmd)
}

var testCmd = &cobra.Command{
	Use:     "test",
	Aliases: []string{},
	Short:   "Test command",
	Long:    constants.Header + "\nTest command",
	GroupID: "helper",
	Hidden:  true,
}

var testZstdCmd = &cobra.Command{
	Use:     "zstd",
	Aliases: []string{},
	Short:   "Test zstd functionality",
	Long:    constants.Header + "\nTest zstd functionality",
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) (err error) {
		image := args[0]
		ref, err := ref.New(image)
		if err != nil {
			return err
		}
		toolRef := &containers.ToolRef{
			Registry:   ref.Registry,
			Repository: ref.Repository,
			Version:    ref.Tag,
		}

		progressReader := common.CreateProgressReader("Downloading", configuration.Debug || configuration.Trace)
		var files []string
		err = testFetchLayer(toolRef, progressReader, func(reader io.ReadCloser) error {
			files, err = testInspect(reader)
			if err != nil {
				return err
			}
			return nil
		})
		if err != nil {
			return err
		}

		fmt.Printf("Files: %d\n", len(files))

		return nil
	},
}

func testGetRegclient() *regclient.RegClient {
	rcOpts := []regclient.Opt{}
	rcOpts = append(rcOpts, regclient.WithUserAgent("uniget"))
	rcOpts = append(rcOpts, regclient.WithConfigHost(config.Host{
		Name: "127.0.0.1:5000",
		TLS:  config.TLSDisabled,
	}))

	return regclient.New(rcOpts...)
}

func testFetchLayer(tool *containers.ToolRef, p tui.ProgressReader, callback func(reader io.ReadCloser) error) error {
	ctx := context.Background()

	r, err := rref.New(tool.String())
	if err != nil {
		return fmt.Errorf("failed to create reference for %s: %w", tool, err)
	}

	rc := testGetRegclient()
	//nolint:errcheck
	defer rc.Close(ctx, r)

	logging.Debugf("Pulling %s", r)

	err = containers.GetFirstLayerFromRegistry(ctx, rc, r, p, func(reader io.ReadCloser) error {
		err := callback(reader)
		if err != nil {
			return fmt.Errorf("failed to execute callback: %w", err)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("failed to get layer for ref %s: %w", tool, err)
	}

	return nil
}

func testInspect(layer io.ReadCloser) ([]string, error) {
	result := make([]string, 0)
	err := archive.ProcessTarContents(layer, func(reader *tar.Reader, header *tar.Header) error {
		if header.Typeflag == tar.TypeDir {
			return nil
		}
		switch header.Typeflag {
		case tar.TypeDir:
		case tar.TypeReg:
			mode, err := myos.ConvertFileModeToString(header.Mode)
			if err != nil {
				return fmt.Errorf("unable to convert mode: %s", err)
			}
			result = append(result, fmt.Sprintf("-%s %s", mode, header.Name))

		case tar.TypeSymlink, tar.TypeLink:
			mode, err := myos.ConvertFileModeToString(header.Mode)
			if err != nil {
				return fmt.Errorf("unable to convert mode: %s", err)
			}
			result = append(result, fmt.Sprintf("l%s %s -> %s", mode, header.Name, header.Linkname))

		default:
			result = append(result, fmt.Sprintf("Unknown: %s", header.Name))
		}

		return nil
	})
	if err != nil {
		return result, err
	}

	return result, nil
}
