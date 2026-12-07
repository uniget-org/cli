package source

import (
	"io"
	"testing"

	"gitlab.com/uniget-org/cli/pkg/containers"
	"gitlab.com/uniget-org/cli/pkg/tui"
)

func TestIsOciRef(t *testing.T) {
	tests := []struct {
		name string
		url  string
		want bool
	}{
		{name: "oci scheme", url: "oci://example.com/foo:tag", want: true},
		{name: "http", url: "http://example.com/foo", want: false},
		{name: "file", url: "file:///tmp/foo", want: false},
		{name: "no scheme", url: "example.com/foo:tag", want: false},
		{name: "empty", url: "", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsOciRef(&Source{URL: tt.url}); got != tt.want {
				t.Errorf("IsOciRef(%q) = %v, want %v", tt.url, got, tt.want)
			}
		})
	}
}

func TestNewOciDownloader(t *testing.T) {
	d := NewOciDownloader()
	if d == nil {
		t.Fatal("NewOciDownloader() returned nil")
	}
}

func TestOciBackend_GetCompression(t *testing.T) {
	t.Run("zero value backend reports none", func(t *testing.T) {
		d := NewOciDownloader()

		compression, err := d.GetCompression(&Source{URL: "oci://example.com/foo:tag"})
		if err != nil {
			t.Fatalf("GetCompression() unexpected error: %v", err)
		}
		if compression != containers.CompressionNone {
			t.Errorf("GetCompression() = %s, want %s", compression, containers.CompressionNone)
		}
	})

	t.Run("returns compression detected during GetFromRegistry", func(t *testing.T) {
		d := NewOciDownloader()
		d.Compression = containers.CompressionZstd

		compression, err := d.GetCompression(&Source{URL: "oci://example.com/foo:tag"})
		if err != nil {
			t.Fatalf("GetCompression() unexpected error: %v", err)
		}
		if compression != containers.CompressionZstd {
			t.Errorf("GetCompression() = %s, want %s", compression, containers.CompressionZstd)
		}
	})
}

func TestOciBackend_Get(t *testing.T) {
	// A wrong-but-valid-scheme ref exercises the full registry path without
	// network: regclient fails creating the reference first.
	d := NewOciDownloader()

	// An uppercase letter in the repository segment is rejected by regclient.
	err := d.Get(&Source{URL: "oci://example.com/BAD:tag"}, tui.NewQuietProgressReader(), func(reader io.ReadCloser) error { return nil })
	if err == nil {
		t.Fatal("Get() expected error for invalid ref, got nil")
	}
}

func TestOciBackend_GetFromRegistry_InvalidRef(t *testing.T) {
	d := NewOciDownloader()

	// An uppercase letter in the repository segment is rejected by regclient.
	err := d.GetFromRegistry(&Source{URL: "oci://example.com/BAD:tag"}, tui.NewQuietProgressReader(), func(reader io.ReadCloser) error { return nil })
	if err == nil {
		t.Fatal("GetFromRegistry() expected error for invalid ref, got nil")
	}
}

func TestOciBackend_GetFromRegistry_Success(t *testing.T) {
	d := NewOciDownloader()

	err := d.Get(&Source{URL: "oci://ghcr.io/uniget-org/tools/metadata:main"}, tui.NewQuietProgressReader(), func(reader io.ReadCloser) error {
		size, err := io.Copy(io.Discard, reader)
		if err != nil {
			t.Fatalf("failed to read layer: %s", err)
		}
		if size == 0 {
			t.Errorf("expected layer to be non-empty")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}
