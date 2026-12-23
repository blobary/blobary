package counter

import (
	"io"
)

// Writer wraps an optional writer and counts the bytes written through it. A
// nil writer makes it a pure counter: bytes are only tallied, never forwarded.
type Writer struct {
	writer io.Writer
	total  int64
}

// NewWriter creates a counter over w. When w is nil the counter only tallies
// the written bytes.
func NewWriter(w io.Writer) *Writer {
	return &Writer{writer: w}
}

// Write forwards p to the underlying writer (when present) and adds the number
// of bytes written to the running total.
func (r *Writer) Write(p []byte) (n int, err error) {
	if r.writer == nil {
		r.total += int64(len(p))
		return len(p), nil
	}
	n, err = r.writer.Write(p)
	r.total += int64(n)
	return n, err
}

// Size returns the number of bytes written so far.
func (r *Writer) Size() int64 {
	return r.total
}
