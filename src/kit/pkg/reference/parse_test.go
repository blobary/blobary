package reference

import (
	"errors"
	"strings"
	"testing"

	"github.com/blobary/blobary/pkg/digester"
)

const validSHA256 = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

func TestParse(t *testing.T) {
	t.Run("no requirements requires all parts", func(t *testing.T) {
		raw := "registry:5000/amazing/repo:tag@sha256:" + validSHA256
		got, err := Parse("  " + raw + "  ")
		if err != nil {
			t.Fatalf("Parse(%q) unexpected error: %v", raw, err)
		}
		assertResult(t, got, "registry:5000", "amazing/repo", "tag", validSHA256)
	})

	t.Run("no requirements rejects missing parts", func(t *testing.T) {
		cases := []struct {
			name    string
			input   string
			wantErr error
		}{
			{"empty", "", ErrParseEmpty},
			{"whitespace", "   ", ErrParseEmpty},
			{"no digest", "registry:5000/amazing/repo:tag", ErrDigestEmpty},
			{"no tag", "registry:5000/amazing/repo@sha256:" + validSHA256, ErrTagEmpty},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				got, err := Parse(tc.input)
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("Parse(%q) error = %v, want %v", tc.input, err, tc.wantErr)
				}
				if got != nil {
					t.Fatalf("Parse(%q) result = %v, want nil", tc.input, got)
				}
			})
		}
	})

	t.Run("require repository only", func(t *testing.T) {
		cases := []struct {
			input string
			want  string
		}{
			{"amazing/repo", "amazing/repo"},
			{"repo", "repo"},
		}
		for _, tc := range cases {
			t.Run(tc.input, func(t *testing.T) {
				got, err := Parse(tc.input, RequireRepository)
				if err != nil {
					t.Fatalf("Parse(%q) unexpected error: %v", tc.input, err)
				}
				assertResult(t, got, "", tc.want, "", "")
			})
		}
	})

	t.Run("require repository rejects empty repository", func(t *testing.T) {
		if _, err := Parse("/", RequireRepository); !errors.Is(err, ErrRepoComponentEmpty) {
			t.Fatalf("error = %v, want %v", err, ErrRepoComponentEmpty)
		}
	})

	t.Run("require tag", func(t *testing.T) {
		cases := []struct {
			input    string
			wantRepo string
			wantTag  string
		}{
			{"repo:1.2", "repo", "1.2"},
			{"amazing/repo:v1", "amazing/repo", "v1"},
		}
		for _, tc := range cases {
			t.Run(tc.input, func(t *testing.T) {
				got, err := Parse(tc.input, RequireTag)
				if err != nil {
					t.Fatalf("Parse(%q) unexpected error: %v", tc.input, err)
				}
				assertResult(t, got, "", tc.wantRepo, tc.wantTag, "")
			})
		}
	})

	t.Run("require tag rejects missing and invalid tag", func(t *testing.T) {
		cases := []struct {
			input   string
			wantErr error
		}{
			{"repo", ErrTagEmpty},
			{"repo:", ErrTagEmpty},
			{"repo:-v1", ErrTagInvalidStart},
			{"repo:.v1", ErrTagInvalidStart},
			{"repo:bad tag", ErrTagInvalidChar},
		}
		for _, tc := range cases {
			t.Run(tc.input, func(t *testing.T) {
				if _, err := Parse(tc.input, RequireTag); !errors.Is(err, tc.wantErr) {
					t.Fatalf("Parse(%q) error = %v, want %v", tc.input, err, tc.wantErr)
				}
			})
		}
	})

	t.Run("require digest", func(t *testing.T) {
		got, err := Parse("repo@sha256:"+validSHA256, RequireDigest)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		assertResult(t, got, "", "repo", "", validSHA256)
	})

	t.Run("require digest rejects missing and invalid digest", func(t *testing.T) {
		cases := []struct {
			input   string
			wantErr error
		}{
			{"repo", ErrDigestEmpty},
			{"repo@", ErrDigestEmpty},
			{"repo@sha256:zzzz", ErrDigestInvalid},
			{"repo@unknown:" + validSHA256, ErrDigestInvalid},
		}
		for _, tc := range cases {
			t.Run(tc.input, func(t *testing.T) {
				if _, err := Parse(tc.input, RequireDigest); !errors.Is(err, tc.wantErr) {
					t.Fatalf("Parse(%q) error = %v, want %v", tc.input, err, tc.wantErr)
				}
			})
		}
	})

	t.Run("require tag and digest together", func(t *testing.T) {
		got, err := Parse("repo:1.2@sha256:"+validSHA256, RequireTag, RequireDigest)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		assertResult(t, got, "", "repo", "1.2", validSHA256)
	})

	t.Run("require registry and repository", func(t *testing.T) {
		got, err := Parse("192.168.33.17:4554/amazing/repo", RequireRegistry, RequireRepository)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		assertResult(t, got, "192.168.33.17:4554", "amazing/repo", "", "")
	})

	t.Run("parses present unrequired parts", func(t *testing.T) {
		got, err := Parse("amazing/repo:1.2@sha256:"+validSHA256, RequireRepository)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		assertResult(t, got, "", "amazing/repo", "1.2", validSHA256)
	})
}

func TestValidateDigest(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		wantErr error
	}{
		{"valid", "sha256:" + validSHA256, nil},
		{"empty", "", ErrDigestEmpty},
		{"malformed", "sha256:zzzz", ErrDigestInvalid},
		{"unknown algorithm", "unknown:" + validSHA256, ErrDigestInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateDigest(tc.input)
			if tc.wantErr == nil {
				if err != nil {
					t.Fatalf("ValidateDigest(%q) unexpected error: %v", tc.input, err)
				}
				return
			}
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ValidateDigest(%q) error = %v, want %v", tc.input, err, tc.wantErr)
			}
		})
	}
}

func assertResult(t *testing.T, got *Result, registry, repository, tag, digestHex string) {
	t.Helper()
	if got.Registry != registry {
		t.Errorf("Registry = %q, want %q", got.Registry, registry)
	}
	if got.Repository != repository {
		t.Errorf("Repository = %q, want %q", got.Repository, repository)
	}
	if got.Tag != tag {
		t.Errorf("Tag = %q, want %q", got.Tag, tag)
	}
	if digestHex == "" {
		if !got.Digest.IsZero() {
			t.Errorf("Digest = %v, want empty", got.Digest)
		}
		return
	}
	want, err := digester.ParseDigest("sha256:" + digestHex)
	if err != nil {
		t.Fatalf("failed to build expected digest: %v", err)
	}
	if !got.Digest.Equal(want) {
		t.Errorf("Digest = %v, want %v", got.Digest, want)
	}
	if got.Digest.String() != "sha256:"+strings.ToLower(digestHex) {
		t.Errorf("Digest.String() = %q", got.Digest.String())
	}
}
