package shared

type EncoderType string

const (
	DefaultEncoderType EncoderType = "default"
	JsonEncoderType    EncoderType = "json"
	YamlEncoderType    EncoderType = "yaml"
)

type OutputType int8

const (
	// StdOutput writes to os.Stdout.
	StdOutput OutputType = iota
	// StdErrOutput writes to os.Stderr.
	StdErrOutput
	// CustomOutput writes to the user configured destination (a log file or any io.Writer).
	CustomOutput
)

// FileOutput is the previous name of CustomOutput.
//
// Deprecated: use CustomOutput.
const FileOutput = CustomOutput

type DateTimeFormat int8

const (
	IT DateTimeFormat = iota
	JP
	US
	UnixTimestamp
)
