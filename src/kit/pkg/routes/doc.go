// Package routes defines the HTTP handlers for the endpoints of the OCI
// Distribution Specification v1.1.0.
//
// Every endpoint is described by an interface with one method per HTTP method
// or resource operation. A handler receives the parsed path parameters (or the
// repository directly when the endpoint has a single path parameter), a narrow
// storage surface and the http request/response pair; it writes the response
// itself and returns an error only for unexpected failures.
//
// # Specification
//
// https://github.com/opencontainers/distribution-spec/blob/v1.1.0/spec.md
//
// # Interfaces
//
//   - Ping       Is an API version check (GET/HEAD /v2/).
//   - Manifest   Is a manifest endpoints: GET/HEAD/PUT/DELETE /v2/<name>/manifests/<reference>.
//   - Blob       Is a blob endpoints: GET/HEAD/DELETE /v2/<name>/blobs/<digest>.
//   - Upload     Is a resumable blob upload: POST, PATCH, PUT, GET, DELETE /v2/<name>/blobs/uploads/<reference> (POST also serves cross-repository mount).
//   - Tags       Is a tag listing: GET /v2/<name>/tags/list.
//   - Referrers  Is a referrers listing: GET /v2/<name>/referrers/<digest>.
//
// # Endpoints
//
//	Ping.Get         end-1     GET    /v2/
//	Ping.Head        end-1     HEAD   /v2/
//	Blob.Get         end-2     GET    /v2/<name>/blobs/<digest> (Range -> 206/416)
//	Blob.Head        end-2     HEAD   /v2/<name>/blobs/<digest>
//	Manifest.Get     end-3     GET    /v2/<name>/manifests/<reference>
//	Manifest.Head    end-3     HEAD   /v2/<name>/manifests/<reference>
//	Upload.Post      end-4a    POST   /v2/<name>/blobs/uploads/
//	Upload.Post      end-4b    POST   /v2/<name>/blobs/uploads/?digest=<digest>
//	Upload.Post      end-4c    POST   /v2/<name>/blobs/uploads/?digest-algorithm=<algorithm>
//	Upload.Patch     end-5     PATCH  /v2/<name>/blobs/uploads/<reference>
//	Upload.Put       end-6     PUT    /v2/<name>/blobs/uploads/<reference>?digest=<digest>
//	Manifest.Put     end-7a    PUT    /v2/<name>/manifests/<tag-or-digest>
//	Manifest.Put     end-7b    PUT    /v2/<name>/manifests/<digest>?tag=1&tag=2
//	Tags.Get         end-8a    GET    /v2/<name>/tags/list
//	Tags.Get         end-8b    GET    /v2/<name>/tags/list?n=<integer>&last=<tagname>
//	Manifest.Delete  end-9     DELETE /v2/<name>/manifests/<reference>
//	Blob.Delete      end-10    DELETE /v2/<name>/blobs/<digest>
//	Upload.Post      end-11    POST   /v2/<name>/blobs/uploads/?mount=<digest>&from=<other_name>
//	Referrers.Get    end-12a   GET    /v2/<name>/referrers/<digest>
//	Referrers.Get    end-12b   GET    /v2/<name>/referrers/<digest>?artifactType=<mediaType>
//	Referrers.Get    end-12ext GET    /v2/<name>/referrers/<digest>?artifactType=<mediaType>&n=<integer>&last=<cursor>
//	Upload.Get       end-13    GET    /v2/<name>/blobs/uploads/<reference>
//	Upload.Delete    end-14    DELETE /v2/<name>/blobs/uploads/<reference>
//
// # Path parameters
//
// The router extracts the path parameters before calling a handler and passes
// them in an Args value where the endpoint needs more than one:
//
//   - ManifestArgs   Repository, reference (tag or digest).
//   - BlobArgs       Repository, digest.
//   - UploadArgs     Repository, session (upload session identifier).
//   - ReferrersArgs  Repository, parent (subject).
//
// Endpoints with a single path parameter (Upload.Post, Tags) receive the
// repository directly. Ping has no path parameters.
//
// # Query parameters
//
// Query parameters are not part of the Args values: the handler reads them
// from the request URL itself. These are the parameters the specification
// defines per endpoint:
//
//	POST   /v2/<name>/blobs/uploads/  mount and from (mount), digest (monolithic); mount takes precedence over digest
//	PUT    /v2/<name>/blobs/uploads/<reference>  digest (required)
//	GET    /v2/<name>/tags/list?n=<integer>&last=<tagname>
//	GET    /v2/<name>/referrers/<digest>?artifactType=<mediaType>&n=<integer>&last=<cursor>
//
// # Storage surfaces
//
// Read-only endpoints accept storage.Reader; mutating endpoints accept the
// narrow mutating surface they need:
//
//	Ping       Lifecycle
//	Manifest   Reader for Head/Get, Writer for Put, Deleter for Delete
//	Blob       Reader for Head/Get, Deleter for Delete
//	Upload     Writer
//	Tags       Reader
//	Referrers  Reader
//
// # Responses
//
// Handlers write the response themselves. Successful responses carry the
// headers required by the spec for the endpoint (Location, Range,
// Docker-Content-Digest, Content-Type, OCI-Chunk-Min-Length, OCI-Subject,
// OCI-Filters-Applied and Link where applicable). Error responses use the
// ErrorCode body from the errcode package.
package routes
