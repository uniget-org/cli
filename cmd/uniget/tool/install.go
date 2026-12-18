package tool

import (
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/spf13/cobra"

	"gitlab.com/uniget-org/cli/internal/common"
	"gitlab.com/uniget-org/cli/internal/constants"
	"gitlab.com/uniget-org/cli/pkg/containers"
	"gitlab.com/uniget-org/cli/pkg/logging"
	myos "gitlab.com/uniget-org/cli/pkg/os"
	"gitlab.com/uniget-org/cli/pkg/tool"
)

var (
	installTagsMode          bool
	installFilename          string
	installSkipDeps          bool
	installSkipConflicts     bool
	installCheck             bool
	installDryRun            bool
	installReinstall         bool
	installPathToTarMappings map[string]string
)

func initToolInstallCmd() {
	installCmd.Flags().BoolVar(&installTagsMode, "tags", false, "Install tool(s) matching tag")
	installCmd.Flags().StringVar(&installFilename, "file", "", "Read tools from file")
	installCmd.Flags().BoolVar(&installDryRun, "dry-run", false, "Show tool(s) planned for installation")
	installCmd.Flags().BoolVar(&installSkipDeps, "skip-deps", false, "Skip dependencies")
	installCmd.Flags().BoolVar(&installSkipConflicts, "skip-conflicts", false, "Skip conflicting tools")
	installCmd.Flags().BoolVar(&installCheck, "check", false, "Abort after checking versions")
	installCmd.Flags().BoolVarP(&installReinstall, "reinstall", "r", false, "Reinstall tool(s)")
	installCmd.Flags().StringToStringVar(&installPathToTarMappings, "path-to-tar-mappings", nil, "Map paths in tar file to target paths (for debugging purposes)")
	installCmd.MarkFlagsMutuallyExclusive("tags", "file")
	installCmd.MarkFlagsMutuallyExclusive("check", "dry-run")
	err := installCmd.Flags().MarkHidden("path-to-tar-mappings")
	if err != nil {
		logging.Error.Printfln("Unable to mark path-to-tar-mappings flag as hidden: %s", err)
	}

	toolCmd.AddCommand(installCmd)
}

var installCmd = &cobra.Command{
	Use: "install [tool...]",
	Aliases: []string{
		"i",
	},
	Short:   "Install tools",
	Long:    constants.Header + "\nInstall and update tools",
	GroupID: "tool",
	Args:    cobra.OnlyValidArgs,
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
		var requestedTools = &tool.Tools{}

		// Collect requested tools based on mode
		if installTagsMode {
			logging.Debugf("Adding tools matching tags to requested tools")
			requestedTools, err = configuration.GetToolsByTags(args)
			if err != nil {
				return logging.HandleError(err, "Failed to get tools by tags")
			}

		} else if installFilename != "" {
			logging.Debugf("Adding tools from file %s to requested tools", installFilename)
			data, err := os.ReadFile(installFilename) // #nosec G304 -- Accept file from arbitrary location
			if err != nil {
				return logging.HandleError(err, "Unable to read file %s", installFilename)
			}
			for line := range strings.SplitSeq(string(data), "\n") {
				if len(line) == 0 {
					continue
				} else if strings.HasPrefix(line, "#") {
					continue
				}

				logging.Debugf("Adding %s to requested tools", line)
				tool, err := configuration.GetToolByName(line)
				if err != nil {
					logging.Warning.Printfln("Unable to find tool %s: %s", line, err)
					continue
				}
				requestedTools.Tools = append(requestedTools.Tools, *tool)
			}

		} else {
			logging.Debugf("Adding %s to requested tools", strings.Join(args, ","))
			for _, toolName := range args {
				tool, err := configuration.GetToolByName(toolName)
				if err != nil {
					return logging.HandleError(err, "Unable to find tool %s", toolName)
				}
				requestedTools.Tools = append(requestedTools.Tools, *tool)
			}
		}
		logging.Debugf("Requested %d tool(s)", len(requestedTools.Tools))

		return installTools(cmd.OutOrStdout(), requestedTools, installCheck, installDryRun, installReinstall, installSkipDeps, installSkipConflicts)
	},
}

