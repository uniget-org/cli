package containers

import (
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"time"

	// register functions for sha256
	_ "crypto/sha256"
	// register functions for sha512
	_ "crypto/sha512"

	"github.com/klauspost/compress/zstd"
	"github.com/opencontainers/go-digest"
	"gitlab.com/uniget-org/cli/pkg/tui"

	"github.com/regclient/regclient"
	"github.com/regclient/regclient/config"
	"github.com/regclient/regclient/types/descriptor"
	"github.com/regclient/regclient/types/manifest"
	"github.com/regclient/regclient/types/mediatype"
	"github.com/regclient/regclient/types/platform"
	"github.com/regclient/regclient/types/ref"
)

func GetRegclient() *regclient.RegClient {
	rcOpts := []regclient.Opt{}
	rcOpts = append(rcOpts, regclient.WithDockerCredsFile("i_do_not_exist"))
	rcOpts = append(rcOpts, regclient.WithUserAgent("uniget"))
	rcOpts = append(rcOpts, regclient.WithConfigHost(config.Host{
		Name: "127.0.0.1:5000",
		TLS:  config.TLSDisabled,
	}))

	return regclient.New(rcOpts...)
}

func GetImageTags(t *ToolRef) ([]string, error) {
	ctx := context.Background()

	r, err := ref.New(t.String())
	if err != nil {
		return []string{}, fmt.Errorf("failed to parse image name <%s>: %s", t.String(), err)
	}

	rc := GetRegclient()
	//nolint:errcheck
	defer rc.Close(ctx, r)

	tags, err := rc.TagList(ctx, r)
	if err != nil {
		return nil, fmt.Errorf("failed to list tags: %s", err)
	}

	var filteredTags []string
	for _, tag := range tags.Tags {
		if tag == "latest" || tag == "main" || tag == "test" {
			continue
		}

		filteredTags = append(filteredTags, tag)
	}

	return filteredTags, nil
}

func GetImageDigest(image *ToolRef) (string, error) {
	rc := GetRegclient()
	//nolint:errcheck
	defer rc.Close(context.Background(), image.GetRef())

	m, err := rc.ManifestGet(context.Background(), image.GetRef())
	if err != nil {
		return "", fmt.Errorf("failed to get manifest: %s", err)
	}

	return m.GetDescriptor().Digest.String(), nil
}

func GetImageLabels(image *ToolRef) (labels map[string]string, err error) {
	rc := GetRegclient()
	//nolint:errcheck
	defer rc.Close(context.Background(), image.GetRef())

	m, err := GetPlatformManifestForLocalPlatform(context.Background(), rc, image.GetRef())
	if err != nil {
		return nil, fmt.Errorf("failed to get manifest: %s", err)
	}

	mi, ok := m.(manifest.Imager)
	if !ok {
		return nil, fmt.Errorf("failed to get configer")
	}

	cd, err := mi.GetConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to get config: %s", err)
	}

	cfg, err := rc.BlobGetOCIConfig(context.Background(), image.GetRef(), cd)
	if err != nil {
		return nil, fmt.Errorf("failed to get OCI config: %s", err)
	}

	// 4) Labels are here
	labels = make(map[string]string)
	for k, v := range cfg.GetConfig().Config.Labels {
		labels[k] = v
	}

	return labels, nil
}

