package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"

	"github.com/regclient/regclient/pkg/template"
	"github.com/regclient/regclient/types/manifest"
	"github.com/regclient/regclient/types/platform"
	"github.com/regclient/regclient/types/ref"
	"github.com/spf13/cobra"
	"gitlab.com/uniget-org/cli/internal/common"
	"gitlab.com/uniget-org/cli/internal/constants"
	"gitlab.com/uniget-org/cli/pkg/containers"
	"gitlab.com/uniget-org/cli/pkg/logging"
)

var (
	regResolveLatest    = false
	regVersion          = "latest"
	regFormat           = "pretty"
	regManifestPlatform = ""
	regSizeHuman        = false
	regSavePath         = "./"
)

func initRegCmd() {
	regCmd.PersistentFlags().BoolVarP(&regResolveLatest, "resolve-latest", "", regResolveLatest, "Resolve latest version to the actual version")

	regIndexCmd.Flags().StringVarP(&regVersion, "version", "", regVersion, "Specify the version for the index")
	regIndexCmd.Flags().StringVarP(&regFormat, "format", "f", regFormat, "Specify the output format (pretty|json)")

	regManifestCmd.Flags().StringVarP(&regVersion, "version", "", regVersion, "Specify the version for the manifest")
	regManifestCmd.Flags().StringVarP(&regManifestPlatform, "platform", "", "", "Specify the platform for the manifest")
	regManifestCmd.Flags().StringVarP(&regFormat, "format", "f", regFormat, "Specify the output format (pretty|json)")

	regSizeCmd.Flags().StringVarP(&regVersion, "version", "", regVersion, "Specify the version for the manifest")
	regSizeCmd.Flags().StringVarP(&regManifestPlatform, "platform", "", "", "Specify the platform for the manifest")
	regSizeCmd.Flags().BoolVarP(&regSizeHuman, "human", "H", regSizeHuman, "Display size in human-readable format")
	regSizeCmd.Flags().StringVarP(&regFormat, "format", "f", regFormat, "Specify the output format (json|text)")

	regRefCmd.Flags().StringVarP(&regVersion, "version", "", regVersion, "Specify the version for the reference")

	regSaveCmd.Flags().StringVar(&regSavePath, "path", regSavePath, "Specify the path to save the layer")

	regCmd.AddCommand(regIndexCmd)
	regCmd.AddCommand(regManifestCmd)
	regCmd.AddCommand(regSizeCmd)
	regCmd.AddCommand(regTagsCmd)
	regCmd.AddCommand(regRefCmd)
	regCmd.AddCommand(regSaveCmd)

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
	tool, err := tools.GetByName(toolName)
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

var regRefCmd = &cobra.Command{
	Use:     "reference",
	Aliases: []string{"ref", "r"},
	Short:   "Display image reference",
	Long:    constants.Header + "\nDisplay image reference",
	Args:    cobra.ExactArgs(1),
	ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return tools.GetNames(), cobra.ShellCompDirectiveNoFileComp
	},
	PreRunE: func(cmd *cobra.Command, args []string) (err error) {
		tools, err = configuration.EnsureMetadata()
		if err != nil {
			return logging.HandleError(err, "Failed to load metadata")
		}

		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println(buildReference(args[0]))

		return nil
	},
}

var regIndexCmd = &cobra.Command{
	Use:     "index",
	Aliases: []string{"i"},
	Short:   "Display image index",
	Long:    constants.Header + "\nDisplay image index",
	Args:    cobra.ExactArgs(1),
	ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return tools.GetNames(), cobra.ShellCompDirectiveNoFileComp
	},
	PreRunE: func(cmd *cobra.Command, args []string) (err error) {
		tools, err = configuration.EnsureMetadata()
		if err != nil {
			return logging.HandleError(err, "Failed to load metadata")
		}

		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) (err error) {
		format := getFormatString()

		ctx := context.Background()

		image := buildReference(args[0])
		r, err := ref.New(image)
		if err != nil {
			return logging.HandleError(err, "Failed to parse image name <%s>", image)
		}

		rc := containers.GetRegclient()
		//nolint:errcheck
		defer rc.Close(ctx, r)

		m, err := rc.ManifestGet(ctx, r)
		if err != nil {
			return logging.HandleError(err, "Failed to get manifest")
		}

		err = template.Writer(cmd.OutOrStdout(), format, m)
		if err != nil {
			return logging.HandleError(err, "Failed to write template")
		}

		return nil
	},
}

