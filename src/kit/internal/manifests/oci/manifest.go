package oci

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"github.com/blobary/kit/pkg/digester"
	"github.com/blobary/kit/pkg/manifests"
)

// Manifest provides `application/vnd.oci.image.manifest.v1+json` media type
// structure when marshalled to JSON.
type Manifest struct {
	Versioned

	// MediaType specifies the type of this document data structure e.g. `application/vnd.oci.image.manifest.v1+json`
	MediaType string `json:"mediaType,omitempty"`

	// ArtifactType specifies the IANA media type of artifact when the manifest is used for an artifact.
	ArtifactType string `json:"artifactType,omitempty"`

	// Config references a configuration object for a container, by digest.
	// The referenced configuration object is a JSON blob that the runtime uses to set up the container.
	Config Descriptor `json:"config"`

	// Layers is an indexed list of layers referenced by the manifest.
	Layers []Descriptor `json:"layers"`

	// Subject is an optional link from the image manifest to another manifest forming an association between the image manifest and the other manifest.
	Subject *Descriptor `json:"subject,omitempty"`

	// Annotations contains arbitrary metadata for the image manifest.
	Annotations map[string]string `json:"annotations,omitempty"`
}

func (r *Manifest) normalize() {
	r.SchemaVersion = 2
	r.MediaType = MediaTypeManifest
	if r.Layers == nil {
		r.Layers = []Descriptor{}
	}
	if r.Config.Digest.IsZero() {
		r.Config = EmptyDescriptor()
	}
}

// Generic marshals this manifest model into its wire payload and wraps it as a
// Manifest. The receiver is normalized in place before marshalling:
// schemaVersion is forced to 2, mediaType to the OCI manifest media type,
// layers to a non-nil slice and an empty config to EmptyDescriptor. Callers
// must treat the receiver as consumed by the call.
func (r *Manifest) Generic() (_ manifests.Manifest, err error) {
	r.normalize()

	res := manifestImpl{}
	res.model = *r

	if res.payload, err = json.Marshal(r); err != nil {
		return nil, err
	}

	if res.descriptor, err = descriptorFromPayload(res.payload, MediaTypeManifest); err != nil {
		return nil, err
	}

	return &res, nil
}

type manifestImpl struct {
	payload    []byte
	model      Manifest
	descriptor manifests.Descriptor
}

func (r *manifestImpl) Payload() []byte {
	return slices.Clone(r.payload)
}

func (r *manifestImpl) Descriptor() manifests.Descriptor {
	return r.descriptor
}

func (r *manifestImpl) ArtifactType() string {
	return r.model.ArtifactType
}

func (r *manifestImpl) Annotations() map[string]string {
	return maps.Clone(r.model.Annotations)
}

func (r *manifestImpl) Content() []manifests.Descriptor {
	res := make([]manifests.Descriptor, 0, 1+len(r.model.Layers))
	res = append(res, r.model.Config.Descriptor)
	for i := range r.model.Layers {
		res = append(res, r.model.Layers[i].Descriptor)
	}
	return res
}

func (r *manifestImpl) Parent() *manifests.Descriptor {
	if r.model.Subject == nil {
		return nil
	}
	cp := r.model.Subject.Descriptor
	return &cp
}

func (r *manifestImpl) Children() []manifests.Descriptor {
	return nil
}

func descriptorFromPayload(payload []byte, mediaType string) (manifests.Descriptor, error) {
	digest, err := digester.Canonical().ComputeBytes(payload)
	if err != nil {
		return manifests.Descriptor{}, fmt.Errorf("failed to compute payload descriptor: %w", err)
	}

	return manifests.Descriptor{
		Digest:    digest,
		Size:      int64(len(payload)),
		MediaType: mediaType,
	}, nil
}
