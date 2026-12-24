// Package cas defines the contracts of the content-addressable blob store: blob
// content addressed by digest and written only through resumable upload
// sessions.
//
// The blob store owns the blob content. The registry (pkg/storage) only links a
// blob into a repository and unlinks it later; a zero reference count marks the
// blob for later garbage collection.
//
// # Interfaces
//
//	Reader            read-only blob store surface: Close, StatBlob, OpenBlob.
//	Writer            mutating blob store surface: Upload and Resume.
//	Deleter           destructive blob store surface: Delete.
//	GarbageCollector  collects blobs with a zero reference count.
//	Blobs             Reader + Writer.
//	Uploader          a resumable blob upload session staging content before Commit.
//
// Consumers that need only one surface should accept the matching narrow
// interface instead of Blobs.
//
// # Errors
//
// Errors are errcode.Error values from errcode; compare them with errors.Is
// against the corresponding Descriptor.Error() value, which matches on Code:
//
//	errcode.BlobUnknown         a blob is not present in the store.
//	errcode.DigestInvalid       uploaded content does not match its digest.
//	errcode.SizeInvalid         uploaded content does not match its size.
//	errcode.BlobUploadUnknown   an upload session is not found.
//	errcode.BlobUploadInvalid   an upload session can no longer proceed.
//
// Context cancellation and transient store failures are returned as-is and are
// never mapped to a not-found error.
//
// # Lifecycle
//
// Implementations must be safe for concurrent use and must observe context
// cancellation. Closing a store is idempotent: closing an already closed store
// returns nil.
//
// # Upload sessions
//
// Content is streamed into a private staging area owned by the store, validated
// on Commit, and only then becomes visible as a blob. Session state (id,
// offset, running hash, owner) is persisted in the metadata store, so a session
// survives a process restart and can be resumed from another replica. An
// abandoned session must be Canceled to release its staging. A session has a
// single writer at a time, enforced by a lease in the metadata store with a TTL
// renewed on every write: a concurrent or stale writer gets
// errcode.BlobUploadInvalid. The store guarantees that Writer.Resume returns
// the same session with the same Size() after a restart.
//
// # Ownership
//
// The blob store is the single owner of blob content: it publishes blobs on
// Commit and removes them on Delete or GarbageCollect. The registry never
// writes or removes blob content; it only links and unlinks blobs.
package cas
