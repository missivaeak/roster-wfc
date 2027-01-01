// Package protocol contains JSON types shared with the frontend.
// Run go generate ./backend/... from the repository root after editing them.
package protocol

//go:generate go tool tygo generate

// MessageData is the payload of an envelope
type MessageData interface {
	HydrationMessage | PingMessage | PongMessage | AckMessage | ErrorMessage
}

// Envelope is a JSON object that contains a message and a type and metadata
type Envelope[T any] struct {
	Type      string `json:"type"`
	ID        string `json:"id"`
	Direction string `json:"direction" tstype:"'up' | 'down'"`
	Data      T      `json:"data"`
}

// PingMessage is a standard ping message
type PingMessage struct{}

// PongMessage is a standard pong message
type PongMessage struct{}

// AckMessage is an acknowledgement, a positive no op message
type AckMessage struct{}

// ErrorMessage is some kind of negative response
type ErrorMessage struct {
	Text string `json:"text"`
}

// HydrationMessage sends a row with the columns selected by the query.
type HydrationMessage struct {
	Table   string         `json:"table"`
	ID      string         `json:"id"`
	Version int            `json:"version"`
	Columns map[string]any `json:"columns"`
}
