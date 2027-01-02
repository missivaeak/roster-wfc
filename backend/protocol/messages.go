// Package protocol contains JSON types shared with the frontend.
// Run go generate ./backend/... from the repository root after editing them.
package protocol

//go:generate go tool tygo generate

// MessageData is the payload of an envelope
type MessageData interface {
	EventHydration | PlayerHydration | Ping | Pong | Ack | Error
}

// Envelope is a JSON object that contains a message and a type and metadata
type Envelope[T any] struct {
	Type      string `json:"type"`
	ID        string `json:"id"`
	Direction string `json:"direction" tstype:"'up' | 'down'"`
	Data      T      `json:"data"`
}

// Ping is a standard ping message
type Ping struct{}

// Pong is a standard pong message
type Pong struct{}

// Ack is a standard ack message
type Ack struct{}

// Error is some kind of negative response
type Error struct {
	Text string `json:"text"`
}

// EventHydration sends a message with event and attendance data
type EventHydration struct {
	EventView `tstype:",extends"`
}

// PlayerHydration sends player, chararcter and tag data
type PlayerHydration struct {
	PlayerView `tstype:",extends"`
}

// RaidHydration sends raid data
type RaidHydration struct {
	RaidView `tstype:",extends"`
}
