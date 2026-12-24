package kit

import (
	"github.com/blobary/kit/internal/manifests/oci"
	"github.com/blobary/kit/pkg/digester"
	"github.com/blobary/kit/pkg/errcode"
	"github.com/blobary/kit/pkg/manifests"
	"github.com/blobary/kit/pkg/names"
)

///////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
// Digester
///////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

const (
	SHA256 = digester.SHA256
	SHA512 = digester.SHA512
)

type Digest = digester.Digest
type Digester = digester.Digester

var (
	ErrEmpty   = digester.ErrEmpty
	ErrInvalid = digester.ErrInvalid
)

// NewDigester creates a Digester for the given algorithm (SHA256 or SHA512).
func NewDigester(alg string) (*Digester, error) {
	return digester.New(alg)
}

// Canonical returns a Digester using SHA-256.
func Canonical() *Digester {
	return digester.Canonical()
}

// Extended returns a Digester using SHA-512.
func Extended() *Digester {
	return digester.Extended()
}

// ParseDigest parses a digest string in "algorithm:hex" form.
func ParseDigest(raw string) (Digest, error) {
	return digester.ParseDigest(raw)
}

///////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
// References
///////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

const MaxRepoNameLen = names.MaxRepoNameLen

const (
	NameTypeTag    = names.TypeTag
	NameTypeDigest = names.TypeDigest
)

var (
	ErrParseEmpty = names.ErrParseEmpty

	ErrRepoEmpty             = names.ErrRepoEmpty
	ErrRepoTooLong           = names.ErrRepoTooLong
	ErrRepoInvalidChar       = names.ErrRepoInvalidChar
	ErrRepoInvalidStartEnd   = names.ErrRepoInvalidStartEnd
	ErrRepoInvalidSeparators = names.ErrRepoInvalidSeparators
	ErrRepoComponentEmpty    = names.ErrRepoComponentEmpty

	ErrTagEmpty        = names.ErrTagEmpty
	ErrTagTooLong      = names.ErrTagTooLong
	ErrTagInvalidStart = names.ErrTagInvalidStart
	ErrTagInvalidChar  = names.ErrTagInvalidChar

	ErrRegistryInvalid = names.ErrRegistryInvalid

	ErrDigestEmpty   = names.ErrDigestEmpty
	ErrDigestInvalid = names.ErrDigestInvalid
)

type NameType = names.Type
type Namespace = names.Namespace
type Repository = names.Repository
type Ref = names.Ref
type Result = names.Result
type Requirements = names.Requirements
type Requirement = names.Requirement

// Scope concatenates a head with an optional tail and returns it as a scope
// value.
func Scope(head string, tail ...string) (Namespace, error) {
	return names.Scope(head, tail...)
}

// Repo concatenates a head with an optional tail and returns it as a
// Repository value.
func Repo(head string, tail ...string) (Repository, error) {
	return names.Repo(head, tail...)
}

// TagRef validates given value and creates tag reference from it.
func TagRef(value string) (Ref, error) {
	return names.Tag(value)
}

// DigestRef validates given value and creates digest reference from it.
func DigestRef(value digester.Digest) (Ref, error) {
	return names.Digest(value)
}

// RequireRegistry requires the registry part to be present.
func RequireRegistry(r *Requirements) { names.RequireRegistry(r) }

// RequireRepository requires the repository part to be present.
func RequireRepository(r *Requirements) { names.RequireRepository(r) }

// RequireTag requires the tag part to be present.
func RequireTag(r *Requirements) { names.RequireTag(r) }

// RequireDigest requires the digest part to be present.
func RequireDigest(r *Requirements) { names.RequireDigest(r) }

// Parse parses a reference string with optional requirements.
func Parse(str string, requires ...Requirement) (*Result, error) {
	return names.Parse(str, requires...)
}

// ValidateNamespace checks a repository namespace prefix.
func ValidateNamespace(scope string) error {
	return names.ValidateNamespace(scope)
}

// ValidateRepository checks a repository name against the OCI/Docker spec.
func ValidateRepository(name string) error {
	return names.ValidateRepository(name)
}

// ValidateTag checks a tag against the OCI spec.
func ValidateTag(tag string) error {
	return names.ValidateTag(tag)
}

// ValidateRegistry checks a registry host optionally carrying a port.
func ValidateRegistry(host string) error {
	return names.ValidateRegistry(host)
}

// ValidateDigest checks a digest string in "algorithm:hex" form.
func ValidateDigest(raw string) error {
	return names.ValidateDigest(raw)
}

///////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
// Error codes
///////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

type CodeDescriptor = errcode.Descriptor
type CodeError = errcode.Error
type CodeErrors = errcode.Errors

var (
	CodeBlobUnknown         = errcode.BlobUnknown
	CodeBlobUploadInvalid   = errcode.BlobUploadInvalid
	CodeBlobUploadUnknown   = errcode.BlobUploadUnknown
	CodeDigestInvalid       = errcode.DigestInvalid
	CodeManifestBlobUnknown = errcode.ManifestBlobUnknown
	CodeManifestInvalid     = errcode.ManifestInvalid
	CodeManifestUnknown     = errcode.ManifestUnknown
	CodeNameInvalid         = errcode.NameInvalid
	CodeNameUnknown         = errcode.NameUnknown
	CodeSizeInvalid         = errcode.SizeInvalid
	CodeUnauthorized        = errcode.Unauthorized
	CodeDenied              = errcode.Denied
	CodeUnsupported         = errcode.Unsupported
	CodeTooManyRequests     = errcode.TooManyRequests
)

// CodeList builds an Errors envelope from the given errors, preserving their
// order.
func CodeList(errs ...CodeError) CodeErrors {
	return errcode.List(errs...)
}

///////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
// Manifests
///////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

// GenericManifest is the common interface implemented by manifest types of
// different formats (OCI, Docker, and others). It abstracts the wire payload
// together with the graph edges between manifests so that storage and traversal
// do not depend on a concrete manifest format.
type GenericManifest = manifests.Manifest

// Deserializer parses a manifest payload into a Manifest. Each manifest format
// provides its own implementation: the constructor validates the payload and
// media type upfront, and performs the format-specific decoding.
type Deserializer = manifests.Deserializer

// BlobDescriptor describes the shape of stored blob content: its digest, size
// in bytes and media type. It carries only what the blob store.
type BlobDescriptor = manifests.Descriptor

// Manifest is an OCI manifest.
//
// Media type: `application/vnd.oci.image.manifest.v1+json`
type Manifest = oci.Manifest

// Index is an OCI index. It references other manifests for various platforms.
//
// Media type: `application/vnd.oci.image.index.v1+json`
type Index = oci.Index

// DeserializeOCI parses an OCI manifest or index payload according to
// mediaType. Only MediaTypeManifest and MediaTypeIndex are accepted; any other
// value returns ErrUnsupported. The payload shape must match mediaType, and if
// the payload declares a mediaType field it must equal the given one.
func DeserializeOCI(payload []byte, mediaType string) (GenericManifest, error) {
	return oci.New(payload, mediaType)
}
