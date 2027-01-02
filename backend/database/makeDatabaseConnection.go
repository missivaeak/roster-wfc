// Package database provides an interface for interacting with the database
package database

// hydrations := []protocol.Envelope[jsontext.Value]{
// 	{
// 		Type:      "hydration",
// 		ID:        uuid.New().String(),
// 		Direction: "down",
// 		Data: protocol.EventHydration{
// 			Version: 1,
// 			Table:   "event",
// 			ID:      "1",
// 			Columns: map[string]any{
// 				"date": "2028-01-01",
// 				"time": "20:00:00",
// 			},
// 		},
// 	},
// 	{
// 		Type:      "hydration",
// 		ID:        uuid.New().String(),
// 		Direction: "down",
// 		Data: protocol.Hydration{
// 			Version: 1,
// 			Table:   "assignment",
// 			ID:      "1",
// 			Columns: map[string]any{
// 				"event_id":     "1",
// 				"player_id":    "1",
// 				"character_id": "1",
// 			},
// 		},
// 	},
// 	{
// 		Type:      "hydration",
// 		ID:        uuid.New().String(),
// 		Direction: "down",
// 		Data: protocol.Hydration{
// 			Version: 1,
// 			Table:   "player",
// 			ID:      "1",
// 			Columns: map[string]any{},
// 		},
// 	},
// 	{
// 		Type:      "hydration",
// 		ID:        uuid.New().String(),
// 		Direction: "down",
// 		Data: protocol.Hydration{
// 			Version: 1,
// 			Table:   "character",
// 			ID:      "1",
// 			Columns: map[string]any{
// 				"player_id": "1",
// 				"class":     "warrior",
// 			},
// 		},
// 	},
// 	{
// 		Type:      "hydration",
// 		ID:        uuid.New().String(),
// 		Direction: "down",
// 		Data: protocol.Hydration{
// 			Version: 1,
// 			Table:   "tag",
// 			ID:      "1",
// 			Columns: map[string]any{
// 				"character_id": "1",
// 				"type":         "spec",
// 				"value":        "arms",
// 			},
// 		},
// 	},
// 	{
// 		Type:      "hydration",
// 		ID:        uuid.New().String(),
// 		Direction: "down",
// 		Data: protocol.Hydration{
// 			Version: 1,
// 			Table:   "tag",
// 			ID:      "2",
// 			Columns: map[string]any{
// 				"character_id": "1",
// 				"type":         "role",
// 				"value":        "melee",
// 			},
// 		},
// 	},
// }
