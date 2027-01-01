package handlers

import (
	"uuid"

	"github.com/missivaeak/roster-wfc/backend/protocol"
	"github.com/samber/lo"
)

func HandleConnect() ([][]byte, error) {
	hydrationMessages := []protocol.Envelope[protocol.HydrationMessage]{
		{
			Type:      "hydration",
			ID:        uuid.New().String(),
			Direction: "down",
			Data: protocol.HydrationMessage{
				Version: 1,
				Columns: protocol.TableRow{},
				Table:   "players",
				ID:      uuid.New().String(),
			},
		},
	}

	return lo.MapErr(
		hydrationMessages,
		func(item protocol.Envelope[protocol.HydrationMessage], index int) ([]byte, error) {
			return item.FormatJSON()
		},
	)
}
