package metadata

import (
	"fmt"
	"io"
	"os"

	"gitlab.com/uniget-org/cli/internal/constants"
	"gitlab.com/uniget-org/cli/pkg/source"
	"gitlab.com/uniget-org/cli/pkg/tool"
	"gitlab.com/uniget-org/cli/pkg/tui"
)

type MetadataSource struct {
	Source     *source.Source
	Downloader *source.Downloader
	Unpacker   *Unpacker
	Directory  string
	Files      map[string]string
	Verifier   *MetadataVerifier
}

func NewMetadataSource(
	url string,
	directory string,
	unpacker *Unpacker,
	files map[string]string,
	verifier *MetadataVerifier,
) (*MetadataSource, error) {
	metadataSource := &source.Source{
		URL: url,
	}
	downloader, err := source.NewBackendFromScheme(metadataSource)
	if err != nil {
		return nil, err
	}

	return &MetadataSource{
		Source:     metadataSource,
		Downloader: &downloader,
		Directory:  directory,
		Unpacker:   unpacker,
		Files:      files,
		Verifier:   verifier,
	}, nil
}

func (m *MetadataSource) Download(p tui.ProgressReader) error {
	err := os.Chdir(m.Directory)
	if err != nil {
		return fmt.Errorf("error changing directory to %s: %s", m.Directory, err)
	}

	var sourceReader io.ReadCloser
	err = (*m.Downloader).Get(m.Source, p, func(reader io.ReadCloser) error {
		sourceReader = reader
		return nil
	})
	if err != nil {
		return fmt.Errorf("error downloading metadata: %s", err)
	}
	if sourceReader == nil {
		return fmt.Errorf("error downloading metadata: no data received")
	}

	if m.Unpacker == nil {
		compression, err := (*m.Downloader).GetCompression(m.Source)
		if err != nil {
			return fmt.Errorf("error getting compression: %s", err)
		}
		dynamicUnpacker, err := NewUnpackerFromCompression(compression)
		if err != nil {
			return fmt.Errorf("error creating unpacker: %s", err)
		}
		m.Unpacker = &dynamicUnpacker
	}
	err = (*m.Unpacker).Unpack(sourceReader)
	if err != nil {
		return fmt.Errorf("error unpacking metadata: %s", err)
	}

	if m.Verifier != nil {
		err = (*m.Verifier).Verify(m)
		if err != nil {
			return fmt.Errorf("error verifying metadata: %s", err)
		}
	}

	return nil
}

func (m *MetadataSource) Load() (*tool.Tools, error) {
	tools, err := tool.LoadFromFile(m.Files[constants.MetadataFileName])
	if err != nil {
		return nil, fmt.Errorf("error loading tools from %s: %s", constants.MetadataFileName, err)
	}

	return tools, nil
}
func (m *MetadataSource) String() string {
	return fmt.Sprintf("MetadataSource{Source: %v, Downloader: %s, Directory: %s, Files: %v, Verifier: %s}", m.Source, (*m.Downloader).String(), m.Directory, m.Files, (*m.Verifier).String())
}
