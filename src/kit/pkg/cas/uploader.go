package cas

import (
	"context"
	"io"

	"github.com/blobary/kit/pkg/manifests"
)

// Uploader is a resumable blob upload session. Content is streamed into a
// private staging area owned by the store, validated on Commit, and only then
// becomes visible as a blob. An abandoned session must be Canceled to release
// its staging.
//
// A session has a single writer at a time, enforced by a lease in the metadata
// store with a TTL renewed on every write: a concurrent or stale writer gets
// errcode.BlobUploadInvalid. Session state is persisted, so the session survives a
// process restart; Writer.Resume returns the same session with the same Size()
// after a restart and reports errcode.BlobUploadUnknown only when the session does not
// exist, was committed or was canceled.
type Uploader interface {
	// ID returns the persistent opaque upload identifier. It is stable across
	// restarts and is used only to resume the session; it is otherwise
	// meaningless to the caller.
	ID() string

	// Size returns the number of bytes written so far.
	Size() int64

	// Write appends 'p' to the staging area at the current Size(). The caller
	// validates Content-Range against Size() before writing: on a mismatch the
	// session must not be modified. It returns errcode.BlobUploadInvalid when the session
	// can no longer accept content (for example, a write after Commit); the
	// client must restart the upload.
	Write(ctx context.Context, p []byte) (int, error)

	// Copy streams all of 'r' into the staging area at the current Size(). The
	// caller validates Content-Range against Size() before writing: on a mismatch
	// the session must not be modified. It returns errcode.BlobUploadInvalid when the
	// session can no longer accept content; the client must restart the upload.
	Copy(ctx context.Context, r io.Reader) (int64, error)

	// Commit validates the staged content against 'desc' and publishes it as a
	// blob. An empty 'desc'.Digest asks the store to compute it; a non-positive
	// 'desc'.Size disables the size check. It returns errcode.DigestInvalid or
	// errcode.SizeInvalid on mismatch, and errcode.BlobUploadInvalid when the
	// session is broken and cannot be completed. Commit is idempotent: a
	// repeated call after success returns the same descriptor with no error.
	Commit(ctx context.Context, desc manifests.Descriptor) (manifests.Descriptor, error)

	// Cancel abandons the upload, releasing its staging area. It is safe to call
	// after Commit.
	Cancel(ctx context.Context) error
}
