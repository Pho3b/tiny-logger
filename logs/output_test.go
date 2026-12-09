package logs

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/Pho3b/tiny-logger/shared"
	"github.com/Pho3b/tiny-logger/test"
	"github.com/stretchr/testify/assert"
)

func TestLogger_SetOutput_RedirectsAllLevels(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger().SetOutput(&buf)

	stdout := test.CaptureOutput(func() {
		stderr := test.CaptureErrorOutput(func() {
			logger.Info("to writer")
			logger.Error("error to writer")
		})
		assert.Empty(t, stderr)
	})

	assert.Empty(t, stdout)
	assert.Equal(t, "INFO: to writer\nERROR: error to writer\n", buf.String())
	assert.Nil(t, logger.GetLogFile())
	assert.Equal(t, &buf, logger.GetOutput())
}

func TestLogger_SetOutput_Nil(t *testing.T) {
	logger := NewLogger()
	warnOut := test.CaptureOutput(func() { logger.SetOutput(nil) })

	assert.Equal(t, "WARN: the given output writer is nil, skipping logs redirection\n", warnOut)
	assert.Nil(t, logger.GetOutput())
}

func TestLogger_SetOutput_ColorAndEncodersUseWriter(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger().SetOutput(&buf).SetEncoder(shared.JsonEncoderType)

	stdout := test.CaptureOutput(func() {
		logger.Info("json msg", "k", "v")
		logger.Color("\033[31m", "colored")
	})

	assert.Empty(t, stdout)
	assert.Contains(t, buf.String(), `{"level":"INFO","msg":"json msg","extras":{"k":"v"}}`)
	assert.Contains(t, buf.String(), "colored")
}

func TestLogger_EnableBuffering_HoldsUntilFlush(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger().SetOutput(&buf).EnableBuffering(true)

	logger.Info("buffered")
	assert.Empty(t, buf.String(), "nothing should reach the writer before Flush")

	assert.NoError(t, logger.Flush())
	assert.Equal(t, "INFO: buffered\n", buf.String())
}

func TestLogger_EnableBuffering_DisableFlushes(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger().SetOutput(&buf).EnableBuffering(true)

	logger.Info("pending")
	logger.EnableBuffering(false)

	assert.Equal(t, "INFO: pending\n", buf.String())
	assert.Equal(t, &buf, logger.GetOutput(), "after disabling, the raw writer is used again")

	logger.Info("direct")
	assert.Equal(t, "INFO: pending\nINFO: direct\n", buf.String())
}

func TestLogger_EnableBuffering_WithoutOutputUsesStdout(t *testing.T) {
	logger := NewLogger()

	stdout := test.CaptureOutput(func() {
		logger.EnableBuffering(true)
		logger.Info("buffered info")
		assert.NoError(t, logger.Flush())
	})

	assert.Equal(t, "INFO: buffered info\n", stdout)
}

// Regression: enabling buffering without an explicit output used to move the errors to stdout.
func TestLogger_EnableBuffering_WithoutOutputKeepsErrorsOnStderr(t *testing.T) {
	logger := NewLogger().EnableBuffering(true)

	var stdout string
	stderr := test.CaptureErrorOutput(func() {
		stdout = test.CaptureOutput(func() {
			logger.Info("to stdout")
			logger.Error("to stderr")
			assert.NoError(t, logger.Flush())
		})
	})

	assert.Equal(t, "INFO: to stdout\n", stdout)
	assert.Equal(t, "ERROR: to stderr\n", stderr)
}

// Regression: the buffer used to keep the os.Stdout it saw when buffering was enabled, so a later
// reassignment of os.Stdout was ignored, unlike what the unbuffered path does.
func TestLogger_EnableBuffering_FollowsStdoutReassignment(t *testing.T) {
	logger := NewLogger().EnableBuffering(true) // enabled before os.Stdout is swapped

	stdout := test.CaptureOutput(func() {
		logger.Info("late stdout")
		assert.NoError(t, logger.Flush())
	})

	assert.Equal(t, "INFO: late stdout\n", stdout)
}

func TestLogger_EnableBuffering_SetOutputRepointsBuffer(t *testing.T) {
	var first, second bytes.Buffer
	logger := NewLogger().SetOutput(&first).EnableBuffering(true)

	logger.Info("one")
	logger.SetOutput(&second)
	logger.Info("two")
	assert.NoError(t, logger.Flush())

	assert.Equal(t, "INFO: one\n", first.String(), "pending lines are flushed to the old writer")
	assert.Equal(t, "INFO: two\n", second.String())
}

func TestLogger_Flush_NoopWhenNotBuffered(t *testing.T) {
	assert.NoError(t, NewLogger().Flush())
}

