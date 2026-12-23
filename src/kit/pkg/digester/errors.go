package digester

import (
	"errors"
)

// Digest errors.
var (
	// ErrEmpty reports an empty digest.
	ErrEmpty = errors.New("digest is empty")

	// ErrInvalid reports a malformed digest value.
	ErrInvalid = errors.New("digest is invalid")
)
