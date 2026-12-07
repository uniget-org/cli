package source

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gitlab.com/uniget-org/cli/pkg/containers"
	"gitlab.com/uniget-org/cli/pkg/tui"
)

func TestIsFileRef(t *testing.T) {
	tests := []struct {
		name string
		url  string
		want bool
	}{
		{name: "file scheme", url: "file:///tmp/foo", want: true},
		{name: "http", url: "http://example.com/foo", want: false},
		{name: "oci", url: "oci://example.com/foo:tag", want: false},
		{name: "plain path", url: "/tmp/foo", want: false},
		{name: "empty", url: "", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsFileRef(&Source{URL: tt.url}); got != tt.want {
				t.Errorf("IsFileRef(%q) = %v, want %v", tt.url, got, tt.want)
			}
		})
	}
}

func TestNewFileDownloader(t *testing.T) {
	d := NewFileDownloader()
	if d == nil {
		t.Fatal("NewFileDownloader() returned nil")
	}
}

func TestFileBackend_GetCompression(t *testing.T) {
	tests := []struct {
		name        string
		url         string
		want        containers.Compression
		wantErr     bool
		wantErrPart string
	}{
		{name: "tar.gz", url: "file:///tmp/metadata.tar.gz", want: containers.CompressionGzip},
		{name: "tar.zst", url: "file:///tmp/metadata.tar.zst", want: containers.CompressionZstd},
		{name: "tar", url: "file:///tmp/metadata.tar", want: containers.CompressionNone},
		{name: "unsupported extension", url: "file:///tmp/metadata.tgz", wantErr: true, wantErrPart: "error getting compression from filename"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := NewFileDownloader()

			compression, err := d.GetCompression(&Source{URL: tt.url})
			if tt.wantErr {
				if err == nil {
					t.Fatalf("GetCompression(%q) expected error, got nil", tt.url)
				}
				if !strings.Contains(err.Error(), tt.wantErrPart) {
					t.Errorf("GetCompression(%q) error = %q, want it to contain %q", tt.url, err.Error(), tt.wantErrPart)
				}

				return
			}
			if err != nil {
				t.Fatalf("GetCompression(%q) unexpected error: %v", tt.url, err)
			}
			if compression != tt.want {
				t.Errorf("GetCompression(%q) = %s, want %s", tt.url, compression, tt.want)
			}
		})
	}
}

func TestFileBackend_Get(t *testing.T) {
	t.Run("reads file contents via callback", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "payload.txt")
		payload := []byte("hello world")
		if err := os.WriteFile(path, payload, 0o600); err != nil {
			t.Fatalf("setup: WriteFile: %v", err)
		}

		d := NewFileDownloader()

		var got []byte
		err := d.Get(&Source{URL: "file://" + path}, tui.NewQuietProgressReader(), func(reader io.ReadCloser) error {
			b, err := io.ReadAll(reader)
			if err != nil {
				return err
			}
			got = b
			return nil
		})
		if err != nil {
			t.Fatalf("Get() unexpected error: %v", err)
		}
		if !bytes.Equal(got, payload) {
			t.Errorf("callback contents = %q, want %q", got, payload)
		}
	})

	t.Run("missing file returns error", func(t *testing.T) {
		dir := t.TempDir()
		missing := filepath.Join(dir, "does-not-exist")

		d := NewFileDownloader()

		called := false
		err := d.Get(&Source{URL: "file://" + missing}, tui.NewQuietProgressReader(), func(reader io.ReadCloser) error {
			called = true
			return nil
		})
		if err == nil {
			t.Fatal("Get() expected error for missing file, got nil")
		}
		if called {
			t.Error("callback should not be invoked when file cannot be opened")
		}
	})

	t.Run("propagates callback error", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "payload.txt")
		if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
			t.Fatalf("setup: WriteFile: %v", err)
		}

		d := NewFileDownloader()

		want := errors.New("callback failed")
		err := d.Get(&Source{URL: "file://" + path}, tui.NewQuietProgressReader(), func(reader io.ReadCloser) error {
			return want
		})
		if !errors.Is(err, want) {
			t.Errorf("Get() error = %v, want %v", err, want)
		}
	})
}
