package logs

import (
	"bytes"
	"os"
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
		logger.Error("buffered error")
		assert.NoError(t, logger.Flush())
	})

	assert.Equal(t, "ERROR: buffered error\n", stdout)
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
