package handlers

import (
	"uuid"

	"github.com/missivaeak/roster-wfc/backend/protocol"
)

func handlePing(pingMessage protocol.PingMessage) protocol.Envelope[protocol.PongMessage] {
	return protocol.Envelope[protocol.PongMessage]{
		Type:      "pong",
		Direction: "down",
		ID:        uuid.New().String(),
		Data:      protocol.PongMessage{},
	}
}