var regManifestCmd = &cobra.Command{
	Use:     "manifest",
	Aliases: []string{"m"},
	Short:   "Display image manifest",
	Long:    constants.Header + "\nDisplay image manifest",
	Args:    cobra.ExactArgs(1),
	ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return tools.GetNames(), cobra.ShellCompDirectiveNoFileComp
	},
	PreRunE: func(cmd *cobra.Command, args []string) (err error) {
		tools, err = configuration.EnsureMetadata()
		if err != nil {
			return logging.HandleError(err, "Failed to load metadata")
		}

		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) (err error) {
		format := getFormatString()

		ctx := context.Background()

		image := buildReference(args[0])
		r, err := ref.New(image)
		if err != nil {
			return logging.HandleError(err, "Failed to parse image name <%s>", image)
		}

		rc := containers.GetRegclient()
		//nolint:errcheck
		defer rc.Close(ctx, r)

		if regManifestPlatform == "" {
			regManifestPlatform = platform.Local().String()
		}

		p, err := platform.Parse(regManifestPlatform)
		if err != nil {
			return logging.HandleError(err, "Failed to parse platform <%s>", regManifestPlatform)
		}
		m, err := containers.GetPlatformManifest(ctx, rc, r, p)
		if err != nil {
			return logging.HandleError(err, "Failed to get platform manifest")
		}

		err = template.Writer(cmd.OutOrStdout(), format, m)
		if err != nil {
			return logging.HandleError(err, "Failed to write template")
		}

		return nil
	},
}

var regSizeCmd = &cobra.Command{
	Use:     "size",
	Aliases: []string{"s"},
	Short:   "Display size of first layer",
	Long:    constants.Header + "\nDisplay image size",
	Args:    cobra.ExactArgs(1),
	ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return tools.GetNames(), cobra.ShellCompDirectiveNoFileComp
	},
	PreRunE: func(cmd *cobra.Command, args []string) (err error) {
		tools, err = configuration.EnsureMetadata()
		if err != nil {
			return logging.HandleError(err, "Failed to load metadata")
		}

		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) (err error) {
		ctx := context.Background()

		toolName := args[0]
		sizeTool, err := tools.GetByName(toolName)
		if err != nil {
			return logging.HandleError(err, "Failed to get tool by name <%s>", toolName)
		}
		registries, repositories := sizeTool.GetSourcesWithFallback(constants.Registry, constants.ImageRepository)
		toolRef, err := containers.FindToolRef(registries, repositories, sizeTool.Name, sizeTool.Version)
		if err != nil {
			return logging.HandleError(err, "Failed to find tool reference for <%s>", toolName)
		}
		if configuration.VerifyImageSignature {
			err = containers.VerifyContainerImageSignature(toolRef, constants.SigstoreIssuer, "", "", constants.SigstoreSubjectRegexp)
			if err != nil {
				return logging.HandleError(err, "Failed to verify tool signature for %s", toolName)
			}
		}

		image := buildReference(toolName)
		r, err := ref.New(image)
		if err != nil {
			return logging.HandleError(err, "Failed to parse image name <%s>", image)
		}

		rc := containers.GetRegclient()
		//nolint:errcheck
		defer rc.Close(ctx, r)

		if regManifestPlatform == "" {
			regManifestPlatform = platform.Local().String()
		}

		p, err := platform.Parse(regManifestPlatform)
		if err != nil {
			return logging.HandleError(err, "Failed to parse platform <%s>", regManifestPlatform)
		}
		m, err := containers.GetPlatformManifest(ctx, rc, r, p)
		if err != nil {
			return logging.HandleError(err, "Failed to get platform manifest")
		}

		mi, ok := m.(manifest.Imager)
		if !ok {
			return logging.HandleError(err, "Failed to assert manifest as imager")
		}
		size, err := mi.GetSize()
		if err != nil {
			return logging.HandleError(err, "Failed to get size")
		}

		units := []string{"B", "KB", "MB", "GB", "TB"}
		index := 0
		if regSizeHuman {
			for size > 1024 {
				size /= 1024
				index++
			}
			fmt.Printf("%v%s\n", size, units[index])

		} else {
			fmt.Printf("%v\n", size)
		}

		return nil
	},
}

