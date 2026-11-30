package logs

import (
	"bufio"
	"io"
	"sync"
)

// defaultBufferSize is the size of the in-memory buffer used when buffering is enabled.
const defaultBufferSize = 64 * 1024

// bufferedWriter wraps a bufio.Writer with a mutex so that concurrent log writes neither
// interleave nor race on the underlying buffer.
// Buffered bytes reach the destination only when the buffer fills up or Flush is called.
type bufferedWriter struct {
	mu sync.Mutex
	w  *bufio.Writer
}

func newBufferedWriter(dst io.Writer) *bufferedWriter {
	return &bufferedWriter{w: bufio.NewWriterSize(dst, defaultBufferSize)}
}

// Write buffers p, flushing to the destination only when the buffer is full.
func (b *bufferedWriter) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	return b.w.Write(p)
}

// Flush writes any buffered data to the destination.
func (b *bufferedWriter) Flush() error {
	b.mu.Lock()
	defer b.mu.Unlock()

	return b.w.Flush()
}

// reset flushes the pending data to the current destination and then points the buffer to dst.
func (b *bufferedWriter) reset(dst io.Writer) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	err := b.w.Flush()
	b.w.Reset(dst)

	return err
}
