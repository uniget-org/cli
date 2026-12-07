package source

import (
	"fmt"
	"io"
	"os"
	"strings"

	"gitlab.com/uniget-org/cli/pkg/containers"
	"gitlab.com/uniget-org/cli/pkg/tui"
)

type FileBackend struct {
}

func NewFileDownloader() *FileBackend {
	return &FileBackend{}
}

func IsFileRef(source *Source) bool {
	return strings.HasPrefix(source.URL, "file://")
}

func (d *FileBackend) Get(source *Source, p tui.ProgressReader, callback func(reader io.ReadCloser) error) (err error) {
	f, err := os.Open(strings.TrimPrefix(source.URL, "file://"))
	if err != nil {
		return fmt.Errorf("failed to open file %s: %s", source.URL, err)
	}
	//nolint:errcheck
	defer f.Close()

	return callback(f)
}

func (d *FileBackend) GetCompression(source *Source) (containers.Compression, error) {
	compression, err := GetCompressionFromFilename(source.URL)
	if err != nil {
		return containers.CompressionNone, fmt.Errorf("error getting compression from filename: %w", err)
	}

	return compression, nil
}

func (d *FileBackend) String() string {
	return "FileBackend{}"
}
