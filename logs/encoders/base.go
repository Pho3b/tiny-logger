package encoders

import (
	"bytes"
	"fmt"
	"strconv"
	"sync"

	"github.com/Pho3b/tiny-logger/internal/services"
	"github.com/Pho3b/tiny-logger/logs/colors"
	ll "github.com/Pho3b/tiny-logger/logs/log_level"
	s "github.com/Pho3b/tiny-logger/shared"
)

const (
	averageWordLen      = 30
	defaultCharOverhead = 50
)

// composer is implemented by every encoder: it writes a single log line (without the trailing
// newline) into buf. headerColors is only honored by encoders that render a colored header.
type composer interface {
	compose(
		buf *bytes.Buffer,
		logger s.LoggerConfigsInterface,
		lvl ll.LogLvlName,
		showLogLevel bool,
		headerColors bool,
		args ...any,
	)
}

type baseEncoder struct {
	encoderType     s.EncoderType
	bufferSyncPool  sync.Pool
	printer         services.Printer
	DateTimePrinter *services.DateTimePrinter
}

// log composes a log line through enc and prints it to the given output type.
func (b *baseEncoder) log(
	enc composer,
	logger s.LoggerConfigsInterface,
	lvl ll.LogLvlName,
	outType s.OutputType,
	args ...any,
) {
	buf := b.getBuffer()
	enc.compose(buf, logger, lvl, logger.GetShowLogLevel(), logger.GetColorsEnabled(), args...)
	buf.WriteByte('\n')
	b.printer.PrintLog(outType, buf, logger.GetOutput())
	b.putBuffer(buf)
}

// color composes a log line through enc, wraps it in the given color and prints it.
func (b *baseEncoder) color(enc composer, logger s.LoggerConfigsInterface, color colors.Color, args ...any) {
	if len(args) == 0 {
		return
	}

	buf := b.getBuffer()
	buf.WriteString(color.String())
	enc.compose(buf, logger, ll.InfoLvlName, false, false, args...)
	buf.WriteString(colors.Reset.String())
	buf.WriteByte('\n')
	b.printer.PrintLog(colorOutput(logger), buf, logger.GetOutput())
	b.putBuffer(buf)
}

// castAndConcatenateInto writes all the given arguments cast to string and concatenated by a white space
// into the given buffer.
// The function uses the slower fmt.Sprint only for unknown types
func (b *baseEncoder) castAndConcatenateInto(buf *bytes.Buffer, args ...any) {
	argsLen := len(args)
	buf.Grow(averageWordLen * argsLen)

	for i, arg := range args {
		if i > 0 {
			buf.WriteByte(' ')
		}

		switch v := arg.(type) {
		case string:
			buf.WriteString(v)
		case []byte:
			buf.Write(v)
		case int:
			buf.Write(strconv.AppendInt(buf.AvailableBuffer(), int64(v), 10))
		case int8:
			buf.Write(strconv.AppendInt(buf.AvailableBuffer(), int64(v), 10))
		case int16:
			buf.Write(strconv.AppendInt(buf.AvailableBuffer(), int64(v), 10))
		case int32:
			buf.Write(strconv.AppendInt(buf.AvailableBuffer(), int64(v), 10))
		case int64:
			buf.Write(strconv.AppendInt(buf.AvailableBuffer(), v, 10))
		case uint:
			buf.Write(strconv.AppendUint(buf.AvailableBuffer(), uint64(v), 10))
		case uint8:
			buf.Write(strconv.AppendUint(buf.AvailableBuffer(), uint64(v), 10))
		case uint16:
			buf.Write(strconv.AppendUint(buf.AvailableBuffer(), uint64(v), 10))
		case uint32:
			buf.Write(strconv.AppendUint(buf.AvailableBuffer(), uint64(v), 10))
		case uint64:
			buf.Write(strconv.AppendUint(buf.AvailableBuffer(), v, 10))
		case float32:
			buf.Write(strconv.AppendFloat(buf.AvailableBuffer(), float64(v), 'f', -1, 32))
		case float64:
			buf.Write(strconv.AppendFloat(buf.AvailableBuffer(), v, 'f', -1, 64))
		case bool:
			if v {
				buf.WriteString("true")
				break
			}

			buf.WriteString("false")
		case fmt.Stringer:
			buf.WriteString(v.String())
		case error:
			buf.WriteString(v.Error())
		default:
			buf.WriteString(fmt.Sprint(v))
		}
	}
}

// castToString is a fast casting method that returns the given argument as a string.
// It uses the slow fmt.Sprint only for unknown types
func (b *baseEncoder) castToString(arg any) string {
	switch v := arg.(type) {
	case string:
		return v
	case []byte:
		return string(v)
	case int:
		return strconv.Itoa(v)
	case int8:
		return strconv.FormatInt(int64(v), 10)
	case int16:
		return strconv.FormatInt(int64(v), 10)
	case int32:
		return strconv.FormatInt(int64(v), 10)
	case int64:
		return strconv.FormatInt(v, 10)
	case uint:
		return strconv.FormatUint(uint64(v), 10)
	case uint8:
		return strconv.FormatUint(uint64(v), 10)
	case uint16:
		return strconv.FormatUint(uint64(v), 10)
	case uint32:
		return strconv.FormatUint(uint64(v), 10)
	case uint64:
		return strconv.FormatUint(v, 10)
	case float32:
		return strconv.FormatFloat(float64(v), 'f', -1, 32)
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case bool:
		if v {
			return "true"
		}

		return "false"
	case fmt.Stringer:
		return v.String()
	case error:
		return v.Error()
	default:
		return fmt.Sprint(v)
	}
}

// splitMsgAndExtras splits the variadic args into the first element (the message, cast to string
// through the given cast function) and the remaining elements (the extras).
// It returns an empty message and no extras when no args are given, avoiding an out-of-range panic
// for callers that invoke the encoder directly with no arguments.
func splitMsgAndExtras(cast func(any) string, args ...any) (string, []any) {
	if len(args) == 0 {
		return "", nil
	}

	return cast(args[0]), args[1:]
}

// colorOutput returns the output type a Color log should be written to, honoring a configured
// output (file or io.Writer) the same way the standard log methods do.
func colorOutput(logger s.LoggerConfigsInterface) s.OutputType {
	if logger.GetOutput() != nil {
		return s.FileOutput
	}

	return s.StdOutput
}

// getBuffer returns a new bytes buffer from the pool.
// If the pool is empty, a new buffer is created.
func (b *baseEncoder) getBuffer() *bytes.Buffer {
	return b.bufferSyncPool.Get().(*bytes.Buffer)
}

// putBuffer puts the given bytes buffer back to the pool.
func (b *baseEncoder) putBuffer(buf *bytes.Buffer) {
	buf.Reset()
	b.bufferSyncPool.Put(buf)
}

// GetType returns the encoder type.
func (b *baseEncoder) GetType() s.EncoderType {
	return b.encoderType
}

// newBaseEncoder returns a baseEncoder of the given type with an initialized buffer pool.
func newBaseEncoder(
	encoderType s.EncoderType,
	printer services.Printer,
	dateTimePrinter *services.DateTimePrinter,
) *baseEncoder {
	return &baseEncoder{
		encoderType:     encoderType,
		printer:         printer,
		DateTimePrinter: dateTimePrinter,
		bufferSyncPool:  sync.Pool{New: func() any { return new(bytes.Buffer) }},
	}
}
