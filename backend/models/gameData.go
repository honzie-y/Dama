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
}

type GamePlayer struct {
	GameID uuid.UUID `json:"game_id" gorm:"column:game_id;not null"`
	PlayerID uuid.UUID `json:"player_id" gorm:"column:player_id;not null"`
	Coins int `json:"coins" gorm:"column:coins;not null"`
}

// Game Sessions for real time
type GameState struct {
	GameID uuid.UUID `json:"game_id"`
	GameLevel string `json:"game_level"`
	GameSize int `json:"game_size"`
	Bot bool `json:"bot"`
	Players []PlayerState `json:"players"`
	CurrTurn uuid.UUID `json:"curr_turn"`
	TotalCoins int `json:"total_coins"`
	Status string `json:"status"`
	Round int `json:"round"`
	UpdatedAt time.Time `json:"updated_at"`
}

type PlayerState struct {
	PlayerID uuid.UUID `json:"player_id"`
	Username string `json:"username"`
	HorsePieces [20]HorseState `json:"horse_pieces"`
	Points int `json:"points"`
	CurrDice [3]int `json:"curr_dice"`
	TrueDice [3]int `json:"true_dice"`
	SideDice [][3]int `json:"side_dice"`
	TrueDicePunish int `json:"true_dice_punish"`
	Connected bool `json:"connected"`
}

type HorseState struct {
	Position [3]int `json:"position"`
	OnBoard bool `json:"on_board"`
}

