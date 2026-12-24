package cas

import (
	"context"

	"github.com/blobary/kit/pkg/digester"
)

// Writer is the mutating surface of a blob store.
//
// Content is written only through upload sessions; there is no direct put.
// Implementations must be safe for concurrent use and must observe context
// cancellation.
type Writer interface {
	Lifecycle

	// Upload begins a new upload session. Session state is persisted in the
	// metadata store, and the ID it returns is stable across restarts. The
	// session is not visible as a blob until Uploader.Commit succeeds. Upload
	// always starts a session; whether the content already exists is not checked.
	//
	// 'algorithm' selects the hash algorithm the store uses to address the blob;
	// a zero value selects the store default (sha256).
	Upload(ctx context.Context, algorithm digester.Algorithm) (Uploader, error)

	// Resume re-opens a previously started upload by its 'id' from persistent
	// state and returns the same session with the same Size() after a restart.
	// It returns errcode.BlobUploadUnknown when the session does not exist, was
	// committed or was canceled.
	Resume(ctx context.Context, id string) (Uploader, error)
}
