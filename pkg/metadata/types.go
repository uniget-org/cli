package metadata

import (
	"fmt"
	"io"
	"os"

	"gitlab.com/uniget-org/cli/internal/constants"
	"gitlab.com/uniget-org/cli/pkg/logging"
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
	Content    tool.Tools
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
	logging.Debugf("Change to target directory: %s", m.Directory)
	err := os.Chdir(m.Directory)
	if err != nil {
		return fmt.Errorf("error changing directory to %s: %s", m.Directory, err)
	}

	var sourceReader io.ReadCloser
	logging.Debugf("Starting download of metadata from URL: %s", m.Source.URL)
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
		logging.Debugf("No unpacker provided, determining compression for dynamic unpacker")
		compression, err := (*m.Downloader).GetCompression(m.Source)
		if err != nil {
			return fmt.Errorf("error getting compression: %s", err)
		}
		logging.Debugf("Determined compression: %s", compression)
		dynamicUnpacker, err := NewUnpackerFromCompression(compression)
		if err != nil {
			return fmt.Errorf("error creating unpacker: %s", err)
		}
		m.Unpacker = &dynamicUnpacker
		logging.Debugf("Created dynamic unpacker: %v", dynamicUnpacker)
	}

	logging.Debugf("Starting unpacking of metadata")
	err = (*m.Unpacker).Unpack(sourceReader)
	if err != nil {
		return fmt.Errorf("error unpacking metadata: %s", err)
	}

	if m.Verifier != nil {
		logging.Debugf("Starting verification of metadata")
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
	downloader := "<nil>"
	if m.Downloader != nil {
		downloader = (*m.Downloader).String()
	}
	verifier := "<nil>"
	if m.Verifier != nil {
		verifier = (*m.Verifier).String()
	}
	return fmt.Sprintf("MetadataSource{Source: %v, Downloader: %s, Directory: %s, Files: %v, Verifier: %s}", m.Source, downloader, m.Directory, m.Files, verifier)
}
