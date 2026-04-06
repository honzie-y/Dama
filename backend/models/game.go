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
	Points int `json:"points" gorm:"column:points;not null"`
	Coins int `json:"coins" gorm:"column:coins;not null"`
}

// Game Sessions for real time
type GameState struct {
	GameID uuid.UUID `json:"game_id"`
	GameLevel string `json:"game_level"`
	GameSize int `json:"game_size"`
	TotalCoins int `json:"total_coins"`
	FinalCoins []FinalCoins `json:"final_coins"`
	Bot bool `json:"bot"`
	Players []PlayerState `json:"players"`
	MoveOwner uuid.UUID `json:"move_owner"`
	MoveMotive string `json:"move_motive"`
	MoveTimes int `json:"move_times"`  // track two actions - walk horses and place horses 
	MoveHorsesNum int `json:"move_horses_num"` // track the amount of horses that can be placed
	MoveSteps int `json:"move_steps"` // track the steps for walk horses and place horses
	DiceOwner uuid.UUID `json:"dice_owner"`// Priority: action times > dice times
	DiceTimes int `json:"dice_times"` // track roll dices
	TrueSideHits int `json:"true_side_hits"`
	HGGFirstPasser uuid.UUID `json:"hhg_first_passer"`
	Winner uuid.UUID `json:"winner"`
	Round int `json:"round"`
	Board [91]Cell `json:"board"`
	Status string `json:"status"`
	UpdatedAt time.Time `json:"updated_at"`
}

type PlayerState struct {
	PlayerID uuid.UUID `json:"player_id"`
	Username string `json:"username"`
	HorsePieces [20]HorseState `json:"horse_pieces"`
	Points int `json:"points"`
	LatestDice [3]int `json:"latest_dice"`
	DiceM int `json:"dice_m"` // track the M of true side dice of the player
	TrueDice [3]int `json:"true_dice"`
	SideDice [][3]int `json:"side_dice"`
	Connected bool `json:"connected"`
}

type HorseState struct {
	Position int `json:"position"`
	OnBoard bool `json:"on_board"`
	ReachedDest bool `json:"reached_dest"`
}

type Cell struct {
	CurrOwner uuid.UUID `json:"curr_owner"`
	HorsePieces []int `json:"horse_pieces"`
}

type FinalCoins struct {
	PlayerID uuid.UUID `json:"player_id"`
	Coins int `json:"coins"`
}



