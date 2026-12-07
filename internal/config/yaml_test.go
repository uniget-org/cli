package config

import (
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

func TestConfigUnmarshalYAMLKeepsDefaults(t *testing.T) {
	clearConfigEnv(t)

	yamlConfig, err := NewDefaultConfig()
	if err != nil {
		t.Fatalf("expected NewDefaultConfig to succeed, got %s", err)
	}
	data := "prefix: /tmp/uniget-test\nlog_level: debug\n"

	if err := yaml.Unmarshal([]byte(data), yamlConfig); err != nil {
		t.Fatalf("expected unmarshal to succeed, got %s", err)
	}
	if yamlConfig.Prefix != "/tmp/uniget-test" {
		t.Errorf("expected Prefix to be /tmp/uniget-test, got %s", yamlConfig.Prefix)
	}
	if yamlConfig.LogLevel != "debug" {
		t.Errorf("expected LogLevel to be debug, got %s", yamlConfig.LogLevel)
	}
	if len(yamlConfig.MetadataSources) != 1 {
		t.Fatalf("expected default metadata source to be kept, got %d sources", len(yamlConfig.MetadataSources))
	}
	if yamlConfig.MetadataSources["uniget"].Downloader == nil {
		t.Errorf("expected default metadata source to keep downloader")
	}
	if yamlConfig.MetadataSources["uniget"].Verifier == nil {
		t.Errorf("expected default metadata source to keep verifier")
	}
}

func TestConfigUnmarshalYAMLRebuildsMetadataSource(t *testing.T) {
	clearConfigEnv(t)

	yamlConfig, err := NewDefaultConfig()
	if err != nil {
		t.Fatalf("expected NewDefaultConfig to succeed, got %s", err)
	}
	data := `
metadata:
  uniget:
    url: oci://ghcr.io/uniget-org/tools/metadata:main
    unpacker: tar.gz
    verifier:
      type: sigstore
`

	if err := yaml.Unmarshal([]byte(data), yamlConfig); err != nil {
		t.Fatalf("expected unmarshal to succeed, got %s", err)
	}

	metadataSource := yamlConfig.MetadataSources["uniget"]
	if metadataSource == nil {
		t.Fatal("expected metadata source uniget to exist")
	}
	if metadataSource.Downloader == nil {
		t.Errorf("expected downloader to be rebuilt from url scheme")
	}
	if metadataSource.Unpacker == nil {
		t.Errorf("expected unpacker to be created")
	}
	if _, ok := metadataSource.Files["metadata.json.sigstore.json"]; !ok {
		t.Errorf("expected signature file to be added for sigstore verifier")
	}
}

func TestConfigUnmarshalYAMLErrors(t *testing.T) {
	clearConfigEnv(t)

	tests := []struct {
		name     string
		data     string
		expected string
	}{
		{
			name:     "missing url",
			data:     "metadata:\n  custom:\n    unpacker: none\n",
			expected: "requires url",
		},
		{
			name:     "unknown unpacker",
			data:     "metadata:\n  custom:\n    url: file:///tmp/metadata.json\n    unpacker: bogus\n",
			expected: "unknown unpacker",
		},
		{
			name:     "unknown verifier",
			data:     "metadata:\n  custom:\n    url: file:///tmp/metadata.json\n    verifier:\n      type: bogus\n",
			expected: "unknown verifier type",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			yamlConfig, err := NewDefaultConfig()
			if err != nil {
				t.Fatalf("expected NewDefaultConfig to succeed, got %s", err)
			}
			err = yaml.Unmarshal([]byte(test.data), yamlConfig)
			if err == nil {
				t.Fatalf("expected unmarshal to fail")
			}
			if !strings.Contains(err.Error(), test.expected) {
				t.Errorf("expected error to contain %s, got %s", test.expected, err.Error())
			}
		})
	}
}
