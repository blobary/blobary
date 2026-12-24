package oci

import (
	"bytes"
	"encoding/json"
	"errors"
	"testing"

	"github.com/blobary/kit/pkg/digester"
	"github.com/blobary/kit/pkg/errcode"
	"github.com/blobary/kit/pkg/manifests"
)

const testDigestA = "sha256:1111111111111111111111111111111111111111111111111111111111111111"
const testDigestB = "sha256:2222222222222222222222222222222222222222222222222222222222222222"

func descriptorJSON(digest string, size int64, mediaType string) map[string]any {
	return map[string]any{
		"digest":    digest,
		"size":      size,
		"mediaType": mediaType,
	}
}

func manifestObject(mediaType string) map[string]any {
	obj := map[string]any{
		"schemaVersion": 2,
		"config":        descriptorJSON(testDigestA, 10, MediaTypeConfig),
		"layers": []any{
			descriptorJSON(testDigestB, 20, MediaTypeLayerGzip),
		},
		"annotations": map[string]string{"org.example.key": "value"},
	}
	if mediaType != "" {
		obj["mediaType"] = mediaType
	}
	return obj
}

func indexObject(mediaType string, manifests ...map[string]any) map[string]any {
	obj := map[string]any{
		"schemaVersion": 2,
		"manifests":     []any{},
	}
	if len(manifests) > 0 {
		list := make([]any, 0, len(manifests))
		for _, m := range manifests {
			list = append(list, m)
		}
		obj["manifests"] = list
	}
	if mediaType != "" {
		obj["mediaType"] = mediaType
	}
	return obj
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal fixture: %v", err)
	}
	return data
}

func expectedDigest(t *testing.T, payload []byte) digester.Digest {
	t.Helper()
	d, err := digester.Canonical().ComputeBytes(payload)
	if err != nil {
		t.Fatalf("compute digest: %v", err)
	}
	return d
}

func assertDescriptor(t *testing.T, got manifests.Descriptor, payload []byte, wantMediaType string) {
	t.Helper()
	if got.MediaType != wantMediaType {
		t.Fatalf("descriptor mediaType = %q, want %q", got.MediaType, wantMediaType)
	}
	if got.Size != int64(len(payload)) {
		t.Fatalf("descriptor size = %d, want %d", got.Size, len(payload))
	}
	if !got.Digest.Equal(expectedDigest(t, payload)) {
		t.Fatalf("descriptor digest = %s, want %s", got.Digest, expectedDigest(t, payload))
	}
}

func assertManifestInvalid(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	var ec errcode.Error
	if !errors.As(err, &ec) {
		t.Fatalf("error = %v, want errcode.ManifestInvalid", err)
	}
	if ec.Code != errcode.ManifestInvalid.Code {
		t.Fatalf("error code = %q, want %q", ec.Code, errcode.ManifestInvalid.Code)
	}
}

func TestManifestBuilderSignature(t *testing.T) {
	var _ manifests.Deserializer = New
}

func TestNewUnsupportedInput(t *testing.T) {
	manifestPayload := mustJSON(t, manifestObject(MediaTypeManifest))
	indexPayload := mustJSON(t, indexObject(MediaTypeIndex, descriptorJSON(testDigestA, 10, MediaTypeManifest)))

	unsupportedMedia := map[string]string{
		"empty media type": "",
		"unknown media":    "application/vnd.example.unknown+json",
	}
	for name, mediaType := range unsupportedMedia {
		t.Run(name, func(t *testing.T) {
			got, err := New(manifestPayload, mediaType)
			if err == nil {
				t.Fatalf("expected error, got manifest %#v", got)
			}
			if got != nil {
				t.Fatalf("expected nil manifest, got %#v", got)
			}
			if !errors.Is(err, manifests.ErrUnsupported) {
				t.Fatalf("error = %v, want interfaces.ErrUnsupported", err)
			}
		})
	}

	emptyPayloads := map[string]struct {
		payload   []byte
		mediaType string
	}{
		"nil payload":   {nil, MediaTypeManifest},
		"empty payload": {[]byte{}, MediaTypeIndex},
	}
	for name, tc := range emptyPayloads {
		t.Run(name, func(t *testing.T) {
			got, err := New(tc.payload, tc.mediaType)
			if got != nil {
				t.Fatalf("expected nil manifest, got %#v", got)
			}
			assertManifestInvalid(t, err)
		})
	}

	t.Run("manifest", func(t *testing.T) {
		got, err := New(manifestPayload, MediaTypeManifest)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		if got == nil {
			t.Fatal("expected non-nil manifest")
		}
	})

	t.Run("index", func(t *testing.T) {
		got, err := New(indexPayload, MediaTypeIndex)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		if got == nil {
			t.Fatal("expected non-nil manifest")
		}
	})
}

