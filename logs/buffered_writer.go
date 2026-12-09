package logs

import (
	"io"
	"os"
	"sync"
)

const defaultBufferSize = 64 * 1024 // 64KB

// bufferedWriter accumulates writes in memory and forwards them to dst in large chunks.
type bufferedWriter struct {
	mu  sync.Mutex
	dst io.Writer // nil means os.Stdout, resolved at write time so a later reassignment of it is followed
	buf []byte
}

// Write adds the given msg to the b.buf and returns the number of written byte.
// When the msg does not fit in the free space the pending data is flushed first, so every
// write reaching the destination is made of whole records.
//
// If that flush fails the pending data is kept and the flush is retried by the next Write or Flush.
// msg is dropped, and the error returned, only when the failed flush did not free enough room for it.
func (b *bufferedWriter) Write(msg []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	// If the message doesn't fit, flush to make room, and give up only if the flush fails and there is still no room.
	if len(msg) > b.bufferFreeSpace() {
		if err := b.flush(); err != nil && len(b.buf) > 0 && len(msg) > b.bufferFreeSpace() {
			return 0, err
		}
	}

	// Bigger than the whole buffer, buffering it would only add a copy.
	if len(msg) > cap(b.buf) {
		return b.target().Write(msg)
	}

	b.buf = append(b.buf, msg...)
	return len(msg), nil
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

	n, err := b.target().Write(b.buf)
	if n < len(b.buf) && err == nil {
		err = io.ErrShortWrite
	}

	n = max(0, min(n, len(b.buf))) // never trust a misbehaving io.Writer with a slice bound
	b.buf = b.buf[:copy(b.buf, b.buf[n:])]

	return err
}

// bufferFreeSpace returns the number of free bytes currently free in the bufferedWriter buffer.
func (b *bufferedWriter) bufferFreeSpace() int {
	return cap(b.buf) - len(b.buf)
}

// target returns the destination of the buffered data that is set to os.Stdout when the current dst is nil.
func (b *bufferedWriter) target() io.Writer {
	if b.dst == nil {
		return os.Stdout
	}

	return b.dst
}

// reset flushes the pending data to the current destination and then points the buffer to dst(destination).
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

// newBufferedWriter returns a new bufferedWriter that buffers writes to dst and uses a mutex so that
// concurrent log writes neither interleave nor race on the underlying buffer.
//
// The bufferedWriter content bytes reach the destination (terminal, file, etc.) only when the buffer fills up or Flush is called.
func newBufferedWriter(dst io.Writer) *bufferedWriter {
	return &bufferedWriter{dst: dst, buf: make([]byte, 0, defaultBufferSize)}
}
