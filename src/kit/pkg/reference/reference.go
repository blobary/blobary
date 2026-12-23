package reference

import (
	"github.com/blobary/blobary/pkg/digester"
)

type Type int

const (
	TypeTag = iota
	TypeDigest
)

// Tag validates given value and creates tag reference from it.
func Tag(value string) (Ref, error) {
	if err := ValidateTag(value); err != nil {
		return Ref{}, err
	}
	return Ref{tag: value}, nil
}

// Digest validates given value and creates digest reference from it.
func Digest(value digester.Digest) (Ref, error) {
	if value.IsZero() {
		return Ref{}, ErrDigestEmpty
	}
	if err := ValidateDigest(value.String()); err != nil {
		return Ref{}, err
	}
	return Ref{digest: value}, nil
}

// Ref is a reference value that may contain a tag or a digest.
type Ref struct {
	tag    string
	digest digester.Digest
}

// Type returns type of value this reference contains.
func (r *Ref) Type() Type {
	if r.tag != "" {
		return TypeTag
	}
	return TypeDigest
}

// Tag returns tag. May be empty.
func (r *Ref) Tag() string {
	return r.tag
}

// Digest returns digest. May be empty.
func (r *Ref) Digest() digester.Digest {
	return r.digest
}
