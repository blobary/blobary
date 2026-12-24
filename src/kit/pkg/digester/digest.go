package digester

import (
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash"
	"strings"
)

type Algorithm = string

const (
	SHA256 = Algorithm("sha256")
	SHA512 = Algorithm("sha512")
)

var algorithms = map[string]func() hash.Hash{
	SHA256: sha256.New,
	SHA512: sha512.New,
}

var digestHexLen = map[string]int{
	SHA256: sha256.Size * 2,
	SHA512: sha512.Size * 2,
}

func newDigester(alg string) (hash.Hash, error) {
	newHash, ok := algorithms[alg]
	if !ok {
		return nil, fmt.Errorf("unsupported digest algorithm: %q", alg)
	}
	return newHash(), nil
}

type Digest struct{ alg, hex string }

func (r Digest) Equal(other Digest) bool {
	return r.alg == other.alg && r.hex == other.hex
}

// IsZero reports whether digest is the zero value. Used by encoding/json via
// the "omitzero" struct tag option, since "omitempty" has no effect on struct
// fields.
func (r Digest) IsZero() bool {
	return r.alg == "" || r.hex == ""
}

// Algorithm return hash algorithm.
func (r *Digest) Algorithm() Algorithm {
	return r.alg
}

// Hex return hash value.
func (r *Digest) Hex() string {
	return r.hex
}

func (r Digest) String() string {
	return fmt.Sprintf("%s:%s", r.alg, r.hex)
}

func (r Digest) MarshalJSON() ([]byte, error) {
	if r.IsZero() {
		return nil, fmt.Errorf("failed to marshall empty digest")
	}
	return json.Marshal(r.String())
}

// UnmarshalJSON implements json.Unmarshaler
func (r *Digest) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return fmt.Errorf("digest must be a JSON string: %w", err)
	}
	return r.UnmarshalText([]byte(s))
}

// MarshalText implements encoding.TextMarshaler. This is required to use
// Digest as a key in a map when marshaling JSON.
func (r Digest) MarshalText() (text []byte, err error) {
	if r.IsZero() {
		return nil, fmt.Errorf("failed to marshall empty digest")
	}
	return []byte(r.String()), nil
}

// ParseDigest parses a digest string in "algorithm:hex" form.
func ParseDigest(raw string) (Digest, error) {
	if raw == "" {
		return Digest{}, ErrEmpty
	}
	var d Digest
	if err := d.UnmarshalText([]byte(raw)); err != nil {
		return Digest{}, err
	}
	return d, nil
}

// UnmarshalText implements encoding.TextUnmarshaler. This is required to use
// Digest as a key in a map when unmarshalling JSON.
func (r *Digest) UnmarshalText(text []byte) error {
	alg, value, ok := strings.Cut(string(text), ":")
	if !ok {
		return fmt.Errorf("%w: missing algorithm separator str=%s", ErrInvalid, string(text))
	}
	if alg == "" {
		return fmt.Errorf("%w: empty algorithm str=%s", ErrInvalid, string(text))
	}
	expectedLen, ok := digestHexLen[alg]
	if !ok {
		return fmt.Errorf("%w: unsupported algorithm str=%s", ErrInvalid, string(text))
	}
	if len(value) != expectedLen {
		return fmt.Errorf("%w: invalid hex length expect=%d got=%d str%s", ErrInvalid, expectedLen, len(value), string(text))
	}
	if _, err := hex.DecodeString(value); err != nil {
		return fmt.Errorf("%w str=%s", ErrInvalid, string(text))
	}
	r.alg = alg
	r.hex = strings.ToLower(value)
	return nil
}