func findInstalledTools(tools *tool.Tools) (*tool.Tools, error) {
	var requestedTools = &tool.Tools{}
	for index, tool := range tools.Tools {
		logging.Debugf("Getting status for requested tool %s", tool.Name)

		err := tools.Tools[index].UpdateStatus(
			configuration.Prefix,
			configuration.Target,
			configuration.GetCacheDirectory(),
			configuration.Arch,
			configuration.AltArch,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to update status for tool %s: %s", tool.Name, err)
		}

		if tools.Tools[index].IsInstalled() {
			logging.Debugf("Adding %s to requested tools", tool.Name)
			requestedTools.Tools = append(requestedTools.Tools, tool)
		}
	}

	return requestedTools, nil
}

func installTools(w io.Writer, requestedTools *tool.Tools, check bool, plan bool, reinstall bool, skipDependencies bool, skipConflicts bool) (err error) {
	var plannedTools tool.Tools

	// Add dependencies of requested tools
	// Set installation order
	for _, tool := range requestedTools.Tools {
		err := configuration.ResolveDependencies(&plannedTools, &tool)
		if err != nil {
			return logging.HandleError(err, "Unable to resolve dependencies for tool %s", tool.Name)
		}
	}
	for _, requestedTool := range requestedTools.Tools {
		tool, err := plannedTools.GetByName(requestedTool.Name)
		if err != nil {
			return logging.HandleError(err, "Unable to find tool %s in planned tools", requestedTool.Name)
		}
		tool.Status.IsRequested = true
	}
	logging.Debugf("Planned %d tool(s)", len(plannedTools.Tools))

	renamedTools := make(map[string]string, 0)
	removedTools := make(map[string]string, 0)
	for _, plannedTool := range plannedTools.Tools {
		if len(plannedTool.Lifecycle.RenamedTo) > 0 {
			renamedTools[plannedTool.Name] = plannedTool.Lifecycle.RenamedTo

		} else if len(plannedTool.Lifecycle.RemovedWithReason) > 0 {
			removedTools[plannedTool.Name] = plannedTool.Lifecycle.RemovedWithReason
		}
	}
	if len(renamedTools) > 0 {
		for oldName, newName := range renamedTools {
			logging.Warning.Printfln("%s was renamed. Please uninstall %s and install %s manually and try again.",
				oldName, oldName, newName)
		}
	}
	if len(removedTools) > 0 {
		for oldName, reason := range removedTools {
			logging.Warning.Printfln("%s was removed: %s. Please uninstall %s manually and try again.",
				oldName, reason, oldName)
		}
	}
	if len(renamedTools) > 0 || len(removedTools) > 0 {
		return logging.HandleError(errors.New("renamed or removed tools require your attention"), "Renamed or removed tools require your attention")
	}

	// Populate status of planned tools
	for index, tool := range plannedTools.Tools {
		if skipDependencies && !tool.Status.IsRequested {
			continue
		}

		logging.Debugf("Getting status for requested tool %s", tool.Name)
		err := plannedTools.Tools[index].UpdateStatus(
			configuration.Prefix,
			configuration.Target,
			configuration.GetCacheDirectory(),
			configuration.Arch,
			configuration.AltArch,
		)
		if err != nil {
			return logging.HandleError(err, "Failed to update status for tool %s", plannedTools.Tools[index].Name)
		}

		logging.Tracef("Tool %s: %+v", plannedTools.Tools[index].Name, plannedTools.Tools[index])
	}

	// Check for conflicts
	var conflictsDetected = false
	var conflictsWithInstalled tool.Tools
	var conflictsBetweenPlanned tool.Tools
	for index, tool := range plannedTools.Tools {
		if !tool.Status.BinaryPresent && len(tool.ConflictsWith) > 0 {
			for _, conflict := range tool.ConflictsWith {
				conflictTool, err := plannedTools.GetByName(conflict)
				if err != nil {
					continue
				}
				if plannedTools.Contains(conflict) {
					if conflictTool.Status.BinaryPresent {
						conflictsWithInstalled.Tools = append(conflictsWithInstalled.Tools, tool)
					} else {
						conflictsBetweenPlanned.Tools = append(conflictsBetweenPlanned.Tools, tool)
					}
					conflictsDetected = true

					if skipConflicts {
						plannedTools.Tools[index].Status.SkipDueToConflicts = true
					}
				}
			}
		}
	}
	if conflictsDetected {
		plannedTools.ListWithStatus(w)
	}
	if len(conflictsWithInstalled.Tools) > 0 {
		logging.Error.Printfln("Conflicts with installed tools:")
		for _, conflict := range conflictsWithInstalled.Tools {
			logging.Error.Printfln("  %s conflicts with %s", conflict.Name, strings.Join(conflict.ConflictsWith, ", "))
		}
		conflictsDetected = true
	}
	if len(conflictsBetweenPlanned.Tools) > 0 {
		logging.Error.Printfln("Conflicts between planned tools:")
		for _, conflict := range conflictsBetweenPlanned.Tools {
			logging.Error.Printfln("  %s conflicts with %s", conflict.Name, strings.Join(conflict.ConflictsWith, ", "))
		}
		conflictsDetected = true
	}
	if conflictsDetected && !skipConflicts {
		return logging.HandleError(errors.New("conflicts detected"), "Conflicts detected")
	}

	// Terminate if checking or planning
	if plan || check {
		// TODO: Improve output
		//       - Show version status (installed, outdated, missing)
		//       - Use color and emoji
		if !conflictsDetected {
			plannedTools.ListWithStatus(w)
		}
	}
	if check {
		for _, tool := range plannedTools.Tools {
			if !tool.Status.BinaryPresent || !tool.Status.VersionMatches {
				return logging.HandleError(errors.New("found missing or outdated tool"), "Found missing or outdated tool")
			}
		}
	}
	if plan || check {
		return nil
	}

	// Flag path-to-tar can only be used when installing a single tool
	if len(installPathToTarMappings) > 0 {
		logging.Debugf("Using path-to-tar-mappings for installation: %+v", installPathToTarMappings)
	}

	// Install
	configuration.AssertWritableTarget()
	configuration.AssertLibDirectory()
	err = runPreInstallHooks(plannedTools.GetNames()...)
	if err != nil {
		return logging.HandleError(err, "Unable to run pre-install hooks")
	}
	var postHookTools tool.Tools
	for _, plannedTool := range plannedTools.Tools {

		if plannedTool.Status.VersionMatches && !reinstall {
			//logging.Skip.Printfln("Skipping %s %s because it is already installed.", plannedTool.Name, plannedTool.Version)
			continue
		}
		if plannedTool.Status.SkipDueToConflicts {
			logging.Skip.Printfln("Skipping %s because it conflicts with another tool.", plannedTool.Name)
			continue
		}
		if skipDependencies && !plannedTool.Status.IsRequested {
			logging.Skip.Printfln("Skipping %s because it is a dependency (--skip-deps was specified)", plannedTool.Name)
			continue
		}

		registries, repositories := plannedTool.GetSourcesWithFallback(constants.Registry, constants.ImageRepository)
		ref, err := containers.FindToolRef(registries, repositories, plannedTool.Name, "latest")
		if err != nil {
			return logging.HandleError(err, "Error finding tool %s:%s", plannedTool.Name, plannedTool.Version)
		}
		if configuration.VerifyImageSignature {
			err = containers.VerifyContainerImageSignature(ref, constants.SigstoreIssuer, "", "", constants.SigstoreSubjectRegexp)
			if err != nil {
				return logging.HandleError(err, "Error verifying tool signature for %s", plannedTool.Name)
			}
		}

		if plannedTool.IsInstalled() {
			binaryFilePath := plannedTool.Binary
			if myos.BinaryFileIsInUse(configuration.GetTarget(), binaryFilePath) {
				logging.Warning.Printfln("%s: Binary is in use", plannedTool.Name)
				continue
			}

			err = uninstallTool(plannedTool.Name)
			if err != nil {
				logging.Warning.Printfln("Unable to uninstall %s: %s", plannedTool.Name, err)
				continue
			}
			err = printToolUpdateMessage(w, plannedTool.Name)
			if err != nil {
				logging.Warning.Printfln("Unable to print tool update: %s", err)
				continue
			}
		}

		if !skipDependencies {
			for _, depName := range plannedTool.RuntimeDependencies {
				dep, err := plannedTools.GetByName(depName)
				if err != nil {
					logging.Error.Printfln("Unable to find dependency %s", depName)
					return logging.HandleError(err, "Unable to find dependency %s", depName)
				}

				err = dep.GetBinaryStatus()
				if err != nil {
					logging.Error.Printfln("Unable to get binary status of dependency %s: %s", depName, err)
					return logging.HandleError(err, "Unable to get binary status of dependency %s", depName)
				}
				err = dep.GetMarkerFileStatus(configuration.GetCacheDirectory())
				if err != nil {
					logging.Error.Printfln("Unable to get marker file status of dependency %s: %s", depName, err)
					return logging.HandleError(err, "Unable to get marker file status of dependency %s", depName)
				}
				err = dep.GetVersionStatus()
				if err != nil {
					logging.Error.Printfln("Unable to get version status of dependency %s: %s", depName, err)
					return logging.HandleError(err, "Unable to get version status of dependency %s", depName)
				}

				if dep.Status.BinaryPresent || dep.Status.MarkerFilePresent {
					continue
				}
				logging.Error.Printfln("Dependency %s is missing", depName)
				return logging.HandleError(errors.New("dependency is missing"), "Dependency %s is missing", depName)
			}
		}

		// Change working directory to prefix
		// so that unpacking can ignore the target directory
		installDir := configuration.Prefix
		if len(installDir) == 0 {
			installDir = "/"
		}
		err = os.Chdir(installDir)
		if err != nil {
			return logging.HandleError(err, "Error changing directory to %s", installDir)
		}
		dir, err := os.Getwd()
		if err != nil {
			return logging.HandleError(err, "Error getting working directory")
		}
		logging.Debugf("Current directory: %s", dir)

		progressReader := common.CreateProgressReader(fmt.Sprintf("%s %s", plannedTool.Name, plannedTool.Version), configuration.Debug || configuration.Trace)
		if progressReader.IsQuiet() {
			logging.Info.Printfln("Installing %s %s", plannedTool.Name, plannedTool.Version)
		}

		var pathToTar string
		var layer io.ReadCloser
		var installedFiles []string
		installTool := func(plannedTool tool.Tool, layer io.ReadCloser) error {
			installedFiles, err = plannedTool.Install(w, layer, configuration.PathRewriteRules, createPatchFileCallback(plannedTool))
			if err != nil {
				logging.Error.Printfln("Unable to install %s: %s", plannedTool.Name, err)
				logging.Warning.Printfln("Removing partial installation")
				err = uninstallFiles(installedFiles)
				if err != nil {
					logging.Warning.Printfln("Unable to remove partial installation: %s", err)
				}
				return fmt.Errorf("unable to install %s: %s", plannedTool.Name, err)
			}

			return nil
		}
		pathToTar, hasPathToTar := installPathToTarMappings[plannedTool.Name]
		installSuccessful := true
		if hasPathToTar {
			logging.Debugf("Using tar file mappings for installation")
			var fileInfo os.FileInfo
			if fileInfo, err = os.Stat(pathToTar); os.IsNotExist(err) {
				return logging.HandleError(errors.New("tar file does not exist"), "Tar file %s does not exist", pathToTar)
			}
			layer, err = os.Open(pathToTar) // #nosec G304 -- Location supplied by user
			if err != nil {
				return logging.HandleError(err, "Unable to read tar file %s", pathToTar)
			}
			//nolint:errcheck
			defer layer.Close()

			progressReader.SetTotal(fileInfo.Size())
			progressReader.SetReader(layer)
			err = installTool(plannedTool, progressReader)
			if err != nil {
				installSuccessful = false
			}

		} else {
			logging.Debugf("Using default behaviour for installation")
			registries, repositories := plannedTool.GetSourcesWithFallback(constants.Registry, constants.ImageRepository)
			ref, err := containers.FindToolRef(registries, repositories, plannedTool.Name, "latest")
			if err != nil {
				return logging.HandleError(err, "Error finding tool %s:%s", plannedTool.Name, plannedTool.Version)
			}

			logging.Debugf("Getting image %s", ref)
			err = fetchLayer(ref, progressReader, func(reader io.ReadCloser) error {
				err := installTool(plannedTool, reader)
				if err != nil {
					installSuccessful = false
					return fmt.Errorf("unable to install %s: %s", plannedTool.Name, err)
				}
				return nil
			})
			if err != nil {
				return logging.HandleError(err, "Unable to install from image")
			}
		}
		if !installSuccessful {
			continue
		}

		logging.Debugf("Installed files: %d", len(installedFiles))
		logging.Tracef("Installed files: %v", installedFiles)
		err = writeInstalledFiles(&plannedTool, installedFiles)
		if err != nil {
			logging.Error.Printfln("Unable to write installed files: %s", err)
		}
		plannedToolJSON, err := json.MarshalIndent(plannedTool, "", "  ")
		if err != nil {
			logging.Error.Printfln("Unable to marshal tool: %s", err)
		}
		manifestFilename := configuration.GetLibDirectory() + "/manifests/" + plannedTool.Name + ".json"
		err = os.WriteFile(manifestFilename, []byte(plannedToolJSON), 0644) // #nosec G306 -- File must be world-readable
		if err != nil {
			logging.Error.Printfln("Unable to write manifest file: %s", err)
		}
		logging.Success.Printfln("%s %s", plannedTool.Name, plannedTool.Version)

		err = printToolUsageMessage(w, plannedTool.Name)
		if err != nil {
			logging.Warning.Printfln("Unable to print tool usage: %s", err)
			continue
		}

		err = plannedTool.CreateMarkerFile(configuration.GetCacheDirectory())
		if err != nil {
			logging.Warning.Printfln("Unable to create marker file: %s", err)
			continue
		}

		postHookTools.Tools = append(postHookTools.Tools, plannedTool)
	}

	err = installProfileDShim()
	if err != nil {
		return logging.HandleError(err, "Unable to install profile.d shim")
	}

	if len(postHookTools.Tools) > 0 {
		err = runPostInstallHooks(postHookTools.GetNames()...)
		if err != nil {
			return logging.HandleError(err, "Unable to run post-install hooks")
		}
	}

	return nil
}

