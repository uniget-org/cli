package tool

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	rref "github.com/regclient/regclient/types/ref"

	"gitlab.com/uniget-org/cli/pkg/containers"
	"gitlab.com/uniget-org/cli/pkg/logging"
	"gitlab.com/uniget-org/cli/pkg/source"
	"gitlab.com/uniget-org/cli/pkg/tui"
)

func NewDownloaderFromScheme(url string) (Downloader, error) {
	sourceStruct := &source.Source{
		URL: url,
	}

	if source.IsFileRef(sourceStruct) {
		return NewFileDownloader(), nil

	} else if source.IsWebRef(sourceStruct) {
		return NewWebDownloader(), nil

	} else if source.IsOciRef(sourceStruct) {
		return NewOciDownloader(), nil
	}

	return nil, fmt.Errorf("unsupported scheme for url: %s", url)
}

func GetCompressionFromFilename(filename string) (containers.Compression, error) {
	switch {
	case strings.HasSuffix(filename, ".tar.gz"):
		return containers.CompressionGzip, nil
	case strings.HasSuffix(filename, ".tar.zst"):
		return containers.CompressionZstd, nil
	case strings.HasSuffix(filename, ".tar"):
		return containers.CompressionNone, nil
	default:
		return containers.CompressionNone, fmt.Errorf("unsupported file extension for %s", filename)
	}
}

type Downloader interface {
	Get(url string, p tui.ProgressReader, callback func(reader io.ReadCloser) error) error
	String() string
}

// FILE

type FileBackend struct {
}

func NewFileDownloader() *FileBackend {
	return &FileBackend{}
}

func IsFileRef(url string) bool {
	return strings.HasPrefix(url, "file://")
}

func (d *FileBackend) Get(url string, p tui.ProgressReader, callback func(reader io.ReadCloser) error) (err error) {
	f, err := os.Open(strings.TrimPrefix(url, "file://"))
	if err != nil {
		return fmt.Errorf("failed to open file %s: %s", url, err)
	}
	//nolint:errcheck
	defer f.Close()

	return callback(f)
}

func (d *FileBackend) String() string {
	return "FileBackend{}"
}

// WEB

type WebBackend struct {
}

func NewWebDownloader() *WebBackend {
	return &WebBackend{}
}

func IsWebRef(url string) bool {
	return strings.HasPrefix(url, "http://") || strings.HasPrefix(url, "https://")
}

func (d *WebBackend) Get(url string, p tui.ProgressReader, callback func(reader io.ReadCloser) error) (err error) {
	resp, err := http.Get(url) // #nosec G107 -- URL is configurable by the user
	if err != nil {
		return fmt.Errorf("failed to get %s: %w", url, err)
	}
	//nolint:errcheck
	defer resp.Body.Close()

	return callback(resp.Body)
}

func (d *WebBackend) String() string {
	return "WebBackend{}"
}

// OCI

type OciBackend struct {
	Compression containers.Compression
}

func NewOciDownloader() *OciBackend {
	return &OciBackend{}
}

func IsOciRef(url string) bool {
	return strings.HasPrefix(url, "oci://")
}

func (d *OciBackend) Get(url string, p tui.ProgressReader, callback func(reader io.ReadCloser) error) error {
	return d.GetFromRegistry(url, p, callback)
}

func (d *OciBackend) GetFromRegistry(url string, p tui.ProgressReader, callback func(reader io.ReadCloser) error) error {
	ctx := context.Background()

	ref := strings.TrimPrefix(url, "oci://")
	r, err := rref.New(ref)
	if err != nil {
		return fmt.Errorf("failed to create reference for %s: %w", ref, err)
	}

	rc := containers.GetRegclient()
	//nolint:errcheck
	defer rc.Close(ctx, r)

	logging.Debugf("Pulling %s", r)
	err = containers.GetFirstLayerFromRegistry(ctx, rc, r, p, func(reader io.ReadCloser) error {
		err := callback(reader)
		if err != nil {
			return fmt.Errorf("failed to execute callback: %w", err)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("failed to get layer for ref %s: %w", ref, err)
	}

	return nil
}

func (d *OciBackend) String() string {
	return "OciBackend{}"
}
