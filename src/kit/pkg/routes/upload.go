package routes

import (
	"context"
	"net/http"

	"github.com/blobary/kit/pkg/names"
	"github.com/blobary/kit/pkg/registry"
)

// UploadArgs carries the path parameters of an upload session endpoint,
// extracted from the URL by the router before the handler is called.
type UploadArgs struct {
	// Repository is the target repository.
	Repository names.Repository

	// Session is the opaque upload session identifier from the Location URL
	// returned by the POST that started the upload.
	Session string
}

// Upload is the set of handlers for the resumable blob upload endpoints defined
// by the OCI Distribution Specification v1.1.0:
//
//	POST   /v2/<name>/blobs/uploads/
//	POST   /v2/<name>/blobs/uploads/?digest=<digest>
//	POST   /v2/<name>/blobs/uploads/?digest-algorithm=<algorithm>
//	POST   /v2/<name>/blobs/uploads/?mount=<digest>&from=<other_name>
//	PATCH  /v2/<name>/blobs/uploads/<reference>
//	PUT    /v2/<name>/blobs/uploads/<reference>?digest=<digest>
//	GET    /v2/<name>/blobs/uploads/<reference>
//	DELETE /v2/<name>/blobs/uploads/<reference>
//
// <name> maps to UploadArgs.Repository and <reference> to UploadArgs.Session.
// Error responses use the spec's ErrorCode body (pkg/errcode).
type Upload interface {
	// Get reports the current upload offset. The client uses it after a 416 to
	// learn the valid offset and Location before resuming. 204 No Content with
	// Location and Range: 0-<Size-1>; an empty session reports 0-0.
	//
	// Specification endpoints:
	//   - end-13 GET /v2/<name>/blobs/uploads/<reference>
	//
	// See https://github.com/opencontainers/distribution-spec/blob/v1.1.0/spec.md#pushing-a-blob-in-chunks
	Get(ctx context.Context, w http.ResponseWriter, r *http.Request, writer registry.Writer, args UploadArgs) error

	// Post serves the single POST /v2/<name>/blobs/uploads/ path and dispatches
	// on the query parameters itself, in this order of precedence:
	//
	//  1. mount present (end-11): the blob named by mount is mounted from the
	//     repository named by from. The specification treats 'from' as optional
	//     (the registry may look the blob up itself and cross-mount it when it can
	//     be found). A successful mount answers 201 Created with Location (a
	//     pullable blob URL) and Docker-Content-Digest. When mounting is not
	//     supported, 'from' is absent and the blob cannot be found, or the blob
	//     cannot be mounted, the registry answers 202 Accepted with Location and
	//     the client falls back to a normal upload completed with PUT. Only an
	//     invalid digest yields 400 (DIGEST_INVALID).
	//  2. digest present without mount (end-4b): monolithic upload; the body is
	//     the whole blob. The registry may accept it in one request and answer
	//     201 Created with Location; a registry that does not support
	//     single-request uploads answers 202 Accepted with Location and the
	//     client proceeds with PUT. Whether the blob already exists is not
	//     checked by the CAS layer; the handler decides between 201 and 202.
	//  3. digest-algorithm present without mount or digest (end-4c): a new upload
	//     session is started for the requested hash algorithm, e.g.
	//     digest-algorithm=sha512. The handler parses the query parameter and
	//     passes the algorithm to registry.Writer.Upload, which answers 202
	//     Accepted with Location and Range: 0-0 (and optionally
	//     OCI-Chunk-Min-Length). An unknown or unsupported algorithm yields 400
	//     (DIGEST_INVALID or UNSUPPORTED).
	//  4. none present (end-4a): a new upload session is started and the
	//     registry answers 202 Accepted with Location (containing a UUID session
	//     ID), Range: 0-<end-of-range> (0-0 for a new session) and optionally
	//     OCI-Chunk-Min-Length; the client proceeds with PATCH and PUT.
	//
	// The handler reads the query parameters itself. Precedence is: mount,
	// digest, digest-algorithm, then a plain new session.
	//
	// Specification endpoints:
	//   - end-4a POST /v2/<name>/blobs/uploads/
	//   - end-4b POST /v2/<name>/blobs/uploads/?digest=<digest>
	//   - end-4c POST /v2/<name>/blobs/uploads/?digest-algorithm=<algorithm>
	//   - end-11 POST /v2/<name>/blobs/uploads/?mount=<digest>&from=<other_name>
	//
	// See https://github.com/opencontainers/distribution-spec/blob/v1.1.0/spec.md#pushing-a-blob-monolithically
	// See https://github.com/opencontainers/distribution-spec/blob/v1.1.0/spec.md#pushing-a-blob-in-chunks
	// See https://github.com/opencontainers/distribution-spec/blob/v1.1.0/spec.md#mounting-a-blob-from-another-repository
	Post(ctx context.Context, w http.ResponseWriter, r *http.Request, writer registry.Writer, repo names.Repository) error

	// Patch appends one chunk to the session. The body is the chunk with
	// Content-Type: application/octet-stream and Content-Range: <start>-<end>
	// (inclusive, the first chunk starts at 0). Each chunk answers 202 Accepted
	// with Location and Range: 0-<end-of-range>. A chunk uploaded out of order
	// yields 416 Requested Range Not Satisfiable; the client then calls GET to
	// learn the valid offset. If the POST response carried OCI-Chunk-Min-Length,
	// every chunk except the final one should be at least that size.
	//
	// The handler parses Content-Range and compares 'start' with session.Size().
	// When they differ it must not write: it answers 416 with Range: 0-<Size-1>
	// (0-0 for an empty session) and Location. Only when 'start' == Size() does
	// it call Write or Copy with the body.
	//
	// Specification endpoints:
	//   - end-5 PATCH /v2/<name>/blobs/uploads/<reference>
	//
	// See https://github.com/opencontainers/distribution-spec/blob/v1.1.0/spec.md#pushing-a-blob-in-chunks
	Patch(ctx context.Context, w http.ResponseWriter, r *http.Request, writer registry.Writer, args UploadArgs) error

	// Put closes the session. The digest query parameter is the digest of the whole
	// blob, not of the final chunk; the body is optional and, when present, carries
	// the final chunk with Content-Range. On success the registry validates the
	// content against the digest, links the blob into the repository and answers
	// 201 Created with Location (a pullable blob URL).
	//
	// When the body carries Content-Range, the same check as Patch applies before
	// writing the final chunk: a mismatch yields 416 and leaves the session open.
	// Without Content-Range the body, if any, is appended at the current offset.
	//
	// Specification endpoints:
	//   - end-6 PUT /v2/<name>/blobs/uploads/<reference>?digest=<digest>
	//
	// See https://github.com/opencontainers/distribution-spec/blob/v1.1.0/spec.md#pushing-a-blob-in-chunks
	Put(ctx context.Context, w http.ResponseWriter, r *http.Request, writer registry.Writer, args UploadArgs) error

	// Delete cancels the upload session and releases its staging area. It
	// answers 204 No Content on success; an unknown session yields 404
	// BLOB_UPLOAD_UNKNOWN. Clients send this when aborting an upload and ignore
	// failures; a registry that does not receive it should eventually time out
	// unfinished sessions.
	//
	// Specification endpoints:
	//   - end-14 DELETE /v2/<name>/blobs/uploads/<reference>
	//
	// See https://github.com/opencontainers/distribution-spec/blob/v1.1.0/spec.md#cancel-a-blob-upload
	Delete(ctx context.Context, w http.ResponseWriter, r *http.Request, writer registry.Writer, args UploadArgs) error
}
