// Package protocol contains JSON types shared with the frontend.
// Run go generate ./backend/... from the repository root after editing them.
package protocol

//go:generate go tool tygo generate

// PingMessageUp is a standard ping message
type PingMessageUp struct {
	Type string `json:"type" tstype:"'ping'"`
	ID   string `json:"id"`
}

func (PingMessageUp) isMessageUp() {}

// PongMessageUp is a standard pong message
type PongMessageUp struct {
	Type string `json:"type" tstype:"'pong'"`
	ID   string `json:"id"`
}

func (PongMessageUp) isMessageUp() {}

// PingMessageDown is a standard ping message
type PingMessageDown struct {
	Type string `json:"type" tstype:"'ping'"`
	ID   string `json:"id"`
}

func (PingMessageDown) isMessageDown() {}

// PongMessageDown is a standard pong message
type PongMessageDown struct {
	Type string `json:"type" tstype:"'pong'"`
	ID   string `json:"id"`
}

func (PongMessageDown) isMessageDown() {}
