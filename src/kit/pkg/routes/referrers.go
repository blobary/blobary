package routes

import (
	"context"
	"net/http"

	"github.com/blobary/kit/pkg/digester"
	"github.com/blobary/kit/pkg/names"
	"github.com/blobary/kit/pkg/registry"
)

// ReferrersArgs carries the path parameters of a referrers endpoint, extracted
// from the URL by the router before the handler is called.
type ReferrersArgs struct {
	// Repository is the target repository.
	Repository names.Repository

	// Subject is the digest of the manifest named in the subject field.
	Subject digester.Digest
}

// Referrers is the set of handlers for the referrers listing endpoints defined
// by the OCI Distribution Specification v1.1.0:
//
//	GET /v2/<name>/referrers/<digest>
//	GET /v2/<name>/referrers/<digest>?artifactType=<artifactType>
//	GET /v2/<name>/referrers/<digest>?artifactType=<artifactType>&n=<integer>&last=<cursor> (end-12ext)
//
// <name> maps to ReferrersArgs.Repository and <digest> to ReferrersArgs.Subject;
// the artifactType filter is read from the request URL by the handler. Error
// responses use the spec's ErrorCode body (pkg/errcode).
type Referrers interface {
	// Get returns the descriptors of manifests in the repository whose subject
	// field names subject. 200 OK with a JSON body that is an image index
	// (Content-Type: application/vnd.oci.image.index.v1+json) listing the
	// descriptors; when there are no matching referrers an empty manifest list is
	// returned, still with 200. An unknown repository or a subject with no
	// referrers yields 200 with an empty index, not 404; a registry that supports
	// the referrers API must not answer 404 for a valid request (only 400 for an
	// invalid repository name or subject digest). Errors follow the errcode descriptors:
	// errcode.NameInvalid (invalid repository name or subject digest) yields 400
	// Bad Request. The descriptors carry the manifest media type, digest, size and
	// annotations, plus artifactType: the manifest's artifactType when present, or
	// the config descriptor mediaType for an image manifest without one (omitted
	// for an index without artifactType).
	//
	// The handler reads n, last and artifactType from the query string and maps
	// them onto the storage.ReferrersResult returned by storage.Reader.Referrers:
	// n is the page size and last is the pager cursor (an opaque value taken from a
	// previous page's Link header, not a digest). When n is absent the handler
	// collects every matching descriptor through result.Pager and returns no Link
	// header. When n is present the handler requests one page of size n; n=0
	// returns an empty index without calling Pager.Page and sets no Link header.
	// When the pager reports a next cursor, the handler includes a Link header
	// (RFC 5988, rel="next") pointing at the next page. The next-page URL
	// preserves all query parameters of the original request (including
	// artifactType when present and n when present) and sets last to the next
	// cursor.
	//
	// With artifactType (end-12b) the list is filtered to that media type and the
	// response includes the header OCI-Filters-Applied: artifactType; the header
	// lists all applied filters comma-separated. The handler sets this header only
	// when artifactType is non-empty and the returned ReferrersResult.FilterApplied
	// is true; otherwise the header is omitted and the unfiltered list is
	// returned.
	//
	// The handler reads artifactType from the query string and passes it to
	// storage.Reader.Referrers. The registry indexes a manifest by its subject when
	// it is pushed through Manifest.Put and must also include preexisting manifests
	// that have a valid subject field when the API is enabled.
	//
	// Specification endpoints:
	//   - end-12a   GET /v2/<name>/referrers/<digest>
	//   - end-12b   GET /v2/<name>/referrers/<digest>?artifactType=<artifactType>
	//   - end-12ext GET /v2/<name>/referrers/<digest>?artifactType=<artifactType>&n=<integer>&last=<cursor>
	//
	// See https://github.com/opencontainers/distribution-spec/blob/v1.1.0/spec.md#listing-referrers
	// See https://github.com/opencontainers/distribution-spec/blob/v1.1.0/spec.md#enabling-the-referrers-api
	Get(ctx context.Context, w http.ResponseWriter, r *http.Request, reader registry.Reader, args ReferrersArgs) error
}
