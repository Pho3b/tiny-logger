package logs

import (
	"errors"
	"io"
	"os"

	"github.com/Pho3b/tiny-logger/internal/services"
	"github.com/Pho3b/tiny-logger/logs/colors"
	"github.com/Pho3b/tiny-logger/logs/encoders"
	ll "github.com/Pho3b/tiny-logger/logs/log_level"
	s "github.com/Pho3b/tiny-logger/shared"
)

type Logger struct {
	dateEnabled     bool
	timeEnabled     bool
	colorsEnabled   bool
	showLogLevel    bool
	encoder         s.EncoderInterface
	logLvl          ll.LogLevel
	outFile         *os.File
	out             io.Writer
	bufOut          *bufferedWriter
	dateTimeFormat  s.DateTimeFormat
	printer         services.Printer
	dateTimePrinter *services.DateTimePrinter
}

// Debug logs a debug-level message if the logger's log level allows it.
func (l *Logger) Debug(args ...any) {
	if l.logLvl.Lvl >= ll.DebugLvl && len(args) > 0 {
		l.encoder.Log(l, ll.DebugLvlName, l.output(os.Stdout), args...)
	}
}

// Info logs an informational-level message if the logger's log level allows it.
func (l *Logger) Info(args ...any) {
	if l.logLvl.Lvl >= ll.InfoLvl && len(args) > 0 {
		l.encoder.Log(l, ll.InfoLvlName, l.output(os.Stdout), args...)
	}
}

// Warn logs a warning-level message if the logger's log level allows it.
func (l *Logger) Warn(args ...any) {
	if l.logLvl.Lvl >= ll.WarnLvl && len(args) > 0 {
		l.encoder.Log(l, ll.WarnLvlName, l.output(os.Stdout), args...)
	}
}

// Error logs an error-level message if the logger's log level allows it.
func (l *Logger) Error(args ...any) {
	if l.logLvl.Lvl >= ll.ErrorLvl && len(args) > 0 && !l.areAllNil(args...) {
		l.encoder.Log(l, ll.ErrorLvlName, l.errOutput(), args...)
	}
}

// FatalError logs a fatal error message and terminates the application only if any given args is not NIl,
// otherwise the method does nothing.
func (l *Logger) FatalError(args ...any) {
	if len(args) > 0 && !l.areAllNil(args...) {
		l.encoder.Log(l, ll.FatalErrorLvlName, l.errOutput(), args...)

		if err := l.Flush(); err != nil {
			reportError(err)
		}

		os.Exit(1)
	}
}

// Color formats and prints a colored log message using the specified color.
func (l *Logger) Color(color colors.Color, args ...any) {
	l.encoder.Color(l, color, args...)
}

// GetLogLvlName returns the current log level name as a string.
func (l *Logger) GetLogLvlName() ll.LogLvlName {
	return ll.LogLvlIntToName[l.logLvl.Lvl]
}

// GetLogLvlIntValue returns the current log level as an int8 value.
func (l *Logger) GetLogLvlIntValue() int8 {
	return l.logLvl.Lvl
}

// SetLogLvl sets the log level of the logger based on a provided log level name.
// If the provided name is invalid, it defaults to DebugLvlName.
func (l *Logger) SetLogLvl(logLvlName ll.LogLvlName) *Logger {
	l.logLvl.Lvl = ll.RetrieveLogLvlIntFromName(logLvlName)

	return l
}

// SetLogLvlEnvVariable sets the log level based on an environment variable. If the variable is not found,
// defaults to DebugLvlName.
//
// NOTE: The environment variable value must be a valid ll.LogLvlName string.
func (l *Logger) SetLogLvlEnvVariable(envVariableName string) *Logger {
	l.logLvl.EnvVariable = envVariableName
	l.logLvl.Lvl = ll.RetrieveLogLvlFromEnv(l.logLvl.EnvVariable)

	return l
}

// GetColorsEnabled returns true if color output is enabled, false otherwise.
func (l *Logger) GetColorsEnabled() bool {
	return l.colorsEnabled
}

