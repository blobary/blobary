package oci

const (
	// MediaTypeDescriptor specifies the media type for a content descriptor.
	MediaTypeDescriptor = "application/vnd.oci.descriptor.v1+json"

	// MediaTypeIndex specifies the media type for an image index.
	MediaTypeIndex = "application/vnd.oci.image.index.v1+json"

	// MediaTypeManifest specifies the media type for an image manifest.
	MediaTypeManifest = "application/vnd.oci.image.manifest.v1+json"

	// MediaTypeConfig specifies the media type for the image configuration.
	MediaTypeConfig = "application/vnd.oci.image.config.v1+json"

	// MediaTypeEmptyJson specifies the media type for an unused blob containing the value "{}".
	MediaTypeEmptyJson = "application/vnd.oci.empty.v1+json"
)

const (
	// MediaTypeLayerTar is the media type used for layers referenced by the manifest.
	MediaTypeLayerTar = "application/vnd.oci.image.layer.v1.tar"

	// MediaTypeLayerGzip is the media type used for gzipped layers
	// referenced by the manifest.
	MediaTypeLayerGzip = "application/vnd.oci.image.layer.v1.tar+gzip"

	// MediaTypeLayerZstd is the media type used for zstd compressed
	// layers referenced by the manifest.
	MediaTypeLayerZstd = "application/vnd.oci.image.layer.v1.tar+zstd"
)
