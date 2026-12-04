package encoders

import (
	"bytes"

	"github.com/Pho3b/tiny-logger/internal/services"
	c "github.com/Pho3b/tiny-logger/logs/colors"
	ll "github.com/Pho3b/tiny-logger/logs/log_level"
	s "github.com/Pho3b/tiny-logger/shared"
)

type DefaultEncoder struct {
	*baseEncoder
}

// Log formats and prints a Log message to the given output type.
func (d *DefaultEncoder) Log(
	logger s.LoggerConfigsInterface,
	logLvlName ll.LogLvlName,
	outType s.OutputType,
	args ...any,
) {
	d.log(d, logger, logLvlName, outType, args...)
}

// Color formats and prints a colored Log message using the specified color.
func (d *DefaultEncoder) Color(logger s.LoggerConfigsInterface, color c.Color, args ...any) {
	d.color(d, logger, color, args...)
}

// compose writes the plain text log line into buf: 'LEVEL [date time]: arg1 arg2 ...'.
func (d *DefaultEncoder) compose(
	buf *bytes.Buffer,
	logger s.LoggerConfigsInterface,
	logLevel ll.LogLvlName,
	showLogLevel bool,
	headerColors bool,
	args ...any,
) {
	buf.Grow(len(args)*averageWordLen + defaultCharOverhead)

	dateEnabled, timeEnabled := logger.GetDateTimeEnabled()
	isDateOrTimeEnabled := dateEnabled || timeEnabled
	colors := d.printer.RetrieveColorsFromLogLevel(headerColors, logLevel)
	buf.WriteString(string(colors[0]))

	if showLogLevel {
		buf.WriteString(logLevel.String())

		if isDateOrTimeEnabled {
			buf.WriteByte(' ')
		}
	}

	if isDateOrTimeEnabled {
		dateStr, timeStr, unixTs := d.DateTimePrinter.RetrieveDateTime(logger.GetDateTimeFormat(), dateEnabled, timeEnabled)
		d.addFormattedDateTime(buf, dateStr, timeStr, unixTs)
	}

	if showLogLevel || isDateOrTimeEnabled {
		buf.WriteByte(':')
		buf.WriteByte(' ')
	}

	buf.WriteString(string(colors[1]))
	d.castAndConcatenateInto(buf, args...)
}

// addFormattedDateTime formats and adds the date and time strings enclosed in square brackets to the given buffer.
func (d *DefaultEncoder) addFormattedDateTime(buf *bytes.Buffer, dateStr, timeStr, unixTs string) {
	if unixTs != "" {
		buf.WriteByte('[')
		buf.WriteString(unixTs)
		buf.WriteByte(']')

		return
	}

	if dateStr == "" && timeStr == "" {
		return
	}

	buf.WriteByte('[')
	buf.WriteString(dateStr)

	if dateStr != "" && timeStr != "" {
		buf.WriteByte(' ')
	}

	buf.WriteString(timeStr)
	buf.WriteByte(']')
}

// NewDefaultEncoder initializes and returns a new DefaultEncoder instance.
func NewDefaultEncoder(printer services.Printer, dateTimePrinter *services.DateTimePrinter) *DefaultEncoder {
	return &DefaultEncoder{baseEncoder: newBaseEncoder(s.DefaultEncoderType, printer, dateTimePrinter)}
}