// EnableColors enables or disables color output in the logger based on the given parameter.
// Colors apply only on the header elements [Data, Time, Log Level]
func (l *Logger) EnableColors(enable bool) *Logger {
	l.colorsEnabled = enable

	return l
}

// GetShowLogLevel returns the showLogLevel value of the logger.
func (l *Logger) GetShowLogLevel() bool {
	return l.showLogLevel
}

// ShowLogLevel enables/disables the log level visibility of the logger.
func (l *Logger) ShowLogLevel(enable bool) *Logger {
	l.showLogLevel = enable

	return l
}

// GetDateTimeEnabled returns the current date and time settings of the logger.
func (l *Logger) GetDateTimeEnabled() (dateEnabled bool, timeEnabled bool) {
	return l.dateEnabled, l.timeEnabled
}

// AddDateTime enables or disables both date and time in log output.
func (l *Logger) AddDateTime(addDateTime bool) *Logger {
	l.dateEnabled = addDateTime
	l.timeEnabled = addDateTime

	return l
}

// AddDate enables or disables the date in log output based on the provided parameter.
func (l *Logger) AddDate(addDate bool) *Logger {
	l.dateEnabled = addDate

	return l
}

// AddTime enables or disables time in log output based on the provided parameter.
func (l *Logger) AddTime(addTime bool) *Logger {
	l.timeEnabled = addTime

	return l
}

// GetEncoderType returns the currently set Encoder type.
func (l *Logger) GetEncoderType() s.EncoderType {
	return l.encoder.GetType()
}

// SetEncoder sets the Encoder that will be used to print logs.
func (l *Logger) SetEncoder(encoderType s.EncoderType) *Logger {
	switch encoderType {
	case s.DefaultEncoderType:
		l.encoder = encoders.NewDefaultEncoder(l.printer, l.dateTimePrinter)
	case s.JsonEncoderType:
		l.encoder = encoders.NewJSONEncoder(l.printer, services.NewJsonMarshaler(), l.dateTimePrinter)
	case s.YamlEncoderType:
		l.encoder = encoders.NewYAMLEncoder(l.printer, services.NewYamlMarshaler(), l.dateTimePrinter)
	}

	return l
}

// GetLogFile returns the current log file. If no file is set, it returns nil.
func (l *Logger) GetLogFile() *os.File {
	return l.outFile
}

// SetLogFile sets the given os.File as the current Logger output log file.
// If the given file is nil, a warning is logged and the method does nothing.
func (l *Logger) SetLogFile(file *os.File) *Logger {
	if file == nil {
		l.Warn("the given log file is nil, skipping logs redirection")
		return l
	}

	l.outFile = file
	return l.SetOutput(file)
}

// CloseLogFile flushes any buffered logs and closes the current log file if it exists.
// If no file is set, a warning is logged and the method does nothing.
//
// The file is always closed, even when the final flush fails (both errors are then returned),
// otherwise a failing destination would leak the file descriptor. If the file was the active
// output, logs go back to stdout/stderr and buffering is switched off: the buffer was bound to the
// closed file, call EnableBuffering again to buffer the new destination.
func (l *Logger) CloseLogFile() error {
	if l.outFile == nil {
		l.Warn("no log file opened, skipping close")
		return nil
	}

	file := l.outFile
	fileIsOutput := l.out == io.Writer(file)

	flushErr := l.Flush()
	closeErr := file.Close()

	l.outFile = nil
	if fileIsOutput {
		l.out = nil
		l.bufOut = nil
	}

	return errors.Join(flushErr, closeErr)
}

// GetOutput returns the writer every log level is currently redirected to, or nil when logs
// go to stdout/stderr.
// When buffering is enabled the returned writer is the buffer itself, if no output was set explicitly
// that buffer only carries the stdout levels, errors still go to stderr.
func (l *Logger) GetOutput() io.Writer {
	if l.bufOut != nil {
		return l.bufOut
	}

	return l.out
}

