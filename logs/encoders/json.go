package encoders

import (
	"bytes"
	"io"

	"github.com/Pho3b/tiny-logger/internal/services"
	c "github.com/Pho3b/tiny-logger/logs/colors"
	ll "github.com/Pho3b/tiny-logger/logs/log_level"
	s "github.com/Pho3b/tiny-logger/shared"
)

type JSONEncoder struct {
	*baseEncoder
	jsonMarshaler services.JsonMarshaler
}

// Log formats and prints a log message to the given writer.
func (j *JSONEncoder) Log(
	logger s.LoggerConfigsInterface,
	logLvlName ll.LogLvlName,
	out io.Writer,
	args ...any,
) {
	j.log(j, logger, logLvlName, out, args...)
}

// Color formats and prints a colored Log message using the specified color.
func (j *JSONEncoder) Color(logger s.LoggerConfigsInterface, color c.Color, args ...any) {
	j.color(j, logger, color, args...)
}

// compose writes the JSON log entry into buf. The first arg is the message, the rest are the extras.
func (j *JSONEncoder) compose(
	buf *bytes.Buffer,
	logger s.LoggerConfigsInterface,
	logLevel ll.LogLvlName,
	showLogLevel bool,
	_ bool,
	args ...any,
) {
	var dateStr, timeStr, unixTs string

	msg, extras := splitMsgAndExtras(j.castToString, args...)
	buf.Grow((averageWordLen * len(extras)) + len(msg) + 60)

	dateEnabled, timeEnabled := logger.GetDateTimeEnabled()
	if dateEnabled || timeEnabled {
		dateStr, timeStr, unixTs = j.DateTimePrinter.RetrieveDateTime(logger.GetDateTimeFormat(), dateEnabled, timeEnabled)
	}

	if !showLogLevel {
		logLevel = ""
	}

	j.jsonMarshaler.MarshalInto(
		buf,
		services.JsonLogEntry{
			Level:   logLevel.String(),
			Date:    dateStr,
			Time:    timeStr,
			UnixTS:  unixTs,
			Message: msg,
			Extras:  extras,
		},
	)
}

// NewJSONEncoder initializes and returns a new JSONEncoder instance.
func NewJSONEncoder(
	printer services.Printer,
	jsonMarshaler services.JsonMarshaler,
	dateTimePrinter *services.DateTimePrinter,
) *JSONEncoder {
	return &JSONEncoder{
		baseEncoder:   newBaseEncoder(s.JsonEncoderType, printer, dateTimePrinter),
		jsonMarshaler: jsonMarshaler,
	}
}
