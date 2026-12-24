package oci

import (
	"encoding/json"
	"errors"
	"maps"
	"slices"

	"github.com/blobary/kit/pkg/manifests"
)

// Index references manifests for various platforms. This structure provides
// `application/vnd.oci.image.index.v1+json` media type when marshalled to JSON.
type Index struct {
	Versioned

	// MediaType specifies the type of this document data structure e.g. `application/vnd.oci.image.index.v1+json`
	MediaType string `json:"mediaType,omitempty"`

	// ArtifactType specifies the IANA media type of artifact when the manifest is used for an artifact.
	ArtifactType string `json:"artifactType,omitempty"`

	// Manifests references platform specific manifests.
	Manifests []Descriptor `json:"manifests"`

	// Subject is an optional link from the image manifest to another manifest forming an association between the image manifest and the other manifest.
	Subject *Descriptor `json:"subject,omitempty"`

	// Annotations contains arbitrary metadata for the image index.
	Annotations map[string]string `json:"annotations,omitempty"`
}

func (r *Index) normalize() {
	r.SchemaVersion = 2
	r.MediaType = MediaTypeIndex
	if r.Manifests == nil {
		r.Manifests = []Descriptor{}
	}
}

// Generic marshals this index model into its wire payload and wraps it as a
// Manifest. The index must reference at least one manifest. The receiver is
// normalized in place before marshalling: schemaVersion is forced to 2 and
// mediaType to the OCI index media type. Callers must treat the receiver as
// consumed by the call.
func (r *Index) Generic() (_ manifests.Manifest, err error) {
	if len(r.Manifests) == 0 {
		return nil, errors.New("index requires at least one manifest")
	}

	r.normalize()

	res := indexImpl{}
	res.model = *r

	if res.payload, err = json.Marshal(r); err != nil {
		return nil, err
	}

	if res.descriptor, err = descriptorFromPayload(res.payload, r.MediaType); err != nil {
		return nil, err
	}

	return &res, nil
}

type indexImpl struct {
	payload    []byte
	model      Index
	descriptor manifests.Descriptor
}

func (r *indexImpl) Payload() []byte {
	return slices.Clone(r.payload)
}

func (r *indexImpl) Descriptor() manifests.Descriptor {
	return r.descriptor
}

func (r *indexImpl) ArtifactType() string {
	return r.model.ArtifactType
}

func (r *indexImpl) Annotations() map[string]string {
	return maps.Clone(r.model.Annotations)
}

func (r *indexImpl) Content() []manifests.Descriptor {
	return nil
}

func (r *indexImpl) Parent() *manifests.Descriptor {
	if r.model.Subject == nil {
		return nil
	}
	cp := r.model.Subject.Descriptor
	return &cp
}

func (r *indexImpl) Children() []manifests.Descriptor {
	res := make([]manifests.Descriptor, 0, len(r.model.Manifests))
	for i := range r.model.Manifests {
		res = append(res, r.model.Manifests[i].Descriptor)
	}
	return res
}