// SetOutput redirects all log levels to the given io.Writer (SetLogFile is a shorthand for this
// method that also tracks the *os.File so it can be closed through CloseLogFile).
// If the given writer is nil, a warning is logged and the method does nothing.
//
// Concurrency: to keep logging fast the logger does not lock around the write, so logging from
// several goroutines is only as safe as the writer itself.
// Common destinations such as os.Stdout, os.Stderr, any *os.File and net.Conn are safe.
// In-memory writers such as bytes.Buffer or strings.Builder are not.
// For a writer that is not safe, either enable buffering (the buffer serializes every write) or protect the writer with your own mutex.
func (l *Logger) SetOutput(w io.Writer) *Logger {
	if w == nil {
		l.Warn("the given output writer is nil, skipping logs redirection")
		return l
	}

	// case in which the given writer is euqal to the already configured one
	if w == io.Writer(l.bufOut) {
		return l
	}

	l.out = w

	if l.bufOut != nil {
		if err := l.bufOut.reset(w); err != nil {
			reportError(err)
		}
	}

	return l
}

// EnableBuffering enables or disables in-memory buffering of the log output.
// When enabled, log lines are accumulated in a 64KB buffer and written to the output only when
// the buffer is full or Flush is called.
//
// Remember to call Flush (e.g. 'defer logger.Flush()') before the program exits, otherwise the last buffered lines are lost.
// Buffering applies to the output set through SetOutput/SetLogFile, every log level included.
//
// If none is set, only the levels going to stdout are buffered, Error and FatalError keep being written straight to stderr.
func (l *Logger) EnableBuffering(enable bool) *Logger {
	if !enable {
		if err := l.Flush(); err != nil {
			reportError(err)
		}

		l.bufOut = nil
		return l
	}

	if l.bufOut == nil {
		// A nil l.out (no output chosen by the user) makes the buffer write to os.Stdout.
		l.bufOut = newBufferedWriter(l.out)
	}

	return l
}

// Flush writes any buffered log lines to the output. It is a no-op when buffering is disabled.
// It can be called while other goroutines/thread are logging.
// But, like every other method, it is not safe to call while the logger is being reconfigured (SetOutput,
// SetLogFile, EnableBuffering, CloseLogFile) the dev must handle the reconfiguratoin thread safety.
func (l *Logger) Flush() error {
	if l.bufOut == nil {
		return nil
	}

	return l.bufOut.Flush()
}

// GetDateTimeFormat returns the current DateTimeFormat of the logger.
func (l *Logger) GetDateTimeFormat() s.DateTimeFormat {
	return l.dateTimeFormat
}

// SetDateTimeFormat sets the DateTimeFormat of the logger.
func (l *Logger) SetDateTimeFormat(format s.DateTimeFormat) *Logger {
	l.dateTimeFormat = format

	return l
}

// output returns the writer configured for the standard output level if any.
// Otherwise it returns the provided w.
func (l *Logger) output(w io.Writer) io.Writer {
	if customOut := l.GetOutput(); customOut != nil {
		return customOut
	}

	return w
}

// errOutput returns the writer configured for the errors level if any.
// Otherwise it returns the os.Stderr by default.
func (l *Logger) errOutput() io.Writer {
	if l.out == nil {
		return os.Stderr
	}

	return l.output(os.Stderr)
}

// areAllNil returns true if all the given args are 'nil', false otherwise.
func (l *Logger) areAllNil(args ...any) bool {
	for _, arg := range args {
		if arg != nil {
			return false
		}
	}

	return true
}

// reportError prints an internal logger error to stderr, the same way the printer does for a failed write.
func reportError(err error) {
	_, _ = os.Stderr.Write([]byte("tiny-logger-err: " + err.Error() + "\n"))
}

// NewLogger creates and returns a new Logger instance with default settings.
func NewLogger() *Logger {
	logger := &Logger{showLogLevel: true, dateTimeFormat: s.IT}
	logger.SetLogLvlEnvVariable(ll.DefaultEnvLogLvlVar)
	logger.printer = services.NewPrinter()
	logger.dateTimePrinter = services.GetDateTimePrinter()
	logger.SetEncoder(s.DefaultEncoderType)

	return logger
}
