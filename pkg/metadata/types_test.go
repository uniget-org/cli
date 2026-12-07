package metadata

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/safearchive/tar"
	"github.com/klauspost/compress/zstd"

	"gitlab.com/uniget-org/cli/pkg/containers"
	"gitlab.com/uniget-org/cli/pkg/source"
	"gitlab.com/uniget-org/cli/pkg/tui"
)

type fakeDownloader struct {
	err            error
	called         bool
	src            *source.Source
	data           string
	noData         bool
	compression    containers.Compression
	compressionErr error
}

func (d *fakeDownloader) Get(src *source.Source, p tui.ProgressReader, callback func(reader io.ReadCloser) error) error {
	d.called = true
	d.src = src
	if d.err != nil {
		return d.err
	}
	if d.noData {
		return nil
	}

	return callback(io.NopCloser(strings.NewReader(d.data)))
}

func (d *fakeDownloader) GetCompression(src *source.Source) (containers.Compression, error) {
	if d.compressionErr != nil {
		return containers.CompressionNone, d.compressionErr
	}

	return d.compression, nil
}

func (d *fakeDownloader) String() string {
	return "fakeDownloader{}"
}

type fakeUnpacker struct {
	err     error
	called  bool
	payload string
}

func (u *fakeUnpacker) Unpack(reader io.ReadCloser) error {
	u.called = true
	defer func() {
		_ = reader.Close()
	}()

	data, err := io.ReadAll(reader)
	if err != nil {
		return err
	}
	u.payload = string(data)

	return u.err
}

func (u *fakeUnpacker) String() string {
	return "fakeUnpacker{}"
}

type fakeVerifier struct {
	err            error
	called         bool
	metadataSource *MetadataSource
}

func (v *fakeVerifier) Verify(metadataSource *MetadataSource) error {
	v.called = true
	v.metadataSource = metadataSource

	return v.err
}

func (v *fakeVerifier) String() string {
	return "fakeVerifier{}"
}

func TestNewMetadataSource(t *testing.T) {
	t.Run("creates source for file url", func(t *testing.T) {
		metadataSource, err := NewMetadataSource(
			"file:///tmp/metadata.tgz",
			t.TempDir(),
			nil,
			nil,
			nil,
		)
		if err != nil {
			t.Fatalf("NewMetadataSource() unexpected error: %v", err)
		}
		if metadataSource == nil {
			t.Fatal("NewMetadataSource() returned nil metadata source")
		}
		if metadataSource.Source == nil {
			t.Fatal("Source is nil")
		}
		if got, want := metadataSource.Source.URL, "file:///tmp/metadata.tgz"; got != want {
			t.Errorf("Source.URL = %q, want %q", got, want)
		}
		if metadataSource.Downloader == nil {
			t.Fatal("Downloader is nil")
		}
	})

	t.Run("unsupported scheme returns error", func(t *testing.T) {
		_, err := NewMetadataSource(
			"unsupported://metadata.tgz",
			t.TempDir(),
			nil,
			nil,
			nil,
		)
		if err == nil {
			t.Fatal("NewMetadataSource() expected error for unsupported scheme, got nil")
		}
	})
}

