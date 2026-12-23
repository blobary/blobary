package reference

import (
	"strings"
)

// Repo concatenates a head with an optional tail and returns it as a
// Repository value.
func Repo(head string, tail ...string) (Repository, error) {
	parts := make([]string, 0, len(tail)+1)
	if head != "" {
		parts = append(parts, head)
	}
	parts = append(parts, tail...)
	res := Repository{name: strings.Join(parts, "/")}
	if err := ValidateRepository(res.name); err != nil {
		return Repository{}, err
	}
	return res, nil
}

// Repository is a builder for references.
type Repository struct {
	name string
}

// Split returns the name split by slash.
func (r Repository) Split() []string {
	return strings.Split(r.name, "/")
}

// String returns the repository name.
func (r Repository) String() string {
	return r.name
}
