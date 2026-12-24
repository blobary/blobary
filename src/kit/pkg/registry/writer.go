package registry

import (
	"context"

	"github.com/blobary/kit/pkg/cas"
	"github.com/blobary/kit/pkg/digester"
	"github.com/blobary/kit/pkg/manifests"
	"github.com/blobary/kit/pkg/names"
)

// Writer is the mutating surface of the registry that materializes content:
// manifest revisions, tags and resumable blob uploads. It owns no blob
// lifecycle, so it can be implemented by a write-only sink such as an OCI Image
// Layout writer. Repository names passed to any method are relative to 'Scope':
// the store resolves them as 'Scope'().Repo(name), matching RegistryReader. With
// an empty 'Scope' names are used verbatim and every repository is in scope.
//
// Implementations must:
//   - be safe for concurrent use;
//   - observe context cancellation;
//   - returns an error codes declared in contract only.
type Writer interface {
	Lifecycle

	// WriteManifest stores 'manifest', links it into the repository revisions and
	// returns its digest. The payload bytes are stored verbatim and never
	// re-serialized. The 'descriptor' must be valid and non-empty. The digest is
	// taken from 'descriptor'.
	//
	// Every regular content entry must already exist as a blob in the repository
	// and every children entry as a manifest revision, except for the manifest
	// parent (subject), which may reference a manifest not present in the
	// repository, and except nondistributable layers and sparse references whose
	// acceptance is decided by the implementation. When the parent is accepted, the
	// manifest is recorded as a referrer of the parent digest, and an OCI-Subject
	// header is returned on the wire when the Referrers API is supported. Tags must
	// be validated before the manifest is stored, so an invalid tag rejects the
	// whole call and leaves the repository unchanged. When a tag already exists it
	// is moved to the new digest. Writing a manifest with the same digest twice is
	// idempotent and skips subsequent ones. The 'tags' are the tags from the
	// request: a tag reference path passes the tag itself, and a digest push may
	// pass the values of the 'tag' query parameters; the caller is responsible for
	// the OCI-Tag response header.
	//
	// Rejecting missing content or children entries is permitted by the
	// specification but not required: the specification only mandates accepting a
	// missing parent (subject), while a registry MAY reject descriptors in other
	// fields that reference a blob or manifest not present in the repository.
	//
	// Context cancellation and store failures are returned as-is.
	//
	// Errors:
	//   - errcode.NameInvalid when 'repo' is not a valid repository name or any
	//     tag in 'tags' has an invalid name.
	//   - errcode.ManifestInvalid when Descriptor.MediaType is empty, or
	//     Descriptor.Size is non-zero and differs from len(Payload).
	//   - errcode.ManifestBlobUnknown when a Content or Children entry is not
	//     present in the repository. This rejection is permitted by the
	//     specification, not required; a missing subject never triggers it.
	//   - errcode.DigestInvalid when Descriptor.Digest does not match the payload.
	//
	// Specification endpoints:
	//   - end-7 PUT /v2/<name>/manifests/<reference>
	WriteManifest(ctx context.Context, repo names.Repository, manifest manifests.Manifest, tags ...string) error

	// Tag points 'tag' in 'repo' at 'digest'. The digest must be a manifest
	// revision already linked into the repository. When the tag already exists it
	// is moved to the new digest. An existing repository is required: WriteTag
	// does not create one.
	//
	// Context cancellation and store failures are returned as-is.
	//
	// Errors:
	//   - errcode.NameInvalid when 'repo' is not a valid repository name or 'tag'
	//     has an invalid name.
	//   - errcode.NameUnknown when the repository does not exist.
	//   - errcode.ManifestUnknown when digest is not a manifest revision linked
	//     into the repository.
	Tag(ctx context.Context, repo names.Repository, digest digester.Digest, tag string) error

	// Untag removes the tag association. This method does not remove any data, just
	// untag.
	//
	// Tag deletion is an optional capability of the specification: a registry MAY
	// support deleting a manifest by tag, MAY support only deletion by digest, and
	// MAY disable deletion entirely. When tag deletion is disabled, the registry
	// MUST respond with either 400 Bad Request or 405 Method Not Allowed, and both
	// carry the UNSUPPORTED error code; the store reports this as
	// errcode.Unsupported regardless of which status the registry chose. Removing
	// the last tag from a repository is not specified to drop the repository; any
	// such behaviour is an extension of this store.
	//
	// Context cancellation and store failures are returned as-is.
	//
	// Errors:
	//   - errcode.NameInvalid when 'repo' is not a valid repository name or 'tag'
	//     has an invalid name.
	//   - errcode.NameUnknown when the repository does not exist.
	//   - errcode.ManifestUnknown when the tag does not exist in the repository.
	//   - errcode.Unsupported when the registry disables tag deletion (maps to
	//     400 Bad Request or 405 Method Not Allowed on the wire, both carrying the
	//     UNSUPPORTED error code).
	//
	// Specification endpoint (optional):
	//   - end-9 DELETE /v2/<name>/manifests/<tag>
	Untag(ctx context.Context, repo names.Repository, tag string) error

	// Mount links an already stored blob from the 'from' repository into the
	// 'target' repository without re-uploading it. The blob must be linked into the
	// 'from' repository; linking it into 'target' releases no new blob reference
	// and does not remove the 'from' link. When the blob is not available in 'from'
	// or cannot be mounted, ErrNotMounted is returned and the caller should fall
	// back to a normal upload. Mounting a blob already linked into 'target' is
	// idempotent.
	//
	// Context cancellation and store failures are returned as-is.
	//
	// Errors:
	//   - errcode.NameInvalid when 'target' or 'from' is not a valid repository
	//     name, or 'digest' is not a valid digest.
	//   - ErrNotMounted when the blob is not available in from or cannot be
	//     mounted; the caller falls back to a normal upload.
	//
	// Specification endpoints:
	//   - end-11 POST /v2/<name>/blobs/uploads/?mount=<digest>&from=<other_name>
	Mount(ctx context.Context, target names.Repository, from names.Repository, digest digester.Digest) error

	// Upload begins a new blob upload session for the repository and returns the
	// session handle. The blob is not linked into the repository until
	// RepositoryUploader.Commit succeeds. The upload session is independent of any
	// existing repository: starting a session for an unknown repository is allowed
	// and does not create one.
	//
	// The 'algorithm' selects the hash algorithm the store uses to address the
	// blob; a zero value selects the store default (sha256). Upload always starts a
	// session; you need manually check blob existence before upload opening.
	//
	// Context cancellation and store failures are returned as-is.
	//
	// Errors:
	//   - errcode.NameInvalid when 'repo' is not a valid repository name.
	//
	// Specification endpoints:
	//   - end-4a POST /v2/<name>/blobs/uploads/
	Upload(ctx context.Context, repo names.Repository, algorithm digester.Algorithm) (Uploader, error)

	// ResumeUpload re-opens a previously started upload session by its ID and
	// returns the session handle. Session state is persistent: the returned
	// session has the same Size() after a process restart or on another replica.
	// The session must belong to repo and must not have been committed or
	// cancelled. A committed session is not resumable and is reported as unknown.
	// An unknown ID, a session of another repository or a session that no longer
	// exists is reported as error. A concurrent or stale writer gets
	// errcode.BlobUploadInvalid; a missing session is reported as
	// errcode.BlobUploadUnknown.
	//
	// Context cancellation and store failures are returned as-is.
	//
	// Errors:
	//   - errcode.NameInvalid when 'repo' is not a valid repository name or 'id'
	//     is empty.
	//   - errcode.BlobUploadUnknown when no such session exists for the repository.
	//
	// Specification endpoints:
	//   - end-5 PATCH /v2/<name>/blobs/uploads/<reference>
	//   - end-6 PUT /v2/<name>/blobs/uploads/<reference>?digest=<digest>
	ResumeUpload(ctx context.Context, repo names.Repository, id string) (Uploader, error)
}

// Uploader is a resumable blob upload session bound to a repository. It
// embeds BlobUploader, so it streams into the underlying blob store's staging
// area exactly the same way, and narrows Commit: on success the blob is
// published and linked into the repository.
//
// A session has a single writer at a time, enforced by a lease in the metadata
// store. Session state is persisted, so the session survives a process restart
// and can be resumed from another replica.
type Uploader interface {
	cas.Uploader

	// Commit validates the staged content against 'desc', publishes it as a blob
	// and links it into the repository. Raw/Size/Digest validation rules match
	// cas.Uploader.Commit: an empty desc.Digest asks the store to compute it, a
	// non-positive desc.Size disables the size check, and errcode.DigestInvalid or
	// errcode.SizeInvalid is returned on mismatch. Commit is idempotent: a
	// repeated call after success returns the same descriptor with no error, and
	// re-linking the blob into the repository is a no-op.
	Commit(ctx context.Context, desc manifests.Descriptor) (manifests.Descriptor, error)
}
