package encoders

import (
	"bytes"
	"io"

	"github.com/Pho3b/tiny-logger/internal/services"
	c "github.com/Pho3b/tiny-logger/logs/colors"
	ll "github.com/Pho3b/tiny-logger/logs/log_level"
	s "github.com/Pho3b/tiny-logger/shared"
)

type YAMLEncoder struct {
	*baseEncoder
	yamlMarshaler services.YamlMarshaler
}

// Log formats and prints a log message to the given writer.
func (y *YAMLEncoder) Log(
	logger s.LoggerConfigsInterface,
	logLvlName ll.LogLvlName,
	out io.Writer,
	args ...any,
) {
	y.log(y, logger, logLvlName, out, args...)
}

// Color formats and prints a colored Log message using the specified color.
func (y *YAMLEncoder) Color(logger s.LoggerConfigsInterface, color c.Color, args ...any) {
	y.color(y, logger, color, args...)
}

// compose writes the YAML log entry into buf. The first arg is the message, the rest are the extras.
func (y *YAMLEncoder) compose(
	buf *bytes.Buffer,
	logger s.LoggerConfigsInterface,
	logLevel ll.LogLvlName,
	showLogLevel bool,
	_ bool,
	args ...any,
) {
	var dateStr, timeStr, unixTs string

	msg, extras := splitMsgAndExtras(y.castToString, args...)
	buf.Grow((averageWordLen * len(extras)) + len(msg) + 60)

	dateEnabled, timeEnabled := logger.GetDateTimeEnabled()
	if dateEnabled || timeEnabled {
		dateStr, timeStr, unixTs = y.DateTimePrinter.RetrieveDateTime(logger.GetDateTimeFormat(), dateEnabled, timeEnabled)
	}

	if !showLogLevel {
		logLevel = ""
	}

	y.yamlMarshaler.MarshalInto(
		buf,
		services.YamlLogEntry{
			Level:   logLevel.String(),
			Date:    dateStr,
			Time:    timeStr,
			UnixTS:  unixTs,
			Message: msg,
			Extras:  extras,
		},
	)
}

// NewYAMLEncoder initializes and returns a new YAMLEncoder instance.
func NewYAMLEncoder(
	printer services.Printer,
	yamlMarshaler services.YamlMarshaler,
	dateTimePrinter *services.DateTimePrinter,
) *YAMLEncoder {
	return &YAMLEncoder{
		baseEncoder:   newBaseEncoder(s.YamlEncoderType, printer, dateTimePrinter),
		yamlMarshaler: yamlMarshaler,
	}
}
