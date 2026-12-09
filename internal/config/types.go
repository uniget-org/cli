package config

import (
	"fmt"
	"os"
	"reflect"
	"runtime"
	"strconv"
	"strings"

	"github.com/pterm/pterm"
	"gitlab.com/uniget-org/cli/internal/constants"
	"gitlab.com/uniget-org/cli/pkg/containers"
	"gitlab.com/uniget-org/cli/pkg/logging"
	"gitlab.com/uniget-org/cli/pkg/metadata"
	"gitlab.com/uniget-org/cli/pkg/source"
	"gitlab.com/uniget-org/cli/pkg/tool"
	"go.yaml.in/yaml/v3"
)

type UnpackerEnum string

const (
	UnpackerNone    UnpackerEnum = "none"
	UnpackerTarGz   UnpackerEnum = "tar.gz"
	UnpackerTarZstd UnpackerEnum = "tar.zstd"
)

func (u UnpackerEnum) String() string {
	return string(u)
}

type VerifierEnum string

const (
	VerifierNone     VerifierEnum = "none"
	VerifierSigstore VerifierEnum = "sigstore"
)

func (v VerifierEnum) String() string {
	return string(v)
}

type VerifierConfig struct {
	Type    VerifierEnum      `yaml:"type"`
	Options map[string]string `yaml:"options"`
}

type MetadataConfig struct {
	URL      string         `yaml:"url"`
	Unpacker UnpackerEnum   `yaml:"unpacker"`
	Files    []string       `yaml:"files"`
	Verifier VerifierConfig `yaml:"verifier"`
}

func (m MetadataConfig) ToMetadataSource(directory string) (*metadata.MetadataSource, error) {
	if len(m.URL) == 0 {
		return nil, fmt.Errorf("requires url")
	}

	files := make(map[string]string, len(m.Files)+1)
	for _, file := range m.Files {
		files[file] = file
	}
	if len(files) == 0 {
		files[constants.MetadataFileName] = constants.MetadataFileName
	}

	var unpacker *metadata.Unpacker
	switch m.Unpacker {
	case UnpackerNone:
		unpackerValue := metadata.NewNullUnpacker()
		unpacker = &unpackerValue
	case UnpackerTarGz:
		unpackerValue, err := metadata.NewUnpackerFromCompression(containers.CompressionGzip)
		if err != nil {
			return nil, fmt.Errorf("error creating unpacker: %w", err)
		}
		unpacker = &unpackerValue
	case UnpackerTarZstd:
		unpackerValue, err := metadata.NewUnpackerFromCompression(containers.CompressionZstd)
		if err != nil {
			return nil, fmt.Errorf("error creating unpacker: %w", err)
		}
		unpacker = &unpackerValue
	default:
		if len(m.Unpacker) > 0 {
			return nil, fmt.Errorf("unknown unpacker: %s", m.Unpacker)
		}
		// No unpacker given. The unpacker is determined dynamically from the
		// compression at download time.
	}

	var verifier *metadata.MetadataVerifier
	switch m.Verifier.Type {
	case VerifierSigstore:
		issuer := constants.SigstoreIssuer
		sanRegex := constants.SigstoreSubjectRegexp
		if len(m.Verifier.Options["issuer"]) > 0 {
			issuer = m.Verifier.Options["issuer"]
		}
		if len(m.Verifier.Options["san_regex"]) > 0 {
			sanRegex = m.Verifier.Options["san_regex"]
		}
		// Sigstore verification requires the signature file.
		files[constants.MetadataFileName+".sigstore.json"] = constants.MetadataFileName + ".sigstore.json"
		verifier = metadata.NewSigstoreMetadataVerifier(issuer, "", "", sanRegex)
	case VerifierNone:
		verifierValue := metadata.MetadataVerifier(metadata.NewNullMetadataVerifier())
		verifier = &verifierValue
	case "":
		// No verifier given. Verification is skipped.
	default:
		return nil, fmt.Errorf("unknown verifier type: %s", m.Verifier.Type)
	}

	return metadata.NewMetadataSource(m.URL, directory, unpacker, files, verifier)
}

