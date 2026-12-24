package registry

import (
	"context"
	"io"

	"github.com/blobary/kit/pkg/digester"
	"github.com/blobary/kit/pkg/manifests"
	"github.com/blobary/kit/pkg/names"
)

// Reader is the read-only surface of the registry: the repositories, tags,
// manifest revisions and repository-scoped blob reads.
//
// Repository names passed to any method are relative to 'Scope': the store
// resolves them as 'Scope'().Repo(name). Repositories enumerates repository names
// relative to 'Scope' as well, stripped of the prefix, and only for repositories
// physically stored under it. With an empty 'Scope' names are used verbatim and
// every repository is in scope.
//
// Implementations must:
//   - be safe for concurrent use;
//   - observe context cancellation;
//   - returns an error codes declared in contract only.
type Reader interface {
	Lifecycle

	// Repositories returns a pager over the repository names, relative to 'Scope'
	// and byte-sorted. Pagination, iteration and collection are performed through
	// the Pager[string] returned; see Pager for 'cursor', 'size' and 'next'
	// semantics. Remote stores must probe the catalog endpoint lazily on the first
	// call and cache the result. An unsuccessful call yields no pager.
	//
	// Errors:
	//   - errcode.Unsupported when the registry cannot list repositories.
	Repositories(ctx context.Context) (Pager[string], error)

	// Tags returns a pager over the tags in the repository in lexical order.
	// Pagination, iteration and collection are performed through the Pager[string]
	// returned; see Pager for 'cursor', 'size' and 'next' semantics. An existing
	// repository without tags yields an empty pager and no error.
	//
	// Name validation and existence checks happen when Tags is called, not
	// lazily in Pager.Page: a successful call yields a pager whose Page,
	// Enumerate and Collect report only context cancellation and store failures.
	//
	// Context cancellation and store failures are returned as-is.
	//
	// Errors:
	//   - errcode.NameInvalid when 'repo' is not a valid repository name.
	//   - errcode.NameUnknown when the repository does not exist: either it was
	//     never written or its last tag was removed (DeleteTag drops the
	//     repository).
	//
	// Specification endpoints:
	//   - end-8a GET /v2/<name>/tags/list
	//   - end-8b GET /v2/<name>/tags/list?n=<integer>&last=<integer>
	Tags(ctx context.Context, repo names.Repository) (Pager[string], error)

	// Bindings returns a pager over the manifest digests in the repository that
	// have at least one tag, each paired with the tags pointing at it. Bindings
	// are byte-sorted by Digest, and the tags within a binding are byte-sorted
	// without duplicates. Pagination, iteration and collection are performed
	// through the Pager[Binding] returned; see Pager for 'cursor', 'size' and
	// 'next' semantics. An existing repository without tags yields an empty pager
	// and no error.
	//
	// Name validation and existence checks happen when Bindings is called, not
	// lazily in Pager.Page: a successful call yields a pager whose Page,
	// Enumerate and Collect report only context cancellation and store failures.
	//
	// Context cancellation and store failures are returned as-is.
	//
	// Errors:
	//   - errcode.NameInvalid when 'repo' is not a valid repository name.
	//   - errcode.NameUnknown when the repository does not exist: either it was
	//     never written or its last tag was removed (DeleteTag drops the
	//     repository).
	Bindings(ctx context.Context, repo names.Repository) (Pager[Binding], error)

	// Digest returns the digest the tag currently points at. The digest is the
	// tag's current target: the latest WriteTag wins.
	//
	// Context cancellation and store failures are returned as-is.
	//
	// Errors:
	//   - errcode.NameInvalid when 'repo' is not a valid repository name or 'tag'
	//     has invalid name.
	//   - errcode.NameUnknown when the repository does not exist.
	//   - errcode.ManifestUnknown when the repository exists but the tag does not.
	//
	// Specification endpoints:
	//   - end-3 HEAD /v2/<name>/manifests/<reference>
	Digest(ctx context.Context, repo names.Repository, tag string) (digester.Digest, error)

	// Manifest returns the manifest the reference points at, parsed into its wire
	// type. 'ref' is either a tag or a digest: a tag is resolved to its current
	// digest first. An existing repository without tags yields
	// errcode.ManifestUnknown for any tag reference.
	//
	// Context cancellation and store failures are returned as-is.
	//
	// Errors:
	//   - errcode.NameInvalid when 'repo' is not a valid repository name or 'ref'
	//     carries an invalid tag or digest.
	//   - errcode.NameUnknown when the repository does not exist.
	//   - errcode.ManifestUnknown when the repository exists but the tag or digest
	//     does not.
	//   - errcode.ManifestInvalid when the stored payload cannot be decoded as a
	//     supported manifest format.
	//
	// Specification endpoints:
	//   - end-3 GET /v2/<name>/manifests/<reference>
	Manifest(ctx context.Context, repo names.Repository, ref names.Ref) (manifests.Manifest, error)

	// Referrers returns a ReferrersResult over the descriptors of every manifest
	// revision in the repository whose subject is the given digest, in digest
	// order. A non-empty 'artifactType' keeps only the entries whose effective
	// artifact type matches it; FilterApplied is true when the filter was applied
	// and false when the registry does not support filtering and returns the
	// unfiltered list. With an empty 'artifactType' no filter is requested and
	// FilterApplied is false. Pagination, iteration and collection are performed
	// through the Pager in the result; see Pager for 'cursor', 'size' and 'next'
	// semantics. An unknown repository or a subject with no referrers yields an
	// empty pager and no error; an empty page is a non-nil slice, so it serializes
	// as an empty JSON array rather than null. The returned descriptors carry the
	// manifest media type, digest, size and annotations.
	//
	// Context cancellation and store failures are returned as-is.
	//
	// Errors:
	//   - errcode.NameInvalid when 'repo' is not a valid repository name or
	//     'subject' is not a valid digest.
	//
	// Specification endpoints:
	//   - end-12a GET /v2/<name>/referrers/<digest>
	//   - end-12b GET /v2/<name>/referrers/<digest>?artifactType=<artifactType>
	Referrers(ctx context.Context, repo names.Repository, subject digester.Digest, artifactType string) (ReferrersResult, error)

	// StatBlob returns the descriptor of a blob linked into the repository without
	// reading its content. The descriptor carries the blob digest, size and media
	// type. A blob that exists in the blob store but is not linked into the
	// repository is unknown to it. A linked blob whose content is missing from the
	// blob store is reported as errcode.BlobUnknown, not as an internal failure.
	//
	// Context cancellation and store failures are returned as-is.
	//
	// Errors:
	//   - errcode.NameInvalid when 'repo' is not a valid repository name or
	//     'digest' is not a valid digest.
	//   - errcode.NameUnknown when the repository does not exist.
	//   - errcode.BlobUnknown when the repository exists but the blob is not
	//     linked into it.
	//
	// Specification endpoints:
	//   - end-2 HEAD /v2/<name>/blobs/<digest>
	StatBlob(ctx context.Context, repo names.Repository, digest digester.Digest) (manifests.Descriptor, error)

	// OpenBlob returns a reader over 'length' bytes of a blob linked into the
	// repository starting at 'offset'. A zero 'length' reads to the end. The
	// caller closes the returned reader. The blob must be linked into the
	// repository: a blob that exists in the blob store but is not linked is
	// unknown to the repository.
	//
	// Context cancellation and store failures are returned as-is.
	//
	// Errors:
	//   - errcode.NameInvalid when 'repo' is not a valid repository name or
	//     'digest' is not a valid digest.
	//   - errcode.NameUnknown when the repository does not exist.
	//   - errcode.BlobUnknown when the repository exists but the blob is not
	//     linked into it, or its content is missing from the blob store.
	//   - errcode.SizeInvalid when 'offset' is past the blob end (including
	//     'offset' == size) or 'length' extends past it.
	//
	// Specification endpoints:
	//   - end-2 GET /v2/<name>/blobs/<digest>
	OpenBlob(ctx context.Context, repo names.Repository, offset, length uint64) (io.ReadCloser, error)
}
