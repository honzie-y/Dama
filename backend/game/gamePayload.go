package game

import (
	"encoding/json"

	"github.com/google/uuid"
)

type Dices [3]int

type GameAction string

const (
	rollDices GameAction = "roll_dices"
	rollDicesPlaceHorses GameAction = "roll_dices_place_horses"
	chooseHorsesToWalk GameAction = "choose_horses_to_walk"
)

type handlePayload struct {
	Update json.RawMessage `json:"update"`
	Next json.RawMessage `json:"next"`
}

type moveHorses struct {
	PlayerID uuid.UUID `json:"player_id"`
	HorsePieces []int `json:"horse_pieces"`
	Steps int `json:"steps"`
	FinalPosition int `json:"final_position"`
}

type AttackedHorses struct {
	PlayerID uuid.UUID `json:"player_id"`
	HorsePieces []int `json:"horses_pieces"`
}

type rollDicesPlaceHorsesUpdate struct {
	PlayerID uuid.UUID `json:"player_id"`
	UpdateOf GameAction `json:"update_of"`
	Points int `json:"points"`
	PlaceHorses moveHorses `json:"place_horses"`
	AttackedHorses `json:"attacked_horses"`
	Dices DicesInfo `json:"dices"`
}

type rollDicesUpdate struct {
	PlayerID uuid.UUID `json:"player_id"`
	UpdateOf GameAction `json:"update_of"`
	Points int `json:"points"`
	Dices DicesInfo `json:"dices"`
}

type walkHorsesUpdate struct {
	PlayerID uuid.UUID `json:"player_id"`
	UpdateOf GameAction `json:"update_of"`
	WalkHorses moveHorses `json:"walk_horses"`
	AttackedHorses `json:"attacked_horses"`
}

type nextAction struct {
	PlayerID uuid.UUID `json:"player_id"`
	Action GameAction `json:"action"`
}




