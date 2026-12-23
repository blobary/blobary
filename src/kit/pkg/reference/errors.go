package reference

import (
	"errors"

	"github.com/blobary/blobary/pkg/digester"
)

// Parsing errors.
var (
	// ErrParseEmpty reports an empty string hash been passed to the Parse.
	ErrParseEmpty = errors.New("empty string")
)

// Repository errors.
var (
	// ErrRepoEmpty reports an empty repository name.
	ErrRepoEmpty = errors.New("repository name is empty")

	// ErrRepoTooLong reports a repository name longer than 255 characters.
	ErrRepoTooLong = errors.New("repository name is too long")

	// ErrRepoInvalidChar reports a character outside the allowed set.
	ErrRepoInvalidChar = errors.New("repository name contains an invalid character")

	// ErrRepoInvalidStartEnd reports a component starting or ending with a
	// separator.
	ErrRepoInvalidStartEnd = errors.New("repository name component starts or ends with a separator")

	// ErrRepoInvalidSeparators reports doubled or mixed separators.
	ErrRepoInvalidSeparators = errors.New("repository name has invalid separators")

	// ErrRepoComponentEmpty reports an empty path component (a "//").
	ErrRepoComponentEmpty = errors.New("repository name has an empty component")
)

// Tag errors.
var (
	// ErrTagEmpty reports an empty tag.
	ErrTagEmpty = errors.New("tag is empty")

	// ErrTagTooLong reports a tag longer than 128 characters.
	ErrTagTooLong = errors.New("tag is too long")

	// ErrTagInvalidStart reports a tag starting with '.' or '-'.
	ErrTagInvalidStart = errors.New("tag starts with an invalid character")

	// ErrTagInvalidChar reports a character outside [A-Za-z0-9_.-].
	ErrTagInvalidChar = errors.New("tag contains an invalid character")

	// ErrRegistryInvalid reports a malformed registry host or port.
	ErrRegistryInvalid = errors.New("registry host is invalid")
)

// Digest errors.
var (
	// ErrDigestEmpty reports an empty digest.
	ErrDigestEmpty = digester.ErrEmpty

	// ErrDigestInvalid reports a malformed digest value.
	ErrDigestInvalid = digester.ErrInvalid
)
