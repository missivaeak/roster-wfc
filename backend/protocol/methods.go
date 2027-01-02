package protocol

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
)

func (envelope Envelope[T]) FormatJSON() ([]byte, error) {
	return json.Marshal(envelope, jsontext.WithIndent("  "))
}

type JSONFormatter interface {
	FormatJSON() ([]byte, error)
}
