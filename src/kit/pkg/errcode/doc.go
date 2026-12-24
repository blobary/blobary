// Package errcode is the OCI Distribution error surface.
//
// See https://github.com/opencontainers/distribution-spec/blob/main/spec.md#error-codes
//
// It defines the serializable Error type, the Errors envelope and List helper,
// the Descriptor metadata type, and the 14 error codes specified by the OCI
// Distribution Specification (spec.md, "Error Codes", code-1..code-14). The
// Descriptor Status field holds the natural HTTP status mapping for each code.
package errcode
