package handlers

import (
	"encoding/json/v2"
	"log"

	"github.com/missivaeak/roster-wfc/backend/protocol"
)

func Handle(message []byte) ([]byte, error) {
	var messageUp protocol.MessageUp
	err := json.Unmarshal(message, &messageUp)
	if err != nil {
		return nil, err
	}
	log.Println(messageUp)

	messagePong := protocol.PongMessageDown{}
	messageDown, err := json.Marshal(messagePong)
	if err != nil {
		return nil, err
	}

	return messageDown, nil
}
