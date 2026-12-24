package names

import (
	"net"
	"strconv"
	"strings"

	"github.com/blobary/blobary/pkg/digester"
)

// MaxRepoNameLen is the maximum total repository name length.
const MaxRepoNameLen = 255

// ValidateNamespace checks a repository namespace prefix. An empty namespace is
// valid; otherwise the rules are those of ValidateRepository.
func ValidateNamespace(scope string) error {
	if scope == "" {
		return nil
	}
	return ValidateRepository(scope)
}

// ValidateRepository checks a repository name against the OCI/Docker spec. A
// repository name consists of slash-separated path components. Each component
// is an alphanumeric lowercase name, optionally separated by one or two
// underscores, dots or hyphens:
//
//	[a-z0-9]+((\.|_|__|-+)[a-z0-9]+)*
//
// The total name length must not exceed 255 characters.
//
// Returns nil if the name is valid, or a specific error otherwise:
//   - ErrRepoEmpty             - the name is an empty string
//   - ErrRepoTooLong           - the name is longer than 255 characters
//   - ErrRepoInvalidChar       - a character outside [a-z0-9/._-] was found
//   - ErrRepoInvalidStartEnd   - a component starts or ends with a separator
//   - ErrRepoInvalidSeparators - separators are doubled/mixed incorrectly
//   - ErrRepoComponentEmpty    - a "//" was found (empty component)
func ValidateRepository(name string) error {
	if name == "" {
		return ErrRepoEmpty
	}
	if len(name) > MaxRepoNameLen {
		return ErrRepoTooLong
	}
	for _, component := range strings.Split(name, "/") {
		if err := validateRepoComponent(component); err != nil {
			return err
		}
	}
	return nil
}

// ValidateTag checks a tag against the OCI spec:
// [A-Za-z0-9_][A-Za-z0-9_.-]{0,127}. Returns nil if the tag is valid, or a
// specific error otherwise:
//   - ErrTagEmpty        - the tag is an empty string
//   - ErrTagTooLong      - the tag is longer than 128 characters
//   - ErrTagInvalidStart - the first character is '.' or '-'
//   - ErrTagInvalidChar  - a character outside [A-Za-z0-9_.-] was found
func ValidateTag(tag string) error {
	if tag == "" {
		return ErrTagEmpty
	}
	if len(tag) > 128 {
		return ErrTagTooLong
	}
	for i, r := range tag {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_':
		case r == '.' || r == '-':
			if i == 0 {
				return ErrTagInvalidStart
			}
		default:
			return ErrTagInvalidChar
		}
	}
	return nil
}

// ValidateRegistry checks a registry host optionally carrying a port. It
// accepts DNS-like hostnames, IPv4 literals, bracketed IPv6 literals
// ("[::1]") and an optional ":port" (1..65535). An empty host is valid: the
// registry is optional in a qualified reference.
func ValidateRegistry(host string) error {
	if host == "" {
		return nil
	}
	name, port, err := splitHostPort(host)
	if err != nil {
		return err
	}
	if port != "" {
		num, err := strconv.Atoi(port)
		if err != nil || num < 1 || num > 65535 {
			return ErrRegistryInvalid
		}
	}
	if name == "" {
		return ErrRegistryInvalid
	}
	// Bracketed IPv6 literal: validate through net.ParseIP after trimming
	// the brackets; splitHostPort already stripped a trailing port.
	if strings.HasPrefix(name, "[") && strings.HasSuffix(name, "]") {
		ip := net.ParseIP(strings.Trim(name, "[]"))
		if ip == nil || ip.To16() == nil {
			return ErrRegistryInvalid
		}
		return nil
	}
	// IPv4 or DNS hostname.
	if ip := net.ParseIP(name); ip != nil {
		return nil
	}
	if err := validateHostname(name); err != nil {
		return err
	}
	return nil
}

// ValidateDigest checks a digest string in "algorithm:hex" form. An empty
// string reports ErrDigestEmpty; any other malformed value reports
// ErrDigestInvalid.
func ValidateDigest(raw string) error {
	if raw == "" {
		return ErrDigestEmpty
	}
	var d digester.Digest
	return d.UnmarshalText([]byte(raw))
}

// splitHostPort splits a registry host into the name and the optional port,
// tolerating a bracketed IPv6 literal.
func splitHostPort(host string) (name, port string, err error) {
	if host == "" {
		return "", "", nil
	}
	// Bracketed IPv6: "[::1]" or "[::1]:5000".
	if host[0] == '[' {
		end := strings.Index(host, "]")
		if end < 0 {
			return "", "", ErrRegistryInvalid
		}
		name = host[:end+1]
		rest := host[end+1:]
		if rest == "" {
			return name, "", nil
		}
		if rest[0] != ':' {
			return "", "", ErrRegistryInvalid
		}
		return name, rest[1:], nil
	}
	// A single ':' may be a port separator; more than one means an unbracketed
	// IPv6 literal, which must be bracketed.
	if strings.Count(host, ":") > 1 {
		return "", "", ErrRegistryInvalid
	}
	if i := strings.LastIndex(host, ":"); i >= 0 {
		return host[:i], host[i+1:], nil
	}
	return host, "", nil
}

// validateHostname checks a DNS hostname: dot-separated labels of
// [a-zA-Z0-9-], each 1..63 characters, not starting or ending with a hyphen.
func validateHostname(name string) error {
	if len(name) > 253 {
		return ErrRegistryInvalid
	}
	for _, label := range strings.Split(name, ".") {
		if label == "" || len(label) > 63 {
			return ErrRegistryInvalid
		}
		if label[0] == '-' || label[len(label)-1] == '-' {
			return ErrRegistryInvalid
		}
		for i := range label {
			c := label[i]
			if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' {
				continue
			}
			return ErrRegistryInvalid
		}
	}
	return nil
}

func validateRepoComponent(component string) error {
	if component == "" {
		return ErrRepoComponentEmpty
	}
	if len(component) > MaxRepoNameLen {
		return ErrRepoTooLong
	}

	isSep := func(r rune) bool { return r == '.' || r == '_' || r == '-' }

	if r := rune(component[0]); isSep(r) {
		return ErrRepoInvalidStartEnd
	}

	for i := range component {
		r := rune(component[i])
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || isSep(r) {
			continue
		}
		return ErrRepoInvalidChar
	}

	for i := 0; i < len(component); {
		if !isSep(rune(component[i])) {
			i++
			continue
		}
		sep := component[i]
		j := i
		for j < len(component) && component[j] == sep {
			j++
		}
		if sep == '_' && j-i > 2 {
			return ErrRepoInvalidSeparators
		}
		if j < len(component) && isSep(rune(component[j])) {
			return ErrRepoInvalidSeparators
		}
		if j == len(component) {
			return ErrRepoInvalidStartEnd
		}
		i = j
	}
	return nil
}