func createPatchFileCallback(tool tool.Tool) func(path string) string {
	var patchFile = func(templatePath string) string {
		if !strings.HasSuffix(templatePath, ".go-template") {
			logging.Debugf("Skipping file %s. Will not patch.", templatePath)
			return templatePath
		}

		curDir, err := os.Getwd()
		if err != nil {
			logging.Error.Printfln("Unable to get current directory: %s", err)
			return templatePath
		}
		if !filepath.IsLocal(filepath.Clean(templatePath)) {
			logging.Error.Printfln("Refusing to patch file %s outside of the installation directory", templatePath)
			return templatePath
		}
		fullTemplatePath := filepath.Join(curDir, templatePath)

		values := make(map[string]any)
		values["Target"] = configuration.Target
		values["RelativeTarget"] = configuration.Target
		values["Prefix"] = configuration.Prefix
		values["Name"] = tool.Name
		values["Version"] = tool.Version

		if configuration.User {
			values["Target"] = configuration.Prefix + "/" + configuration.Target
		} else {
			values["Target"] = "/" + configuration.Target
		}

		if len(tool.RuntimeDependencies) > 0 {
			for _, depName := range tool.RuntimeDependencies {
				depTool, err := configuration.GetToolByName(depName)
				if err != nil {
					logging.Warning.Printfln("Unable to find dependency %s: %s", depName, err)
				}
				camelCaseDepName := depTool.GetCamelCaseName()
				values[fmt.Sprintf("%sVersion", camelCaseDepName)] = depTool.Version
			}
		}
		logging.Debugf("Patching file %s with values: %+v", fullTemplatePath, values)

		filePath := strings.TrimSuffix(fullTemplatePath, ".go-template")
		logging.Debugf("Patching file %s <- %s", filePath, fullTemplatePath)
		logging.Debugf("values = %v", values)

		templathPathInfo, err := os.Stat(fullTemplatePath)
		if err != nil {
			logging.Error.Printfln("Unable to get file info: %s", err)
			return templatePath
		}

		file, err := os.Create(filePath) // #nosec G304 -- File path was checked before callback
		if err != nil {
			logging.Error.Printfln("Unable to create file: %s", err)
			return templatePath
		}
		defer func() {
			err := file.Close()
			if err != nil {
				logging.Warning.Printfln("Unable to close file: %s", err)
			}
		}()
		if stat, ok := templathPathInfo.Sys().(*syscall.Stat_t); ok {
			err = file.Chown(int(stat.Uid), int(stat.Gid))
			if err != nil {
				logging.Error.Printfln("Unable to set file ownership: %s", err)
				return templatePath
			}
		}
		err = file.Chmod(templathPathInfo.Mode())
		if err != nil {
			logging.Error.Printfln("Unable to set file permissions: %s", err)
			return templatePath
		}

		tmpl, err := template.ParseFiles(fullTemplatePath)
		if err != nil {
			logging.Error.Printfln("Unable to parse template file: %s", err)
			return templatePath
		}
		err = tmpl.Execute(file, values)
		if err != nil {
			logging.Error.Printfln("Unable to execute template: %s", err)
			return templatePath
		}

		err = os.Remove(fullTemplatePath)
		if err != nil {
			logging.Error.Printfln("Unable to remove template file: %s", err)
			return templatePath
		}

		return filePath
	}

	return patchFile
}