func TestLogger_CloseLogFile_FlushesBufferedLines(t *testing.T) {
	testFileName := "buffered_close_test_log_file.txt"
	file := createMockOutFile(testFileName)
	defer os.Remove(testFileName)

	logger := NewLogger().SetLogFile(file).EnableBuffering(true)
	logger.Info("flushed on close")

	content, _ := os.ReadFile(testFileName)
	assert.Empty(t, content)

	assert.NoError(t, logger.CloseLogFile())

	content, err := os.ReadFile(testFileName)
	assert.NoError(t, err)
	assert.Equal(t, "INFO: flushed on close\n", string(content))
	assert.Nil(t, logger.GetLogFile())

	// With the file closed, the buffer is detached and logs go back to stdout.
	stdout := test.CaptureOutput(func() {
		logger.Info("back to stdout")
		assert.NoError(t, logger.Flush())
	})
	assert.Equal(t, "INFO: back to stdout\n", stdout)
}

func TestLogger_EnableBuffering_ConcurrentWritesDoNotInterleave(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger().SetOutput(&buf).EnableBuffering(true)

	const goroutines, perGoroutine = 8, 500
	line := strings.Repeat("x", 200)

	var wg sync.WaitGroup
	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < perGoroutine; i++ {
				logger.Info(line)
			}
		}()
	}
	wg.Wait()
	assert.NoError(t, logger.Flush())

	lines := strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\n")
	assert.Len(t, lines, goroutines*perGoroutine)
	for _, l := range lines {
		assert.Equal(t, "INFO: "+line, l)
	}
}

// redirectStderrToFile sends os.Stderr to a temp file for the rest of the test and returns a
// function reading what was written so far. Unlike test.CaptureErrorOutput it cannot block on a
// full pipe, so it is safe for tests that emit a lot of error output.
func redirectStderrToFile(t *testing.T) func() string {
	t.Helper()

	f, err := os.Create(filepath.Join(t.TempDir(), "stderr.txt"))
	if err != nil {
		t.Fatal(err)
	}

	orig := os.Stderr
	os.Stderr = f
	t.Cleanup(func() {
		os.Stderr = orig
		_ = f.Close()
	})

	return func() string {
		content, _ := os.ReadFile(f.Name())
		return string(content)
	}
}

// assertFileClosed fails the test if f is still open, i.e. its descriptor leaked.
//
// It closes f a second time on purpose: that reports os.ErrClosed on every supported Go version, while
// the error File.Stat returns for a closed file does not wrap os.ErrClosed on Go 1.21. An open file
// closes without error, so a leak is still detected.
func assertFileClosed(t *testing.T, f *os.File) {
	t.Helper()

	assert.ErrorIs(t, f.Close(), os.ErrClosed, "the file must be closed, otherwise the descriptor leaks")
}

func createTempLogFile(t *testing.T) *os.File {
	t.Helper()

	f, err := os.Create(filepath.Join(t.TempDir(), "out.log"))
	if err != nil {
		t.Fatal(err)
	}

	return f
}

// Regression (bug 1): CloseLogFile used to leave the buffer attached to the closed file, so
// Color() output was swallowed by it and Flush() later failed with 'file already closed'.
func TestLogger_CloseLogFile_DetachesTheBufferBoundToTheFile(t *testing.T) {
	logger := NewLogger().SetLogFile(createTempLogFile(t)).EnableBuffering(true)
	logger.Info("in file")

	assert.NoError(t, logger.CloseLogFile())
	assert.Nil(t, logger.GetOutput(), "the buffer bound to the closed file must be detached")
	assert.Nil(t, logger.GetLogFile())

	stdout := test.CaptureOutput(func() {
		logger.Info("info after close")
		logger.Color("\033[31m", "color after close")
	})

	assert.Contains(t, stdout, "info after close")
	assert.Contains(t, stdout, "color after close", "every log method must route to the same place")
	assert.NoError(t, logger.Flush(), "nothing is left buffered towards the closed file")
}

func TestLogger_CloseLogFile_KeepsTheBufferWhenAnotherOutputIsActive(t *testing.T) {
	var buf bytes.Buffer
	file := createTempLogFile(t)
	logger := NewLogger().SetLogFile(file).SetOutput(&buf).EnableBuffering(true)

	logger.Info("before")
	assert.NoError(t, logger.CloseLogFile())
	assertFileClosed(t, file)
	assert.Equal(t, "INFO: before\n", buf.String(), "pending lines are flushed on close")

	logger.Info("after")
	assert.NoError(t, logger.Flush())
	assert.Equal(t, "INFO: before\nINFO: after\n", buf.String(), "the writer set through SetOutput stays active and buffered")
}

// Regression (bug 3): when the final flush failed CloseLogFile used to return before calling
// Close(), leaking the descriptor. Because of the sticky error it could never be closed afterwards.
func TestLogger_CloseLogFile_ClosesTheFileEvenWhenFlushFails(t *testing.T) {
	readOnly, err := os.Open(os.DevNull) // every write on a read-only handle fails
	if err != nil {
		t.Fatal(err)
	}

	logger := NewLogger().SetLogFile(readOnly).EnableBuffering(true)
	logger.Info("cannot be flushed")

	assert.Error(t, logger.CloseLogFile(), "the flush failure must be reported")

	assertFileClosed(t, readOnly)
	assert.Nil(t, logger.GetLogFile())
	assert.Nil(t, logger.GetOutput())

	warn := test.CaptureOutput(func() { assert.NoError(t, logger.CloseLogFile()) })
	assert.Contains(t, warn, "no log file opened", "a second close finds nothing left to close")
}

