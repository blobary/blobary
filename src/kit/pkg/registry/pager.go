package registry

import "context"

// Pager is a paginated listing of items shared by the repository, tag and
// binding listings. Page returns one page, Enumerate walks every page, and
// Collect gathers all items into one slice.
//
// Implementations must:
//   - be safe for concurrent use;
//   - observe context cancellation;
//   - returns an error codes declared in contract only.
type Pager[T any] interface {
	// Page returns one page of items, byte-sorted within the page by the
	// listing key. The 'cursor' is the value returned as 'next' by the previous
	// call; an empty 'cursor' starts from the beginning. The 'next' is empty when
	// there are no more pages; a non-empty 'next' is opaque and must be passed
	// back unchanged. 'size' is the desired page size; 'size'=0 returns an empty
	// items slice with an empty 'next' and no error, without consulting the
	// store.
	Page(ctx context.Context, size uint16, cursor string) (items []T, next string, err error)

	// Enumerate walks every item page by page from the beginning, calling 'on'
	// for each. It returns nil when 'on' returns ErrStop. Any other error from
	// 'on' stops iteration and is returned. Cancellation is observed between
	// pages. 'on' must not call back into the store. A 'size' of 0 yields an
	// empty walk: 'on' is not called and the method returns nil.
	Enumerate(ctx context.Context, size uint16, on func(item T) error) error

	// Collect gathers every item into a single slice in listing order.
	Collect(ctx context.Context) (items []T, err error)
}