func GetFirstLayerShaFromRegistry(image *ToolRef) (LayerInfo, error) {
	ctx := context.Background()

	r, err := ref.New(image.String())
	if err != nil {
		return LayerInfo{}, fmt.Errorf("failed to parse image name <%s>: %s", image, err)
	}

	rc := GetRegclient()
	//nolint:errcheck
	defer rc.Close(ctx, r)

	manifestCtx, manifestCancel := context.WithTimeout(ctx, 60*time.Second)
	defer manifestCancel()
	m, err := GetPlatformManifestForLocalPlatform(manifestCtx, rc, r)
	if err != nil {
		return LayerInfo{}, fmt.Errorf("failed to get manifest: %s", err)
	}

	if m.IsList() {
		return LayerInfo{}, fmt.Errorf("manifest is a list")
	}

	mi, ok := m.(manifest.Imager)
	if !ok {
		return LayerInfo{}, fmt.Errorf("failed to get imager")
	}

	layers, err := mi.GetLayers()
	if err != nil {
		return LayerInfo{}, fmt.Errorf("failed to get layers: %s", err)
	}

	if len(layers) > 1 {
		return LayerInfo{}, fmt.Errorf("image must have exactly one layer but got %d", len(layers))
	}

	layer := layers[0]
	layerInfo := LayerInfo{
		Digest:      layer.Digest.String(),
		Compression: CompressionNone,
	}
	switch layer.MediaType {
	case mediatype.OCI1Layer:
		layerInfo.Compression = CompressionNone
	case mediatype.OCI1LayerZstd, mediatype.Docker2LayerZstd:
		layerInfo.Compression = CompressionZstd
	case mediatype.OCI1LayerGzip, mediatype.Docker2LayerGzip:
		layerInfo.Compression = CompressionGzip
	default:
		return LayerInfo{}, fmt.Errorf("unknown media type encountered: %s", layer.MediaType)
	}

	return layerInfo, nil
}

func HeadPlatformManifestForLocalPlatform(ctx context.Context, rc *regclient.RegClient, r ref.Ref) (bool, error) {
	return HeadPlatformManifest(ctx, rc, r, platform.Local())
}

func GetPlatformManifestForLocalPlatform(ctx context.Context, rc *regclient.RegClient, r ref.Ref) (manifest.Manifest, error) {
	return GetPlatformManifest(ctx, rc, r, platform.Local())
}

func HeadPlatformManifest(ctx context.Context, rc *regclient.RegClient, r ref.Ref, p platform.Platform) (bool, error) {
	_, err := rc.ManifestHead(ctx, r)
	if err != nil {
		return false, fmt.Errorf("failed to get manifest: %s", err)
	}

	return true, nil
}

func GetPlatformManifest(ctx context.Context, rc *regclient.RegClient, r ref.Ref, p platform.Platform) (manifest.Manifest, error) {
	m, err := rc.ManifestGet(ctx, r)
	if err != nil {
		return nil, fmt.Errorf("failed to get manifest: %s", err)
	}

	if m.IsList() {
		desc, err := manifest.GetPlatformDesc(m, &p)
		if err != nil {
			return nil, fmt.Errorf("error getting platform descriptor")
		}

		m, err = rc.ManifestGet(ctx, r, regclient.WithManifestDesc(*desc))
		if err != nil {
			return nil, fmt.Errorf("failed to get manifest: %s", err)
		}
	}

	return m, nil
}

func HeadManifest(ctx context.Context, rc *regclient.RegClient, r ref.Ref) (bool, error) {
	manifestCtx, manifestCancel := context.WithTimeout(ctx, 60*time.Second)
	defer manifestCancel()

	_, err := HeadPlatformManifestForLocalPlatform(manifestCtx, rc, r)
	if err != nil {
		return false, fmt.Errorf("failed to get manifest: %s", err)
	}

	return true, nil
}

func GetManifest(ctx context.Context, rc *regclient.RegClient, r ref.Ref) (manifest.Manifest, error) {
	manifestCtx, manifestCancel := context.WithTimeout(ctx, 60*time.Second)
	defer manifestCancel()

	m, err := GetPlatformManifestForLocalPlatform(manifestCtx, rc, r)
	if err != nil {
		return nil, fmt.Errorf("failed to get manifest: %s", err)
	}

	return m, nil
}

