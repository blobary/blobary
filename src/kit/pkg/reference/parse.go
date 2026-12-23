package reference

import (
	"strings"

	"github.com/blobary/blobary/pkg/digester"
)

// Result holds the parts of a reference that Parse extracted from a string.
// Empty fields were not present in the parsed string.
type Result struct {
	Registry   string          `json:"registry,omitempty"`
	Repository string          `json:"repository,omitempty"`
	Tag        string          `json:"tag,omitempty"`
	Digest     digester.Digest `json:"digest,omitempty"`
}

// Requirements is the set of reference parts the caller expects Parse to find
// in a string. It is populated by the Require* functions and passed to Parse.
type Requirements struct {
	registry   bool
	repository bool
	tag        bool
	digest     bool
}

// Requirement marks a reference part as required for Parse. A missing required
// part makes Parse fail.
type Requirement func(r *Requirements)

// RequireRegistry requires the registry part to be present.
func RequireRegistry(r *Requirements) { r.registry = true }

// RequireRepository requires the repository part to be present.
func RequireRepository(r *Requirements) { r.repository = true }

// RequireTag requires the tag part to be present. A tag cannot exist without a
// repository, so this also requires the repository.
func RequireTag(r *Requirements) { r.repository = true; r.tag = true }

// RequireDigest requires the digest part to be present. A digest cannot exist
// without a repository, so this also requires the repository.
func RequireDigest(r *Requirements) { r.repository = true; r.digest = true }

// Parse parses strings like:
//   - registry:5000
//   - registry:5000/amazing/repo:tag;
//   - localhost/amazing/repo:tag;
//   - localhost:5000/amazing/repo:tag;
//   - [::1]:5000/amazing/repo@sha256:digest;
//   - 192.168.33.17:4554/amazing/repo@sha256:digest;
//   - registry/amazing/repo:tag;
//   - repo:1.2;
//   - repo@sha256:digest;
//   - repo:1.2@sha256:digest.
//
// Each requirement states a part the caller expects to be present; a missing
// required part is an error. When no requirement is passed, all parts
// (registry, repository, tag and digest) are required. Parts that are present
// are always parsed into the result, even if not required.
func Parse(str string, requires ...Requirement) (*Result, error) {
	str = strings.TrimSpace(str)
	if str == "" {
		return nil, ErrParseEmpty
	}

	r := Requirements{}
	for _, require := range requires {
		require(&r)
	}
	if !r.registry && !r.repository && !r.tag && !r.digest {
		r.registry, r.repository, r.tag, r.digest = true, true, true, true
	}

	var res Result

	if i := strings.LastIndex(str, "@"); i >= 0 {
		raw := str[i+1:]
		str = str[:i]
		if raw == "" {
			return nil, ErrDigestEmpty
		}
		digest, err := digester.ParseDigest(raw)
		if err != nil {
			return nil, err
		}
		res.Digest = digest
	}

	// A ':' may be either a tag separator or a registry port separator. When a
	// tag is expected, or a '/' separates a registry from the rest, a ':' after
	// the last '/' is a tag; otherwise it belongs to the registry host.
	if r.tag || strings.Contains(str, "/") {
		if i := strings.LastIndex(str, ":"); i > strings.LastIndex(str, "/") {
			res.Tag = str[i+1:]
			str = str[:i]
			if err := ValidateTag(res.Tag); err != nil {
				return nil, err
			}
		}
	}

	switch {
	case r.registry && r.repository:
		if i := strings.Index(str, "/"); i >= 0 {
			res.Registry, res.Repository = str[:i], str[i+1:]
		} else if r.registry {
			return nil, ErrRegistryInvalid
		} else {
			res.Repository = str
		}
	case r.registry:
		res.Registry = str
	case r.repository:
		res.Repository = str
	}

	if r.registry {
		if res.Registry == "" {
			return nil, ErrRegistryInvalid
		}
		if err := ValidateRegistry(res.Registry); err != nil {
			return nil, err
		}
	}
	if r.repository {
		if res.Repository == "" {
			return nil, ErrRepoEmpty
		}
		if err := ValidateRepository(res.Repository); err != nil {
			return nil, err
		}
	}
	if r.tag && res.Tag == "" {
		return nil, ErrTagEmpty
	}
	if r.digest && res.Digest.IsZero() {
		return nil, ErrDigestEmpty
	}

	return &res, nil
}