var regTagsCmd = &cobra.Command{
	Use:     "tags",
	Aliases: []string{"t"},
	Short:   "Display tags for image",
	Long:    constants.Header + "\nDisplay tags for image",
	Args:    cobra.ExactArgs(1),
	ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return tools.GetNames(), cobra.ShellCompDirectiveNoFileComp
	},
	PreRunE: func(cmd *cobra.Command, args []string) (err error) {
		tools, err = configuration.EnsureMetadata()
		if err != nil {
			return logging.HandleError(err, "Failed to load metadata")
		}

		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) (err error) {
		ctx := context.Background()

		image := buildReference(args[0])
		r, err := ref.New(image)
		if err != nil {
			return logging.HandleError(err, "Failed to parse image name <%s>", image)
		}

		rc := containers.GetRegclient()
		//nolint:errcheck
		defer rc.Close(ctx, r)

		tags, err := rc.TagList(ctx, r)
		if err != nil {
			return logging.HandleError(err, "Failed to list tags")
		}

		sortedTags := tags.Tags
		sort.Strings(sortedTags)
		for _, tag := range sortedTags {
			fmt.Println(tag)
		}

		return nil
	},
}

var regSaveCmd = &cobra.Command{
	Use:     "save",
	Aliases: []string{},
	Short:   "Save the first layer to disk",
	Long:    constants.Header + "\nSave the first layer to disk",
	Args:    cobra.ExactArgs(1),
	ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return tools.GetNames(), cobra.ShellCompDirectiveNoFileComp
	},
	PreRunE: func(cmd *cobra.Command, args []string) (err error) {
		tools, err = configuration.EnsureMetadata()
		if err != nil {
			return logging.HandleError(err, "Failed to load metadata")
		}

		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) (err error) {
		ctx := context.Background()

		toolName := args[0]
		if !filepath.IsLocal(toolName) {
			return logging.HandleError(err, "Tool name %s is not a safe file name", toolName)
		}
		saveTool, err := tools.GetByName(toolName)
		if err != nil {
			return logging.HandleError(err, "Failed to get tool %s", toolName)
		}
		registries, repositories := saveTool.GetSourcesWithFallback(constants.Registry, constants.ImageRepository)
		toolRef, err := containers.FindToolRef(registries, repositories, saveTool.Name, saveTool.Version)
		if err != nil {
			return logging.HandleError(err, "Failed to find tool reference for <%s>", toolName)
		}
		if configuration.VerifyImageSignature {
			err = containers.VerifyContainerImageSignature(toolRef, constants.SigstoreIssuer, "", "", constants.SigstoreSubjectRegexp)
			if err != nil {
				return logging.HandleError(err, "Failed to verify tool signature for %s", toolName)
			}
		}

		image := buildReference(toolName)
		r, err := ref.New(image)
		if err != nil {
			return logging.HandleError(err, "Failed to parse image name <%s>", image)
		}

		rc := containers.GetRegclient()
		//nolint:errcheck
		defer rc.Close(ctx, r)

		progressReader := common.CreateProgressReader("Downloading", configuration.Debug || configuration.Trace)
		err = containers.GetFirstLayerFromRegistry(ctx, rc, r, progressReader, func(reader io.ReadCloser) error {
			file, err := os.Create(regSavePath + "/" + toolName + ".tar") // #nosec G304 -- Both vars are directly controlled by the user
			if err != nil {
				return fmt.Errorf("failed to create file: %w", err)
			}
			//nolint:errcheck
			defer file.Close()

			_, err = io.Copy(file, reader)
			if err != nil {
				return fmt.Errorf("failed to write layer to file: %w", err)
			}

			return nil
		})
		if err != nil {
			return fmt.Errorf("failed to get layer for ref %s: %w", toolName, err)
		}

		return nil
	},
}
