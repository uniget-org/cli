package constants

import (
	_ "embed"
	"time"
)

var (
	//go:embed logo.txt
	Header string
	Slogan = "The universal installer and updater for (container) tools" + "\n" +
		"                                       https://uniget.dev"

	ConfigPaths = []string{
		"/etc/uniget/config.yaml",
		"$HOME/.config/uniget/config.yaml",
	}
)

const (
	ProjectName                 = "uniget"
	MetadataFileName            = "metadata.json"
	MetadataImageTag            = "main"
	HooksRootDirectory          = "hooks"
	HooksPreInstallDirectory    = HooksRootDirectory + "/pre-install.d"
	HooksPostInstallDirectory   = HooksRootDirectory + "/post-install.d"
	HooksPreUninstallDirectory  = HooksRootDirectory + "/pre-uninstall.d"
	HooksPostUninstallDirectory = HooksRootDirectory + "/post-uninstall.d"
	Registry                    = "ghcr.io"
	Organization                = "uniget-org"
	ImageRepository             = Organization + "/tools"
	ToolSeparator               = "/"
	RegistryImagePrefix         = Registry + "/" + ImageRepository + ToolSeparator
	SigstoreIssuer              = "https://token.actions.githubusercontent.com"
	SigstoreSubjectRegexp       = "https://github\\.com/uniget-org/tools/\\.github/workflows/[^.]+\\.yml@.+"
	VersionCheckTimeout         = 60 * time.Second
)
