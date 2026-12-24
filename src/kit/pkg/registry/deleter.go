package registry

import (
	"context"

	"github.com/blobary/kit/pkg/digester"
	"github.com/blobary/kit/pkg/names"
)

// Deleter is the destructive surface of the registry: it unlinks and removes
// repository metadata. Repository names are relative to 'Scope' and resolved as
// 'Scope'().Repo(name), matching RegistryReader.
//
// Deletion is an optional capability of the OCI Distribution specification: a
// registry MAY support deleting manifests and blobs, and MAY disable deletion
// entirely. When deletion is disabled, the registry MUST respond with either
// 400 Bad Request or 405 Method Not Allowed, both carrying the UNSUPPORTED
// error code; the store reports this uniformly as errcode.Unsupported. This is
// a deliberate configuration of the registry, not a store failure and not an
// authorization denial.
//
// Implementations must be safe for concurrent use and must observe context
// cancellation.
type Deleter interface {
	Lifecycle

	// DeleteRepository removes a repository, its tags and all its metadata,
	// releasing the reference count of every blob it linked. Blob content is left
	// in the blob store. Deleting an unknown repository is reported as
	// errcode.NameUnknown.
	//
	// Repository deletion is an extension of this store, not an endpoint of the
	// OCI Distribution specification: the specification defines deletion only for
	// manifests and blobs. The disabled-deletion rule still applies to this
	// operation as a matter of store policy; when the registry disables deletion,
	// errcode.Unsupported is returned.
	//
	// Context cancellation and store failures are returned as-is.
	//
	// Errors:
	//   - errcode.NameInvalid when 'repo' is not a valid repository name.
	//   - errcode.NameUnknown when the repository does not exist.
	//   - errcode.Unsupported when deletion is disabled by the registry.
	DeleteRepository(ctx context.Context, repo names.Repository) error

	// DeleteManifest deletes a manifest revision from the repository.
	//
	// A tag reference is resolved to its digest first. The manifest is then
	// unlinked from the repository revisions, and all tags in the repository that
	// point to that manifest digest are removed as part of the deletion. Blob
	// content is not removed. This matches the OCI Distribution specification:
	// deleting a manifest by digest removes the tags that reference it, so a GET
	// by the digest or by any of those tags returns 404. Deleting by tag removes
	// only that tag (see Writer.Untag) and leaves the manifest revision in place.
	//
	// Deletion is an optional capability of the specification. When the registry
	// disables deletion, it responds with either 400 Bad Request or 405 Method
	// Not Allowed, both carrying the UNSUPPORTED error code; the store reports
	// this as errcode.Unsupported regardless of which status the registry chose.
	//
	// Context cancellation and store failures are returned as-is.
	//
	// Errors:
	//   - errcode.NameInvalid when 'repo' is not a valid repository name or 'ref'
	//     carries an invalid tag or digest.
	//   - errcode.NameUnknown when the repository does not exist.
	//   - errcode.ManifestUnknown when the tag or digest cannot be resolved to a
	//     manifest revision in the repository.
	//   - errcode.Unsupported when deletion is disabled by the registry.
	//
	// Specification endpoints:
	//   - end-9 DELETE /v2/<name>/manifests/<reference>
	DeleteManifest(ctx context.Context, repo names.Repository, ref names.Ref) error

	// DeleteBlob unlinks a blob from the repository, releasing one reference. Blob
	// content is not removed; it is left in the blob store. Deleting a blob that
	// is not linked into the repository is reported as errcode.BlobUnknown, not
	// as success.
	//
	// Deletion is an optional capability of the specification. When the registry
	// disables deletion, it responds with either 400 Bad Request or 405 Method
	// Not Allowed, both carrying the UNSUPPORTED error code; the store reports
	// this as errcode.Unsupported regardless of which status the registry chose.
	//
	// Context cancellation and store failures are returned as-is.
	//
	// Errors:
	//   - errcode.NameInvalid when 'repo' is not a valid repository name or 'blob'
	//     is not a valid digest.
	//   - errcode.NameUnknown when the repository does not exist.
	//   - errcode.BlobUnknown when the blob is not linked into the repository.
	//   - errcode.Unsupported when deletion is disabled by the registry.
	//
	// Specification endpoints:
	//   - end-10 DELETE /v2/<name>/blobs/<digest>
	DeleteBlob(ctx context.Context, repo names.Repository, blob digester.Digest) error
}
