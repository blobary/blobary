package oci

import (
	"github.com/blobary/kit/pkg/digester"
	"github.com/blobary/kit/pkg/manifests"
)

// EmptyDescriptor is the descriptor of a blob with content of `{}`.
func EmptyDescriptor() Descriptor {
	res := Descriptor{}
	res.MediaType = MediaTypeEmptyJson
	res.Digest = emptyDescriptorDigest
	res.Size = 2
	res.Data = []byte(`{}`)
	return res
}

// Descriptor describes the disposition of targeted content. This structure
// provides `application/vnd.oci.descriptor.v1+json` mediatype when marshalled
// to JSON.
type Descriptor struct {
	manifests.Descriptor

	// URLs specifies a list of URLs from which this object MAY be downloaded
	URLs []string `json:"urls,omitempty"`

	// Annotations contains arbitrary metadata relating to the targeted content.
	Annotations map[string]string `json:"annotations,omitempty"`

	// Data is an embedding of the targeted content. This is encoded as a base64
	// string when marshalled to JSON (automatically, by encoding/json). If
	// present, Data can be used directly to avoid fetching the targeted content.
	Data []byte `json:"data,omitempty"`

	// Platform describes the platform which the image in the manifest runs on.
	//
	// This should only be used when referring to a manifest.
	Platform *Platform `json:"platform,omitempty"`

	// ArtifactType is the IANA media type of this artifact.
	ArtifactType string `json:"artifactType,omitempty"`
}

// Platform describes the platform which the image in the manifest runs on.
type Platform struct {
	// Architecture field specifies the CPU architecture, for example
	// `amd64` or `ppc64le`.
	Architecture string `json:"architecture"`

	// OS specifies the operating system, for example `linux` or `windows`.
	OS string `json:"os"`

	// OSVersion is an optional field specifying the operating system
	// version, for example on Windows `10.0.14393.1066`.
	OSVersion string `json:"os.version,omitempty"`

	// OSFeatures is an optional field specifying an array of strings,
	// each listing a required OS feature (for example on Windows `win32k`).
	OSFeatures []string `json:"os.features,omitempty"`

	// Variant is an optional field specifying a variant of the CPU, for
	// example `v7` to specify ARMv7 when architecture is `arm`.
	Variant string `json:"variant,omitempty"`
}

// emptyDescriptorDigest is sha256 of '{}'.
var emptyDescriptorDigest = parse("sha256:44136fa355b3678a1146ad16f7e8649e94fb4fc21fe77e8310c060f61caaff8a")

func parse(raw string) digester.Digest {
	var res digester.Digest
	_ = res.UnmarshalText([]byte(raw))
	return res
}
