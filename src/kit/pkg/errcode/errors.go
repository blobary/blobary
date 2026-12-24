package errcode

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// List builds an Errors envelope from the given errors, preserving their order.
// The envelope is the {"errors":[...]} body the specification defines for 4xx
// responses; use it when an operation fails on more than one item.
func List(errs ...Error) Errors {
	res := make(Errors, 0, len(errs))
	res = append(res, errs...)
	return res
}

// Error is the serializable wire form of an OCI Distribution error: a spec code
// plus an optional detail payload. Detail is code-specific; the specification
// leaves its shape to each error code (for example, MANIFEST_BLOB_UNKNOWN
// carries an object with the offending digest).
type Error struct {
	Code    string `json:"code"`
	Message string `json:"message,omitempty"`
	Detail  any    `json:"detail,omitempty"`
}

// Error returns a human-readable representation of the error.
func (r Error) Error() string {
	return fmt.Sprintf("%s: %s", r.Code, r.Message)
}

// Is reports whether target is an Error with the same spec code, so errors.Is
// compares errors by Code regardless of Message and Detail.
func (r Error) Is(target error) bool {
	var t Error
	ok := errors.As(target, &t)
	return ok && r.Code == t.Code
}

// Errors is the {"errors":[...]} envelope the specification defines for 4xx
// response bodies.
type Errors []Error

var _ error = Errors{}

// Error returns a human-readable representation of the envelope. An empty
// envelope renders as "<nil>", a single error as its own message and multiple
// errors joined by " >> ".
func (r Errors) Error() string {
	switch len(r) {
	case 0:
		return "<nil>"
	case 1:
		return r[0].Error()
	default:
		texts := make([]string, 0, len(r))
		for _, err := range r {
			texts = append(texts, err.Error())
		}
		return strings.Join(texts, " >> ")
	}
}

// MarshalJSON encodes the envelope as {"errors":[...]}.
func (r Errors) MarshalJSON() ([]byte, error) {
	value := struct {
		Errors []Error `json:"errors"`
	}{Errors: r}
	if value.Errors == nil {
		value.Errors = []Error{}
	}
	return json.Marshal(value)
}

// UnmarshalJSON decodes a {"errors":[...]} envelope.
func (r *Errors) UnmarshalJSON(data []byte) error {
	var decoded struct {
		Errors []Error `json:"errors"`
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	*r = decoded.Errors
	return nil
}
