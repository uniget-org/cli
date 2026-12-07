package metadata

import (
	"fmt"
	"io"

	"github.com/google/safearchive/tar"
	"gitlab.com/uniget-org/cli/pkg/archive"
	"gitlab.com/uniget-org/cli/pkg/containers"
)

type Unpacker interface {
	Unpack(reader io.ReadCloser) error
	String() string
}

func NewUnpackerFromCompression(compression containers.Compression) (Unpacker, error) {
	switch compression {
	case containers.CompressionGzip:
		return NewTarGzUnpacker(), nil
	case containers.CompressionZstd:
		return NewTarZstdUnpacker(), nil
	case containers.CompressionNone:
		return NewNullUnpacker(), nil
	default:
		return nil, fmt.Errorf("unsupported compression type: %s", compression)
	}
}

type TarGzUnpacker struct{}

func NewTarGzUnpacker() Unpacker {
	return &TarGzUnpacker{}
}

func (u TarGzUnpacker) Unpack(upstreamReader io.ReadCloser) error {
	err := archive.Gunzip(upstreamReader, func(gunzipReader io.Reader) error {
		err := archive.Untar(io.NopCloser(gunzipReader), func(tarReader *tar.Reader, header *tar.Header) error {
			err := archive.CallbackExtractTarItem(tarReader, header)
			if err != nil {
				return fmt.Errorf("error extracting tar item %s: %s", header.Name, err)
			}

			return nil
		})
		if err != nil {
			return fmt.Errorf("error untarring: %s", err)
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("error gunzipping: %s", err)
	}

	return nil
}
func (u TarGzUnpacker) String() string {
	return "TarGzUnpacker{}"
}

type TarZstdUnpacker struct{}

func NewTarZstdUnpacker() Unpacker {
	return &TarZstdUnpacker{}
}

func (u TarZstdUnpacker) Unpack(upstreamReader io.ReadCloser) error {
	err := archive.Unzstd(upstreamReader, func(zstdReader io.Reader) error {
		err := archive.Untar(io.NopCloser(zstdReader), func(tarReader *tar.Reader, header *tar.Header) error {
			err := archive.CallbackExtractTarItem(tarReader, header)
			if err != nil {
				return fmt.Errorf("error extracting tar item %s: %s", header.Name, err)
			}

			return nil
		})
		if err != nil {
			return fmt.Errorf("error untarring: %s", err)
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("error unzstding: %s", err)
	}

	return nil
}
func (u TarZstdUnpacker) String() string {
	return "TarZstdUnpacker{}"
}

type NullUnpacker struct{}

func NewNullUnpacker() Unpacker {
	return &NullUnpacker{}
}

func (u NullUnpacker) Unpack(upstreamReader io.ReadCloser) error {
	return nil
}
func (u NullUnpacker) String() string {
	return "NullUnpacker{}"
}
