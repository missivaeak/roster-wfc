package handlers

import (
	"uuid"

	"github.com/missivaeak/roster-wfc/backend/protocol"
)

func handlePing(_ protocol.Ping) protocol.Envelope[protocol.Pong] {
	return protocol.Envelope[protocol.Pong]{
		Type:      "pong",
		Direction: "down",
		ID:        uuid.New().String(),
		Data:      protocol.Pong{},
	}
}
