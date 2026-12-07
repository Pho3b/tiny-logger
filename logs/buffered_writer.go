package logs

import (
	"io"
	"sync"
)

const defaultBufferSize = 64 * 1024 // 64KB

// bufferedWriter accumulates writes in memory and forwards them to dst in large chunks.
//
// It is intentionally not a bufio.Writer: bufio keeps the first error it meets forever, so one failed
// flush would silently drop every following log even after the destination had recovered, and it
// fills the buffer to the last byte, cutting the record being written in two.
type bufferedWriter struct {
	mu  sync.Mutex
	dst io.Writer
	buf []byte // pending bytes, len(buf) <= cap(buf) == defaultBufferSize
}

// Write buffers p. When p does not fit in the free space the pending data is flushed first, so every
// write reaching the destination is made of whole records (unless a single record is larger than the buffer).
//
// If that flush fails the error is returned and p is dropped, the pending data is kept and the flush
// is retried by the next Write or Flush.
func (b *bufferedWriter) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if len(p) > cap(b.buf)-len(b.buf) {
		if err := b.flush(); err != nil {
			return 0, err
		}
	}

	if len(p) > cap(b.buf) { // Bigger than the whole buffer: buffering it would only add a copy.
		return b.dst.Write(p)
	}

	b.buf = append(b.buf, p...)

	return len(p), nil
}

// Flush writes any buffered data to the destination. On failure the bytes not yet written are kept,
// so a later call can deliver them once the destination recovers.
func (b *bufferedWriter) Flush() error {
	b.mu.Lock()
	defer b.mu.Unlock()

	return b.flush()
}

// flush writes the pending data to dst and keeps whatever dst did not accept. The caller must hold b.mu.
func (b *bufferedWriter) flush() error {
	if len(b.buf) == 0 {
		return nil
	}

	n, err := b.dst.Write(b.buf)
	if n < len(b.buf) && err == nil {
		err = io.ErrShortWrite
	}

	n = max(0, min(n, len(b.buf))) // never trust a misbehaving io.Writer with a slice bound
	b.buf = b.buf[:copy(b.buf, b.buf[n:])]

	return err
}

// newBufferedWriter returns a new bufferedWriter that buffers writes to dst and uses a mutex so that
// concurrent log writes neither interleave nor race on the underlying buffer.
//
// The bufferedWriter content bytes reach the destination (terminal, file, etc.) only when the buffer fills up or Flush is called.
func newBufferedWriter(dst io.Writer) *bufferedWriter {
	return &bufferedWriter{dst: dst, buf: make([]byte, 0, defaultBufferSize)}
}

// reset flushes the pending data to the current destination and then points the buffer to dst.
// If the flush fails the data that could not be delivered is dropped, as it cannot follow the new
// destination, and the flush error is returned.
func (b *bufferedWriter) reset(dst io.Writer) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	err := b.flush()
	b.buf = b.buf[:0]
	b.dst = dst

	return err
}