type Config struct {
	Os                          string
	Arch                        string
	AltArch                     string
	LogLevel                    string `yaml:"log_level" env:"UNIGET_LOGLEVEL"`
	Debug                       bool   `env:"UNIGET_DEBUG"`
	Trace                       bool   `env:"UNIGET_TRACE"`
	User                        bool   `yaml:"user" env:"UNIGET_USER"`
	AutoUpdate                  bool   `yaml:"auto_update" env:"UNIGET_AUTOUPDATE"`
	Prefix                      string `yaml:"prefix" env:"UNIGET_PREFIX"`
	Target                      string `yaml:"target" env:"UNIGET_TARGET"`
	CacheRoot                   string
	LibRoot                     string
	ConfigRoot                  string
	IntegrateProfileD           bool `env:"UNIGET_INTEGRATEPROFILED"`
	IntegrateEtc                bool `env:"UNIGET_INTEGRATEETC"`
	IntegrateAll                bool `env:"UNIGET_INTEGRATEALL"`
	PathRewriteRules            []tool.PathRewrite
	HooksPreInstallDirectory    string
	HooksPostInstallDirectory   string
	HooksPreUninstallDirectory  string
	HooksPostUninstallDirectory string
	VerifyImageSignature        bool                                `env:"UNIGET_VERIFY_IMAGE_SIGNATURE"`
	MetadataSources             map[string]*metadata.MetadataSource `yaml:"metadata"`
	Tools                       []tool.Tool
}

func ReadConfigFromFile(config *Config) error {
	for _, path := range constants.ConfigPaths {
		path = os.ExpandEnv(path)

		if _, err := os.Stat(path); err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return fmt.Errorf("failed to stat config %s: %w", path, err)
		}

		data, err := os.ReadFile(path) // #nosec G304 - Paths are hardcoded, environment is under user control
		if err != nil {
			return fmt.Errorf("failed to read config from %s: %w", path, err)
		}

		if err := yaml.Unmarshal(data, config); err != nil {
			return fmt.Errorf("failed to unmarshal config from %s: %w", path, err)
		}
	}
	return nil
}

func NewDefaultConfig(opts ...ConfigOption) (*Config, error) {
	src := &source.Source{
		URL: "oci://ghcr.io/uniget-org/tools/metadata:main",
	}
	downloader, err := source.NewBackendFromScheme(src)
	if err != nil {
		logging.Error.Printfln("Failed to create downloader: %v", err)
		os.Exit(1)
	}
	config := &Config{
		Os:                   runtime.GOOS,
		AltArch:              runtime.GOARCH,
		LogLevel:             pterm.LogLevelInfo.String(),
		Debug:                false,
		Trace:                false,
		User:                 false,
		AutoUpdate:           false,
		Prefix:               "/",
		Target:               "usr/local",
		IntegrateProfileD:    false,
		IntegrateEtc:         false,
		IntegrateAll:         false,
		VerifyImageSignature: true,
		MetadataSources:      make(map[string]*metadata.MetadataSource, 0),
	}
	for _, opt := range opts {
		opt(config)
	}

	err = ReadConfigFromFile(config)
	if err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}
	_, exists := config.MetadataSources["uniget"]
	if exists {
		logging.Warning.Printfln("Metadata source 'uniget' is using a reserved name and will be overwritten.")
	}
	config.MetadataSources["uniget"] = &metadata.MetadataSource{
		Source:     src,
		Downloader: &downloader,
		Unpacker:   nil,
		Files: map[string]string{
			constants.MetadataFileName:                    constants.MetadataFileName,
			constants.MetadataFileName + ".sigstore.json": constants.MetadataFileName + ".sigstore.json",
		},
		Verifier: metadata.NewSigstoreMetadataVerifier(
			constants.SigstoreIssuer,
			"",
			"",
			constants.SigstoreSubjectRegexp,
		),
	}

	t := reflect.TypeOf(*config)
	v := reflect.ValueOf(config).Elem()
	for fieldDef := range t.Fields() {
		envVarName := fieldDef.Tag.Get("env")
		if len(envVarName) > 0 && len(os.Getenv(envVarName)) > 0 {
			field := v.FieldByName(fieldDef.Name)
			switch field.Kind() {
			case reflect.String:
				field.SetString(os.Getenv(envVarName))
			case reflect.Bool:
				val, err := strconv.ParseBool(os.Getenv(envVarName))
				if err == nil {
					field.SetBool(val)
				}
			case reflect.Int:
				val, err := strconv.Atoi(os.Getenv(envVarName))
				if err == nil {
					field.SetInt(int64(val))
				}
			default:
				panic("Unsupported type " + field.Kind().String() + " for field: " + fieldDef.Name)
			}
		}
	}

	if config.IntegrateAll {
		config.IntegrateProfileD = true
		config.IntegrateEtc = true
	}

	switch config.AltArch {
	case "amd64":
		config.Arch = "x86_64"
	case "arm64":
		config.Arch = "aarch64"
	default:
		logging.Error.Printfln("Unsupported architecture: %s", config.AltArch)
		os.Exit(1)
	}

	return config, nil
}

