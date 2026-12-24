package cas

import (
	"context"
	"io"

	"github.com/blobary/kit/pkg/digester"
	"github.com/blobary/kit/pkg/manifests"
)

// Blobs is the full blob store: the read-only Reader surface plus the mutating
// Writer surface and the upload sessions it hands out. Implementations must be
// safe for concurrent use and must observe context cancellation.
type Blobs interface {
	Reader
	Writer
	Deleter
}

// Reader is the read-only surface of a blob store. Implementations must be safe
// for concurrent use and must observe context cancellation.
type Reader interface {
	Lifecycle

	// StatBlob returns the descriptor of a blob. It returns errcode.BlobUnknown when
	// the blob is provably absent; transient failures are returned as-is.
	StatBlob(ctx context.Context, digest digester.Digest) (manifests.Descriptor, error)

	// OpenBlob returns a reader over 'length' bytes of the blob starting at
	// 'offset'. A negative 'length' reads to the end. The caller closes the
	// reader. It returns errcode.BlobUnknown when the blob is provably absent.
	OpenBlob(ctx context.Context, digest digester.Digest, offset, length int64) (io.ReadCloser, error)
}
