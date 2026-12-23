package digester

import (
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func mustDigest(t *testing.T, alg, value string) Digest {
	t.Helper()
	var d Digest
	if err := d.UnmarshalText([]byte(alg + ":" + value)); err != nil {
		t.Fatalf("unmarshal %s:%s: %v", alg, value, err)
	}
	return d
}

func TestParseDigest(t *testing.T) {
	sum := sha256.Sum256([]byte("abc"))
	valid := "sha256:" + hex.EncodeToString(sum[:])

	got, err := ParseDigest(valid)
	if err != nil {
		t.Fatalf("ParseDigest(%q) error: %v", valid, err)
	}
	if got.Algorithm() != SHA256 || got.Hex() != hex.EncodeToString(sum[:]) {
		t.Errorf("ParseDigest(%q) = %+v", valid, got)
	}

	if _, err := ParseDigest(""); !errors.Is(err, ErrEmpty) {
		t.Errorf("ParseDigest(\"\") error = %v, want %v", err, ErrEmpty)
	}
	if _, err := ParseDigest("sha256:zz"); !errors.Is(err, ErrInvalid) {
		t.Errorf("ParseDigest(\"sha256:zz\") error = %v, want %v", err, ErrInvalid)
	}
}

func TestDigestEqual(t *testing.T) {
	tests := []struct {
		name string
		a, b Digest
		want bool
	}{
		{"identical", Digest{alg: SHA256, hex: "aa"}, Digest{alg: SHA256, hex: "aa"}, true},
		{"different hex", Digest{alg: SHA256, hex: "aa"}, Digest{alg: SHA256, hex: "bb"}, false},
		{"different alg", Digest{alg: SHA256, hex: "aa"}, Digest{alg: SHA512, hex: "aa"}, false},
		{"zero values", Digest{}, Digest{}, true},
		{"zero and non-zero", Digest{}, Digest{alg: SHA256, hex: "aa"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.a.Equal(tt.b); got != tt.want {
				t.Errorf("Equal() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDigestAccessorsAndString(t *testing.T) {
	d := Digest{alg: SHA256, hex: "abcd"}
	if d.Algorithm() != SHA256 {
		t.Errorf("Algorithm() = %q, want %q", d.Algorithm(), SHA256)
	}
	if d.Hex() != "abcd" {
		t.Errorf("Hex() = %q, want %q", d.Hex(), "abcd")
	}
	if d.String() != "sha256:abcd" {
		t.Errorf("String() = %q, want %q", d.String(), "sha256:abcd")
	}
	if d.IsZero() {
		t.Error("IsZero() = true for non-zero digest")
	}
	if !(Digest{}).IsZero() {
		t.Error("IsZero() = false for zero digest")
	}
}

func TestDigestUnmarshalText(t *testing.T) {
	sum256 := sha256.Sum256([]byte("abc"))
	sum512 := sha512.Sum512([]byte("abc"))

	tests := []struct {
		name    string
		input   string
		want    Digest
		wantErr bool
	}{
		{"sha256 lower", "sha256:" + hex.EncodeToString(sum256[:]), Digest{alg: SHA256, hex: hex.EncodeToString(sum256[:])}, false},
		{"sha256 upper normalized", "sha256:" + strings.ToUpper(hex.EncodeToString(sum256[:])), Digest{alg: SHA256, hex: hex.EncodeToString(sum256[:])}, false},
		{"sha512", "sha512:" + hex.EncodeToString(sum512[:]), Digest{alg: SHA512, hex: hex.EncodeToString(sum512[:])}, false},
		{"missing separator", "sha256", Digest{}, true},
		{"empty algorithm", ":abcd", Digest{}, true},
		{"empty value", "sha256:", Digest{}, true},
		{"unsupported algorithm", "md5:d41d8cd98f00b204e9800998ecf8427e", Digest{}, true},
		{"short sha256", "sha256:abcd", Digest{}, true},
		{"long sha512", "sha512:" + hex.EncodeToString(sum512[:]) + "00", Digest{}, true},
		{"invalid hex", "sha256:" + "zzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzz", Digest{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := Digest{alg: "previous", hex: "value"}
			err := d.UnmarshalText([]byte(tt.input))
			if tt.wantErr {
				if err == nil {
					t.Fatalf("UnmarshalText(%q) = nil error, want error", tt.input)
				}
				if d.alg != "previous" || d.hex != "value" {
					t.Errorf("receiver mutated on error: %+v", d)
				}
				return
			}
			if err != nil {
				t.Fatalf("UnmarshalText(%q) unexpected error: %v", tt.input, err)
			}
			if !d.Equal(tt.want) {
				t.Errorf("UnmarshalText(%q) = %+v, want %+v", tt.input, d, tt.want)
			}
		})
	}
}

func TestDigestTextRoundTrip(t *testing.T) {
	sum := sha512.Sum512(nil)
	original := Digest{alg: SHA512, hex: hex.EncodeToString(sum[:])}
	text, err := original.MarshalText()
	if err != nil {
		t.Fatalf("MarshalText() error: %v", err)
	}
	var decoded Digest
	if err := decoded.UnmarshalText(text); err != nil {
		t.Fatalf("UnmarshalText() error: %v", err)
	}
	if !decoded.Equal(original) {
		t.Errorf("round trip = %+v, want %+v", decoded, original)
	}

	if _, err := (Digest{}).MarshalText(); err == nil {
		t.Error("MarshalText() on zero digest = nil error, want error")
	}
}

func TestDigestJSON(t *testing.T) {
	sum256 := sha256.Sum256([]byte("abc"))
	hexSum := hex.EncodeToString(sum256[:])
	original := Digest{alg: SHA256, hex: hexSum}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("Marshal() error: %v", err)
	}
	if string(data) != `"sha256:`+hexSum+`"` {
		t.Errorf("Marshal() = %s, want %q", data, `"sha256:`+hexSum+`"`)
	}
	var decoded Digest
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal() error: %v", err)
	}
	if !decoded.Equal(original) {
		t.Errorf("JSON round trip = %+v, want %+v", decoded, original)
	}

	if _, err := json.Marshal(Digest{}); err == nil {
		t.Error("Marshal() on zero digest = nil error, want error")
	}

	for _, bad := range []string{`null`, `123`, `{}`, `"sha256:zz"`, `"nope:abcd"`} {
		var d Digest
		if err := json.Unmarshal([]byte(bad), &d); err == nil {
			t.Errorf("Unmarshal(%s) = nil error, want error", bad)
		}
	}

	key := original
	raw, err := json.Marshal(map[Digest]int{key: 1})
	if err != nil {
		t.Fatalf("map Marshal() error: %v", err)
	}
	var back map[Digest]int
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatalf("map Unmarshal() error: %v", err)
	}
	if back[key] != 1 {
		t.Errorf("map round trip = %v, want %v", back, map[Digest]int{key: 1})
	}
}
