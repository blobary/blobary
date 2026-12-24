package cas

import (
	"context"

	"github.com/blobary/kit/pkg/digester"
)

// Deleter is the destructive surface of a blob store. Implementations must be
// safe for concurrent use and must observe context cancellation.
type Deleter interface {
	Lifecycle

	// Delete removes the blob content. It returns nil when the blob is provably
	// absent, so deleting the same 'digest' twice is idempotent. Transient
	// failures are returned as-is.
	Delete(ctx context.Context, digest digester.Digest) error
}

type Lifecycle interface {
	// Address returns the address where the store actually lives.
	Address() string

	// Ping reports whether the store is reachable.
	Ping(ctx context.Context) error

	// Close releases the resources the store owns. It is idempotent.
	Close(ctx context.Context) error
}
