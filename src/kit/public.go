package kit

import "github.com/blobary/blobary/pkg/digester"

const (
	ShA256 = digester.SHA256
	SHA512 = digester.SHA512
)

type Digest = digester.Digest
type Digester = digester.Digester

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
