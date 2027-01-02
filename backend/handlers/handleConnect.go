package handlers

import (
	"uuid"

	"github.com/missivaeak/roster-wfc/backend/protocol"
	"github.com/samber/lo"
)

func HandleConnect() ([][]byte, error) {
	raidHydration := protocol.Envelope[protocol.RaidHydration]{
		Type:      "raidHydration",
		ID:        uuid.New().String(),
		Direction: "down",
		Data: protocol.RaidHydration{
			ID:      "1",
			Version: 1,
			Bosses: []protocol.BossView{
				{
					ID:      "1",
					Version: 1,
					Name:    "Onyxia",
					RaidID:  "1",
					Tags: []protocol.Tag{
						{
							ID:          "1",
							Version:     1,
							Name:        "Tank",
							Icon:        "tank",
							Description: "Tank",
							Amount:      2,
						},
					},
				},
			},
		},
	}

	playerHydration := protocol.Envelope[protocol.PlayerHydration]{
		Type:      "playerHydration",
		ID:        uuid.New().String(),
		Direction: "down",
		Data: protocol.PlayerHydration{
			ID:      "1",
			Version: 1,
			Name:    "Player 1",
			Characters: []protocol.CharacterView{
				{
					ID:      "1",
					Version: 1,
					Name:    "Character 1",
					Class:   "Warrior",
					Tags: []protocol.Tag{
						{
							ID:          "1",
							Version:     1,
							Name:        "Tank",
							Icon:        "tank",
							Description: "Tank",
							Amount:      1,
						},
					},
				},
			},
		},
	}

	eventHydration := protocol.Envelope[protocol.EventHydration]{
		Type:      "eventHydration",
		ID:        uuid.New().String(),
		Direction: "down",
		Data: protocol.EventHydration{
			ID:      "1",
			Version: 1,
			Date:    "2023-03-01",
			Time:    "12:00:00",
			Size:    20,
			Attendances: []protocol.Attendance{
				{
					ID:            "1",
					Version:       1,
					EventID:       "1",
					CharacterID:   "1",
					PlayerID:      "1",
					RaidBotStatus: "signed",
					Status:        "available",
				},
			},
			BossIDs: []string{"1"},
		},
	}

	return lo.MapErr(
		[]protocol.JSONFormatter{raidHydration, playerHydration, eventHydration},
		func(item protocol.JSONFormatter, _ int) ([]byte, error) {
			return item.FormatJSON()
		},
	)
}