func (c *Config) UnmarshalYAML(value *yaml.Node) error {
	raw := struct {
		LogLevel        *string                    `yaml:"log_level"`
		User            *bool                      `yaml:"user"`
		AutoUpdate      *bool                      `yaml:"auto_update"`
		Prefix          *string                    `yaml:"prefix"`
		Target          *string                    `yaml:"target"`
		MetadataSources map[string]*MetadataConfig `yaml:"metadata"`
	}{}
	if err := value.Decode(&raw); err != nil {
		return err
	}

	if raw.LogLevel != nil {
		c.LogLevel = *raw.LogLevel
	}
	if raw.User != nil {
		c.User = *raw.User
	}
	if raw.AutoUpdate != nil {
		c.AutoUpdate = *raw.AutoUpdate
	}
	if raw.Prefix != nil {
		c.Prefix = *raw.Prefix
	}
	if raw.Target != nil {
		c.Target = *raw.Target
	}

	for name, metadataConfig := range raw.MetadataSources {
		if metadataConfig == nil {
			return fmt.Errorf("metadata source %s requires url", name)
		}
		metadataSource, err := metadataConfig.ToMetadataSource("")
		if err != nil {
			return fmt.Errorf("metadata source %s: %w", name, err)
		}
		c.MetadataSources[name] = metadataSource
	}

	return nil
}

func (c *Config) SetGlobalConfig(opts ...ConfigOption) {
	c.CacheRoot = "var/cache"
	c.LibRoot = "var/lib"
	c.ConfigRoot = "etc"
	c.MetadataSources["uniget"].Directory = c.GetCacheDirectory()

	for _, opt := range opts {
		opt(c)
	}

	c.setDefaultPathRewriteRules()
	c.PathRewriteRules = append(c.PathRewriteRules, tool.PathRewrite{
		Source:    "etc/systemd/",
		Target:    "/etc/systemd/",
		Operation: "REPLACE",
	})
	if c.IntegrateProfileD {
		c.PathRewriteRules = append(c.PathRewriteRules, tool.PathRewrite{
			Source:    "etc/profile.d/",
			Target:    "/etc/profile.d/",
			Operation: "REPLACE",
		})
	}
}

