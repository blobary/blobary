package reference

import (
	"fmt"
	"strings"
)

// Scope concatenates a head with an optional tail and returns it as a scope
// value.
func Scope(head string, tail ...string) (Namespace, error) {
	parts := make([]string, 0, len(tail)+1)
	if head != "" {
		parts = append(parts, head)
	}
	parts = append(parts, tail...)
	if len(parts) == 0 {
		return Namespace{}, nil
	}
	prefix := strings.Join(parts, "/")
	if err := ValidateNamespace(prefix); err != nil {
		return Namespace{}, err
	}
	return Namespace{prefix: prefix}, nil
}

// Namespace is a repository path prefix within a registry.
type Namespace struct {
	prefix string
}

// String converts the namespace directly to a string.
func (r Namespace) String() string {
	return r.prefix
}

// Split splits the namespace by slash.
func (r Namespace) Split() []string {
	return strings.Split(r.prefix, "/")
}

// IsEmpty returns true, if scope is empty, false otherwise.
func (r Namespace) IsEmpty() bool {
	return r.String() == ""
}

// Repo gives source repository, prepends current scope to this and returns it.
func (r Namespace) Repo(source Repository) Repository {
	if r.IsEmpty() {
		return source
	}

	res := Repository{}
	res.name = fmt.Sprintf("%s/%s", r.prefix, source.String())

	return res
}