// Regression (bug 2): a failed flush used to make the buffered logger drop every following line
// for good, even after the destination had recovered.
func TestLogger_Buffering_RecoversAfterTheSinkFailed(t *testing.T) {
	stderr := redirectStderrToFile(t)
	sink := &flakyWriter{}
	logger := NewLogger().SetOutput(sink).EnableBuffering(true)

	line := strings.Repeat("x", 100)
	sink.failing = true
	for i := 0; i < 1000; i++ { // ~100KB, more than the buffer holds: forces flush attempts
		logger.Info(line)
	}

	sink.failing = false
	for i := 0; i < 10; i++ {
		logger.Info(fmt.Sprintf("AFTER-RECOVERY-%d", i))
	}

	assert.NoError(t, logger.Flush())
	assert.Equal(t, 10, strings.Count(sink.got.String(), "AFTER-RECOVERY"), "lines logged after the recovery must be delivered")
	assert.Contains(t, stderr(), "tiny-logger-err: sink down", "the outage is reported, not swallowed")
}

func TestLogger_SetOutput_ReportsAFailedFlushAndStillSwitches(t *testing.T) {
	sink := &flakyWriter{}
	var next bytes.Buffer
	logger := NewLogger().SetOutput(sink).EnableBuffering(true)

	logger.Info("pending")
	sink.failing = true

	stderr := test.CaptureErrorOutput(func() { logger.SetOutput(&next) })
	assert.Contains(t, stderr, "tiny-logger-err: sink down")

	logger.Info("new")
	assert.NoError(t, logger.Flush())
	assert.Equal(t, "INFO: new\n", next.String())
}

func TestLogger_EnableBuffering_DisableReportsAFailedFlush(t *testing.T) {
	sink := &flakyWriter{}
	logger := NewLogger().SetOutput(sink).EnableBuffering(true)

	logger.Info("pending")
	sink.failing = true

	stderr := test.CaptureErrorOutput(func() { logger.EnableBuffering(false) })
	assert.Contains(t, stderr, "tiny-logger-err: sink down")
	assert.Same(t, sink, logger.GetOutput(), "after disabling, the raw writer is used again")
}

// Regression (bug 4): lines used to be cut in two whenever the 64KB buffer filled up.
func TestLogger_Buffering_NeverSplitsALogLineAcrossWrites(t *testing.T) {
	sink := &recordingWriter{}
	logger := NewLogger().SetOutput(sink).EnableBuffering(true)

	line := strings.Repeat("y", 99) // 'INFO: ' + 99 + '\n' = 106 bytes
	for i := 0; i < 2000; i++ {
		logger.Info(line)
	}

	assert.NoError(t, logger.Flush())
	assert.Greater(t, len(sink.calls), 1)

	for i, call := range sink.calls {
		assert.Truef(t, bytes.HasSuffix(call, []byte("\n")), "write #%d ends in the middle of a log line", i)
	}

	assert.Equal(t, strings.Repeat("INFO: "+line+"\n", 2000), sink.content())
}

// Regression (bug 5): enabling buffering without an output used to pin the output to stdout for
// good, so after disabling it errors were still written to stdout instead of stderr.
func TestLogger_EnableBuffering_DisableRestoresTheDefaultRouting(t *testing.T) {
	logger := NewLogger()
	logger.EnableBuffering(true)
	logger.EnableBuffering(false)

	assert.Nil(t, logger.GetOutput(), "no output was ever set explicitly")

	var stdout string
	stderr := test.CaptureErrorOutput(func() {
		stdout = test.CaptureOutput(func() { logger.Error("after toggle") })
	})

	assert.Empty(t, stdout, "errors must go back to stderr")
	assert.Equal(t, "ERROR: after toggle\n", stderr)
}

func TestLogger_EnableBuffering_KeepsAnExplicitOutputWhenToggledOff(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger().SetOutput(&buf)
	logger.EnableBuffering(true)
	logger.EnableBuffering(false)

	assert.Same(t, &buf, logger.GetOutput())
}

// Regression: handing the buffer returned by GetOutput back to SetOutput used to make the buffer
// its own destination, deadlocking the next Flush.
func TestLogger_SetOutput_IgnoresItsOwnBuffer(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger().SetOutput(&buf).EnableBuffering(true)

	logger.SetOutput(logger.GetOutput())
	logger.Info("still delivered")

	assert.NoError(t, logger.Flush())
	assert.Equal(t, "INFO: still delivered\n", buf.String())
}
