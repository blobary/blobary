package routes

import (
	"context"
	"net/http"

	"github.com/blobary/kit/pkg/names"
	"github.com/blobary/kit/pkg/registry"
)

// Tags is the handler for the tag listing endpoints defined by the OCI
// Distribution Specification v1.1.0:
//
//	GET /v2/<name>/tags/list
//	GET /v2/<name>/tags/list?n=<integer>&last=<tagname>
//
// The <name> is the target repository; the n and last query parameters are read
// from the request URL by the handler. A successful response is a JSON body of
// the form {"name": "<name>", "tags": ["<tag1>", ...]} with tags in lexical
// order; a repository without tags yields an empty tags list.
type Tags interface {
	// Get returns the tags of repo in lexical order. Without query parameters
	// (end-8a) every tag is returned with 200 OK. With n (end-8b) at most n tags
	// are returned; n=0 yields an empty list and must not include a Link header.
	// With last, the result starts non-inclusively after last; last is a tag name,
	// not a numerical index, and n is optional when last is given. A last value
	// that is not an existing tag is not an error: the handler returns the tags
	// that sort lexicographically after it.
	//
	// Errors follow the errcode descriptors: errcode.NameInvalid yields 400 for an
	// invalid repository name, and errcode.NameUnknown yields 404 when the
	// repository is unknown. A non-numeric or negative n is ignored and treated as
	// absent.
	//
	// The handler reads n and last from the query string and maps them onto the
	// storage.Pager returned by registry.Tags: cursor is last. When n is absent (or
	// ignored as invalid) and last is empty the handler collects every tag through
	// the pager (Collect/Enumerate) and does not page by size. When n is absent and
	// last is non-empty the handler starts at cursor last and pages until the pager
	// is exhausted, returning every tag after last; the response is a single page
	// and carries no Link header. When n is present and greater than 65535 it is
	// clamped to 65535 (math.MaxUint16). For n=0 the handler returns the empty list
	// directly, does not call Pager.Page and sets no Link header.
	//
	// Specification endpoints:
	//   - end-8a GET /v2/<name>/tags/list
	//   - end-8b GET /v2/<name>/tags/list?n=<integer>&last=<tagname>
	//
	// See https://github.com/opencontainers/distribution-spec/blob/v1.1.0/spec.md#listing-tags
	Get(ctx context.Context, w http.ResponseWriter, r *http.Request, reader registry.Reader, repo names.Repository) error
}
