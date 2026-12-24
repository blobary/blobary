package kit

import (
	"github.com/blobary/blobary/pkg/digester"
	"github.com/blobary/blobary/pkg/errcode"
	"github.com/blobary/blobary/pkg/reference"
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

const MaxRepoNameLen = reference.MaxRepoNameLen

const (
	TypeTag    = reference.TypeTag
	TypeDigest = reference.TypeDigest
)

var (
	ErrParseEmpty = reference.ErrParseEmpty

	ErrRepoEmpty             = reference.ErrRepoEmpty
	ErrRepoTooLong           = reference.ErrRepoTooLong
	ErrRepoInvalidChar       = reference.ErrRepoInvalidChar
	ErrRepoInvalidStartEnd   = reference.ErrRepoInvalidStartEnd
	ErrRepoInvalidSeparators = reference.ErrRepoInvalidSeparators
	ErrRepoComponentEmpty    = reference.ErrRepoComponentEmpty

	ErrTagEmpty        = reference.ErrTagEmpty
	ErrTagTooLong      = reference.ErrTagTooLong
	ErrTagInvalidStart = reference.ErrTagInvalidStart
	ErrTagInvalidChar  = reference.ErrTagInvalidChar

	ErrRegistryInvalid = reference.ErrRegistryInvalid

	ErrDigestEmpty   = reference.ErrDigestEmpty
	ErrDigestInvalid = reference.ErrDigestInvalid
)

type Type = reference.Type
type Namespace = reference.Namespace
type Repository = reference.Repository
type Ref = reference.Ref
type Result = reference.Result
type Requirements = reference.Requirements
type Requirement = reference.Requirement

// Scope concatenates a head with an optional tail and returns it as a scope
// value.
func Scope(head string, tail ...string) (Namespace, error) {
	return reference.Scope(head, tail...)
}

// Repo concatenates a head with an optional tail and returns it as a
// Repository value.
func Repo(head string, tail ...string) (Repository, error) {
	return reference.Repo(head, tail...)
}

// TagRef validates given value and creates tag reference from it.
func TagRef(value string) (Ref, error) {
	return reference.Tag(value)
}

// DigestRef validates given value and creates digest reference from it.
func DigestRef(value digester.Digest) (Ref, error) {
	return reference.Digest(value)
}

// RequireRegistry requires the registry part to be present.
func RequireRegistry(r *Requirements) { reference.RequireRegistry(r) }

// RequireRepository requires the repository part to be present.
func RequireRepository(r *Requirements) { reference.RequireRepository(r) }

// RequireTag requires the tag part to be present.
func RequireTag(r *Requirements) { reference.RequireTag(r) }

// RequireDigest requires the digest part to be present.
func RequireDigest(r *Requirements) { reference.RequireDigest(r) }

// Parse parses a reference string with optional requirements.
func Parse(str string, requires ...Requirement) (*Result, error) {
	return reference.Parse(str, requires...)
}

// ValidateNamespace checks a repository namespace prefix.
func ValidateNamespace(scope string) error {
	return reference.ValidateNamespace(scope)
}

// ValidateRepository checks a repository name against the OCI/Docker spec.
func ValidateRepository(name string) error {
	return reference.ValidateRepository(name)
}

// ValidateTag checks a tag against the OCI spec.
func ValidateTag(tag string) error {
	return reference.ValidateTag(tag)
}

// ValidateRegistry checks a registry host optionally carrying a port.
func ValidateRegistry(host string) error {
	return reference.ValidateRegistry(host)
}

// ValidateDigest checks a digest string in "algorithm:hex" form.
func ValidateDigest(raw string) error {
	return reference.ValidateDigest(raw)
}

// /////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
// Error codes
// /////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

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