func GetFirstLayerFromManifest(ctx context.Context, rc *regclient.RegClient, m manifest.Manifest, p tui.ProgressReader, callback func(layerInfo LayerInfo, reader io.ReadCloser) error) error {
	return GetLayerFromManifestByIndex(ctx, rc, m, 0, p, callback)
}

func GetLayerFromManifestByIndex(ctx context.Context, rc *regclient.RegClient, m manifest.Manifest, index int, p tui.ProgressReader, callback func(layerInfo LayerInfo, reader io.ReadCloser) error) error {
	if m.IsList() {
		return fmt.Errorf("manifest is a list")
	}

	mi, ok := m.(manifest.Imager)
	if !ok {
		return fmt.Errorf("failed to get imager")
	}

	layers, err := mi.GetLayers()
	if err != nil {
		return fmt.Errorf("failed to get layers: %s", err)
	}

	if len(layers) < index {
		return fmt.Errorf("image only has %d layers", len(layers))
	}

	layer := layers[index]
	var compression Compression
	switch layer.MediaType {
	case mediatype.OCI1Layer:
		compression = CompressionNone
	case mediatype.OCI1LayerZstd, mediatype.Docker2LayerZstd:
		compression = CompressionZstd
	case mediatype.OCI1LayerGzip, mediatype.Docker2LayerGzip:
		compression = CompressionGzip
	default:
		return fmt.Errorf("unsupported layer media type %s", layer.MediaType)
	}

	d, err := digest.Parse(string(layer.Digest))
	if err != nil {
		return fmt.Errorf("failed to parse digest %s: %s", layer.Digest, err)
	}

	blob, err := rc.BlobGet(context.Background(), m.GetRef(), descriptor.Descriptor{Digest: d})
	if err != nil {
		return fmt.Errorf("failed to get blob for digest %s: %s", layer.Digest, err)
	}

	p.SetTotal(layer.Size)
	p.SetReader(blob)
	err = callback(LayerInfo{
		Digest:      layer.Digest.String(),
		Compression: compression,
	}, p)
	if err != nil {
		return fmt.Errorf("failed to execute callback: %w", err)
	}

	return nil
}

func GetFirstLayerFromRegistryRaw(ctx context.Context, rc *regclient.RegClient, r ref.Ref, p tui.ProgressReader, callback func(layerInfo LayerInfo, reader io.ReadCloser) error) (err error) {
	m, err := GetManifest(ctx, rc, r)
	if err != nil {
		return fmt.Errorf("failed to get manifest: %s", err)
	}

	err = GetFirstLayerFromManifest(ctx, rc, m, p, func(layerInfo LayerInfo, reader io.ReadCloser) error {
		err = callback(layerInfo, reader)
		if err != nil {
			return fmt.Errorf("failed to execute callback: %w", err)
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("failed to get first layer: %s", err)
	}

	return nil
}

func GetFirstLayerFromRegistry(ctx context.Context, rc *regclient.RegClient, r ref.Ref, p tui.ProgressReader, callback func(reader io.ReadCloser) error) (err error) {
	err = GetFirstLayerFromRegistryRaw(ctx, rc, r, p, func(layerInfo LayerInfo, reader io.ReadCloser) error {
		var decompressor io.ReadCloser

		switch layerInfo.Compression {
		case CompressionNone:
			decompressor = reader
		case CompressionGzip:
			decompressor, err = gzip.NewReader(reader)
			if err != nil {
				return fmt.Errorf("failed to gunzip layer: %s", err)
			}
		case CompressionZstd:
			zstdDecoder, err := zstd.NewReader(reader)
			if err != nil {
				return fmt.Errorf("failed to decompress zstd layer: %s", err)
			}
			decompressor = zstdDecoder.IOReadCloser()
		default:
			return fmt.Errorf("unsupported compression type %s", layerInfo.Compression)
		}

		err = callback(decompressor)
		if err != nil {
			return fmt.Errorf("failed to execute callback: %w", err)
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("failed to get first layer: %s", err)
	}

	return nil
}
