package registry

import (
	"github.com/blobary/kit/pkg/digester"
	"github.com/blobary/kit/pkg/manifests"
)

// Binding pairs a manifest digest with the tags that currently point at it.
type Binding struct {
	// Digest is the manifest digest the tags are bound to. It is the listing
	// key: bindings are byte-sorted by Digest.
	Digest digester.Digest

	// Tags are the tags bound to Digest, byte-sorted, without duplicates.
	Tags []string
}

// ReferrersResult is the result of a referrers query.
type ReferrersResult struct {
	// Pager iterates the matching descriptors in digest order. See Pager for
	// 'cursor', 'size' and 'next' semantics.
	Pager Pager[manifests.Descriptor]

	// FilterApplied reports whether the 'artifactType' filter was applied to the
	// result. It is false when no 'artifactType' was requested or when the
	// registry does not support filtering and returned the unfiltered list.
	FilterApplied bool
}
