package digester

import (
	"bytes"
	"encoding/hex"
	"hash"
	"io"

	"github.com/blobary/kit/pkg/streams"
)

// Digester computes content digests, both one-shot and incrementally.
// A zero-value Digester is not usable; create one with New.
type Digester struct {
	alg     string
	hasher  hash.Hash
	counter streams.CounterWriter
}

// New creates a Digester for the given algorithm (SHA256 or SHA512).
func New(alg string) (*Digester, error) {
	hasher, err := newDigester(alg)
	if err != nil {
		return nil, err
	}
	return &Digester{
		alg:     alg,
		hasher:  hasher,
		counter: *streams.NewCounterWriter(hasher),
	}, nil
}

// Canonical returns a Digester using SHA-256.
func Canonical() *Digester {
	d, _ := New(SHA256)
	return d
}

// Extended returns a Digester using SHA-512.
func Extended() *Digester {
	d, _ := New(SHA512)
	return d
}

// ComputeBytes returns the digest of data. It is one-shot: it does not affect
// the state accumulated through Write, Size or Digest.
func (r *Digester) ComputeBytes(data []byte) (Digest, error) {
	return r.Compute(bytes.NewReader(data))
}

// Compute streams data until EOF and returns its digest. It is one-shot: it
// does not affect the state accumulated through Write, Size or Digest.
func (r *Digester) Compute(data io.Reader) (res Digest, err error) {
	hasher, err := newDigester(r.alg)
	if err != nil {
		return Digest{}, err
	}
	if _, err := io.Copy(streams.NewCounterWriter(hasher), data); err != nil {
		return Digest{}, err
	}
	return Digest{alg: r.alg, hex: hex.EncodeToString(hasher.Sum(nil))}, nil
}

// Write accumulates data into the running digest and tracks the byte count.
func (r *Digester) Write(p []byte) (int, error) {
	return r.counter.Write(p)
}

// Size returns the number of bytes accumulated through Write so far.
func (r *Digester) Size() int64 {
	return r.counter.Size()
}

// Digest returns the digest of the bytes accumulated through Write so far.
func (r *Digester) Digest() Digest {
	return Digest{alg: r.alg, hex: hex.EncodeToString(r.hasher.Sum(nil))}
}
