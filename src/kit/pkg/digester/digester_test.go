package digester

import (
	"bytes"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestNew(t *testing.T) {
	for _, alg := range []string{SHA256, SHA512} {
		if _, err := New(alg); err != nil {
			t.Errorf("New(%q) error: %v", alg, err)
		}
	}
	for _, alg := range []string{"", "md5", "sha1", "SHA256"} {
		if _, err := New(alg); err == nil {
			t.Errorf("New(%q) = nil error, want error", alg)
		}
	}
}

func TestCanonicalAndExtended(t *testing.T) {
	canonical := Canonical()
	got, err := canonical.ComputeBytes([]byte("abc"))
	if err != nil {
		t.Fatalf("ComputeBytes() error: %v", err)
	}
	sum256 := sha256.Sum256([]byte("abc"))
	want := Digest{alg: SHA256, hex: hex.EncodeToString(sum256[:])}
	if !got.Equal(want) {
		t.Errorf("Canonical().ComputeBytes() = %s, want %s", got, want)
	}

	extended := Extended()
	got, err = extended.ComputeBytes([]byte("abc"))
	if err != nil {
		t.Fatalf("ComputeBytes() error: %v", err)
	}
	sum512 := sha512.Sum512([]byte("abc"))
	want = Digest{alg: SHA512, hex: hex.EncodeToString(sum512[:])}
	if !got.Equal(want) {
		t.Errorf("Extended().ComputeBytes() = %s, want %s", got, want)
	}
}

func TestComputeBytesVectors(t *testing.T) {
	sum256Empty := sha256.Sum256(nil)
	sum256ABC := sha256.Sum256([]byte("abc"))
	sum512Empty := sha512.Sum512(nil)
	sum512ABC := sha512.Sum512([]byte("abc"))

	tests := []struct {
		name  string
		alg   string
		input []byte
		want  Digest
	}{
		{"sha256 empty", SHA256, nil, Digest{alg: SHA256, hex: hex.EncodeToString(sum256Empty[:])}},
		{"sha256 abc", SHA256, []byte("abc"), Digest{alg: SHA256, hex: hex.EncodeToString(sum256ABC[:])}},
		{"sha512 empty", SHA512, nil, Digest{alg: SHA512, hex: hex.EncodeToString(sum512Empty[:])}},
		{"sha512 abc", SHA512, []byte("abc"), Digest{alg: SHA512, hex: hex.EncodeToString(sum512ABC[:])}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d, err := New(tt.alg)
			if err != nil {
				t.Fatalf("New(%q) error: %v", tt.alg, err)
			}
			got, err := d.ComputeBytes(tt.input)
			if err != nil {
				t.Fatalf("ComputeBytes() error: %v", err)
			}
			if !got.Equal(tt.want) {
				t.Errorf("ComputeBytes() = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestComputeStreaming(t *testing.T) {
	d, err := New(SHA256)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}
	data := []byte(strings.Repeat("blobary", 1000))
	want := Digest{alg: SHA256, hex: hex.EncodeToString(func() []byte {
		s := sha256.Sum256(data)
		return s[:]
	}())}

	got, err := d.Compute(io.MultiReader(bytes.NewReader(data[:100]), bytes.NewReader(data[100:])))
	if err != nil {
		t.Fatalf("Compute() error: %v", err)
	}
	if !got.Equal(want) {
		t.Errorf("Compute() = %s, want %s", got, want)
	}
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) {
	return 0, errors.New("boom")
}

func TestComputeReadError(t *testing.T) {
	d, err := New(SHA256)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}
	if _, err := d.Compute(failingReader{}); err == nil {
		t.Error("Compute() = nil error, want read error")
	}
}

func TestWriteSizeDigest(t *testing.T) {
	d, err := New(SHA256)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}
	if d.Size() != 0 {
		t.Errorf("Size() = %d, want 0", d.Size())
	}
	if !d.Digest().Equal(Digest{alg: SHA256, hex: hex.EncodeToString(func() []byte {
		s := sha256.Sum256(nil)
		return s[:]
	}())}) {
		t.Errorf("Digest() of empty input = %s, want empty sha256", d.Digest())
	}

	for _, part := range []string{"ab", "c", "def"} {
		n, err := d.Write([]byte(part))
		if err != nil {
			t.Fatalf("Write(%q) error: %v", part, err)
		}
		if n != len(part) {
			t.Errorf("Write(%q) = %d, want %d", part, n, len(part))
		}
	}
	if d.Size() != 6 {
		t.Errorf("Size() = %d, want 6", d.Size())
	}
	sum := sha256.Sum256([]byte("abcdef"))
	want := Digest{alg: SHA256, hex: hex.EncodeToString(sum[:])}
	first := d.Digest()
	if !first.Equal(want) {
		t.Errorf("Digest() = %s, want %s", first, want)
	}
	if second := d.Digest(); !second.Equal(first) {
		t.Errorf("second Digest() = %s, want %s", second, first)
	}
}

func TestComputeDoesNotAffectWriteState(t *testing.T) {
	d, err := New(SHA512)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}
	if _, err := d.Write([]byte("abc")); err != nil {
		t.Fatalf("Write() error: %v", err)
	}
	before := d.Digest()
	if _, err := d.ComputeBytes([]byte("other data")); err != nil {
		t.Fatalf("ComputeBytes() error: %v", err)
	}
	if _, err := d.Compute(strings.NewReader("more data")); err != nil {
		t.Fatalf("Compute() error: %v", err)
	}
	if after := d.Digest(); !after.Equal(before) {
		t.Errorf("Digest() changed after Compute: %s -> %s", before, after)
	}
	if d.Size() != 3 {
		t.Errorf("Size() = %d, want 3", d.Size())
	}
}
