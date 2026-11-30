package tool

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"gitlab.com/uniget-org/cli/internal/constants"
	"gitlab.com/uniget-org/cli/pkg/logging"
)

func (tool *Tool) GetCamelCaseName() string {
	var camelCaseName strings.Builder
	re, err := regexp.Compile("[a-zA-Z0-9]") // Ensure the regex is compiled
	if err != nil {
		logging.Error.Printfln("Error compiling regex: %s", err)
		return tool.Name // Fallback to original name if regex fails
	}
	newWord := true
	// iterate of characters in the name
	for _, char := range tool.Name {

		// if a new word was detected, uppercase the character
		if newWord {
			camelCaseName.WriteString(strings.ToUpper(string(char)))
			newWord = false
			continue
		}

		// if char is a word character, add it to the camelCaseName
		if !re.MatchString(string(char)) {
			newWord = true
			continue
		}

		// all other characters are added as lowercase
		camelCaseName.WriteString(strings.ToLower(string(char)))
	}
	return camelCaseName.String()
}

func (tool *Tool) MatchesName(term string) bool {
	match, err := regexp.MatchString(term, tool.Name)
	return err == nil && match
}

func (tool *Tool) MatchesDescription(term string) bool {
	match, err := regexp.MatchString(strings.ToLower(term), strings.ToLower(tool.Description))
	return err == nil && match
}

func (tool *Tool) HasTag(term string) bool {
	return slices.Contains(tool.Tags, term)
}

func (tool *Tool) MatchesTag(term string) bool {
	for _, tag := range tool.Tags {
		match, err := regexp.MatchString(term, tag)
		if err == nil && match {
			return true
		}
	}
	return false
}

func (tool *Tool) HasBuildDependency(term string) bool {
	return slices.Contains(tool.BuildDependencies, term)
}

func (tool *Tool) HasRuntimeDependency(term string) bool {
	return slices.Contains(tool.RuntimeDependencies, term)
}

func (tool *Tool) MatchesBuildDependency(term string) bool {
	for _, dep := range tool.BuildDependencies {
		match, err := regexp.MatchString(term, dep)
		if err == nil && match {
			return true
		}
	}
	return false
}

func (tool *Tool) MatchesRuntimeDependency(term string) bool {
	for _, dep := range tool.RuntimeDependencies {
		match, err := regexp.MatchString(term, dep)
		if err == nil && match {
			return true
		}
	}
	return false
}

func replaceVariables(source string, variables []string, values []string) (result string) {
	result = source

	for index := range variables {
		result = strings.ReplaceAll(result, variables[index], values[index])
	}

	return
}

func (tool *Tool) ReplaceVariables(target string, arch string, altArch string) {
	logging.Tracef("Replacing variables for %s", tool.Name)

	if tool.Binary == "false" {
		return
	}

	// Replace variables for binary
	tool.Binary = replaceVariables(tool.Binary,
		[]string{"${name}", "${target}", "${arch}", "${alt_arch}"},
		[]string{tool.Name, target, arch, altArch},
	)
	if tool.Binary != "" && tool.Binary[:1] != "/" {
		tool.Binary = target + "/bin/" + tool.Binary
	}

	// replace variables for check
	tool.Check = replaceVariables(tool.Check,
		[]string{"${binary}", "${name}", "${target}"},
		[]string{tool.Binary, tool.Name, target},
	)
}

func (tool *Tool) GetBinaryStatus() error {
	if tool.Binary == "false" {
		logging.Debugf("Tool %s does not have a binary", tool.Name)
		tool.Status.BinaryPresent = false
		return nil
	}

	fi, err := os.Lstat(tool.Binary)
	if err == nil && fi.Mode()&os.ModeSymlink != 0 {
		logging.Debugf("Binary for tool %s is a symlink", tool.Name)
		tool.Status.BinaryPresent = false
		return nil
	}

	_, err = os.Stat(tool.Binary)
	if err == nil {
		logging.Debugf("Binary for tool %s is present", tool.Name)
		tool.Status.BinaryPresent = true

	} else if errors.Is(err, os.ErrNotExist) {
		logging.Debugf("Binary for tool %s is not present", tool.Name)
		tool.Status.BinaryPresent = false

	} else {
		return fmt.Errorf("unable to check binary status for %s: %s", tool.Name, err)
	}

	return nil
}

func (tool *Tool) GetMarkerFileStatus(markerFileDirectory string) error {
	logging.Tracef("Finding latest marker file for %s in %s", tool.Name, markerFileDirectory)

	if !isSafePathComponent(tool.Name) {
		return fmt.Errorf("tool name %q is not a safe path component", tool.Name)
	}

	markerDirectory := filepath.Join(markerFileDirectory, tool.Name)
	_, err := os.Stat(markerDirectory)
	if err != nil {
		logging.Tracef("Marker file directory %s does not exist", markerDirectory)
		return nil
	}

	version := ""
	entries, err := os.ReadDir(markerDirectory)
	if err != nil {
		return fmt.Errorf("failed to read marker file directory: %s", err)
	}
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			return fmt.Errorf("unable to get info for %s: %s", info.Name(), err)
		}

		logging.Tracef("comparing marker file for version %s with known version %s", info.Name(), version)
		if !info.IsDir() && info.Name() > version {
			version = info.Name()
		}
	}

	if version != "" {
		tool.Status.MarkerFilePresent = true
		tool.Status.MarkerFileVersion = version

		tool.Status.VersionMatches = (tool.Version == tool.Status.MarkerFileVersion)
	}

	return nil
}

