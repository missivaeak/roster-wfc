package protocol

// EventView is a struct for joined data about an event
type EventView struct {
	ID          string       `json:"id"`
	Version     int          `json:"version"`
	Date        string       `json:"date"`
	Time        string       `json:"time"`
	Size        int          `json:"size"`
	BossIDs     []string     `json:"bossIds"`
	Attendances []Attendance `json:"attendances"`
}

// PlayerView is a struct for joined data about a player and characters
type PlayerView struct {
	ID         string          `json:"id"`
	Version    int             `json:"version"`
	Name       string          `json:"name"`
	Characters []CharacterView `json:"characters"`
}

// CharacterView is a struct for joined data about a character
type CharacterView struct {
	ID       string `json:"id"`
	Version  int    `json:"version"`
	Name     string `json:"name"`
	PlayerID string `json:"playerId"`
	Class    string `json:"class"`
	Tags     []Tag  `json:"tags"`
}

// RaidView is a struct for joined data about a raid
type RaidView struct {
	ID      string     `json:"id"`
	Version int        `json:"version"`
	Name    string     `json:"name"`
	Bosses  []BossView `json:"bosses"`
}

// BossView is a struct for joined data about a boss
type BossView struct {
	ID      string `json:"id"`
	Version int    `json:"version"`
	Name    string `json:"name"`
	RaidID  string `json:"raidId"`
	Tags    []Tag  `json:"tags"`
}

// Event is an event that players can attendance
type Event struct {
	ID      string `json:"id"`
	Version int    `json:"version"`
	Date    string `json:"date"`
	Time    string `json:"time"`
	Size    int    `json:"size"`
}

// Raid is a raid which can have bosses assigned to it
type Raid struct {
	ID      string `json:"id"`
	Version int    `json:"version"`
	Name    string `json:"name"`
}

// Boss is a boss in the event
type Boss struct {
	ID      string `json:"id"`
	Version int    `json:"version"`
	Name    string `json:"name"`
	RaidID  string `json:"raidId"`
}

// EventBoss is a cross table of bosses for events
type EventBoss struct {
	ID      string `json:"id"`
	Version int    `json:"version"`
	EventID string `json:"eventID"`
	BossID  string `json:"bossID"`
}

// BossTag is a tag for a boss, signifying a required tag for that boss
type BossTag struct {
	ID      string `json:"id"`
	Version int    `json:"version"`
	BossID  string `json:"bossID"`
	TagID   string `json:"tagID"`
}

// Tag is something a character can have that a boss requires
type Tag struct {
	ID          string `json:"id"`
	Version     int    `json:"version"`
	Name        string `json:"name"`
	Icon        string `json:"icon"`
	Description string `json:"description"`
	Amount      int    `json:"amount"`
}

// CharacterTag is a cross table for assigning tags to characters
type CharacterTag struct {
	ID          string `json:"id"`
	Version     int    `json:"version"`
	CharacterID string `json:"characterId"`
	TagID       string `json:"tagId"`
}

// Attendance is a players attendance for an event
type Attendance struct {
	ID            string `json:"id"`
	Version       int    `json:"version"`
	EventID       string `json:"eventId"`
	CharacterID   string `json:"characterId"`
	PlayerID      string `json:"playerId"`
	RaidBotStatus string `json:"raidBotStatus"`
	Status        string `json:"status"`
}

// Player is a player that can attend events and have characters, corresponds to discord user
type Player struct {
	ID      string `json:"id"`
	Version int    `json:"version"`
	Name    string `json:"name"`
}

// Character is owned by a player and can be assigned tags
type Character struct {
	ID       string `json:"id"`
	Version  int    `json:"version"`
	Name     string `json:"name"`
	PlayerID string `json:"playerId"`
	Class    string `json:"class"`
}