func TestMetadataSourceDownload(t *testing.T) {
	t.Run("successfully downloads unpacks and verifies", func(t *testing.T) {
		currentDir, err := os.Getwd()
		if err != nil {
			t.Fatalf("Getwd() unexpected error: %v", err)
		}
		t.Cleanup(func() {
			_ = os.Chdir(currentDir)
		})

		downloaderImpl := &fakeDownloader{data: "payload"}
		var downloader source.Downloader = downloaderImpl

		unpackerImpl := &fakeUnpacker{}
		var unpacker Unpacker = unpackerImpl

		verifierImpl := &fakeVerifier{}
		var verifier MetadataVerifier = verifierImpl

		directory := t.TempDir()
		metadataSource := &MetadataSource{
			Source:     &source.Source{URL: "file:///tmp/metadata.tgz"},
			Downloader: &downloader,
			Directory:  directory,
			Unpacker:   &unpacker,
			Verifier:   &verifier,
		}

		err = metadataSource.Download(tui.NewQuietProgressReader())
		if err != nil {
			t.Fatalf("Download() unexpected error: %v", err)
		}
		if !downloaderImpl.called {
			t.Fatal("expected downloader to be called")
		}
		if downloaderImpl.src != metadataSource.Source {
			t.Fatal("expected downloader to receive metadata source Source")
		}
		if !unpackerImpl.called {
			t.Fatal("expected unpacker to be called")
		}
		if got, want := unpackerImpl.payload, "payload"; got != want {
			t.Errorf("unpacker payload = %q, want %q", got, want)
		}
		if !verifierImpl.called {
			t.Fatal("expected verifier to be called")
		}
		if verifierImpl.metadataSource != metadataSource {
			t.Fatal("expected verifier to receive metadata source")
		}
		if got, want := mustGetwd(t), directory; got != want {
			t.Errorf("working directory = %q, want %q", got, want)
		}
	})

	t.Run("change directory failure returns error", func(t *testing.T) {
		downloaderImpl := &fakeDownloader{}
		var downloader source.Downloader = downloaderImpl

		unpackerImpl := &fakeUnpacker{}
		var unpacker Unpacker = unpackerImpl

		verifierImpl := &fakeVerifier{}
		var verifier MetadataVerifier = verifierImpl

		metadataSource := &MetadataSource{
			Source:     &source.Source{URL: "file:///tmp/metadata.tgz"},
			Downloader: &downloader,
			Directory:  filepath.Join(t.TempDir(), "does", "not", "exist"),
			Unpacker:   &unpacker,
			Verifier:   &verifier,
		}

		err := metadataSource.Download(tui.NewQuietProgressReader())
		if err == nil {
			t.Fatal("Download() expected error when directory does not exist, got nil")
		}
		if !strings.Contains(err.Error(), "error changing directory") {
			t.Fatalf("Download() error = %q, want changing directory error", err)
		}
		if downloaderImpl.called {
			t.Fatal("expected downloader not to be called")
		}
	})

	t.Run("downloader failure is returned", func(t *testing.T) {
		currentDir, err := os.Getwd()
		if err != nil {
			t.Fatalf("Getwd() unexpected error: %v", err)
		}
		t.Cleanup(func() {
			_ = os.Chdir(currentDir)
		})

		downloaderImpl := &fakeDownloader{err: errors.New("download failed")}
		var downloader source.Downloader = downloaderImpl

		unpackerImpl := &fakeUnpacker{}
		var unpacker Unpacker = unpackerImpl

		verifierImpl := &fakeVerifier{}
		var verifier MetadataVerifier = verifierImpl

		metadataSource := &MetadataSource{
			Source:     &source.Source{URL: "file:///tmp/metadata.tgz"},
			Downloader: &downloader,
			Directory:  t.TempDir(),
			Unpacker:   &unpacker,
			Verifier:   &verifier,
		}

		err = metadataSource.Download(tui.NewQuietProgressReader())
		if err == nil {
			t.Fatal("Download() expected downloader error, got nil")
		}
		if !strings.Contains(err.Error(), "download failed") {
			t.Fatalf("Download() error = %q, want downloader error", err)
		}
		if unpackerImpl.called {
			t.Fatal("expected unpacker not to be called")
		}
		if verifierImpl.called {
			t.Fatal("expected verifier not to be called")
		}
	})

	t.Run("no data received returns error", func(t *testing.T) {
		currentDir, err := os.Getwd()
		if err != nil {
			t.Fatalf("Getwd() unexpected error: %v", err)
		}
		t.Cleanup(func() {
			_ = os.Chdir(currentDir)
		})

		downloaderImpl := &fakeDownloader{noData: true}
		var downloader source.Downloader = downloaderImpl

		unpackerImpl := &fakeUnpacker{}
		var unpacker Unpacker = unpackerImpl

		verifierImpl := &fakeVerifier{}
		var verifier MetadataVerifier = verifierImpl

		metadataSource := &MetadataSource{
			Source:     &source.Source{URL: "file:///tmp/metadata.tar"},
			Downloader: &downloader,
			Directory:  t.TempDir(),
			Unpacker:   &unpacker,
			Verifier:   &verifier,
		}

		err = metadataSource.Download(tui.NewQuietProgressReader())
		if err == nil {
			t.Fatal("Download() expected no data error, got nil")
		}
		if !strings.Contains(err.Error(), "error downloading metadata: no data received") {
			t.Fatalf("Download() error = %q, want no data received error", err)
		}
		if unpackerImpl.called {
			t.Fatal("expected unpacker not to be called")
		}
	})

	t.Run("creates unpacker from compression when unpacker is nil", func(t *testing.T) {
		currentDir, err := os.Getwd()
		if err != nil {
			t.Fatalf("Getwd() unexpected error: %v", err)
		}
		t.Cleanup(func() {
			_ = os.Chdir(currentDir)
		})

		downloaderImpl := &fakeDownloader{data: "payload", compression: containers.CompressionNone}
		var downloader source.Downloader = downloaderImpl

		verifierImpl := &fakeVerifier{}
		var verifier MetadataVerifier = verifierImpl

		directory := t.TempDir()
		metadataSource := &MetadataSource{
			Source:     &source.Source{URL: "file:///tmp/metadata.tar"},
			Downloader: &downloader,
			Directory:  directory,
			Verifier:   &verifier,
		}

		err = metadataSource.Download(tui.NewQuietProgressReader())
		if err != nil {
			t.Fatalf("Download() unexpected error: %v", err)
		}
		if metadataSource.Unpacker == nil {
			t.Fatal("expected unpacker to be created")
		}
		if _, ok := (*metadataSource.Unpacker).(*NullUnpacker); !ok {
			t.Errorf("created unpacker = %T, want *NullUnpacker", *metadataSource.Unpacker)
		}
		if !verifierImpl.called {
			t.Fatal("expected verifier to be called")
		}
	})

	t.Run("dynamic unpacker extracts zstd tarball", func(t *testing.T) {
		currentDir, err := os.Getwd()
		if err != nil {
			t.Fatalf("Getwd() unexpected error: %v", err)
		}
		t.Cleanup(func() {
			_ = os.Chdir(currentDir)
		})

		downloaderImpl := &fakeDownloader{
			data:        string(buildZstdTar(t, "payload.txt", "zstd payload")),
			compression: containers.CompressionZstd,
		}
		var downloader source.Downloader = downloaderImpl

		verifierImpl := &fakeVerifier{}
		var verifier MetadataVerifier = verifierImpl

		directory := t.TempDir()
		metadataSource := &MetadataSource{
			Source:     &source.Source{URL: "file:///tmp/metadata.tar.zst"},
			Downloader: &downloader,
			Directory:  directory,
			Verifier:   &verifier,
		}

		err = metadataSource.Download(tui.NewQuietProgressReader())
		if err != nil {
			t.Fatalf("Download() unexpected error: %v", err)
		}
		if _, ok := (*metadataSource.Unpacker).(*TarZstdUnpacker); !ok {
			t.Errorf("created unpacker = %T, want *TarZstdUnpacker", *metadataSource.Unpacker)
		}
		content, err := os.ReadFile(filepath.Join(directory, "payload.txt")) // #nosec G304 - This is a test
		if err != nil {
			t.Fatalf("expected extracted payload.txt to exist: %v", err)
		}
		if string(content) != "zstd payload" {
			t.Errorf("payload.txt = %q, want %q", string(content), "zstd payload")
		}
	})

	t.Run("GetCompression failure is returned", func(t *testing.T) {
		currentDir, err := os.Getwd()
		if err != nil {
			t.Fatalf("Getwd() unexpected error: %v", err)
		}
		t.Cleanup(func() {
			_ = os.Chdir(currentDir)
		})

		downloaderImpl := &fakeDownloader{data: "payload", compressionErr: errors.New("compression failed")}
		var downloader source.Downloader = downloaderImpl

		verifierImpl := &fakeVerifier{}
		var verifier MetadataVerifier = verifierImpl

		metadataSource := &MetadataSource{
			Source:     &source.Source{URL: "file:///tmp/metadata.tar"},
			Downloader: &downloader,
			Directory:  t.TempDir(),
			Verifier:   &verifier,
		}

		err = metadataSource.Download(tui.NewQuietProgressReader())
		if err == nil {
			t.Fatal("Download() expected GetCompression error, got nil")
		}
		if !strings.Contains(err.Error(), "error getting compression: compression failed") {
			t.Fatalf("Download() error = %q, want wrapped GetCompression error", err)
		}
		if metadataSource.Unpacker != nil {
			t.Fatal("expected unpacker not to be created")
		}
		if verifierImpl.called {
			t.Fatal("expected verifier not to be called")
		}
	})

	t.Run("unsupported compression returns error", func(t *testing.T) {
		currentDir, err := os.Getwd()
		if err != nil {
			t.Fatalf("Getwd() unexpected error: %v", err)
		}
		t.Cleanup(func() {
			_ = os.Chdir(currentDir)
		})

		downloaderImpl := &fakeDownloader{data: "payload", compression: containers.Compression(42)}
		var downloader source.Downloader = downloaderImpl

		verifierImpl := &fakeVerifier{}
		var verifier MetadataVerifier = verifierImpl

		metadataSource := &MetadataSource{
			Source:     &source.Source{URL: "file:///tmp/metadata.tar"},
			Downloader: &downloader,
			Directory:  t.TempDir(),
			Verifier:   &verifier,
		}

		err = metadataSource.Download(tui.NewQuietProgressReader())
		if err == nil {
			t.Fatal("Download() expected unsupported compression error, got nil")
		}
		if !strings.Contains(err.Error(), "error creating unpacker: unsupported compression type") {
			t.Fatalf("Download() error = %q, want unsupported compression error", err)
		}
		if verifierImpl.called {
			t.Fatal("expected verifier not to be called")
		}
	})

	t.Run("unpacker failure is returned", func(t *testing.T) {
		currentDir, err := os.Getwd()
		if err != nil {
			t.Fatalf("Getwd() unexpected error: %v", err)
		}
		t.Cleanup(func() {
			_ = os.Chdir(currentDir)
		})

		downloaderImpl := &fakeDownloader{data: "payload"}
		var downloader source.Downloader = downloaderImpl

		unpackerImpl := &fakeUnpacker{err: errors.New("unpack failed")}
		var unpacker Unpacker = unpackerImpl

		verifierImpl := &fakeVerifier{}
		var verifier MetadataVerifier = verifierImpl

		metadataSource := &MetadataSource{
			Source:     &source.Source{URL: "file:///tmp/metadata.tar"},
			Downloader: &downloader,
			Directory:  t.TempDir(),
			Unpacker:   &unpacker,
			Verifier:   &verifier,
		}

		err = metadataSource.Download(tui.NewQuietProgressReader())
		if err == nil {
			t.Fatal("Download() expected unpacker error, got nil")
		}
		if !strings.Contains(err.Error(), "error unpacking metadata: unpack failed") {
			t.Fatalf("Download() error = %q, want wrapped unpacker error", err)
		}
		if verifierImpl.called {
			t.Fatal("expected verifier not to be called")
		}
	})

	t.Run("verifier failure is wrapped", func(t *testing.T) {
		currentDir, err := os.Getwd()
		if err != nil {
			t.Fatalf("Getwd() unexpected error: %v", err)
		}
		t.Cleanup(func() {
			_ = os.Chdir(currentDir)
		})

		downloaderImpl := &fakeDownloader{data: "payload"}
		var downloader source.Downloader = downloaderImpl

		unpackerImpl := &fakeUnpacker{}
		var unpacker Unpacker = unpackerImpl

		verifierImpl := &fakeVerifier{err: errors.New("verify failed")}
		var verifier MetadataVerifier = verifierImpl

		metadataSource := &MetadataSource{
			Source:     &source.Source{URL: "file:///tmp/metadata.tgz"},
			Downloader: &downloader,
			Directory:  t.TempDir(),
			Unpacker:   &unpacker,
			Verifier:   &verifier,
		}

		err = metadataSource.Download(tui.NewQuietProgressReader())
		if err == nil {
			t.Fatal("Download() expected verifier error, got nil")
		}
		if !strings.Contains(err.Error(), "error verifying metadata: verify failed") {
			t.Fatalf("Download() error = %q, want wrapped verifier error", err)
		}
		if !unpackerImpl.called {
			t.Fatal("expected unpacker to be called before verifier error")
		}
	})
}

