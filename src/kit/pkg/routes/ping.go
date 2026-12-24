package routes

import (
	"context"
	"net/http"

	"github.com/blobary/kit/pkg/registry"
)

// Ping is the set of handlers for the API version check endpoints defined by
// the OCI Distribution Specification v1.1.0:
//
//	GET  /v2/
//	HEAD /v2/
//
// A 200 OK response means the registry implements the specification. The
// endpoints carry no path parameters and MAY be used for
// authentication/authorization purposes.
type Ping interface {
	// Head checks whether the registry implements the specification without
	// returning a body. 200 OK when the registry is reachable; a storage.Ping
	// error is mapped to 500 Internal Server Error. A 401 is added by the
	// authentication middleware, not by the handler.
	//
	// Specification endpoints:
	//   - end-1 HEAD /v2/
	//
	// See https://github.com/opencontainers/distribution-spec/blob/v1.1.0/spec.md#determining-support
	Head(ctx context.Context, w http.ResponseWriter, r *http.Request, lifecycle registry.Lifecycle) error

	// Get checks whether the registry implements the specification. 200 OK when
	// the registry is reachable; a storage.Ping error is mapped to 500 Internal
	// Server Error. A 401 is added by the authentication middleware, not by the
	// handler.
	//
	// Specification endpoints:
	//   - end-1 GET /v2/
	//
	// See https://github.com/opencontainers/distribution-spec/blob/v1.1.0/spec.md#determining-support
	Get(ctx context.Context, w http.ResponseWriter, r *http.Request, lifecycle registry.Lifecycle) error
}
