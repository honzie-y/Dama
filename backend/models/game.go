package models

import (
	"time"

	"github.com/google/uuid"
)

// Game Records for persistent storage in database
type Game struct {
	GameID uuid.UUID `json:"game_id" gorm:"column:game_id;type:uuid;not null;primaryKey;unique;default:gen_random_uuid()"`
	GameLevel string `json:"game_level" gorm:"column:game_level;not null"`
	GameSize int `json:"game_size" gorm:"column:game_size;not null"`
	Bot bool `json:"bot" gorm:"column:bot;not null"`
	Status string `json:"status" gorm:"column:status;not null"`
	Winner uuid.UUID `json:"winner" gorm:"column:winner"`
	CreatedAt time.Time `json:"created_at" gorm:"column:created_at;not null"`
	EndAt time.Time `json:"end_at" gorm:"column:end_at"`
}

type GamePlayer struct {
	GameID uuid.UUID `json:"game_id" gorm:"column:game_id;not null"`
	PlayerID uuid.UUID `json:"player_id" gorm:"column:player_id;not null"`
	Coins int `json:"coins" gorm:"column:coins;not null"`
}

// Game Sessions for real time
type GameState struct {
	GameID uuid.UUID
	GameLevel string
	GameSize int
	Bot bool
	Players []*PlayerState
	CurrentTurn uuid.UUID
	Status string
	Round int
	UpdateAt time.Time
}

type PlayerState struct {
	UserID uuid.UUID
	Username string
	HorsePieces [20]*HorseState
	Coins int
	Dice [3]int
	Connected bool
}

type HorseState struct {
	Position [3]int
	onBoard bool
}

type DiceAction struct {
	UserID uuid.UUID
	Dice [3]int
}

type PlaceHorseAction struct {
	UserID uuid.UUID
	Amount int
	Steps int
}

type WalkHorseAction struct {
	UserID uuid.UUID
	Steps int
	Horses []int
}

