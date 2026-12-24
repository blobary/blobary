// Package registry defines the contracts of the OCI Distribution storage layer.
//
// The package is split into two independent surfaces:
//
//   - Registry (reader.go, writer.go, deleter.go, lifecycle.go): repository
//     metadata, tags, manifest revisions and repository-scoped blob links. A store
//     owns the repository metadata and references a separate content-addressable
//     blob store.
//   - Blob content is owned by the separate content-addressable blob store in
//     pkg/cas (cas.Reader, cas.Writer, cas.Deleter, cas.Uploader), addressed by
//     digest and written only through resumable upload sessions.
//
// The contracts map onto the OCI Distribution Specification:
//
//	https://github.com/opencontainers/distribution-spec/blob/v1.1.0/spec.md
//
// # Interfaces
//
//	Lifecycle      Store identity (Address, Scope) and hooks (Ping, Close), embedded by every registry surface.
//	Pager          Paginated listing of items; used as Pager[string] (repository and tag names) and Pager[Binding] (tag bindings).
//	Reader         Read-only registry surface: repositories, tags, digests, manifests, referrers and repository-scoped blob reads.
//	Writer         Mutating registry surface: manifests, tags and resumable blob uploads.
//	Deleter        Destructive registry surface: unlink manifests, blobs and  tags, remove repository metadata.
//	Registry       Reader + Writer + Deleter.
//	Uploader       A Writer upload session: cas.Uploader plus Commit, which publishes the blob and links it into the  repository.
//
// The blob store surface (Reader, Writer, Uploader) lives in pkg/cas.
//
// Consumers that need only one surface should accept the matching narrow
// interface instead of Registry or cas.Blobs.
//
// # Scope
//
// Repository names passed to any method are relative to the store 'Scope' and are
// resolved as 'Scope'().Repo(name). Repositories enumerates repository names
// relative to 'Scope' as well, stripped of the prefix, and only for repositories
// physically stored under it. With an empty 'Scope' names are used verbatim and
// every repository is in scope.
//
// # Errors
//
// Every method documents the errors it may return in the same form:
//
//	// Errors:
//	//   - errcode.X when ...
//
// Spec error codes come from the errcode package and are the only errors a
// caller should branch on. Context cancellation and store failures are
// returned as-is and are never mapped to a not-found error.
//
// # Lifecycle
//
// Implementations must be safe for concurrent use and must observe context
// cancellation. Closing a store is idempotent.
//
// # Ownership
//
// The registry never writes or removes blob content: it links a blob into a
// repository and unlinks it later, releasing one reference. A zero reference
// count only marks the blob for later garbage collection by the blob store.
package registry