func (tool *Tool) UpdateStatus(prefix string, target string, cacheDirectory string, arch string, altArch string) error {
	tool.ReplaceVariables(prefix+"/"+target, arch, altArch)
	err := tool.GetMarkerFileStatus(cacheDirectory)
	if err != nil {
		return fmt.Errorf("error getting marker file status: %s", err)
	}
	err = tool.GetBinaryStatus()
	if err != nil {
		return fmt.Errorf("error getting binary status: %s", err)
	}
	err = tool.GetVersionStatus()
	if err != nil {
		return fmt.Errorf("error getting version status: %s", err)
	}

	return nil
}

func (tool *Tool) IsInstalled() bool {
	return tool.Status.BinaryPresent && tool.Status.MarkerFilePresent
}

func (tool *Tool) IsUpgradable() bool {
	return tool.IsInstalled() && !tool.Status.VersionMatches
}

func (tool *Tool) IsImportable() bool {
	return tool.Status.BinaryPresent && !tool.Status.MarkerFilePresent
}

func (tool *Tool) CreateMarkerFile(markerFileDirectory string) error {
	logging.Tracef("Creating marker file for %s", tool.Name)

	if !isSafePathComponent(tool.Name) {
		return fmt.Errorf("tool name %q is not a safe path component", tool.Name)
	}
	if !isSafePathComponent(tool.Version) {
		return fmt.Errorf("version %q of tool %q is not a safe path component", tool.Version, tool.Name)
	}

	err := os.MkdirAll(markerFileDirectory, 0755) // #nosec G301 -- Public information
	if err != nil {
		return fmt.Errorf("unable to create marker file directory for %s: %s", tool.Name, err)
	}

	// Use os.Root so neither the tool name nor the version can escape the
	// marker directory or be redirected through a symbolic link.
	root, err := os.OpenRoot(markerFileDirectory)
	if err != nil {
		return fmt.Errorf("unable to open marker file directory for %s: %s", tool.Name, err)
	}
	//nolint:errcheck
	defer root.Close()

	err = root.MkdirAll(tool.Name, 0755) // #nosec G301 -- Public information
	if err != nil {
		return fmt.Errorf("unable to create marker file directory for %s: %s", tool.Name, err)
	}

	file, err := root.Create(filepath.Join(tool.Name, tool.Version))
	if err != nil {
		return fmt.Errorf("unable to create marker file for %s: %s", tool.Name, err)
	}

	err = file.Close()
	if err != nil {
		return fmt.Errorf("unable to close marker file for %s: %s", tool.Name, err)
	}

	return nil
}

func (tool *Tool) RemoveMarkerFile(markerFileDirectory string) error {
	logging.Tracef("Removing marker file for %s", tool.Name)

	if !isSafePathComponent(tool.Name) {
		return fmt.Errorf("tool name %q is not a safe path component", tool.Name)
	}
	if !isSafePathComponent(tool.Version) {
		return fmt.Errorf("version %q of tool %q is not a safe path component", tool.Version, tool.Name)
	}

	root, err := os.OpenRoot(markerFileDirectory)
	if os.IsNotExist(err) {
		logging.Tracef("Marker file for %s does not exist", tool.Name)
		return nil
	} else if err != nil {
		return fmt.Errorf("unable to open marker file directory for %s: %s", tool.Name, err)
	}
	//nolint:errcheck
	defer root.Close()

	err = root.Remove(filepath.Join(tool.Name, tool.Version))
	if os.IsNotExist(err) {
		logging.Tracef("Marker file for %s does not exist", tool.Name)
	} else if err != nil {
		return fmt.Errorf("unable to remove marker file for %s: %s", tool.Name, err)
	}

	return nil
}

func (tool *Tool) RunVersionCheck() (string, error) {
	logging.Tracef("Running version check for %s: %s", tool.Name, tool.Check)
	if err := validateToolCheck(tool.Check); err != nil {
		return "", fmt.Errorf("unable to execute version check for %s: %s", tool.Name, err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), constants.VersionCheckTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/bin/bash", "-c", tool.Check) // #nosec G204 -- Tool metadata is verified on download
	version, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("unable to execute version check (%s): %s", tool.Check, err)
	}

	return strings.TrimSpace(string(version)), nil
}

func (tool *Tool) GetVersionStatus() error {
	if tool.Status.MarkerFilePresent {
		logging.Tracef("Using marker file version for %s: %s", tool.Name, tool.Status.MarkerFileVersion)
		tool.Status.Version = tool.Status.MarkerFileVersion

	} else if tool.Status.BinaryPresent && len(tool.Check) > 0 {
		version, err := tool.RunVersionCheck()
		if err != nil {
			return fmt.Errorf("unable to run version check: %s", err)
		}
		tool.Status.Version = version
	}

	logging.Tracef("Comparing requested version <%s> with installed version <%s>.", tool.Version, tool.Status.Version)
	tool.Status.VersionMatches = (tool.Status.Version == tool.Version)

	return nil
}

func (tool *Tool) GetSources() (registries, repositories []string) {
	for _, source := range tool.Sources {
		registries = append(registries, source.Registry)
		repositories = append(repositories, source.Repository)
	}

	return
}

func (tool *Tool) GetSourcesWithFallback(registry, repository string) (registries, repositories []string) {
	registries, repositories = tool.GetSources()
	registries = append(registries, registry)
	repositories = append(repositories, repository)
	return
}
