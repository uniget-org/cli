package source

import (
	"fmt"
	"io"
	"strings"

	"gitlab.com/uniget-org/cli/pkg/containers"
	"gitlab.com/uniget-org/cli/pkg/tui"
)

type Source struct {
	URL string
}

func NewBackendFromScheme(url *Source) (Downloader, error) {
	if IsFileRef(url) {
		return NewFileDownloader(), nil

	} else if IsWebRef(url) {
		return NewWebDownloader(), nil

	} else if IsOciRef(url) {
		return NewOciDownloader(), nil
	}

	return nil, fmt.Errorf("unsupported scheme for url: %s", url.URL)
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
	Get(source *Source, p tui.ProgressReader, callback func(reader io.ReadCloser) error) error
	GetCompression(source *Source) (containers.Compression, error)
	String() string
}
