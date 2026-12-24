package routes

import (
	"context"
	"net/http"

	"github.com/blobary/kit/pkg/names"
	"github.com/blobary/kit/pkg/registry"
)

// ManifestArgs carries the path parameters of a manifest endpoint, extracted
// from the URL by the router before the handler is called.
type ManifestArgs struct {
	// Repository is the target repository.
	Repository names.Repository

	// Reference is the target manifest reference: a tag or a digest. The spec
	// distinguishes the two by syntax: a digest starts with an algorithm prefix
	// (e.g. "sha256:..."), otherwise the value is a tag.
	Reference names.Ref
}

// Manifest is the set of handlers for the manifest endpoints defined by the
// OCI Distribution Specification v1.1.0:
//
//	GET    /v2/<name>/manifests/<reference>
//	HEAD   /v2/<name>/manifests/<reference>
//	PUT    /v2/<name>/manifests/<reference>
//	DELETE /v2/<name>/manifests/<reference>
//
// The <name> maps to ManifestArgs.Repository and <reference> to
// ManifestArgs.Reference. Successful responses carry the manifest media type in
// Content-Type and the canonical digest in Docker-Content-Digest; error
// responses use the spec's ErrorCode body (pkg/errcode).
type Manifest interface {
	// Head checks whether the manifest referenced by reference (tag or digest)
	// exists, without returning the body. 200 on success, 404 when the repository
	// or manifest is unknown. The response carries the same headers as Get
	// (Content-Type and Docker-Content-Digest).
	//
	// Specification endpoints:
	//   - end-3 HEAD /v2/<name>/manifests/<reference>
	//
	// See https://github.com/opencontainers/distribution-spec/blob/v1.1.0/spec.md#checking-if-content-exists-in-the-registry
	Head(ctx context.Context, w http.ResponseWriter, r *http.Request, reader registry.Reader, args ManifestArgs) error

	// Get returns the manifest referenced by reference (tag or digest). 200 with
	// the manifest body on success, 404 when the repository or manifest is unknown.
	// Content-Type matches the type the manifest was pushed with;
	// Docker-Content-Digest carries the canonical digest.
	//
	// Specification endpoints:
	//   - end-3 GET /v2/<name>/manifests/<reference>
	//
	// See https://github.com/opencontainers/distribution-spec/blob/v1.1.0/spec.md#pulling-manifests
	Get(ctx context.Context, w http.ResponseWriter, r *http.Request, reader registry.Reader, args ManifestArgs) error

	// Put uploads a manifest under the given tag or digest. Content-Type identifies
	// the manifest media type and must match the payload's mediaType field when
	// present. The payload is stored in the exact byte representation provided by
	// the client. Every regular referenced blob must already exist in the
	// repository (else MANIFEST_BLOB_UNKNOWN); nondistributable layers and sparse
	// references may be absent, and whether such manifests are accepted is decided
	// by the implementation. On success the registry answers 201 Created with
	// Location (a pullable manifest URL) and Docker-Content-Digest headers; a body
	// over the manifest size limit yields 413 Payload Too Large.
	//
	// The handler parses the 'tag' query parameters itself. When Reference is a
	// digest, each 'tag' query value is passed to registry.Writer.WriteManifest as
	// a tag to attach to the pushed digest (end-7b); when Reference is a tag, the
	// 'tag' query is ignored. The response must include an OCI-Tag header (RFC 9110
	// field semantics, one or more headers, values comma-separated) naming every
	// accepted tag. The registry should accept at least 10 tags per request and
	// may answer 414 Request-URI Too Long when too many tags are included.
	//
	// When the manifest carries a subject field and the registry supports the
	// referrers API, the response must include the OCI-Subject header with the
	// subject digest, and the manifest is indexed so it is discoverable via GET
	// /v2/<name>/referrers/<digest>. The subject manifest does not have to exist:
	// the PUT still succeeds with 201 and the manifest is indexed by the subject
	// digest regardless. Without the OCI-Subject header the client falls back to
	// the referrers tag schema.
	//
	// Specification endpoints:
	//   - end-7a PUT /v2/<name>/manifests/<tag-or-digest>
	//   - end-7b PUT /v2/<name>/manifests/<digest>?tag=1&tag=2&tag=3
	//
	// See https://github.com/opencontainers/distribution-spec/blob/v1.1.0/spec.md#pushing-manifests
	// See https://github.com/opencontainers/distribution-spec/blob/v1.1.0/spec.md#pushing-manifests-with-subject
	Put(ctx context.Context, w http.ResponseWriter, r *http.Request, writer registry.Writer, args ManifestArgs) error

	// Delete removes the manifest referenced by reference (tag or digest). Deleting
	// by tag removes the tag and answers 202 Accepted; if tag deletion is disabled
	// by the registry implementation the registry answers 400 Bad Request or 405
	// Method Not Allowed (via errcode.Unsupported). Whether deletion is disabled is
	// determined by the registry configuration, not by the storage.Deleter
	// contract. Deleting by digest removes the manifest revision together with all
	// tags pointing to it and answers 202 Accepted, so a later GET by the digest
	// or by any of those tags returns 404; 404 when the repository does not exist.
	// When the manifest carries a subject field, the client updates the referrers
	// tag schema if the referrers API is unavailable.
	//
	// Specification endpoints:
	//   - end-9 DELETE /v2/<name>/manifests/<reference>
	//
	// See https://github.com/opencontainers/distribution-spec/blob/v1.1.0/spec.md#deleting-tags
	// See https://github.com/opencontainers/distribution-spec/blob/v1.1.0/spec.md#deleting-manifests
	Delete(ctx context.Context, w http.ResponseWriter, r *http.Request, deleter registry.Deleter, args ManifestArgs) error
}
