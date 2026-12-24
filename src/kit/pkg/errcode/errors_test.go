package errcode

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

var _ error = Error{}

func TestEmptyMessageOmitted(t *testing.T) {
	data, err := json.Marshal(Error{Code: "NAME_INVALID"})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if _, ok := raw["message"]; ok {
		t.Fatalf("message should be omitted when empty: %s", data)
	}
}

func TestErrorsEnvelope(t *testing.T) {
	data, err := json.Marshal(List(
		NameInvalid.Error(),
		BlobUnknown.Error(),
	))

	assert.NoError(t, err)

	var body struct {
		Errors []Error `json:"errors"`
	}
	err = json.Unmarshal(data, &body)

	assert.NoError(t, err)

	if len(body.Errors) != 2 || body.Errors[0].Code != "NAME_INVALID" || body.Errors[1].Code != "BLOB_UNKNOWN" {
		t.Fatalf("envelope = %s", data)
	}
}

func TestEncodeSafeOnEmpty(t *testing.T) {
	var e Errors
	data, err := json.Marshal(e)
	assert.NoError(t, err)
	var body struct {
		Errors []Error `json:"errors"`
	}
	if err := json.Unmarshal(data, &body); err != nil {
		t.Fatalf("decode %s: %v", data, err)
	}
	if len(body.Errors) != 0 {
		t.Fatalf("expected empty envelope, got %s", data)
	}
}

func TestDescriptorErrorWithDetail(t *testing.T) {
	t.Run("no detail", func(t *testing.T) {
		got := ManifestBlobUnknown.Error()
		assert.Equal(t, Error{Code: "MANIFEST_BLOB_UNKNOWN", Message: "manifest references a manifest or blob unknown to registry"}, got)
		assert.Nil(t, got.Detail)
	})

	t.Run("key value pairs", func(t *testing.T) {
		got := ManifestBlobUnknown.Error("digest", "sha256:abc", "repo", "amazing/repo")
		assert.Equal(t, "MANIFEST_BLOB_UNKNOWN", got.Code)
		assert.Equal(t, map[string]any{"digest": "sha256:abc", "repo": "amazing/repo"}, got.Detail)

		data, err := json.Marshal(got)
		assert.NoError(t, err)

		var raw map[string]any
		assert.NoError(t, json.Unmarshal(data, &raw))
		assert.Equal(t, "MANIFEST_BLOB_UNKNOWN", raw["code"])
		assert.Equal(t, map[string]any{"digest": "sha256:abc", "repo": "amazing/repo"}, raw["detail"])
	})

	t.Run("nil value is kept", func(t *testing.T) {
		got := BlobUnknown.Error("reason", nil)
		assert.Equal(t, map[string]any{"reason": nil}, got.Detail)

		data, err := json.Marshal(got)
		assert.NoError(t, err)
		assert.Contains(t, string(data), `"detail":{"reason":null}`)
	})

	t.Run("odd argument count panics", func(t *testing.T) {
		assert.Panics(t, func() { BlobUnknown.Error("digest") })
	})

	t.Run("non-string key panics", func(t *testing.T) {
		assert.Panics(t, func() { BlobUnknown.Error(1, "value") })
	})
}

func TestErrorString(t *testing.T) {
	assert.Equal(t, "BLOB_UNKNOWN: blob unknown to registry", BlobUnknown.Error().Error())
	assert.Equal(t, "NAME_INVALID: ", (Error{Code: "NAME_INVALID"}).Error())
}

func TestErrorsString(t *testing.T) {
	assert.Equal(t, "<nil>", (Errors{}).Error())
	assert.Equal(t, "NAME_INVALID: invalid repository name", List(NameInvalid.Error()).Error())
	assert.Equal(t, "NAME_INVALID: invalid repository name >> BLOB_UNKNOWN: blob unknown to registry",
		List(NameInvalid.Error(), BlobUnknown.Error()).Error())
}

func TestErrorsUnmarshalJSON(t *testing.T) {
	var got Errors
	err := json.Unmarshal([]byte(`{"errors":[{"code":"BLOB_UNKNOWN","message":"blob unknown to registry"}]}`), &got)
	assert.NoError(t, err)
	assert.Len(t, got, 1)
	assert.Equal(t, BlobUnknown.Error(), got[0])

	raw, err := json.Marshal(got)
	assert.NoError(t, err)

	var roundTrip Errors
	assert.NoError(t, json.Unmarshal(raw, &roundTrip))
	assert.Equal(t, got, roundTrip)
}
