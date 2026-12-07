package metadata

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gitlab.com/uniget-org/cli/pkg/containers"
)

func TestNewTarGzUnpacker(t *testing.T) {
	unpacker := NewTarGzUnpacker()
	if unpacker == nil {
		t.Fatal("NewTarGzUnpacker() returned nil interface")
	}

	if _, ok := unpacker.(*TarGzUnpacker); !ok {
		t.Fatalf("NewTarGzUnpacker() returned %T, want *TarGzUnpacker", unpacker)
	}
}

func TestNewUnpackerFromCompression(t *testing.T) {
	tests := []struct {
		name        string
		compression containers.Compression
		want        any
		wantErr     bool
		wantErrPart string
	}{
		{name: "gzip", compression: containers.CompressionGzip, want: &TarGzUnpacker{}},
		{name: "zstd", compression: containers.CompressionZstd, want: &TarZstdUnpacker{}},
		{name: "none", compression: containers.CompressionNone, want: &NullUnpacker{}},
		{name: "unsupported", compression: containers.Compression(42), wantErr: true, wantErrPart: "unsupported compression type"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			unpacker, err := NewUnpackerFromCompression(tt.compression)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("NewUnpackerFromCompression(%s) expected error, got nil", tt.compression)
				}
				if !strings.Contains(err.Error(), tt.wantErrPart) {
					t.Errorf("NewUnpackerFromCompression(%s) error = %q, want it to contain %q", tt.compression, err.Error(), tt.wantErrPart)
				}

				return
			}
			if err != nil {
				t.Fatalf("NewUnpackerFromCompression(%s) unexpected error: %v", tt.compression, err)
			}
			if unpacker == nil {
				t.Fatalf("NewUnpackerFromCompression(%s) returned nil unpacker", tt.compression)
			}
			switch tt.want.(type) {
			case *TarGzUnpacker:
				if _, ok := unpacker.(*TarGzUnpacker); !ok {
					t.Errorf("NewUnpackerFromCompression(%s) returned %T, want *TarGzUnpacker", tt.compression, unpacker)
				}
			case *TarZstdUnpacker:
				if _, ok := unpacker.(*TarZstdUnpacker); !ok {
					t.Errorf("NewUnpackerFromCompression(%s) returned %T, want *TarZstdUnpacker", tt.compression, unpacker)
				}
			case *NullUnpacker:
				if _, ok := unpacker.(*NullUnpacker); !ok {
					t.Errorf("NewUnpackerFromCompression(%s) returned %T, want *NullUnpacker", tt.compression, unpacker)
				}
			}
		})
	}
}

func TestTarZstdUnpackerUnpack(t *testing.T) {
	t.Run("extracts zstd tarball", func(t *testing.T) {
		currentDir, err := os.Getwd()
		if err != nil {
			t.Fatalf("Getwd() unexpected error: %v", err)
		}
		t.Cleanup(func() {
			_ = os.Chdir(currentDir)
		})

		directory := t.TempDir()
		if err := os.Chdir(directory); err != nil {
			t.Fatalf("Chdir() unexpected error: %v", err)
		}

		unpacker := TarZstdUnpacker{}
		data := buildZstdTar(t, "dir/nested.txt", "zstd payload")

		err = unpacker.Unpack(io.NopCloser(strings.NewReader(string(data))))
		if err != nil {
			t.Fatalf("Unpack() unexpected error: %v", err)
		}
		content, err := os.ReadFile(filepath.Join(directory, "dir", "nested.txt")) // #nosec G304 - This is a test
		if err != nil {
			t.Fatalf("expected extracted nested.txt to exist: %v", err)
		}
		if string(content) != "zstd payload" {
			t.Errorf("nested.txt = %q, want %q", string(content), "zstd payload")
		}
	})

	t.Run("returns error for a non-zstd stream", func(t *testing.T) {
		unpacker := TarZstdUnpacker{}

		err := unpacker.Unpack(io.NopCloser(strings.NewReader("not-a-real-tarball")))
		if err == nil {
			t.Fatal("Unpack() expected error for non-zstd stream, got nil")
		}
		if !strings.Contains(err.Error(), "error unzstding") {
			t.Errorf("Unpack() error = %q, want it to contain %q", err.Error(), "error unzstding")
		}
	})
}

func TestNullUnpackerUnpack(t *testing.T) {
	unpacker := NullUnpacker{}

	err := unpacker.Unpack(io.NopCloser(strings.NewReader("payload")))
	if err != nil {
		t.Fatalf("Unpack() unexpected error: %v", err)
	}
}

func TestTarGzUnpackerUnpack(t *testing.T) {
	t.Run("returns error for a non-gzip stream", func(t *testing.T) {
		unpacker := TarGzUnpacker{}

		err := unpacker.Unpack(io.NopCloser(strings.NewReader("not-a-real-tarball")))
		if err == nil {
			t.Fatal("Unpack() expected error for non-gzip stream, got nil")
		}
	})
}