func mustGetwd(t *testing.T) string {
	t.Helper()

	directory, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd() unexpected error: %v", err)
	}

	return directory
}

func buildZstdTar(t *testing.T, name string, content string) []byte {
	t.Helper()

	tarBuf := &bytes.Buffer{}
	tarWriter := tar.NewWriter(tarBuf)
	header := &tar.Header{
		Name:     name,
		Typeflag: tar.TypeReg,
		Mode:     0o644,
		Size:     int64(len(content)),
	}
	if err := tarWriter.WriteHeader(header); err != nil {
		t.Fatalf("failed to write tar header: %v", err)
	}
	if _, err := tarWriter.Write([]byte(content)); err != nil {
		t.Fatalf("failed to write tar content: %v", err)
	}
	if err := tarWriter.Close(); err != nil {
		t.Fatalf("failed to close tar writer: %v", err)
	}

	zstdBuf := &bytes.Buffer{}
	zstdWriter, err := zstd.NewWriter(zstdBuf)
	if err != nil {
		t.Fatalf("failed to create zstd writer: %v", err)
	}
	if _, err := zstdWriter.Write(tarBuf.Bytes()); err != nil {
		t.Fatalf("failed to write zstd content: %v", err)
	}
	if err := zstdWriter.Close(); err != nil {
		t.Fatalf("failed to close zstd writer: %v", err)
	}

	return zstdBuf.Bytes()
}