func TestNewManifest(t *testing.T) {
	payload := mustJSON(t, manifestObject(MediaTypeManifest))

	got, err := New(payload, MediaTypeManifest)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	assertDescriptor(t, got.Descriptor(), payload, MediaTypeManifest)
	if !bytes.Equal(got.Payload(), payload) {
		t.Fatalf("payload not preserved verbatim: got %s, want %s", got.Payload(), payload)
	}
	if got.ArtifactType() != "" {
		t.Fatalf("artifactType = %q, want empty", got.ArtifactType())
	}
	if got.Annotations()["org.example.key"] != "value" {
		t.Fatalf("annotations = %#v, want org.example.key=value", got.Annotations())
	}
	if got.Parent() != nil {
		t.Fatalf("parent = %#v, want nil", got.Parent())
	}
	if len(got.Children()) != 0 {
		t.Fatalf("children = %#v, want empty", got.Children())
	}
}

func TestNewIndex(t *testing.T) {
	first := descriptorJSON(testDigestA, 10, MediaTypeManifest)
	second := descriptorJSON(testDigestB, 20, MediaTypeManifest)
	payload := mustJSON(t, indexObject(MediaTypeIndex, first, second))

	got, err := New(payload, MediaTypeIndex)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	assertDescriptor(t, got.Descriptor(), payload, MediaTypeIndex)
	if !bytes.Equal(got.Payload(), payload) {
		t.Fatalf("payload not preserved verbatim: got %s, want %s", got.Payload(), payload)
	}
	if got.ArtifactType() != "" {
		t.Fatalf("artifactType = %q, want empty", got.ArtifactType())
	}
	if got.Parent() != nil {
		t.Fatalf("parent = %#v, want nil", got.Parent())
	}
	if len(got.Content()) != 0 {
		t.Fatalf("content = %#v, want empty", got.Content())
	}

	children := got.Children()
	if len(children) != 2 {
		t.Fatalf("children len = %d, want 2", len(children))
	}
	if children[0].Digest.String() != testDigestA || children[0].Size != 10 || children[0].MediaType != MediaTypeManifest {
		t.Fatalf("children[0] = %#v, want digest=%s size=10 mediaType=%s", children[0], testDigestA, MediaTypeManifest)
	}
	if children[1].Digest.String() != testDigestB || children[1].Size != 20 || children[1].MediaType != MediaTypeManifest {
		t.Fatalf("children[1] = %#v, want digest=%s size=20 mediaType=%s", children[1], testDigestB, MediaTypeManifest)
	}
}

func TestNewSubject(t *testing.T) {
	subject := descriptorJSON(testDigestB, 30, MediaTypeManifest)

	t.Run("manifest", func(t *testing.T) {
		obj := manifestObject(MediaTypeManifest)
		obj["subject"] = subject
		payload := mustJSON(t, obj)

		got, err := New(payload, MediaTypeManifest)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		parent := got.Parent()
		if parent == nil {
			t.Fatal("parent = nil, want subject descriptor")
		}
		if parent.Digest.String() != testDigestB || parent.Size != 30 || parent.MediaType != MediaTypeManifest {
			t.Fatalf("parent = %#v, want digest=%s size=30 mediaType=%s", *parent, testDigestB, MediaTypeManifest)
		}
		parent.Size = 999
		if got.Parent().Size != 30 {
			t.Fatal("mutating returned parent changed internal state")
		}
	})

	t.Run("index", func(t *testing.T) {
		obj := indexObject(MediaTypeIndex, descriptorJSON(testDigestA, 10, MediaTypeManifest))
		obj["subject"] = subject
		payload := mustJSON(t, obj)

		got, err := New(payload, MediaTypeIndex)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		parent := got.Parent()
		if parent == nil {
			t.Fatal("parent = nil, want subject descriptor")
		}
		if parent.Digest.String() != testDigestB || parent.Size != 30 || parent.MediaType != MediaTypeManifest {
			t.Fatalf("parent = %#v, want digest=%s size=30 mediaType=%s", *parent, testDigestB, MediaTypeManifest)
		}
	})
}

func TestNewMalformedJSON(t *testing.T) {
	cases := map[string][]byte{
		"truncated object": []byte(`{`),
		"plain text":       []byte(`not json`),
		"json array":       []byte(`[1,2,3]`),
		"null":             []byte(`null`),
	}
	for name, payload := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := New(payload, MediaTypeManifest)
			if got != nil {
				t.Fatalf("expected nil manifest, got %#v", got)
			}
			assertManifestInvalid(t, err)
		})
	}
}

