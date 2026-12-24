package errcode

import (
	"net/http"
)

// Descriptor is the immutable metadata of a spec error code. Its Error method
// produces the wire Error form; the package-level
// descriptors below cover the 14 codes defined by the OCI Distribution
// Specification.
type Descriptor struct {
	// Code is the wire value, e.g. "BLOB_UNKNOWN".
	Code string

	// Message is the short human-readable message returned with the code.
	Message string

	// Status is the HTTP status code the specification associates with the
	// error condition on the endpoint where it is returned.
	Status int
}

// Error returns the wire Error for this code. Optional detail arguments are
// key/value pairs: an even number of arguments where every key (even index)
// is a string. The pairs are collected into Error.Detail as a map. An odd
// argument count or a non-string key panics.
func (r Descriptor) Error(details ...any) Error {
	if len(details) == 0 {
		return Error{Code: r.Code, Message: r.Message}
	}
	if len(details)%2 != 0 {
		panic("errcode: detail must be a list of key/value pairs")
	}
	m := make(map[string]any, len(details)/2)
	for i := 0; i < len(details); i += 2 {
		key, ok := details[i].(string)
		if !ok {
			panic("errcode: detail key must be a string")
		}
		m[key] = details[i+1]
	}
	return Error{Code: r.Code, Message: r.Message, Detail: m}
}

// The 14 error codes defined by the OCI Distribution Specification
// (spec.md, "Error Codes", code-1..code-14). The Code and Message values are
// transcribed from the specification; the Status is its natural HTTP mapping.
var (
	// BlobUnknown (code-1) reports an unknown blob.
	BlobUnknown = Descriptor{
		Code:    "BLOB_UNKNOWN",
		Message: "blob unknown to registry",
		Status:  http.StatusNotFound,
	}

	// BlobUploadInvalid (code-2) reports an upload that can no longer proceed.
	BlobUploadInvalid = Descriptor{
		Code:    "BLOB_UPLOAD_INVALID",
		Message: "blob upload invalid",
		Status:  http.StatusBadRequest,
	}

	// BlobUploadUnknown (code-3) reports an unknown upload session.
	BlobUploadUnknown = Descriptor{
		Code:    "BLOB_UPLOAD_UNKNOWN",
		Message: "blob upload unknown to registry",
		Status:  http.StatusNotFound,
	}

	// DigestInvalid (code-4) reports uploaded content that does not match the
	// provided digest.
	DigestInvalid = Descriptor{
		Code:    "DIGEST_INVALID",
		Message: "provided digest did not match uploaded content",
		Status:  http.StatusBadRequest,
	}

	// ManifestBlobUnknown (code-5) reports a manifest that references an unknown
	// manifest or blob.
	ManifestBlobUnknown = Descriptor{
		Code:    "MANIFEST_BLOB_UNKNOWN",
		Message: "manifest references a manifest or blob unknown to registry",
		Status:  http.StatusBadRequest,
	}

	// ManifestInvalid (code-6) reports an invalid manifest.
	ManifestInvalid = Descriptor{
		Code:    "MANIFEST_INVALID",
		Message: "manifest invalid",
		Status:  http.StatusBadRequest,
	}

	// ManifestUnknown (code-7) reports an unknown manifest.
	ManifestUnknown = Descriptor{
		Code:    "MANIFEST_UNKNOWN",
		Message: "manifest unknown to registry",
		Status:  http.StatusNotFound,
	}

	// NameInvalid (code-8) reports an invalid repository name.
	NameInvalid = Descriptor{
		Code:    "NAME_INVALID",
		Message: "invalid repository name",
		Status:  http.StatusBadRequest,
	}

	// NameUnknown (code-9) reports an unknown repository name.
	NameUnknown = Descriptor{
		Code:    "NAME_UNKNOWN",
		Message: "repository name not known to registry",
		Status:  http.StatusNotFound,
	}

	// SizeInvalid (code-10) reports a length that does not match the content.
	SizeInvalid = Descriptor{
		Code:    "SIZE_INVALID",
		Message: "provided length did not match content length",
		Status:  http.StatusBadRequest,
	}

	// Unauthorized (code-11) reports a request that requires authentication.
	Unauthorized = Descriptor{
		Code:    "UNAUTHORIZED",
		Message: "authentication required",
		Status:  http.StatusUnauthorized,
	}

	// Denied (code-12) reports a request the access controller rejected.
	Denied = Descriptor{
		Code:    "DENIED",
		Message: "requested access to the resource is denied",
		Status:  http.StatusForbidden,
	}

	// Unsupported (code-13) reports an unsupported operation.
	Unsupported = Descriptor{
		Code:    "UNSUPPORTED",
		Message: "the operation is unsupported",
		Status:  http.StatusMethodNotAllowed,
	}

	// TooManyRequests (code-14) reports rate limiting.
	TooManyRequests = Descriptor{
		Code:    "TOOMANYREQUESTS",
		Message: "too many requests",
		Status:  http.StatusTooManyRequests,
	}
)
