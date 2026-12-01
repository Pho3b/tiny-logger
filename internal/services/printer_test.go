package services

import (
	"bytes"
	"os"
	"testing"

	"github.com/Pho3b/tiny-logger/logs/log_level"
	s "github.com/Pho3b/tiny-logger/shared"
	"github.com/Pho3b/tiny-logger/test"

	c "github.com/Pho3b/tiny-logger/logs/colors"
	"github.com/stretchr/testify/assert"
)

func TestPrinter_PrintLog_Stdout(t *testing.T) {
	p := NewPrinter()
	buf := bytes.NewBufferString("hello stdout")

	output := test.CaptureOutput(func() {
		p.PrintLog(s.StdOutput, buf, nil)
	})

	assert.Equal(t, "hello stdout", output)
}

func TestPrinter_PrintLog_Stderr(t *testing.T) {
	p := NewPrinter()
	buf := bytes.NewBufferString("hello stderr")

	output := test.CaptureErrorOutput(func() {
		p.PrintLog(s.StdErrOutput, buf, nil)
	})

	assert.Equal(t, "hello stderr", output)
}

func TestPrinter_PrintLog_CustomOutput_WritesToFile(t *testing.T) {
	p := NewPrinter()
	buf := bytes.NewBufferString("file log")

	tmpFile, err := os.CreateTemp("", "printer-log-*")
	assert.NoError(t, err)
	defer os.Remove(tmpFile.Name())
	defer tmpFile.Close()

	p.PrintLog(s.CustomOutput, buf, tmpFile)

	content, err := os.ReadFile(tmpFile.Name())
	assert.NoError(t, err)
	assert.Equal(t, "file log", string(content))
}

func TestPrinter_PrintLog_CustomOutput_NilFile_WritesErrorToStderr(t *testing.T) {
	p := NewPrinter()
	buf := bytes.NewBufferString("ignored")

	output := test.CaptureErrorOutput(func() {
		p.PrintLog(s.CustomOutput, buf, nil)
	})

	assert.Contains(t, output, "tiny-logger-err: given output is nil")
}

func TestPrinter_PrintLog_WriteError_LogsToStderr(t *testing.T) {
	p := NewPrinter()
	buf := bytes.NewBufferString("data")

	// Create an invalid *os.File to trigger a write error.
	// The fd value here is intentionally bogus.
	badFile := os.NewFile(^uintptr(0), "bad")

	output := test.CaptureErrorOutput(func() {
		p.PrintLog(s.CustomOutput, buf, badFile)
	})

	assert.Contains(t, output, "tiny-logger-err:")
}

func TestPrintColors_EnableColorsTrue(t *testing.T) {
	printer := Printer{}

	result := printer.RetrieveColorsFromLogLevel(true, log_level.FatalErrorLvlName)
	assert.Equal(t, c.Magenta, result[0], "Expected first element to be the provided color")
	assert.Equal(t, c.Reset, result[1], "Expected second element to be the reset color")

	result = printer.RetrieveColorsFromLogLevel(true, log_level.ErrorLvlName)
	assert.Equal(t, c.Red, result[0], "Expected first element to be the provided color")
	assert.Equal(t, c.Reset, result[1], "Expected second element to be the reset color")

	result = printer.RetrieveColorsFromLogLevel(true, log_level.WarnLvlName)
	assert.Equal(t, c.Yellow, result[0], "Expected first element to be the provided color")
	assert.Equal(t, c.Reset, result[1], "Expected second element to be the reset color")

	result = printer.RetrieveColorsFromLogLevel(true, log_level.InfoLvlName)
	assert.Equal(t, c.Cyan, result[0], "Expected first element to be the provided color")
	assert.Equal(t, c.Reset, result[1], "Expected second element to be the reset color")

	result = printer.RetrieveColorsFromLogLevel(true, log_level.DebugLvlName)
	assert.Equal(t, c.Gray, result[0], "Expected first element to be the provided color")
	assert.Equal(t, c.Reset, result[1], "Expected second element to be the reset color")
}

func TestPrintColors_EnableColorsFalse(t *testing.T) {
	printer := Printer{}

	result := printer.RetrieveColorsFromLogLevel(false, log_level.DebugLvlName)
	assert.Equal(t, c.Color(""), result[0], "Expected first element to be an empty string when colors are disabled")
	assert.Equal(t, c.Color(""), result[1], "Expected second element to be an empty string when colors are disabled")

	result = printer.RetrieveColorsFromLogLevel(false, log_level.InfoLvlName)
	assert.Equal(t, c.Color(""), result[0], "Expected first element to be an empty string when colors are disabled")
	assert.Equal(t, c.Color(""), result[1], "Expected second element to be an empty string when colors are disabled")
}