func TestNewMediaTypeMismatch(t *testing.T) {
	t.Run("manifest payload as index", func(t *testing.T) {
		payload := mustJSON(t, manifestObject(MediaTypeManifest))
		got, err := New(payload, MediaTypeIndex)
		if got != nil {
			t.Fatalf("expected nil manifest, got %#v", got)
		}
		assertManifestInvalid(t, err)
	})

	t.Run("index payload as manifest", func(t *testing.T) {
		payload := mustJSON(t, indexObject(MediaTypeIndex, descriptorJSON(testDigestA, 10, MediaTypeManifest)))
		got, err := New(payload, MediaTypeManifest)
		if got != nil {
			t.Fatalf("expected nil manifest, got %#v", got)
		}
		assertManifestInvalid(t, err)
	})
}

func TestNewUnsupportedSchemaVersion(t *testing.T) {
	t.Run("manifest schema 1", func(t *testing.T) {
		obj := manifestObject(MediaTypeManifest)
		obj["schemaVersion"] = 1
		_, err := New(mustJSON(t, obj), MediaTypeManifest)
		assertManifestInvalid(t, err)
	})

	t.Run("index schema 1", func(t *testing.T) {
		obj := indexObject(MediaTypeIndex, descriptorJSON(testDigestA, 10, MediaTypeManifest))
		obj["schemaVersion"] = 1
		_, err := New(mustJSON(t, obj), MediaTypeIndex)
		assertManifestInvalid(t, err)
	})

	t.Run("manifest missing schema", func(t *testing.T) {
		obj := manifestObject(MediaTypeManifest)
		delete(obj, "schemaVersion")
		_, err := New(mustJSON(t, obj), MediaTypeManifest)
		assertManifestInvalid(t, err)
	})

	t.Run("index missing schema", func(t *testing.T) {
		obj := indexObject(MediaTypeIndex, descriptorJSON(testDigestA, 10, MediaTypeManifest))
		delete(obj, "schemaVersion")
		_, err := New(mustJSON(t, obj), MediaTypeIndex)
		assertManifestInvalid(t, err)
	})
}

func TestNewImmutability(t *testing.T) {
	payload := mustJSON(t, manifestObject(MediaTypeManifest))

	got, err := New(payload, MediaTypeManifest)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	original := bytes.Clone(payload)
	payload[0] = ' '
	if !bytes.Equal(got.Payload(), original) {
		t.Fatal("mutating input payload changed stored payload")
	}

	first := got.Payload()
	first[0] = ' '
	if !bytes.Equal(got.Payload(), original) {
		t.Fatal("mutating returned payload changed stored payload")
	}
}

func TestNewManifestContent(t *testing.T) {
	payload := mustJSON(t, manifestObject(MediaTypeManifest))

	got, err := New(payload, MediaTypeManifest)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	content := got.Content()
	if len(content) != 2 {
		t.Fatalf("content len = %d, want 2 (config + one layer)", len(content))
	}
	if content[0].Digest.String() != testDigestA || content[0].Size != 10 || content[0].MediaType != MediaTypeConfig {
		t.Fatalf("content[0] = %#v, want config descriptor", content[0])
	}
	if content[1].Digest.String() != testDigestB || content[1].Size != 20 || content[1].MediaType != MediaTypeLayerGzip {
		t.Fatalf("content[1] = %#v, want first layer descriptor", content[1])
	}
}

func TestNewManifestContentEmptyLayers(t *testing.T) {
	obj := manifestObject(MediaTypeManifest)
	obj["layers"] = []any{}
	payload := mustJSON(t, obj)

	got, err := New(payload, MediaTypeManifest)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	content := got.Content()
	if len(content) != 1 {
		t.Fatalf("content len = %d, want 1", len(content))
	}
	if content[0].Digest.String() != testDigestA || content[0].MediaType != MediaTypeConfig {
		t.Fatalf("content[0] = %#v, want config descriptor", content[0])
	}
}

