package logs

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

var errSinkDown = errors.New("sink down")

// recordingWriter remembers every individual Write call it receives.
type recordingWriter struct {
	calls [][]byte
}

func (r *recordingWriter) Write(p []byte) (int, error) {
	r.calls = append(r.calls, append([]byte(nil), p...))
	return len(p), nil
}

func (r *recordingWriter) content() string {
	return string(bytes.Join(r.calls, nil))
}

// flakyWriter fails every write while failing is true, otherwise it stores what it receives.
type flakyWriter struct {
	failing bool
	got     bytes.Buffer
}

func (f *flakyWriter) Write(p []byte) (int, error) {
	if f.failing {
		return 0, errSinkDown
	}

	return f.got.Write(p)
}

// partialWriter accepts only the first 'limit' bytes of its first call and fails it,
// every following call succeeds entirely.
type partialWriter struct {
	limit int
	calls int
	got   bytes.Buffer
}

func (p *partialWriter) Write(b []byte) (int, error) {
	p.calls++
	if p.calls == 1 && len(b) > p.limit {
		p.got.Write(b[:p.limit])
		return p.limit, errSinkDown
	}

	return p.got.Write(b)
}

// Regression: a flush triggered by a full buffer used to cut the record being written in two,
// so the destination received writes ending in the middle of a log line.
func TestBufferedWriter_NeverSplitsARecordAcrossFlushes(t *testing.T) {
	sink := &recordingWriter{}
	bw := newBufferedWriter(sink)

	record := strings.Repeat("y", 105) + "\n" // 106 bytes: does not divide the buffer size evenly
	var want strings.Builder

	for i := 0; i < 2000; i++ {
		n, err := bw.Write([]byte(record))
		assert.NoError(t, err)
		assert.Equal(t, len(record), n)
		want.WriteString(record)
	}

	assert.NoError(t, bw.Flush())
	assert.Greater(t, len(sink.calls), 1, "the buffer is expected to fill up and flush more than once")

	for i, call := range sink.calls {
		assert.Truef(t, bytes.HasSuffix(call, []byte("\n")), "write #%d ends in the middle of a record", i)
		assert.Zerof(t, len(call)%len(record), "write #%d contains a partial record", i)
	}

	assert.Equal(t, want.String(), sink.content(), "no data may be lost, duplicated or reordered")
}

func TestBufferedWriter_WriteLargerThanTheBufferGoesThroughInOrder(t *testing.T) {
	sink := &recordingWriter{}
	bw := newBufferedWriter(sink)
	huge := strings.Repeat("z", 2*defaultBufferSize) + "\n"

	_, err := bw.Write([]byte("small\n"))
	assert.NoError(t, err)
	n, err := bw.Write([]byte(huge))
	assert.NoError(t, err)
	assert.Equal(t, len(huge), n)
	assert.NoError(t, bw.Flush())

	assert.Equal(t, "small\n"+huge, sink.content())
	assert.Equal(t, "small\n", string(sink.calls[0]), "pending data is flushed before the oversized write")
}

// Regression: bufio.Writer keeps its first error forever, so a single failed flush used to
// discard every later log line even after the destination had recovered.
func TestBufferedWriter_RecoversAfterAWriteError(t *testing.T) {
	sink := &flakyWriter{failing: true}
	bw := newBufferedWriter(sink)

	record := strings.Repeat("x", 99) + "\n" // 100 bytes
	accepted, rejected := 0, 0

	for i := 0; i < 1000; i++ {
		if _, err := bw.Write([]byte(record)); err != nil {
			assert.ErrorIs(t, err, errSinkDown, "the failure must be surfaced to the caller")
			rejected++
		} else {
			accepted++
		}
	}

	assert.Equal(t, defaultBufferSize/len(record), accepted, "only what fits in the buffer is accepted while the sink is down")
	assert.Equal(t, 1000-accepted, rejected)

	sink.failing = false
	_, err := bw.Write([]byte("AFTER-RECOVERY\n"))
	assert.NoError(t, err)
	assert.NoError(t, bw.Flush())

	assert.Equal(t, strings.Repeat(record, accepted)+"AFTER-RECOVERY\n", sink.got.String(),
		"lines held during the outage are delivered in order, followed by the new ones")
}

// Regression: the record that triggered a flush used to be dropped whenever that flush failed,
// even when the flush was partial and had freed enough room for it.
func TestBufferedWriter_KeepsTheRecordWhenAPartialFlushMadeRoom(t *testing.T) {
	sink := &partialWriter{limit: 1000}
	bw := newBufferedWriter(sink)

	full := strings.Repeat("a", defaultBufferSize)
	_, err := bw.Write([]byte(full))
	assert.NoError(t, err)

	n, err := bw.Write([]byte("fits-now\n")) // flush fails after 1000 bytes, which is room enough
	assert.NoError(t, err)
	assert.Equal(t, 9, n)

	assert.NoError(t, bw.Flush())
	assert.Equal(t, full+"fits-now\n", sink.got.String())
}

func TestBufferedWriter_PartialWriteKeepsTheUnwrittenTail(t *testing.T) {
	sink := &partialWriter{limit: 10}
	bw := newBufferedWriter(sink)

	_, err := bw.Write([]byte("0123456789ABCDEFGHIJ"))
	assert.NoError(t, err)

	assert.ErrorIs(t, bw.Flush(), errSinkDown)
	assert.Equal(t, "0123456789", sink.got.String())

	assert.NoError(t, bw.Flush(), "the retry must deliver the remaining bytes")
	assert.Equal(t, "0123456789ABCDEFGHIJ", sink.got.String(), "nothing lost, nothing duplicated")
}

func TestBufferedWriter_ResetDropsWhatCannotBeFlushedAndSwitchesDestination(t *testing.T) {
	down := &flakyWriter{failing: true}
	bw := newBufferedWriter(down)
	_, _ = bw.Write([]byte("lost\n"))

	up := &flakyWriter{}
	assert.ErrorIs(t, bw.reset(up), errSinkDown, "the failed flush to the old destination is reported")

	_, _ = bw.Write([]byte("kept\n"))
	assert.NoError(t, bw.Flush())

	assert.Equal(t, "kept\n", up.got.String())
	assert.Empty(t, down.got.String())
}
