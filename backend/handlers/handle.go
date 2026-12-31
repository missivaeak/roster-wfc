// Package handlers for websocket messages
package handlers

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"uuid"

	"github.com/missivaeak/roster-wfc/backend/protocol"
)

func Handle(message []byte) ([]byte, error) {
	var envelope protocol.Envelope[jsontext.Value]
	err := json.Unmarshal(message, &envelope)
	if err != nil {
		return nil, err
	}

	fmt.Println("envelope: ", envelope)

	switch envelope.Type {
	case "ping":
		var pingMessage protocol.PingMessage
		if err := json.Unmarshal(envelope.Data, &pingMessage); err != nil {
			return nil, err
		}
		return json.Marshal(HandlePing(pingMessage))
	}

	return json.Marshal(protocol.Envelope[protocol.ErrorMessage]{
		Type:      "error",
		ID:        uuid.New().String(),
		Direction: "down",
		Data: protocol.ErrorMessage{
			Text: fmt.Sprint("Unknown message type: ", envelope.Type),
		},
	})
}
