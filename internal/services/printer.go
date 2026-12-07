package services

import (
	"bytes"
	"io"
	"os"

	c "github.com/Pho3b/tiny-logger/logs/colors"
	"github.com/Pho3b/tiny-logger/logs/log_level"
	s "github.com/Pho3b/tiny-logger/shared"
)

type Printer struct {
}

// PrintLog prints the given msgBuffer to the given outputType (stdout or stderr).
// If outType == CustomOutput, the message is written to the given 'out' writer
// (a log file or any io.Writer configured on the logger).
func (p *Printer) PrintLog(outType s.OutputType, msgBuffer *bytes.Buffer, out io.Writer) {
	var err error

	switch outType {
	case s.StdOutput:
		_, err = os.Stdout.Write(msgBuffer.Bytes())
	case s.StdErrOutput:
		_, err = os.Stderr.Write(msgBuffer.Bytes())
	case s.CustomOutput:
		if out == nil {
			_, _ = os.Stderr.Write([]byte("tiny-logger-err: given output is nil\n"))
			return
		}

		_, err = out.Write(msgBuffer.Bytes())
	}

	if err != nil {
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
