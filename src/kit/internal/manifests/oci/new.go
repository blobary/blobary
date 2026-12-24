package oci

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/blobary/kit/pkg/errcode"
	"github.com/blobary/kit/pkg/manifests"
)

// New parses an OCI manifest or index payload according to mediaType. Only
// MediaTypeManifest and MediaTypeIndex are accepted; any other value returns
// ErrUnsupported. The payload must be a JSON object with schemaVersion 2 whose
// shape matches mediaType (config and layers for a manifest, manifests for an
// index). If the payload declares a mediaType field, it must equal the given
// one. Any other payload violation returns errcode.ManifestInvalid.
func New(payload []byte, mediaType string) (manifests.Manifest, error) {
	if mediaType != MediaTypeManifest && mediaType != MediaTypeIndex {
		return nil, manifests.ErrUnsupported
	}

	if len(payload) == 0 {
		return nil, errcode.ManifestInvalid.Error("err", "payload is empty")
	}

	var probe = struct {
		Versioned
		MediaType string          `json:"mediaType"`
		Manifests json.RawMessage `json:"manifests"`
		Config    json.RawMessage `json:"config"`
		Layers    json.RawMessage `json:"layers"`
	}{}

	if err := json.Unmarshal(payload, &probe); err != nil {
		return nil, errcode.ManifestInvalid.Error(
			"err", fmt.Sprintf("failed to prob payload: %s", err.Error()),
		)
	}

	if probe.MediaType != "" && probe.MediaType != mediaType {
		return nil, errcode.ManifestInvalid.Error(
			"err", fmt.Sprintf("payload media type mismatch payload=%s expect=%s", probe.MediaType, mediaType),
		)
	}

	if probe.SchemaVersion != 2 {
		return nil, errcode.ManifestInvalid.Error("err", fmt.Sprintf("unsupported schema version '%d'", probe.SchemaVersion))
	}

	// Manifest

	if mediaType == MediaTypeManifest {
		if probe.Manifests != nil || probe.Config == nil || probe.Layers == nil {
			return nil, errcode.ManifestInvalid.Error(
				"err", "not a manifest shape",
			)
		}

		res := manifestImpl{}

		if err := json.Unmarshal(payload, &res.model); err != nil {
			return nil, errcode.ManifestInvalid.Error("err", err.Error())
		}

		res.model.normalize()

		descriptor, err := descriptorFromPayload(payload, MediaTypeManifest)
		if err != nil {
			return nil, errcode.ManifestInvalid.Error("err", err.Error())
		}

		res.payload = slices.Clone(payload)
		res.descriptor = descriptor

		return &res, nil
	}

	// Index

	if probe.Manifests == nil || probe.Config != nil || probe.Layers != nil {
		return nil, errcode.ManifestInvalid.Error(
			"err", "not an index shape",
		)
	}

	res := indexImpl{}
	if err := json.Unmarshal(payload, &res.model); err != nil {
		return nil, errcode.ManifestInvalid.Error("err", err.Error())
	}

	res.model.normalize()

	descriptor, err := descriptorFromPayload(payload, MediaTypeIndex)
	if err != nil {
		return nil, errcode.ManifestInvalid.Error("err", err.Error())
	}

	res.payload = slices.Clone(payload)
	res.descriptor = descriptor

	return &res, nil
}
