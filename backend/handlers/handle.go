// Package handlers for websocket messages
package handlers

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"uuid"

	"github.com/missivaeak/roster-wfc/backend/protocol"
)

func getFallbackError() string {
	return fmt.Sprintf(`{
  "type": "error",
  "id": "%s",
  "direction": "down",
  "data": {
    "text": "Unknown error"
  }
}`, uuid.New().String())
}

func route(message []byte) ([]byte, error) {
	var envelope protocol.Envelope[jsontext.Value]
	err := json.Unmarshal(message, &envelope)
	if err != nil {
		return nil, err
	}

	switch envelope.Type {
	case "ping":
		var pingMessage protocol.PingMessage
		if err := json.Unmarshal(envelope.Data, &pingMessage); err != nil {
			return nil, err
		}
		return handlePing(pingMessage).FormatJSON()
	}

	return protocol.Envelope[protocol.ErrorMessage]{
		Type:      "error",
		ID:        uuid.New().String(),
		Direction: "down",
		Data: protocol.ErrorMessage{
			Text: fmt.Sprint("Unknown message type: ", envelope.Type),
		},
	}.FormatJSON()
}

func Handle(message []byte) []byte {
	fmt.Println("Received message:", string(message))

	reply, err := route(message)
	if err != nil {
		fallbackError := getFallbackError()
		fmt.Println("Sending reply message:", fallbackError)
		return []byte(fallbackError)
	}

	fmt.Println("Sending message:", string(reply))

	return reply
}
