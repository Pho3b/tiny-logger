package shared

type EncoderType string

const (
	DefaultEncoderType EncoderType = "default"
	JsonEncoderType    EncoderType = "json"
	YamlEncoderType    EncoderType = "yaml"
)

type DateTimeFormat int8

const (
	IT DateTimeFormat = iota
	JP
	US
	UnixTimestamp
)
