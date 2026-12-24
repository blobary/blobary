package manifests

import (
	"errors"

	"github.com/blobary/kit/pkg/digester"
)

// ErrUnsupported reports that a payload is unsupported by the specific
// implementation of Manifest (OCI, docker, ...).
var ErrUnsupported = errors.New("payload is unsupported")

// Deserializer parses a manifest payload into a Manifest. Each manifest format
// provides its own implementation: the constructor validates the payload and
// media type upfront, and performs the format-specific decoding.
type Deserializer = func(payload []byte, mediaType string) (Manifest, error)

// Descriptor describes the shape of stored blob content: its digest, size in
// bytes and media type. It carries only what the blob store.
type Descriptor struct {
	// Digest is the content digest, e.g. sha256:deadbeef.
	Digest digester.Digest `json:"digest"`

	// Size is the content size in bytes.
	Size int64 `json:"size"`

	// MediaType is the media type of the content.
	MediaType string `json:"mediaType"`
}

type Manifest interface {
	// Payload is the exact on-the-wire content, stored and served verbatim.
	Payload() []byte

	// Descriptor addresses the payload: its MediaType is the stored content type,
	// its size is len(Payload) and its digest identifies the content.
	Descriptor() Descriptor

	// ArtifactType is the type of artifact this manifest describes. This field
	// required for non-container manifests.
	ArtifactType() string

	// Annotations are echoed into the Referrers API responses.
	Annotations() map[string]string

	// Content is what the payload is made of (config and layers for a container
	// manifest) without subject. Strict topological order by dependency: [config,
	// layers..., ...].
	Content() []Descriptor

	// Parent is the subject association (a.k.a. Subject from the OCI Image
	// spec), nil when the node declares no subject.
	Parent() *Descriptor

	// Children is a manifests list this manifest points at. Ordered like Content.
	Children() []Descriptor
}