func TestNewMediaTypeMismatchInPayload(t *testing.T) {
	t.Run("manifest payload declares index media type", func(t *testing.T) {
		obj := manifestObject(MediaTypeIndex)
		got, err := New(mustJSON(t, obj), MediaTypeManifest)
		if got != nil {
			t.Fatalf("expected nil manifest, got %#v", got)
		}
		assertManifestInvalid(t, err)
	})

	t.Run("index payload declares manifest media type", func(t *testing.T) {
		obj := indexObject(MediaTypeManifest, descriptorJSON(testDigestA, 10, MediaTypeManifest))
		got, err := New(mustJSON(t, obj), MediaTypeIndex)
		if got != nil {
			t.Fatalf("expected nil manifest, got %#v", got)
		}
		assertManifestInvalid(t, err)
	})

	t.Run("manifest payload without media type accepted", func(t *testing.T) {
		payload := mustJSON(t, manifestObject(""))
		got, err := New(payload, MediaTypeManifest)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		if got.Descriptor().MediaType != MediaTypeManifest {
			t.Fatalf("descriptor mediaType = %q, want %q", got.Descriptor().MediaType, MediaTypeManifest)
		}
	})
}

func TestManifestGeneric(t *testing.T) {
	model := &Manifest{
		Versioned: Versioned{SchemaVersion: 2},
		Config:    Descriptor{Descriptor: manifests.Descriptor{MediaType: MediaTypeConfig}},
	}

	got, err := model.Generic()
	if err != nil {
		t.Fatalf("Generic: %v", err)
	}

	var payload struct {
		SchemaVersion int               `json:"schemaVersion"`
		MediaType     string            `json:"mediaType"`
		Layers        []json.RawMessage `json:"layers"`
	}
	if err := json.Unmarshal(got.Payload(), &payload); err != nil {
		t.Fatalf("unmarshal payload: %v", err)
	}
	if payload.SchemaVersion != 2 {
		t.Fatalf("payload schemaVersion = %d, want 2", payload.SchemaVersion)
	}
	if payload.MediaType != MediaTypeManifest {
		t.Fatalf("payload mediaType = %q, want %q", payload.MediaType, MediaTypeManifest)
	}
	if payload.Layers == nil || len(payload.Layers) != 0 {
		t.Fatalf("payload layers = %#v, want empty array", payload.Layers)
	}
	assertDescriptor(t, got.Descriptor(), got.Payload(), MediaTypeManifest)
	if content := got.Content(); len(content) != 1 || content[0].MediaType != MediaTypeEmptyJson {
		t.Fatalf("content = %#v, want single empty descriptor", content)
	}
}

func TestManifestGenericNormalizesModelInPlace(t *testing.T) {
	model := &Manifest{Versioned: Versioned{SchemaVersion: 1}}

	if _, err := model.Generic(); err != nil {
		t.Fatalf("Generic: %v", err)
	}

	if model.SchemaVersion != 2 {
		t.Fatalf("model schemaVersion = %d, want 2", model.SchemaVersion)
	}
	if model.MediaType != MediaTypeManifest {
		t.Fatalf("model mediaType = %q, want %q", model.MediaType, MediaTypeManifest)
	}
	if model.Layers == nil {
		t.Fatal("model layers = nil, want empty slice")
	}
	if model.Config.MediaType != MediaTypeEmptyJson || model.Config.Size != 2 {
		t.Fatalf("model config = %#v, want empty descriptor", model.Config)
	}
}

func TestIndexGeneric(t *testing.T) {
	model := &Index{
		Versioned: Versioned{SchemaVersion: 2},
		Manifests: []Descriptor{
			{Descriptor: manifests.Descriptor{Digest: parse(testDigestA), Size: 10, MediaType: MediaTypeManifest}},
		},
	}

	got, err := model.Generic()
	if err != nil {
		t.Fatalf("Generic: %v", err)
	}

	assertDescriptor(t, got.Descriptor(), got.Payload(), MediaTypeIndex)
	children := got.Children()
	if len(children) != 1 || children[0].Digest.String() != testDigestA {
		t.Fatalf("children = %#v, want one manifest %s", children, testDigestA)
	}
}

func TestIndexGenericRequiresManifests(t *testing.T) {
	_, err := (&Index{}).Generic()
	if err == nil {
		t.Fatal("expected error for index without manifests")
	}
}

func TestIndexGenericNormalizesModelInPlace(t *testing.T) {
	model := &Index{
		Versioned: Versioned{SchemaVersion: 1},
		Manifests: []Descriptor{{Descriptor: manifests.Descriptor{Digest: parse(testDigestA), Size: 10, MediaType: MediaTypeManifest}}},
	}

	if _, err := model.Generic(); err != nil {
		t.Fatalf("Generic: %v", err)
	}

	if model.SchemaVersion != 2 {
		t.Fatalf("model schemaVersion = %d, want 2", model.SchemaVersion)
	}
	if model.MediaType != MediaTypeIndex {
		t.Fatalf("model mediaType = %q, want %q", model.MediaType, MediaTypeIndex)
	}
}
