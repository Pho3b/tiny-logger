package services

import (
	"bytes"
	"io"
	"os"

	c "github.com/Pho3b/tiny-logger/logs/colors"
	"github.com/Pho3b/tiny-logger/logs/log_level"
)

type Printer struct {
}

// PrintLog writes the given msgBuffer to the given 'out' writer (os.Stdout, os.Stderr, a log file
// or any io.Writer configured on the logger). 
// A failed write is reported on stderr.
func (p *Printer) PrintLog(out io.Writer, msgBuffer *bytes.Buffer) {
	if out == nil {
		_, _ = os.Stderr.Write([]byte("tiny-logger-err: given output is nil\n"))
		return
	}

	if _, err := out.Write(msgBuffer.Bytes()); err != nil {
		_, _ = os.Stderr.Write([]byte("tiny-logger-err: " + err.Error() + "\n"))
	}
}

// RetrieveColorsFromLogLevel returns an array of colors as strings to be used in log output based on a given log level.
// if enableColors is false, it returns an array of empty strings.
func (p *Printer) RetrieveColorsFromLogLevel(enableColors bool, logLevelName log_level.LogLvlName) [2]c.Color {
	var res = [2]c.Color{"", ""}

	if enableColors {
		switch logLevelName {
		case log_level.FatalErrorLvlName:
			res[0] = c.Magenta
		case log_level.ErrorLvlName:
			res[0] = c.Red
		case log_level.WarnLvlName:
			res[0] = c.Yellow
		case log_level.InfoLvlName:
			res[0] = c.Cyan
		case log_level.DebugLvlName:
			res[0] = c.Gray
		}

		res[1] = c.Reset
	}

	return res
}

func NewPrinter() Printer {
	return Printer{}
}
