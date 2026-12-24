package registry

import (
	"context"

	"github.com/blobary/kit/pkg/names"
)

// Registry is the full registry store: read, write and delete. It owns the
// repository metadata and references a separate content-addressable blob store.
// A consumer that needs only one surface should accept the matching narrow
// interface instead.
type Registry interface {
	Reader
	Writer
	Deleter
}

// Lifecycle carries the store identity (Address, Scope) and the lifecycle hooks
// (Ping, Close) shared by every registry surface. It is embedded by
// RegistryReader, RegistryWriter and RegistryDeleter so the store's lifecycle
// is reachable through any of them.
//
// Implementations must:
//   - be safe for concurrent use;
//   - observe context cancellation;
//   - returns an error codes declared in contract only.
type Lifecycle interface {
	// Address returns the address where the store actually lives.
	Address() string

	// Scope returns the repository prefix the store operates in. Every
	// repository it is asked about is resolved under this 'Scope' prefix.
	Scope() names.Namespace

	// Ping reports whether the store is reachable.
	Ping(ctx context.Context) error

	// Close releases the resources the store owns. It is idempotent.
	Close(ctx context.Context) error
}
