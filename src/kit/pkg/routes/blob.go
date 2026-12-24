package routes

import (
	"context"
	"net/http"

	"github.com/blobary/kit/pkg/digester"
	"github.com/blobary/kit/pkg/names"
	"github.com/blobary/kit/pkg/registry"
)

// BlobArgs carries the path parameters of a blob endpoint, extracted from the
// URL by the router before the handler is called.
type BlobArgs struct {
	// Repository is the target repository.
	Repository names.Repository

	// Digest is the target blob digest.
	Digest digester.Digest
}

// Blob is the set of handlers for the blob endpoints defined by the OCI
// Distribution Specification v1.1.0:
//
//	GET    /v2/<name>/blobs/<digest>
//	HEAD   /v2/<name>/blobs/<digest>
//	DELETE /v2/<name>/blobs/<digest>
//
// The <name> maps to BlobArgs.Repository and <digest> to BlobArgs.Digest.
// Successful responses carry the blob digest in Docker-Content-Digest; error
// responses use the spec's ErrorCode body (pkg/errcode).
type Blob interface {
	// Head checks whether the blob referenced by digest exists, without returning
	// the body. 200 on success, 404 when the repository or blob is unknown. The
	// response carries the blob size in Content-Length and the digest in
	// Docker-Content-Digest.
	//
	// Specification endpoints:
	//   - end-2 HEAD /v2/<name>/blobs/<digest>
	//
	// See https://github.com/opencontainers/distribution-spec/blob/v1.1.0/spec.md#checking-if-content-exists-in-the-registry
	Head(ctx context.Context, w http.ResponseWriter, r *http.Request, reader registry.Reader, args BlobArgs) error

	// Get returns the blob content referenced by digest. 200 on success with
	// Docker-Content-Digest matching the response body, 404 when the repository or
	// blob is unknown. A resumable pull uses HTTP Range requests: the client keeps
	// partial data and asks only for the missing range, so the handler must honor
	// Range: bytes=<start>-<end> and answer 206 Partial Content with
	// Content-Range: bytes <start>-<end>/<size> when serving a slice of the blob.
	// A malformed or unsatisfiable Range yields 416 with Content-Range:
	// bytes */<size>. HEAD returns the same headers without a body.
	//
	// Specification endpoints:
	//   - end-2 GET /v2/<name>/blobs/<digest>
	//
	// See https://github.com/opencontainers/distribution-spec/blob/v1.1.0/spec.md#pulling-blobs
	Get(ctx context.Context, w http.ResponseWriter, r *http.Request, reader registry.Reader, args BlobArgs) error

	// Delete unlinks the blob referenced by digest from the repository. 202
	// Accepted on success, 404 when the blob is not found, 405 Method Not Allowed
	// (via errcode.Unsupported) when blob deletion is disabled by the registry
	// implementation. Whether deletion is disabled is determined by the registry
	// configuration, not by the storage.Deleter contract. Blob content is not
	// removed from the content-addressable store, only the repository link.
	// Deleting a blob that is not linked into the repository answers 404
	// BLOB_UNKNOWN.
	//
	// Specification endpoints:
	//   - end-10 DELETE /v2/<name>/blobs/<digest>
	//
	// See https://github.com/opencontainers/distribution-spec/blob/v1.1.0/spec.md#deleting-blobs
	Delete(ctx context.Context, w http.ResponseWriter, r *http.Request, deleter registry.Deleter, args BlobArgs) error
}