func (c *Config) SetUserConfig(opts ...ConfigOption) {
	c.Prefix = os.Getenv("HOME")
	c.Target = ".local"
	c.CacheRoot = strings.TrimPrefix(os.Getenv("XDG_CACHE_HOME"), os.Getenv("HOME")+"/")
	c.LibRoot = strings.TrimPrefix(os.Getenv("XDG_STATE_HOME"), os.Getenv("HOME")+"/")
	c.ConfigRoot = strings.TrimPrefix(os.Getenv("XDG_CONFIG_HOME"), os.Getenv("HOME")+"/")

	for _, opt := range opts {
		opt(c)
	}

	if c.CacheRoot == "" {
		c.CacheRoot = ".cache"
	}
	if c.LibRoot == "" {
		c.LibRoot = ".local/state"
	}
	if c.ConfigRoot == "" {
		c.ConfigRoot = ".config"
	}
	c.MetadataSources["uniget"].Directory = c.GetCacheDirectory()

	c.setDefaultPathRewriteRules()
	c.PathRewriteRules = append(c.PathRewriteRules, []tool.PathRewrite{
		{
			Source:    "libexec/docker/cli-plugins/",
			Target:    ".docker/cli-plugins/",
			Operation: "REPLACE",
			Abort:     true,
		},
		{
			Source:    "etc/systemd/user/",
			Target:    ".config/systemd/user/",
			Operation: "REPLACE",
			Abort:     true,
		},
		{
			Source:    ".local/share/terminfo/",
			Target:    ".terminfo/",
			Operation: "REPLACE",
			Abort:     true,
		},
	}...)
	if c.IntegrateProfileD {
		c.PathRewriteRules = append(c.PathRewriteRules, tool.PathRewrite{
			Source:    "etc/profile.d/",
			Target:    ".config/profile.d/",
			Operation: "REPLACE",
			Abort:     true,
		})
	}
	if c.IntegrateEtc {
		c.PathRewriteRules = append(c.PathRewriteRules, tool.PathRewrite{
			Source:    "etc/",
			Target:    ".config/",
			Operation: "REPLACE",
			Abort:     true,
		})
	}
}

func (c *Config) String() string {
	return "Config{" + "\n" +
		"  Os: " + c.Os + ", " + "\n" +
		"  Arch: " + c.Arch + ", " + "\n" +
		"  AltArch: " + c.AltArch + ", " + "\n" +
		"  LogLevel: " + c.LogLevel + ", " + "\n" +
		"  Debug: " + strconv.FormatBool(c.Debug) + ", " + "\n" +
		"  Trace: " + strconv.FormatBool(c.Trace) + ", " + "\n" +
		"  User: " + strconv.FormatBool(c.User) + ", " + "\n" +
		"  AutoUpdate: " + strconv.FormatBool(c.AutoUpdate) + ", " + "\n" +
		"  Prefix: " + c.Prefix + ", " + "\n" +
		"  Target: " + c.Target + ", " + "\n" +
		"  CacheRoot: " + c.CacheRoot + ", " + "\n" +
		"  LibRoot: " + c.LibRoot + ", " + "\n" +
		"  ConfigRoot: " + c.ConfigRoot + ", " + "\n" +
		"  IntegrateProfileD: " + strconv.FormatBool(c.IntegrateProfileD) + ", " + "\n" +
		"  IntegrateEtc: " + strconv.FormatBool(c.IntegrateEtc) + ", " + "\n" +
		"  IntegrateAll: " + strconv.FormatBool(c.IntegrateAll) + ", " + "\n" +
		"  CacheDirectory: " + c.GetCacheDirectory() + ", " + "\n" +
		"  LibDirectory: " + c.GetLibDirectory() + ", " + "\n" +
		"  ConfigDirectory: " + c.GetConfigDirectory() + ", " + "\n" +
		"  ProfileDDirectory: " + c.GetProfileDDirectory() + ", " + "\n" +
		"  MetadataFile: " + c.GetMetadataFile() + "\n" +
		"  HooksPreInstallDirectory: " + c.GetHooksPreInstallDirectory() + ", " + "\n" +
		"  HooksPostInstallDirectory: " + c.GetHooksPostInstallDirectory() + ", " + "\n" +
		"  HooksPreUninstallDirectory: " + c.GetHooksPreUninstallDirectory() + ", " + "\n" +
		"  HooksPostUninstallDirectory: " + c.GetHooksPostUninstallDirectory() + ", " + "\n" +
		"  VerifyImageSignature: " + strconv.FormatBool(c.VerifyImageSignature) + ", " + "\n" +
		"  MetadataSources: " + fmt.Sprintf("%v", c.MetadataSources) + "\n" +
		"}"
}
