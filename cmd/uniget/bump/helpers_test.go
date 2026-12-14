package bump

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"gitlab.com/uniget-org/cli/internal/config"
	"gitlab.com/uniget-org/cli/internal/constants"
)

// testMetadata mirrors the fixture from the main package tests. The bump
// fixtures only reference images which are not managed by uniget, so the
// metadata is loaded but never consulted.
const testMetadata = `{
	"revision": "test-revision",
	"tools": [
		{
			"name": "jq",
			"version": "1.7.1",
			"binary": "jq",
			"description": "A lightweight and flexible command-line JSON processor",
			"tags": ["utility", "json"],
			"runtime_dependencies": ["baselayout"],
			"messages": {
				"internals": "Internals message for {{ .Name }}",
				"usage": "Usage message for {{ .Name }}",
				"update": "Update message for {{ .Name }}"
			}
		},
		{
			"name": "baselayout",
			"version": "3.5.1",
			"binary": "false",
			"description": "baselayout for testing"
		}
	]
}`

// testRootCmd hosts the bump commands for the tests. InitBumpCmd registers
// flags on package level command variables and must run exactly once, which
// TestMain guarantees.
var testRootCmd *cobra.Command

func TestMain(m *testing.M) {
	var err error
	configuration, err = config.NewDefaultConfig()
	if err != nil {
		panic(err)
	}

	testRootCmd = &cobra.Command{
		Use: constants.ProjectName,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			// Mirrors the root command of the main package which applies the
			// global configuration before any command runs.
			configuration.SetGlobalConfig()
			return nil
		},
	}
	testRootCmd.AddGroup(&cobra.Group{
		ID:    "helper",
		Title: "Helper commands",
	})
	InitBumpCmd(configuration, testRootCmd)

	os.Exit(m.Run())
}

type cobraTestOpts struct {
	stdin io.Reader
}

func runCobraTest(t *testing.T, opts *cobraTestOpts, args ...string) (string, error) {
	t.Helper()

	buf := new(bytes.Buffer)
	if opts != nil && opts.stdin != nil {
		testRootCmd.SetIn(opts.stdin)
	}
	testRootCmd.SetOut(buf)
	testRootCmd.SetErr(buf)
	testRootCmd.SetArgs(args)

	err := testRootCmd.Execute()
	return strings.TrimSpace(buf.String()), err
}

// seedMetadata points the configuration to a temporary prefix containing a
// metadata file for the test fixture. Loading it does not require network
// access because UNIGET_IGNORE_METADATA_SIGNATURE bypasses signature
// verification and the file existing bypasses the download.
func seedMetadata(t *testing.T) {
	t.Helper()
	t.Setenv("UNIGET_USER", "false")

	prefix := t.TempDir()
	t.Setenv("UNIGET_PREFIX", prefix)
	t.Setenv("UNIGET_IGNORE_METADATA_SIGNATURE", "1")

	metadataFile := filepath.Join(prefix, "var", "cache", "uniget", constants.MetadataFileName)
	if err := os.MkdirAll(filepath.Dir(metadataFile), 0o750); err != nil {
		t.Fatalf("failed to create metadata directory: %v", err)
	}
	if err := os.WriteFile(metadataFile, []byte(testMetadata), 0o600); err != nil {
		t.Fatalf("failed to write metadata file: %v", err)
	}

	newConfiguration, err := config.NewDefaultConfig()
	if err != nil {
		t.Fatalf("expected NewDefaultConfig to succeed, got %s", err)
	}
	configuration = newConfiguration
}
