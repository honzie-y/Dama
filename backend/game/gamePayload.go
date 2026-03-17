package game

import "github.com/google/uuid"

type Dices [3]int

type GameAction string

const (
	
)


type horsesPlaced struct {
	Horses []int `json:"horses"`
}


type shangCaiPayload struct {
	Points int `json:"points"`
	CurrDices [3]int `json:"curr_dices"`
	CurrTurn uuid.UUID `json:"curr_turn"`
	NextAction GameAction `json:"next_action"`
}